// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/theme"
)

// A moon on the tab bar, beside the bell, is always there and counts the tabs at
// rest. Their list opens under it as the inbox opens under the bell, from the
// keyboard or a click, each project's tabs under its name, the newest first. A
// tab of it is invoked back, or forgotten.

// ── the moon ─────────────────────────────────────────────────────────

// As a tab goes to rest the moon flashes a few times, so the eye follows it
// there.
const (
	moonFrames = 6
	moonStep   = 120 * time.Millisecond
)

type moonMsg struct{}

func moonTick() tea.Cmd { return tea.Tick(moonStep, func(time.Time) tea.Msg { return moonMsg{} }) }

// stepMoon is one turn of the flash: it returns the next, or nil once it is over.
func (w *workspace) stepMoon() tea.Cmd {
	w.moonFrame = max(w.moonFrame-1, 0)
	if w.moonFrame == 0 {
		w.flashing = false
		return nil
	}
	return moonTick()
}

// limboLabel is the button of Limbo on the tab bar, named as the split is, with
// how many tabs rest.
func (w *workspace) limboLabel() string {
	if n := len(w.limbo); n > 0 {
		return fmt.Sprintf(" %s limbo %d ", w.icons.limbo+w.icons.wordGap, n)
	}
	return " " + w.icons.limbo + w.icons.wordGap + " limbo "
}

// limboRect is where the moon is: after the split and before the bell, always in
// sight where the bell is, so that a tab can be seen to be taken there.
func (w *workspace) limboRect() Rect {
	bell := w.bellRect()
	if bell.W == 0 {
		return Rect{}
	}
	n := ansi.StringWidth(w.limboLabel())
	return Rect{X: bell.X - n, Y: bell.Y, W: n, H: 1}
}

func (w *workspace) overlayLimboButton(rows []string) {
	b := w.limboRect()
	if b.W == 0 {
		return
	}
	// As the split, with how many tabs rest.
	label := w.limboLabel()
	// Pink as a tab goes to rest there, under the mouse and with its list open.
	flash := w.moonFrame > 0 && w.moonFrame%2 == 0
	s := w.bare(label, flash || w.hovered(b) || w.limboOpen)
	w.put(rows, b.Y, b.X, s)
}

// ── the list ─────────────────────────────────────────────────────────

// limboListRect is where the list opens: where the inbox does, but only as tall
// as what rests in it, so the setting under the tabs is in sight. It is empty
// when the screen is too small.
func (w *workspace) limboListRect() Rect {
	r := w.inboxRect()
	if r.W == 0 {
		return r
	}
	lines := len(w.limboRows())
	if lines == 0 {
		lines = 5 // a blank line, what it is, and what to do
	}
	// The border, the title and its rule, the rule under the lines, the setting
	// and the keys.
	r.H = min(r.H, lines+7)
	return r
}

// limboOrder is the order of the list, as places in w.limbo: by project, the
// newest rest first, and the projects by their newest rest.
func (w *workspace) limboOrder() (order []int) {
	var projects []*project
	tabs := map[*project][]int{}
	for i := len(w.limbo) - 1; i >= 0; i-- {
		p := w.limbo[i].project
		if tabs[p] == nil {
			projects = append(projects, p)
		}
		tabs[p] = append(tabs[p], i)
	}
	for _, p := range projects {
		order = append(order, tabs[p]...)
	}
	return order
}

// limboRow is a line of the list: the name of a project, or a tab at rest of it.
type limboRow struct {
	name string // the project's, on its line
	at   int    // the tab's place in limboOrder, or -1 on the line of a project
}

// limboRows are the lines of the list: each project's name, then its tabs.
func (w *workspace) limboRows() (rows []limboRow) {
	order := w.limboOrder()
	names := w.limboNames()
	var last *project
	for k, i := range order {
		if p := w.limbo[i].project; p != last {
			rows = append(rows, limboRow{name: names[p], at: -1})
			last = p
		}
		rows = append(rows, limboRow{at: k})
	}
	return rows
}

// limboNames are the names of the projects of the tabs at rest. Two of one name
// are told apart as the inbox tells them, those that went with their last tab
// counted after those that are still there.
func (w *workspace) limboNames() map[*project]string {
	all := slices.Clone(w.projects)
	for _, r := range w.limbo {
		if !slices.Contains(all, r.project) {
			all = append(all, r.project)
		}
	}
	plain, count := make([]string, len(all)), map[string]int{}
	for k, p := range all {
		plain[k] = w.restingName(p)
		count[plain[k]]++
	}
	names, seen := map[*project]string{}, map[string]int{}
	for k, p := range all {
		name := plain[k]
		seen[name]++
		if count[name] > 1 {
			name = fmt.Sprintf("%s #%d", name, seen[name])
		}
		names[p] = name
	}
	return names
}

