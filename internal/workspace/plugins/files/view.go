// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"image/color"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// areas are the places of the card's parts; one it does not show is empty.
type peekAreas struct {
	card, close, back ui.Rect
	list, title, code ui.Rect
	actions           []action // the buttons, of the last line and of the title
	find, with        ui.Rect  // the fields of the search and of replacing
	view              ui.Rect  // the rendered file, beside the text in two columns
}

// action is a button, with what a click on it does.
type action struct {
	at    ui.Rect
	label string
	key   string // said when the mouse is on it
	main  bool   // filled to stand out
	off   string // why it cannot do it now: it is dimmed, and a click says why
	do    func() tea.Cmd
}

// listWidth is the columns of the list, in a card that has inner of them.
func (p *Card) listWidth(inner int) int {
	auto := min(max(inner*34/100, 30), 48)
	if p.content != nil { // its rows are lines of code, which want the room
		auto = min(max(inner*45/100, 30), 72)
	}
	return p.plugin.side.Width(auto, inner)
}

func (p *Card) areas() (a peekAreas) {
	a.card = p.host.Area()
	cw, ch := a.card.W, a.card.H
	if cw < 24 || ch < 10 {
		return a
	}
	x, inner := a.card.X+1, cw-2
	p.placeActions(&a)
	a.close = ui.Rect{X: x + inner - ui.CloseWidth, Y: a.card.Y + 1, W: ui.CloseWidth, H: 1}
	p.contentButton(&a)
	// Under the field and its rule, over the rule and the line of keys.
	y, h := a.card.Y+3, ch-6
	list := 0
	switch {
	case inner >= ui.Split: // the folders stay in sight wherever there is room for them
		list = p.listWidth(inner)
		a.list = ui.Rect{X: x, Y: y, W: list, H: h}
		list++
	case p.read, p.editing:
		a.back = ui.Rect{X: x, Y: y, W: ui.CloseWidth, H: 1}
	default:
		a.list = ui.Rect{X: x, Y: y, W: inner, H: h}
		return a
	}
	a.title = ui.Rect{X: x + list, Y: y, W: inner - list, H: 1}
	p.placeTop(&a)
	// A rule parts the title from the file.
	a.code = ui.Rect{X: x + list, Y: y + 2, W: inner - list - 1, H: h - 2} // and its bar
	if p.view() == modeSplit {
		// The text, its bar, a rule, the rendered file and its bar.
		text := (a.code.W - 2) / 2
		a.view = ui.Rect{X: a.code.X + text + 2, Y: a.code.Y, W: a.code.W - 2 - text, H: a.code.H}
		a.code.W = text
	}
	return a
}

// picked is the fill of the row marked, stronger than that of the one under the
// mouse.
var picked color.Color = lipgloss.Color("#443a75")

// noAgent says why nothing can be sent, with no agent in the tab to send it to.
func (p *Card) noAgent() string {
	if p.host.CanSend() {
		return ""
	}
	return "No agent in this tab: start claude, codex or another to send to it."
}

// sendButton says what Enter types into the agent.
func (p *Card) sendButton() string {
	r, _ := p.current()
	if r.dir {
		return " ↵ send folder "
	}
	return sendLabel(p.sendLines())
}

func (p *Card) folderButton() string { return " " + p.host.Look().Icons.Files + " show folder " }

// offered are the buttons for what is marked, or for the file being edited.
func (p *Card) offered() []action {
	quietly := func(do func()) func() tea.Cmd {
		return func() tea.Cmd { do(); return nil }
	}
	if p.editing {
		return []action{
			{label: sendLabel(p.sendLines()), off: p.noAgent(), do: quietly(p.sendFromEdit)},
			{label: " save ", key: "ctrl+s", main: p.doc.dirty, do: quietly(p.save)},
			{label: " done ", key: "esc", do: quietly(p.stopEdit)},
			{label: " copy ", key: "ctrl+c", do: p.edCopy},
			{label: " cut ", key: "ctrl+x", do: p.cut},
			{label: " paste ", key: "ctrl+v", do: p.paste},
			{label: " undo ", key: "ctrl+z", do: quietly(func() { p.doc.undo(); p.touched() })},
			{label: " redo ", key: "ctrl+y", do: quietly(func() { p.doc.redo(); p.touched() })},
			{label: " comment ", key: "ctrl+/", do: quietly(p.comment)},
			{label: " replace ", key: "ctrl+h", do: p.openReplace},
			{label: " go to line ", key: "ctrl+g", do: p.openGoTo},
		}
	}
	r, ok := p.current()
	if !ok {
		return nil
	}
	all := p.draftActions()
	if !r.up {
		all = append(all, action{label: p.sendButton(), key: "enter", main: true, off: p.noAgent(), do: quietly(p.tellAgent)})
	}
	if !r.dir && len(p.raw) > 0 {
		all = append(all, action{label: " edit ", key: "ctrl+e", main: true, do: quietly(p.startEdit)},
			action{label: " copy ", key: "ctrl+c", do: p.copyOut})
	}
	if !r.dir {
		all = append(all, action{label: " ↗ open with… ", key: "ctrl+o", do: p.askEditor})
	}
	return append(all, action{label: p.folderButton(), do: quietly(func() { p.openPicked(true) })})
}

