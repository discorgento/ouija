// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package liber

import (
	"strings"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// A right click on the page opens a small menu under it, whose one item types
// into the agent of the tab, or a shell at its prompt, what is marked, if the
// click is on it, and else the line under the click. Nothing is submitted: that
// Enter is the user's, and the page gives way to the terminal for it. It looks
// as the menu of a tab does, and as the one that sends to this page.
const (
	menuWidth = 28 // the frame, and "No agent or shell here" with a space at each side
	menuRows  = 4  // the frame, the item and the line under it
	menuKey   = "s"
)

// pick is what the last drag copied, and where it was, for as long as the page
// stays as it was.
type pick struct {
	text     string
	from, to textarea.Position
}

// has reports whether the position is on what was picked.
func (p pick) has(at textarea.Position) bool {
	after := func(a, b textarea.Position) bool { return a.Row > b.Row || a.Row == b.Row && a.Col >= b.Col }
	return p.text != "" && after(at, p.from) && after(p.to, at)
}

// menu is the one open: where it is in the box, counted from its top left
// corner, and what it would send.
type menu struct {
	at   ui.Rect
	text string
}

// lineAt is the line of the page shown at row y of the field, whole whatever the
// rows the box wraps it in; "" below the text, where the field resolves to its
// end.
func (c *card) lineAt(y int) string {
	lines := strings.Split(c.input.Value(), "\n")
	at := c.input.PositionAt(0, y)
	if at.Row >= len(lines) {
		return ""
	}
	line := lines[at.Row]
	if at.Row == len(lines)-1 && at.Col >= len([]rune(line)) {
		return ""
	}
	return line
}

// openMenu opens the menu for a right click at m, if it is on the text.
func (c *card) openMenu(m tea.Mouse) {
	c.menu = nil
	f, r := c.field(), c.Place(c.host.Area())
	y := m.Y - f.Y
	if c.tab == nil || y < 0 || y >= f.H || r.W < menuWidth+2 || r.H < menuRows+3 {
		return
	}
	x := max(min(m.X-f.X, f.W-1), 0)
	text := c.lineAt(y)
	if c.picked.has(c.input.PositionAt(x, y)) {
		text = c.picked.text
	}
	// Under the click, so the line stays in sight; above it with no room under.
	row, col := m.Y-r.Y+1, m.X-r.X
	if row+menuRows > r.H-1 {
		row = m.Y - r.Y - menuRows
	}
	c.menu = &menu{
		at:   ui.Rect{X: max(min(col, r.W-1-menuWidth), 1), Y: max(row, 1), W: menuWidth, H: menuRows},
		text: text,
	}
}

// menuRect is the menu on the screen.
func (c *card) menuRect() ui.Rect {
	r, at := c.Place(c.host.Area()), c.menu.at
	return ui.Rect{X: r.X + at.X, Y: r.Y + at.Y, W: at.W, H: at.H}
}

// menuItem is where the item is on the screen: the row under the top of the frame.
func (c *card) menuItem() ui.Rect {
	r := c.menuRect()
	return ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: 1}
}

// menuWhy is why the menu cannot send what it has, or "".
func (c *card) menuWhy() string {
	switch {
	case strings.TrimSpace(c.menu.text) == "":
		return "Nothing to send"
	case c.host.TextTarget() == "":
		return "No agent or shell here"
	}
	return ""
}

// menuClick takes a click on the menu: on the item it sends, on the rest of it
// nothing happens.
func (c *card) menuClick(m tea.Mouse) {
	if m.Button == tea.MouseLeft && c.menuItem().Has(m.X, m.Y) {
		c.sendMenu()
	}
}

// sendMenu types what the menu has into the agent, which closes the card. What
// could not be done is said in the footer, in place of the menu.
func (c *card) sendMenu() {
	if c.menuWhy() != "" {
		return
	}
	text := c.menu.text
	c.menu = nil
	if why := c.host.SendText(text); why != "" {
		c.said = why
	}
}

// drawMenu lays the menu over the rows of the box: its item, dimmed with the
// reason below it when it cannot be done, and else what it would send.
func (c *card) drawMenu(rows []string, width int) {
	why := c.menuWhy()
	room := menuWidth - 4
	label, key := ui.Paint(theme.Silver), ui.Paint(theme.Lavender).Bold(true)
	below := strings.Join(strings.Fields(c.menu.text), " ")
	switch {
	case why != "":
		label, key, below = ui.Paint(theme.Muted), ui.Paint(theme.Muted), why
	case c.host.Look().Hovered(c.menuItem()):
		label, key = ui.Paint(theme.Pink).Bold(true), ui.Paint(theme.Pink).Bold(true)
	}
	text := "Send to " + c.host.TextTarget()
	if c.host.TextTarget() == "" {
		text = "Send to agent" // there is none, and the reason is below
	}
	gap := max(room-ansi.StringWidth(text)-len(menuKey), 1)
	content := []string{
		" " + label.Render(text) + strings.Repeat(" ", gap) + key.Render(menuKey),
		" " + ui.Paint(theme.Gray).Render(ansi.Truncate(below, room, "…")),
	}
	ui.Paste(rows, c.menu.at, ui.Box("", content, menuWidth, theme.Lavender), width)
}