// restingName is the name of p, as the sidebar has it. One that went with its
// last tab has the name it will have back: the one the user gave it, or else
// the folder of the tab of it that will be first.
func (w *workspace) restingName(p *project) string {
	switch {
	case slices.Contains(w.projects, p):
		return w.name(p)
	case p.title != "":
		return p.title
	}
	var first *resting
	for i, r := range w.limbo {
		if r.project == p && len(r.tab.Folders) > 0 && (first == nil || r.at < first.at) {
			first = &w.limbo[i]
		}
	}
	switch {
	case first == nil:
		return ""
	case first.tab.Folders[0] == w.home:
		return "~"
	}
	return termsafe.Clean(filepath.Base(first.tab.Folders[0]))
}

// limboRoom is how many lines of the list are in sight: those between the title
// and its rule above, and the rule, the footer and the last line below.
func (w *workspace) limboRoom() int {
	return max(w.limboListRect().H-6-len(w.limboFooter()), 0)
}

// limboEntries are the lines of the list in sight, each with its place.
func (w *workspace) limboEntries() (rows []limboRow, places []Rect) {
	r := w.limboListRect()
	if r.W == 0 {
		return nil, nil
	}
	all := w.limboRows()
	first := min(w.limboTop, max(len(all)-1, 0))
	for i, row := range all[first:min(first+w.limboRoom(), len(all))] {
		rows = append(rows, row)
		places = append(places, Rect{X: r.X + 1, Y: r.Y + 3 + i, W: r.W - 2, H: 1})
	}
	return rows, places
}

// limboFooter is what the list says above its last line: the setting of
// auto-rest, which ‹ and › change.
func (w *workspace) limboFooter() []string {
	less, more := w.restArrows()
	arrow := func(at Rect, s string) string {
		if w.hovered(at) {
			return paint(theme.Pink).Bold(true).Render(s)
		}
		return paint(theme.Lavender).Bold(true).Render(s)
	}
	label, value, _ := strings.Cut(w.restSetting(), ": ")
	return []string{" " + paint(theme.Gray).Render(label+": ") + paint(theme.Text).Render(value) + " " +
		arrow(less, "‹") + arrow(more, "›")}
}

// restSetting is the setting of auto-rest as the footer of the list says it.
func (w *workspace) restSetting() string {
	if w.restAfter == 0 {
		return "auto-rest: off"
	}
	return "auto-rest: ask after " + restLabel(w.restAfter)
}

// restArrows are the ‹ and › of the setting, on the line of the footer, over the
// last line of the list.
func (w *workspace) restArrows() (less, more Rect) {
	r := w.limboListRect()
	if r.W == 0 {
		return Rect{}, Rect{}
	}
	x, y := r.X+2+ansi.StringWidth(w.restSetting())+1, r.Y+r.H-3
	return Rect{X: x, Y: y, W: 1, H: 1}, Rect{X: x + 1, Y: y, W: 1, H: 1}
}

func (w *workspace) openLimbo() {
	if w.limboListRect().W == 0 {
		w.note = "the screen is too small for Limbo"
		return
	}
	w.inboxOpen = false
	w.limboOpen, w.limboTop, w.limboSel, w.limboKeyed = true, 0, 0, false
}

// restLine is what the list says of a tab at rest, in room columns: a moon, its
// name in the style given and its agents, each in its color. The name gives way
// first, down to half the room.
func (w *workspace) restLine(r resting, style lipgloss.Style, room int) string {
	var names, agents []string
	for _, a := range r.tab.Agents {
		if name := cleanTitle(a.Name); name != "" && !slices.Contains(names, name) {
			names = append(names, name)
			agents = append(agents, paint(kindColor(a.Name)).Render(name))
		}
	}
	name := ansi.Truncate(restName(r), max(room-4-ansi.StringWidth(strings.Join(names, " ")), room/2), "…")
	mark := ""
	if r.tab.Remind != nil {
		mark = w.icons.remind + " " // a reminder goes on while it rests
	}
	line := paint(theme.Lavender).Render(w.icons.limbo+" "+mark) + style.Render(name) + "  " + strings.Join(agents, " ")
	// The note has the room left, and gives way first.
	if note := firstLine(r.tab.Note); note != "" && w.liberOn() {
		if left := room - ansi.StringWidth(line) - 2; left > 3 {
			line += "  " + paint(theme.Muted).Render(ansi.Truncate(note, left, "…"))
		}
	}
	return ansi.Truncate(line, room, "…")
}