// placeActions puts the buttons on the last line, as many as there is room for,
// the first ones first, so that nothing needs a key to be known.
func (p *Card) placeActions(a *peekAreas) {
	x, end := a.card.X+2, a.card.X+a.card.W-1
	for _, b := range p.offered() {
		if n := ansi.StringWidth(b.label); x+n <= end {
			b.at = ui.Rect{X: x, Y: a.card.Y + a.card.H - 2, W: n, H: 1}
			a.actions = append(a.actions, b)
			x += n + 1
		}
	}
}

// actionLine is the last line: those buttons.
func (p *Card) actionLine(a peekAreas, width int) string {
	s, x := "", a.card.X+1
	for _, b := range a.actions {
		if b.at.Y != a.card.Y+a.card.H-2 { // one of the top
			continue
		}
		fg, fill := color.Color(theme.Lavender), color.Color(ui.Selected)
		switch hovered := p.host.Look().Hovered(b.at); {
		case b.off != "":
			fg = theme.Gray
		case b.main && hovered:
			fg, fill = theme.Bright, theme.Pink
		case b.main || hovered:
			fg, fill = theme.Bright, theme.Purple
		}
		s += strings.Repeat(" ", b.at.X-x) + p.host.Look().Pill(b.label, fg, fill)
		x = b.at.X + b.at.W
	}
	if a.code.W == 0 && p.said != "" { // no rule over a file to say it on
		s += "  " + ui.Paint(theme.Amber).Render(p.said)
	}
	return ui.Line(s, width, nil)
}

// status is the rule under the name of the file, which says the key of the
// button under the mouse, what was just done, or what the mouse does. While
// replacing, it holds that field.
func (p *Card) status(a peekAreas) string {
	width, rule := a.title.W, ui.Paint(ui.Border)
	if a.with.W > 0 {
		s := " " + ui.Line(p.find.with.View(), a.with.W, nil)
		x := a.with.X + a.with.W
		for _, b := range a.actions {
			if b.at.Y != a.with.Y {
				continue
			}
			fg, fill := theme.Lavender, ui.Selected
			if p.host.Look().Hovered(b.at) {
				fg, fill = theme.Bright, theme.Purple
			}
			s += strings.Repeat(" ", b.at.X-x) + p.host.Look().Pill(b.label, fg, fill)
			x = b.at.X + b.at.W
		}
		if p.said != "" {
			s += "  " + ui.Paint(theme.Amber).Render(p.said)
		}
		return ui.Line(s, width, nil)
	}
	said, ink := p.said, ui.Paint(theme.Amber)
	if d := p.draft(); said == "" && d != nil && !p.editing {
		said = d.summary()
	}
	if r, ok := p.current(); said == "" && ok && !r.dir {
		said, ink = "click to type  ·  click a number to mark its line  ·  ↑↓ choose", ui.Paint(theme.Muted)
		switch {
		case p.showsPreview() && p.changesSaid() != "":
			said = p.changesSaid()
		case p.editing:
			said = "editing  ·  esc to leave"
		case p.previewing():
			said = "ctrl+e to edit  ·  ctrl+f to find  ·  alt+m to change the view"
		}
	}
	for _, b := range a.actions {
		switch hovered := p.host.Look().Hovered(b.at); {
		case hovered && b.off != "" && p.said == "":
			said, ink = b.off, ui.Paint(theme.Amber)
		case hovered && b.key != "":
			said, ink = "shortcut: "+b.key, ui.Paint(theme.Lavender)
		}
	}
	if said == "" {
		return rule.Render(strings.Repeat("─", width))
	}
	said = ansi.Truncate(said, max(width-4, 0), "…")
	return rule.Render("─ ") + ink.Render(said) + rule.Render(" "+strings.Repeat("─", max(width-ansi.StringWidth(said)-3, 0)))
}

