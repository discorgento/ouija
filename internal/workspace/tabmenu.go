// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
)

// A right click on a tab opens its menu under it, which acts on that tab without
// going to it: rename it, pin or unpin it, lay it to rest in Limbo or close it.
// The letter of an item or a click on it does what it says, and ↑ ↓ and enter
// too. Esc, a click away or a key of ouija closes it. While it is open, it has
// the keys and the mouse: nothing reaches a terminal.
const (
	tabMenuRows = 8  // the frame, the five items and the line that says why one cannot be done
	tabMenuMin  = 21 // the narrowest it is, with room for its items
	tabMenuMax  = 40 // the widest, for a long reason
)

// tabMenu is the menu of a tab. It holds the tab, not its place, which may
// change while the menu is open.
type tabMenu struct {
	project *project
	tab     *tab
	sel     int  // the item the keys act on
	keyed   bool // a key picked it, so it shows

	// The menu of text selected in a terminal has these, and no tab's items: it
	// opens under the click, and goes with the tab it was opened on.
	items   []menuItem
	preview string // what it would write, on the line under the items
	at      cell   // where it was opened
}

// menuItem is an item of the menu: what it says, its key, why it cannot be
// done, if it cannot, and what it does.
type menuItem struct {
	label, key, off string
	do              func() tea.Cmd
}

// openTabMenu opens the menu of p's tab i, where the screen has room for it.
func (w *workspace) openTabMenu(p *project, i int) {
	w.tabMenu = &tabMenu{project: p, tab: p.tabs[i]}
	if w.tabMenuRect().W == 0 {
		w.tabMenu = nil
	}
}

// menuTab is where the tab of the menu is now, on the tab bar in sight, or ok
// false when it is not there.
func (w *workspace) menuTab() (p *project, i int, ok bool) {
	m := w.tabMenu
	if m == nil || w.selected() != m.project {
		return nil, 0, false
	}
	i = slices.Index(m.project.tabs, m.tab)
	if m.items != nil && m.project.current() != m.tab {
		return nil, 0, false
	}
	return m.project, i, i >= 0
}

// tabMenuItems are the items of the menu, for its tab as it is now.
func (w *workspace) tabMenuItems() []menuItem {
	p, i, ok := w.menuTab()
	if !ok {
		return nil
	}
	if w.tabMenu.items != nil {
		return w.tabMenu.items
	}
	t := p.tabs[i]
	pin := "Pin"
	if t.pinned {
		pin = "Unpin"
	}
	remind := menuItem{"Remind me…", "m", "", func() tea.Cmd { return w.askRemind(t) }}
	if t.remind != nil {
		remind = menuItem{"Cancel reminder", "m", "", func() tea.Cmd { w.cancelReminder(t); return nil }}
	}
	return []menuItem{
		{"Rename", "r", "", func() tea.Cmd { return w.askRenameTab(p, i) }},
		{pin, "p", "", func() tea.Cmd { w.pinTab(p, t); return nil }},
		// One that cannot rest stays, and the status line says why.
		{"Rest in Limbo", "o", w.restBlock(p, i), func() tea.Cmd { w.askRest(p, i); return nil }},
		remind,
		// The whole tab, as its × closes it.
		{"Close", "x", "", func() tea.Cmd { w.askCloseTab(p, i); return nil }},
	}
}

// tabMenuRect is where the menu is: a rounded box on the rule under the bar,
// from the label of its tab and pulled left to fit the screen, as wide as its
// longest line. It is empty with no menu in sight, or no room for one.
func (w *workspace) tabMenuRect() Rect {
	p, i, ok := w.menuTab()
	if !ok {
		return Rect{}
	}
	if w.tabMenu.items != nil {
		return w.textMenuRect()
	}
	width := tabMenuMin
	for _, it := range w.tabMenuItems() {
		width = max(width, min(ansi.StringWidth(it.off)+4, tabMenuMax))
	}
	// A reminder with a note widens it too, up to its widest.
	width = max(width, min(ansi.StringWidth(w.remindLine())+4, tabMenuMax))
	a := w.layout()
	if w.width < width || a.tabs.Y+1+tabMenuRows+len(w.remindRows(width-4))-1 > a.status.Y {
		return Rect{}
	}
	for _, l := range w.tabLabels(p) {
		if l.tab == i {
			return Rect{X: max(min(l.x, w.width-width), 0), Y: a.tabs.Y + 1, W: width, H: tabMenuRows + len(w.remindRows(width-4)) - 1}
		}
	}
	return Rect{}
}

// menuOpen reports whether the menu is open, and closes it once it has no place
// in sight: its tab went, or the screen got too small for it.
func (w *workspace) menuOpen() bool {
	if w.tabMenu != nil && w.tabMenuRect().W == 0 {
		w.tabMenu = nil
	}
	return w.tabMenu != nil
}