// firstLine is the first line of a note that has more than spaces, trimmed.
func firstLine(note string) string {
	for line := range strings.Lines(note) {
		if line = strings.TrimSpace(line); line != "" {
			return line
		}
	}
	return ""
}

func (w *workspace) overlayLimbo(rows []string) {
	r := w.limboListRect()
	if !w.limboOpen || r.W == 0 {
		return
	}
	title := " " + w.icons.limbo + " " + paint(theme.Bright).Bold(true).Render("Limbo")
	if n := len(w.limbo); n > 0 {
		title += " " + paint(theme.Lavender).Bold(true).Render(fmt.Sprint(n))
	}
	rule := func(s string) string {
		return " " + paint(theme.Muted).Render(s+strings.Repeat("─", max(r.W-4-ansi.StringWidth(s), 0)))
	}
	content := []string{title, rule("")}
	order := w.limboOrder()
	shown, places := w.limboEntries()
	// The name and the agents end before the age, or invoke, and the ×.
	room := max(r.W-2-3-1-len("invoke")-1-closeWidth, 0)
	for i, row := range shown {
		if row.at < 0 {
			content = append(content, " "+paint(theme.Gray).Render(ansi.Truncate(row.name, r.W-4, "…")))
			continue
		}
		name := paint(theme.Bright)
		if w.limboPicked(row, places[i]) {
			name = paint(theme.Pink).Bold(true)
		}
		content = append(content, "   "+w.restLine(w.limbo[order[row.at]], name, room))
	}
	if len(w.limbo) == 0 {
		for _, line := range []string{
			"", "Nothing here yet.",
			"Send a tab to Limbo to free space and memory.",
			"Bring it back whenever you want.",
			"Right click a tab, press o, or drag it here.",
		} {
			if line != "" {
				line = " " + paint(theme.Muted).Render(line)
			}
			content = append(content, line)
		}
	}
	foot := w.limboFooter()
	top := max(r.H-4-len(foot), 0) // the title, its rule and the lines in sight
	for len(content) < top {
		content = append(content, "")
	}
	// The rule under the lines tells how many tabs are past them.
	all, below := w.limboRows(), 0
	for _, row := range all[min(min(w.limboTop, max(len(all)-1, 0))+len(shown), len(all)):] {
		if row.at >= 0 {
			below++
		}
	}
	more := ""
	if below > 0 {
		more = fmt.Sprintf("↓ %d more ", below)
	}
	content = append(append(append(content[:top], rule(more)), foot...),
		" "+paint(theme.Muted).Render("enter invoke · x forget"))
	w.overlay(rows, r, content)
	shut := headerButton(r)
	cross := paint(theme.Muted)
	if w.hovered(shut) {
		cross = paint(theme.Red).Bold(true)
	}
	w.put(rows, shut.Y, shut.X, cross.Render(w.icons.closeLabel()))
	for i, row := range shown {
		if row.at < 0 {
			continue
		}
		x := entryCross(places[i])
		age := paint(theme.Muted).Render(ago(time.Since(w.limbo[order[row.at]].since)))
		if w.limboPicked(row, places[i]) {
			age = paint(theme.Pink).Bold(true).Render("invoke")
		}
		c := paint(theme.Muted)
		if w.hovered(x) {
			c = paint(theme.Red).Bold(true)
		}
		w.put(rows, x.Y, x.X-ansi.StringWidth(age)-1, age)
		w.put(rows, x.Y, x.X, c.Render(w.icons.closeLabel()))
	}
}

// limboPicked reports whether a tab of the list in sight at stands out: the
// mouse is on it, but not on its ×, or a key picked it.
func (w *workspace) limboPicked(row limboRow, at Rect) bool {
	return row.at >= 0 && (w.hovered(at) && !w.hovered(entryCross(at)) || w.limboKeyed && row.at == w.limboSel)
}

// pickLimbo moves the tab the keys act on, and scrolls to keep it in sight, with
// the name of its project when it is the first of it.
func (w *workspace) pickLimbo(to int) {
	w.limboKeyed = true
	w.limboSel = max(min(to, len(w.limbo)-1), 0)
	rows := w.limboRows()
	at := slices.IndexFunc(rows, func(row limboRow) bool { return row.at == w.limboSel })
	if at < 0 {
		w.limboTop = 0
		return
	}
	from := at
	if at > 0 && rows[at-1].at < 0 {
		from = at - 1
	}
	w.limboTop = max(min(w.limboTop, from), at-max(w.limboRoom(), 1)+1)
	w.limboTop = max(min(w.limboTop, len(rows)-1), 0)
}