// draw draws it anew.
func (p *Card) draw() []string {
	a := p.areas()
	if a.card.W < 24 || a.card.H < 10 {
		return nil
	}
	inner := a.card.W - 2
	split := a.list.W > 0 && a.code.W > 0
	edge := ui.Paint(ui.Border)
	rule := func(mid string) string {
		bar := strings.Repeat("─", inner)
		if split {
			bar = strings.Repeat("─", a.list.W) + mid + strings.Repeat("─", inner-a.list.W-1)
		}
		return bar
	}
	var list, code []string
	if a.list.W > 0 {
		narrow := a.list
		narrow.W--
		list = p.drawList(narrow)
		for i, cell := range p.cells(p.bars(a)[0], 0) {
			list[i] += cell
		}
	}
	if a.code.W > 0 {
		code = append([]string{p.title(a), p.status(a)}, p.drawBody(a)...)
	}
	top, taken := "", 0
	for _, b := range a.actions {
		if b.at.Y == a.close.Y {
			fg, fill := theme.Lavender, ui.Selected
			if b.main || p.host.Look().Hovered(b.at) {
				fg, fill = theme.Bright, theme.Purple
			}
			top, taken = p.host.Look().Pill(b.label, fg, fill)+" ", b.at.W+1
		}
	}
	over := edge.Render(rule("┬"))
	if p.content != nil { // the count stays in sight, on the rule over the list
		over = p.countRule(a, inner, rule("┬"))
	}
	lines := []string{
		ui.Line(" "+p.input.View(), inner-ui.CloseWidth-taken, nil) + top + p.host.Look().Cross(a.close, nil),
		over,
	}
	for i := range a.card.H - 6 {
		s := ""
		if list != nil {
			s += list[i]
		}
		if split {
			s += p.plugin.side.Line(a.list, p.host.Look())
		}
		if code != nil {
			s += code[i]
		}
		lines = append(lines, s)
	}
	lines = append(lines, edge.Render(rule("┴")), p.actionLine(a, inner))
	// The rules reach the frame.
	return ui.Frame(lines, a.card.W, 1, a.card.H-4)
}

// countRule is the rule under the field with what was found written on it, over
// the list.
func (p *Card) countRule(a peekAreas, inner int, bar string) string {
	room := inner
	if a.list.W > 0 && a.code.W > 0 {
		room = a.list.W
	}
	said := ansi.Truncate(p.content.said(), max(room-4, 0), "…")
	used := ansi.StringWidth(said) + 3
	if said == "" || used > room {
		return ui.Paint(ui.Border).Render(bar)
	}
	return ui.Paint(ui.Border).Render("─ ") + ui.Paint(theme.Lavender).Render(said) +
		ui.Paint(ui.Border).Render(" "+string([]rune(bar)[used:]))
}

// drawBody draws what is under the title: the file as text, rendered, or both
// side by side, each with its bar.
func (p *Card) drawBody(a peekAreas) []string {
	bars := p.bars(a)
	barred := func(rows []string, s scrolled, held int) []string {
		if s.top == nil {
			return rows
		}
		cells := p.cells(s, held)
		if held == 2 {
			p.markBar(cells, s)
		}
		for i, cell := range cells {
			rows[i] += cell
		}
		return rows
	}
	switch p.view() {
	case modePreview:
		p.sy = syncState{}
		return barred(p.drawPreview(a.code), bars[2], 2)
	case modeSplit:
		p.align(a)
		left := barred(p.drawCode(a.code), bars[1], 1)
		right := barred(p.drawPreview(a.view), bars[2], 2)
		p.sy.record(p)
		rule := ui.Paint(ui.Border).Render("│")
		for i := range left {
			left[i] += rule + right[i]
		}
		return left
	}
	p.sy = syncState{}
	return barred(p.drawCode(a.code), bars[1], 1)
}

