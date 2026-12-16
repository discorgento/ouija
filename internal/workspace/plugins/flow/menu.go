// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package flow

import (
	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// The menu a right click on a box opens: what can be done to that agent.

const menuW = 28

// item is a line of the menu.
type item struct {
	label string
	do    func(c *card, id string)
}

var items = []item{
	{"Rename", func(c *card, id string) { c.startRename(id) }},
	{"Role: plans", func(c *card, id string) { c.setRole(id, plugins.RolePlans) }},
	{"Role: builds", func(c *card, id string) { c.setRole(id, plugins.RoleBuilds) }},
	{"Role: reviews", func(c *card, id string) { c.setRole(id, plugins.RoleReviews) }},
	{"Role: tests", func(c *card, id string) { c.setRole(id, plugins.RoleTests) }},
	{"Role: your own words…", func(c *card, id string) { c.startRole(id) }},
	{"Role: from the drawing", func(c *card, id string) { c.setRole(id, "") }},
	{"Go to its terminal", func(c *card, id string) { c.board.GoTo(id) }},
	{"Remove its flows", func(c *card, id string) {
		c.unflow(id)
		c.said = "No flow to or from " + c.name(id) + " now."
	}},
	{"Close the agent…", func(c *card, id string) { c.board.CloseAgent(id) }},
}

// menu is the menu open, on the box of id, at x, y of the screen.
type menu struct {
	id   string
	x, y int
	at   int // the item chosen with the keys
}

// openMenu opens the menu of the box id where the mouse is, kept inside the
// card.
func (c *card) openMenu(id string, m tea.Mouse) {
	r := c.Place(c.host.Area())
	x := min(m.X, r.X+r.W-1-menuW)
	y := min(m.Y, r.Y+r.H-1-len(items)-2)
	c.menu = &menu{id: id, x: max(x, r.X+1), y: max(y, r.Y+1)}
	c.chosen, c.drag, c.dragged = id, "", false
}

// menuRect is where the menu is on the screen.
func (c *card) menuRect() ui.Rect {
	return ui.Rect{X: c.menu.x, Y: c.menu.y, W: menuW, H: len(items) + 2}
}

// menuKey takes a key while the menu is open.
func (c *card) menuKey(k string) {
	switch k {
	case "up", "shift+tab":
		c.menu.at = (c.menu.at + len(items) - 1) % len(items)
	case "down", "tab":
		c.menu.at = (c.menu.at + 1) % len(items)
	case "enter":
		c.pick(c.menu.at)
	default: // esc, or any other key, closes it
		c.menu = nil
	}
}

// menuClick takes a click while the menu is open: on an item it does it, and
// anywhere else it closes the menu.
func (c *card) menuClick(m tea.Mouse) {
	if i := m.Y - c.menu.y - 1; c.menuRect().Has(m.X, m.Y) && i >= 0 && i < len(items) {
		c.pick(i)
		return
	}
	c.menu = nil
}

func (c *card) pick(i int) {
	id := c.menu.id
	c.menu = nil
	items[i].do(c, id)
}

// drawMenu lays the menu over the lines of the card, whose box is at r.
func (c *card) drawMenu(lines []string, r ui.Rect) {
	at := c.menuRect()
	look := c.host.Look()
	var rows []string
	for i, it := range items {
		ink := ui.Paint(theme.Silver)
		row := ui.Rect{X: at.X + 1, Y: at.Y + 1 + i, W: menuW - 2, H: 1}
		if i == c.menu.at || look.Hovered(row) {
			ink = ui.Ink(theme.Bright, theme.Purple).Bold(true)
		}
		rows = append(rows, ink.Render(ui.Line(" "+it.label, menuW-2, nil)))
	}
	box := ui.Box(c.name(c.menu.id), rows, menuW, theme.Pink)
	rel := ui.Rect{X: at.X - r.X, Y: at.Y - r.Y, W: at.W, H: at.H}
	ui.Paste(lines, rel, box, r.W)
}