// menuItemAt is the item of the menu at x, y, or -1.
func (w *workspace) menuItemAt(x, y int) int {
	r := w.tabMenuRect()
	k := y - r.Y - 1
	if r.W == 0 || k < 0 || k >= len(w.tabMenuItems()) || x <= r.X || x >= r.X+r.W-1 {
		return -1
	}
	return k
}

// pickTabMenu closes the menu and does what its item k says.
func (w *workspace) pickTabMenu(k int) tea.Cmd {
	items := w.tabMenuItems()
	w.tabMenu = nil
	if k < 0 || k >= len(items) {
		return nil
	}
	return items[k].do()
}

// moveTabMenu moves the item the keys act on by d, past those that cannot be
// done.
func (w *workspace) moveTabMenu(d int) {
	items, m := w.tabMenuItems(), w.tabMenu
	m.keyed = true
	for range items {
		m.sel = step(m.sel, d, len(items))
		if items[m.sel].off == "" {
			return
		}
	}
}

// tabMenuKey takes the keys while the menu is open.
func (w *workspace) tabMenuKey(msg tea.KeyPressMsg) tea.Cmd {
	items := w.tabMenuItems()
	switch key := msg.String(); key {
	case "esc":
		w.tabMenu = nil
	case "up", "k":
		w.moveTabMenu(-1)
	case "down", "j":
		w.moveTabMenu(1)
	case "enter":
		return w.pickTabMenu(w.tabMenu.sel)
	default:
		if k := slices.IndexFunc(items, func(it menuItem) bool { return it.key == key }); k >= 0 {
			return w.pickTabMenu(k)
		}
	}
	return nil
}

// tabMenuMouse takes the mouse while the menu is open, and reports whether the
// message was for it. A click on an item does what it says, and a click away
// only closes the menu. The release of a click it took is its own, and so is a
// drag from there; the wheel away from it closes it and goes on.
func (w *workspace) tabMenuMouse(msg tea.MouseMsg) (tea.Cmd, bool) {
	switch msg.(type) {
	case tea.MouseReleaseMsg:
		held := w.menuHeld
		w.menuHeld = false
		return nil, held
	case tea.MouseMotionMsg:
		return nil, w.menuHeld
	}
	if !w.menuOpen() {
		return nil, false
	}
	m := msg.Mouse()
	over := w.tabMenuRect().Has(m.X, m.Y)
	if _, wheel := msg.(tea.MouseWheelMsg); wheel {
		if !over {
			w.tabMenu = nil
		}
		return nil, over
	}
	w.menuHeld = true
	switch k := w.menuItemAt(m.X, m.Y); {
	case !over:
		w.tabMenu = nil
	case m.Button == tea.MouseLeft && k >= 0:
		return w.pickTabMenu(k), true
	}
	return nil, true
}

// onMenuItem reports whether the cell at x, y is an item of the menu that can
// be done.
func (w *workspace) onMenuItem(x, y int) bool {
	k := w.menuItemAt(x, y)
	return k >= 0 && w.tabMenuItems()[k].off == ""
}

// overlayTabMenu draws the menu: each item with its key at the right, the one
// under the mouse or picked in pink and one that cannot be done dimmed, with
// why on the line under them.
func (w *workspace) overlayTabMenu(rows []string) {
	r := w.tabMenuRect()
	if r.W == 0 {
		return
	}
	hover := -1
	if w.mouseAt.W > 0 {
		hover = w.menuItemAt(w.mouseAt.X, w.mouseAt.Y)
	}
	room := r.W - 4 // inside the frame, with a space at each side
	var content []string
	why, onRemind := "", false
	for k, it := range w.tabMenuItems() {
		label, key := paint(theme.Silver), paint(theme.Lavender).Bold(true)
		switch {
		case it.off != "":
			label, key, why = paint(theme.Muted), paint(theme.Muted), it.off
		case k == hover || w.tabMenu.keyed && k == w.tabMenu.sel:
			label, key = paint(theme.Pink).Bold(true), paint(theme.Pink).Bold(true)
			onRemind = onRemind || it.key == "m" && w.tabMenu.items == nil
		}
		gap := max(room-ansi.StringWidth(it.label)-ansi.StringWidth(it.key), 1)
		content = append(content, " "+label.Render(it.label)+strings.Repeat(" ", gap)+key.Render(it.key))
	}
	// What is left of a reminder takes the line where nothing is off, or when its
	// item is the one under the mouse or the keys.
	if info := w.remindLine(); info != "" && (why == "" || onRemind) {
		why = info
	}
	if why == "" {
		why = w.tabMenu.preview
	}
	lines := []string{why}
	if info := w.remindLine(); info != "" && why == info {
		lines = w.remindRows(room)
	}
	// The box keeps its height, whichever text the mouse brings up.
	for k := range w.remindRows(room) {
		line := ""
		if k < len(lines) {
			line = paint(theme.Gray).Render(ansi.Truncate(lines[k], room, "…"))
		}
		content = append(content, " "+line)
	}
	w.overlay(rows, r, content)
}