// rel is a path as the card shows it: from the project's folder, if in it.
func (p *Card) rel(path string) string {
	if rel, err := filepath.Rel(p.root, path); err == nil && filepath.IsLocal(rel) {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(p.host.Short(path))
}

// title is the line over the file: where it is, and the button back to the
// list.
func (p *Card) title(a peekAreas) string {
	s, room := " ", a.title.W-2
	if a.back.W > 0 {
		s = ui.Paint(theme.Lavender).Bold(true).Render(" "+p.host.Look().Icons.Back+" ") + " "
		room -= ui.CloseWidth
	}
	r, ok := p.current()
	if !ok {
		return ui.Line(s, a.title.W, nil)
	}
	right, taken := p.topRight(a)
	room -= taken
	if r.up {
		r.path = filepath.Clean(r.path)
	}
	dir, name := "", p.rel(r.path)
	if i := strings.LastIndexByte(name, '/'); i >= 0 {
		dir, name = name[:i+1], name[i+1:]
	}
	if p.editing { // which mode the keys are in is plain to see
		mode := p.host.Look().Pill(" EDITING ", theme.Bright, theme.Purple) + " "
		room -= ansi.StringWidth(mode)
		s += mode
	}
	unsaved := ""
	if p.plugin.drafts[r.path] != nil {
		unsaved = "  ● unsaved"
		room -= ansi.StringWidth(unsaved)
	}
	name = ansi.Truncate(ui.OneLine(name), room, "…")
	if left := room - ansi.StringWidth(name); dir != "" && left >= 4 {
		s += ui.Paint(theme.Muted).Render(ui.Tail(ui.OneLine(dir), left))
	}
	s += ui.Paint(theme.Bright).Bold(true).Render(name) + ui.Paint(theme.Amber).Render(unsaved)
	return ui.Line(s, a.title.W-taken, nil) + right
}

// drawList draws the rows of the list in sight, keeping the one marked there.
func (p *Card) drawList(at ui.Rect) (lines []string) {
	if p.sel != p.shownSel { // it moved: the list follows
		p.top = min(p.top, max(p.sel-1, 0))
		p.top = max(p.top, p.sel-at.H+1)
		p.shownSel = p.sel
	}
	p.top = max(min(p.top, len(p.items)-at.H), 0)
	_, _, browsing := p.browsed(p.input.Value())
	for i := range at.H {
		n := p.top + i
		if n >= len(p.items) {
			s := ""
			if len(p.items) == 0 && i == 0 {
				s = ui.Paint(theme.Muted).Render("  " + p.empty())
			}
			lines = append(lines, ui.Line(s, at.W, nil))
			continue
		}
		r := p.items[n]
		if r.gap {
			lines = append(lines, ui.Line("", at.W, nil))
			continue
		}
		if r.note {
			lines = append(lines, ui.Line(ui.Paint(theme.Amber).Render(" "+r.heading), at.W, nil))
			continue
		}
		if r.heading != "" {
			// The heading of a section, and a rule to the end of the list.
			head := " " + ui.Tail(ui.OneLine(r.heading), at.W-2) + " "
			rest := strings.Repeat("─", max(at.W-ansi.StringWidth(head)-1, 0))
			lines = append(lines, ui.Line(ui.Paint(theme.Lavender).Bold(true).Render(head)+ui.Paint(ui.Border).Render(rest), at.W, nil))
			continue
		}
		bg := picked
		mark := ui.Ink(theme.Pink, bg).Render("▌")
		if n != p.sel {
			mark = " "
			if !p.host.Look().Hovered(ui.Rect{X: at.X, Y: at.Y + i, W: at.W, H: 1}) {
				bg = nil
			} else {
				bg = ui.Selected
				mark = ui.Ink(theme.Text, bg).Render(" ")
			}
		}
		row := ""
		switch {
		case r.head != nil:
			row = p.headRow(*r.head, at.W-1, bg)
		case r.hit != nil:
			row = hitRow(r, at.W-1, bg)
		default:
			row = p.listRow(r, at.W-2, browsing, bg)
		}
		lines = append(lines, ui.Line(mark+row, at.W, bg))
	}
	return lines
}

// empty is what the list says with nothing in it.
func (p *Card) empty() string {
	switch s := p.content; {
	case s == nil && p.ready:
		return "No file by that name."
	case s == nil:
		return "Reading the project…"
	case utf8.RuneCountInString(s.term) < minTerm:
		return fmt.Sprintf("Type %d characters or more.", minTerm)
	case !s.done:
		return "Searching…"
	case s.failed:
		return "The search failed."
	}
	return "No match in any file."
}

// listRow is a file or folder in the list: its name, the letters found lit, and
// after it, dimmed, the folder it is in.
func (p *Card) listRow(r peekRow, width int, browsing bool, bg color.Color) string {
	if r.up {
		return ui.Ink(theme.Lavender, bg).Bold(true).Render(" "+p.host.Look().Icons.Back+" ..") + ui.Ink(theme.Muted, bg).Render("  back")
	}
	rel := filepath.ToSlash(p.rel(r.path))
	start := strings.LastIndexByte(rel, '/') + 1
	icon, iconInk := p.host.Look().Icons.Doc, ui.Ink(ui.KindColor(r.path), bg)
	if r.dir {
		icon, iconInk = p.host.Look().Icons.Dir, ui.Ink(theme.Lavender, bg)
	}
	s := ui.Ink(theme.Text, bg).Render(" ")
	if r.tree {
		chevron := " "
		switch {
		case r.open:
			chevron = "▾"
		case r.dir:
			chevron = "▸"
		}
		s += ui.Ink(theme.Muted, bg).Render(strings.Repeat("  ", r.depth) + chevron + " ")
	}
	s += iconInk.Render(icon) + ui.Ink(theme.Text, bg).Render(" ")
	for i, c := range rel[start:] {
		style := ui.Ink(theme.Silver, bg)
		if slices.Contains(r.marks, start+i) {
			style = ui.Ink(theme.Pink, bg).Bold(true)
		}
		s += style.Render(ui.OneLine(string(c)))
	}
	if r.dir && !r.tree {
		s += ui.Ink(theme.Muted, bg).Render("/")
	}
	if r.line > 0 {
		s += ui.Ink(theme.Amber, bg).Render(":" + strconv.Itoa(r.line))
	}
	if p.plugin.drafts[r.path] != nil { // changes not saved
		s += ui.Ink(theme.Amber, bg).Render(" ●")
	}
	if p.edited(r.path) { // an editor of it is running
		s += ui.Ink(theme.Pink, bg).Bold(true).Render(" >_")
	}
	// The folder shows where the list is not that of one folder.
	if left := width - ansi.StringWidth(s) - 2; start > 0 && !browsing && !r.tree && left >= 4 {
		dim := theme.Muted
		if bg == picked { // too faint to read over it
			dim = theme.Silver
		}
		s += ui.Ink(dim, bg).Render("  " + ui.Tail(ui.OneLine(rel[:start-1]), left))
	}
	return ansi.Truncate(s, width+1, "…")
}

// drawCode draws the file marked, its long lines broken to be read whole, or
// what a folder holds.
func (p *Card) drawCode(at ui.Rect) (lines []string) {
	if p.editing {
		return p.drawEditor(at)
	}
	if r, ok := p.current(); ok && r.dir {
		inside := folderRows(r.path)
		for i := range at.H {
			s := ""
			if i < len(inside) {
				name := ui.OneLine(filepath.Base(inside[i].path))
				if inside[i].dir {
					name += "/"
				}
				s = ui.Paint(theme.Muted).Render("  " + name)
			}
			lines = append(lines, ui.Line(s, at.W, nil))
		}
		return lines
	}
	digits := max(len(strconv.Itoa(len(p.lines))), 2)
	p.wrap(max(at.W-digits-5, 1)) // the mark, the number, the rule and a margin
	if p.place {
		first := slices.IndexFunc(p.wrapped, func(r codeRow) bool { return r.line == p.mark })
		p.at, p.place = first-at.H/3, false
	}
	if p.goTo > 0 {
		above := p.above
		if above < 0 {
			above = at.H / 3
		}
		if first := slices.IndexFunc(p.wrapped, func(r codeRow) bool { return r.line == p.goTo }); first >= 0 {
			p.at = first - above
		}
		p.goTo = 0
	}
	total := len(p.wrapped)
	if p.note != "" {
		total++
	}
	p.at = max(min(p.at, total-at.H), 0)
	var starts []int
	if p.pick.moved || p.find.open || p.content != nil {
		starts = p.starts()
	}
	for i := range at.H {
		n, s := p.at+i, ""
		switch {
		case n < len(p.wrapped):
			r := p.wrapped[n]
			number, bar, ink := strings.Repeat(" ", digits), " ", ui.Paint(theme.Muted)
			if r.line == p.mark {
				bar, ink = ui.Paint(theme.Amber).Render("▌"), ui.Paint(theme.Amber).Bold(true)
			}
			if r.line != p.mark {
				bar = p.draft().bar(r.line - 1)
			}
			if r.first {
				number = fmt.Sprintf("%*d", digits, r.line)
			}
			start := 0
			if starts != nil {
				start = starts[n]
			}
			text := p.highlight(n, r.line-1, start)
			switch {
			case p.find.open:
				whole := []rune(p.raw[r.line-1])
				text = p.light(text, whole, r.line-1, runeAt(whole, start), len(whole))
			case p.content != nil && r.line == p.mark:
				whole := []rune(p.raw[r.line-1])
				text = p.contentLit(text, whole, runeAt(whole, start))
			}
			s = bar + ink.Render(number) + ui.Paint(ui.Border).Render(" │ ") + text + ansi.ResetStyle
		case n == len(p.wrapped) && p.note != "":
			s = ui.Paint(theme.Amber).Render("  " + p.note)
		}
		lines = append(lines, ui.Line(s, at.W, nil))
	}
	return lines
}
