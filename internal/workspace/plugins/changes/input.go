// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package changes

import (
	"path/filepath"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/ui"
)

// sendHunk types where the change is into the agent of the tab.
func (c *Card) sendHunk() {
	f, ok := c.file()
	if !ok {
		return
	}
	line := 0
	if h, found := c.current(); found && !f.Untracked() {
		line = h.Start
	}
	c.warn = c.host.Send(filepath.Join(c.repo.Root, filepath.FromSlash(f.Path)), false, line)
}

// onKey takes the keys while the card is open.
func (c *Card) onKey(msg tea.KeyPressMsg) tea.Cmd {
	msg.Mod &^= ui.LockMods
	key := msg.String()
	if c.ask != "" {
		yes := c.yes
		c.ask, c.yes = "", nil
		if key == "y" {
			return yes()
		}
		return nil
	}
	c.said, c.warn = "", ""
	if c.focus == changesMessage {
		switch key {
		case "enter":
			return c.doCommit()
		case "esc", "tab", "ctrl+q":
			c.focusOn(changesList)
			return nil
		}
		return c.edit(msg)
	}
	diff := c.focus == changesDiff
	_, onFile := c.file()
	page := max(c.host.Height()-12, 1)
	switch key {
	case "ctrl+q", "ctrl+c", "q":
		c.host.Close()
	case "esc":
		if diff {
			c.focusOn(changesList)
		} else {
			c.host.Close()
		}
	case "up", "k":
		switch {
		case !diff:
			return c.selectEntry(c.sel - 1)
		case onFile && c.hunk > 0:
			c.hunk, c.follow = c.hunk-1, true
		default:
			c.diffTop--
		}
	case "down", "j":
		switch {
		case !diff:
			return c.selectEntry(c.sel + 1)
		case onFile && c.hunk < c.hunks()-1:
			c.hunk, c.follow = c.hunk+1, true
		default:
			c.diffTop++
		}
	case "pgup":
		c.diffTop -= page
	case "pgdown":
		c.diffTop += page
	case "right", "l", "enter":
		c.focusOn(changesDiff)
	case "left", "h":
		c.focusOn(changesList)
	case "tab":
		c.focusOn((c.focus + 1) % 3)
	case "space":
		if diff {
			return c.toggleHunk()
		}
		return c.toggleFile(c.sel)
	case "a":
		return c.toggleAll()
	case "c":
		c.focusOn(changesMessage)
	case "d":
		c.askDiscard()
	case "s":
		c.sendHunk()
	case "p":
		return c.doPull()
	case "P":
		return c.doPush()
	case "=": // the blocks of the list go back to the size the card chooses
		c.filesWant = 0
	case "r":
		return c.read()
	case "t":
		c.askTrust()
	}
	return nil
}

// edit hands a message to the field of the commit.
func (c *Card) edit(msg tea.Msg) (cmd tea.Cmd) {
	if c.focus == changesMessage {
		c.input, cmd = c.input.Update(msg)
	}
	return cmd
}

// onMouse acts on the card; a click away from it closes it.
func (c *Card) onMouse(msg tea.MouseMsg) tea.Cmd {
	m := msg.Mouse()
	a := c.areas()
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
		case c.paneLog.Has(m.X, m.Y):
			c.logTop += by
		case c.paneFiles.Has(m.X, m.Y):
			c.filesTop += by
		case a.diff.Has(m.X, m.Y):
			c.diffTop += by
		}
	case tea.MouseMotionMsg:
		if c.dragging && m.Button == tea.MouseLeft {
			c.filesWant = max(m.Y-c.paneFiles.Y, 2) // the heading of the history follows the mouse
		}
	case tea.MouseReleaseMsg:
		c.dragging = false
	case tea.MouseClickMsg:
		if m.Button != tea.MouseLeft {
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
		// The heading of the history is the handle that resizes the two blocks.
		if c.paneLog.Has(m.X, m.Y) && m.Y == c.paneLog.Y {
			c.dragging = true
			return nil
		}
		// The last drawn is on top.
		for i := len(c.zones) - 1; i >= 0; i-- {
			if z := c.zones[i]; z.at.Has(m.X, m.Y) {
				c.said, c.warn = "", ""
				return z.do()
			}
		}
	}
	return nil
}

// Hand reports whether the cell at x, y is clicked on while it is open.
func (c *Card) Hand(x, y int) bool {
	if c.paneLog.Has(x, y) && y == c.paneLog.Y { // the divider
		return true
	}
	return slices.ContainsFunc(c.zones, func(z changesZone) bool { return z.at.Has(x, y) })
}