// limboLets reports whether k goes on past the open list, which closes: the keys
// of ouija itself, as the inbox lets them through, Alt+Shift+I among them, but
// not Alt+Shift+O, the list's own.
func limboLets(k tea.KeyPressMsg) bool {
	return (ouijaKey(k) || isKey(k, "alt+shift+i")) && !isKey(k, "alt+shift+o")
}

// limboKey takes the keys while the list is open.
func (w *workspace) limboKey(msg tea.KeyPressMsg) tea.Cmd {
	msg.Mod &^= lockMods
	order := w.limboOrder()
	w.limboSel = max(min(w.limboSel, len(order)-1), 0) // one may have been forgotten
	switch msg.String() {
	case "esc", "O", "q", "alt+shift+o":
		w.limboOpen = false
	case "up", "k":
		w.pickLimbo(w.limboSel - 1)
	case "down", "j":
		w.pickLimbo(w.limboSel + 1)
	case "left":
		w.cycleRestAfter(-1)
	case "right":
		w.cycleRestAfter(1)
	case "enter":
		if w.limboSel < len(order) {
			w.limboOpen = false
			w.invoke(order[w.limboSel])
		}
	case "x", "delete", "backspace":
		if w.limboSel < len(order) {
			w.askForget(order[w.limboSel])
		}
	}
	return nil
}

// ── the mouse ────────────────────────────────────────────────────────

// limboMouse takes the mouse messages for the moon and the list, and reports
// whether the message was for them, as noticeMouse does for the inbox.
func (w *workspace) limboMouse(msg tea.MouseMsg) bool {
	if _, release := msg.(tea.MouseReleaseMsg); release {
		held := w.limboHeld
		w.limboHeld = false
		return held
	}
	took := w.limboClick(msg)
	if _, click := msg.(tea.MouseClickMsg); click && took {
		w.limboHeld = true
	}
	return took
}

func (w *workspace) limboClick(msg tea.MouseMsg) bool {
	m := msg.Mouse()
	_, click := msg.(tea.MouseClickMsg)
	_, wheel := msg.(tea.MouseWheelMsg)
	if moon := w.limboRect(); click && m.Button == tea.MouseLeft && moon.Has(m.X, m.Y) {
		if w.limboOpen {
			w.limboOpen = false
		} else {
			w.openLimbo()
		}
		return true
	}
	if !w.limboOpen {
		return false
	}
	r := w.limboListRect()
	switch {
	case r.W == 0:
		w.limboOpen = false
		return false
	case wheel && r.Has(m.X, m.Y):
		if m.Button == tea.MouseWheelUp {
			w.limboTop = max(w.limboTop-1, 0)
		} else {
			w.limboTop = max(min(w.limboTop+1, len(w.limboRows())-1), 0)
		}
		return true
	case !click:
		return false
	case !r.Has(m.X, m.Y):
		w.limboOpen = false
		return !w.pastList(m) // on what takes the user somewhere, it goes on
	}
	if less, more := w.restArrows(); m.Button == tea.MouseLeft {
		switch {
		case headerButton(r).Has(m.X, m.Y):
			w.limboOpen = false
		case less.Has(m.X, m.Y):
			w.cycleRestAfter(-1)
		case more.Has(m.X, m.Y):
			w.cycleRestAfter(1)
		}
	}
	order := w.limboOrder()
	rows, places := w.limboEntries()
	for i, at := range places {
		if rows[i].at < 0 || !at.Has(m.X, m.Y) {
			continue
		}
		switch k := order[rows[i].at]; {
		case m.Button == tea.MouseRight || m.Button == tea.MouseLeft && entryCross(at).Has(m.X, m.Y):
			w.askForget(k)
		case m.Button == tea.MouseLeft:
			w.limboOpen = false
			w.invoke(k)
		}
	}
	return true
}

// limboHand reports whether the cell at x, y is clicked on in the moon or the
// list.
func (w *workspace) limboHand(x, y int) bool {
	if w.limboRect().Has(x, y) {
		return true
	}
	if !w.limboOpen {
		return false
	}
	if r := w.limboListRect(); r.W > 0 && headerButton(r).Has(x, y) {
		return true
	}
	if less, more := w.restArrows(); less.Has(x, y) || more.Has(x, y) {
		return true
	}
	rows, places := w.limboEntries()
	for i, at := range places {
		if rows[i].at >= 0 && at.Has(x, y) {
			return true
		}
	}
	return false
}
