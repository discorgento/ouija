// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package docker

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/ui"
)

func (c *Card) key(msg tea.KeyPressMsg) tea.Cmd {
	msg.Mod &^= ui.LockMods
	key := msg.String()
	if c.alert.Eat() { // the first key reads it away, and does nothing else
		return nil
	}
	if c.ask != "" {
		yes := c.yes
		c.ask, c.yes = "", nil
		if key == "y" {
			return yes()
		}
		return nil
	}
	c.said = ""
	heading := c.sel < len(c.rows) && c.rows[c.sel].at < 0
	page := max(c.host.Height()-14, 1)
	switch key {
	case "esc", "q", "ctrl+q", "ctrl+c":
		c.host.Close()
	case "up", "k":
		return c.choose(c.sel - 1)
	case "down", "j":
		return c.choose(c.sel + 1)
	case "home", "g":
		return c.choose(0)
	case "end", "G":
		return c.choose(len(c.rows) - 1)
	case "left", "h":
		if heading {
			c.fold(true)
		} else if c.sel < len(c.rows) { // to the heading of its group
			g := c.rows[c.sel].group
			return c.choose(slices.IndexFunc(c.rows, func(r row) bool { return r.group == g && r.at < 0 }))
		}
	case "right", "l":
		if heading {
			c.fold(false)
		}
	case "pgup":
		c.back += page
	case "pgdown":
		c.back = max(c.back-page, 0)
	case "enter":
		if heading {
			c.fold(!c.folded[c.groups[c.rows[c.sel].group].name])
		} else {
			c.enter(true)
		}
	case "s":
		c.enter(false)
	case "t":
		if r := c.remote; r != nil {
			c.ask = "Use the Docker at " + r.Host + "?"
			c.yes = func() tea.Cmd {
				trust(r.Host)
				return c.read()
			}
		}
	case "r":
		if c.err != "" {
			return c.read()
		}
		return c.restart()
	case "space":
		return c.toggle()
	}
	return nil
}

// mouse acts on the card; a click away from it closes it.
func (c *Card) mouse(msg tea.MouseMsg) tea.Cmd {
	m, a := msg.Mouse(), c.areas()
	switch msg.(type) {
	case tea.MouseWheelMsg:
		by := 0
		switch m.Button {
		case tea.MouseWheelUp:
			by = -3
		case tea.MouseWheelDown:
			by = 3
		}
		switch {
		case a.list.Has(m.X, m.Y):
			c.top += by
		case a.detail.Has(m.X, m.Y):
			c.back = max(c.back-by, 0)
		}
	case tea.MouseMotionMsg:
		c.plugin.side.Move(m, a.list)
		if c.bar.Held() && m.Button == tea.MouseLeft {
			c.bar.Drag(logScroll{c}, c.logsAt, m)
		}
	case tea.MouseReleaseMsg:
		c.plugin.side.Release()
		c.bar.Release()
	case tea.MouseClickMsg:
		if c.alert.Eat() { // a click reads it away, and does nothing else
			return nil
		}
		if m.Button != tea.MouseLeft {
			return nil
		}
		if c.ask == "" && c.plugin.side.Take(m, a.list, a.detail) {
			return nil
		}
		if c.ask == "" && c.bar.Grab(logScroll{c}, c.logsAt, m) {
			return nil
		}
		if !a.card.Has(m.X, m.Y) {
			c.host.Close()
			return nil
		}
		// The question takes any click as a no.
		if c.ask != "" {
			c.ask, c.yes = "", nil
			return nil
		}
		// The last drawn is on top.
		for i := len(c.zones) - 1; i >= 0; i-- {
			if z := c.zones[i]; z.at.Has(m.X, m.Y) {
				c.said = ""
				return z.do()
			}
		}
	}
	return nil
}

// Hand reports whether the cell at x, y is clicked on.
func (c *Card) Hand(x, y int) bool {
	if s := c.plugin.showing; s != nil {
		return s.Hand(x, y)
	}
	if a := c.areas(); c.plugin.side.On(a.list, a.detail, x, y) {
		return true
	}
	return slices.ContainsFunc(c.zones, func(z zone) bool { return z.at.Has(x, y) })
}
