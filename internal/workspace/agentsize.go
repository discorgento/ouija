// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

// The rule over the heading of the agents is a divider: dragged, it sets how
// many rows the agents take from the projects, and that is remembered. A second
// click on it soon after gives the choice back to ouija.

// agentRule is that rule, or empty with the sidebar hidden or no agents list.
func (w *workspace) agentRule() Rect {
	side := w.layout().side
	s := w.sidebarRows()
	if side.W == 0 || !s.showAgents {
		return Rect{}
	}
	return Rect{X: 0, Y: s.agentTop - 3, W: side.W, H: 1}
}

// grabAgentRule takes the rule under a click, and reports whether there was one.
func (w *workspace) grabAgentRule(x, y int) bool {
	if !w.agentRule().Has(x, y) {
		return false
	}
	now := time.Now()
	if now.Sub(w.agentGrabbed) < doubleClick {
		w.agentGrabbed, w.agentRows = time.Time{}, 0
		return true
	}
	w.agentGrabbed, w.agentSizing = now, true
	return true
}

// agentSizeMouse moves the rule held after the mouse, and reports whether msg
// was part of that.
func (w *workspace) agentSizeMouse(msg tea.MouseMsg) bool {
	if !w.agentSizing {
		return false
	}
	m := msg.Mouse()
	switch msg.(type) {
	case tea.MouseWheelMsg:
		return true
	case tea.MouseReleaseMsg:
		w.agentSizing = false
		return true
	case tea.MouseMotionMsg:
		if m.Button == tea.MouseLeft {
			// The heading and a blank line are under the rule, and a row under the list.
			if m.Y != w.agentRule().Y {
				w.agentRows = max(w.agentBottom()-(m.Y+3), 1)
				// What is kept is what fits, not how far the mouse went.
				w.agentRows = w.sidebarRows().rows
			}
			return true
		}
	}
	w.agentSizing = false // the release did not reach ouija
	return false
}

// agentBottom is the row under the agents list's last one.
func (w *workspace) agentBottom() int {
	height := w.layout().side.H - footRows
	if card := w.updatePlace(); card.H == updateRows {
		height -= card.H
	}
	return height - 1
}
