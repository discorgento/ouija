// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/plugins"
)

// A click away from a box of a plugin, the inbox or Limbo closes it. On what takes the user
// somewhere, the click then goes on and does it, in one: a project, an agent, a
// tab, a button that opens or lists something. What removes or unpins, the
// terminals and the blank places only close the box.

// throughCard reports whether a click at m, with a box open, is for what is in
// sight beside it.
func (w *workspace) throughCard(m tea.Mouse) bool {
	if w.openCard == nil || w.dialog != nil || w.help || w.tabMenu != nil {
		return false
	}
	at := w.pluginCard()
	if p, ok := w.openCard.(plugins.Placer); ok {
		at = p.Place(at)
	}
	return !at.Has(m.X, m.Y) && w.aimed(m)
}

// pastList is aimed for a list, which leaves the last line in sight too: a
// button there takes its click. Beside a box it does that already, and closing
// the box first would open again the one whose button was clicked.
func (w *workspace) pastList(m tea.Mouse) bool {
	if _, ok := w.pluginAt(m.X, m.Y); ok || w.creditRect().Has(m.X, m.Y) || w.feedbackRect().Has(m.X, m.Y) {
		return m.Button == tea.MouseLeft
	}
	return w.aimed(m)
}

// aimed reports whether a click at m is on what takes the user somewhere.
func (w *workspace) aimed(m tea.Mouse) bool {
	left := m.Button == tea.MouseLeft
	if !left && m.Button != tea.MouseRight {
		return false
	}
	// The right button asks for a menu or a name, where a tab or a project has one.
	if left && (w.bellRect().Has(m.X, m.Y) || w.limboRect().Has(m.X, m.Y) || w.bannerAt().whole.Has(m.X, m.Y)) {
		return true
	}
	a := w.layout()
	switch p := w.selected(); {
	case w.railShown() && m.X < railW:
		_, ok := w.railAt(m.X, m.Y)
		return ok && left
	case a.side.Has(m.X, m.Y):
		return w.throughSidebar(m.X, m.Y, left)
	case w.collapsed && m.Y == w.logoRow() && m.X < w.expanderWidth():
		return left
	case p == nil: // the welcome: its buttons
		_, button, agents := w.welcome()
		return left && (button.Has(m.X, m.Y) || slices.ContainsFunc(agents, func(a agentButton) bool { return a.place.Has(m.X, m.Y) }))
	case a.tabs.Has(m.X, m.Y):
		for _, l := range w.tabLabels(p) {
			end := l.x + l.width()
			switch {
			case m.X < l.x || m.X >= end:
			case l.tab < 0: // a button of the bar
				return left
			default:
				return m.X != end-2 && m.X != w.icons.pinAt(end)
			}
		}
	}
	return false
}

// throughSidebar is throughCard for the sidebar.
func (w *workspace) throughSidebar(x, y int, left bool) bool {
	side := w.layout().side
	s := w.sidebarRows()
	if project := s.first + (y-listRow)/cardRows; y >= listRow && project < s.first+s.count {
		top := listRow + (project-s.first)*cardRows
		return !w.cardPin(side.W, top).Has(x, y) && !deleteButton(side.W, top).Has(x, y)
	}
	agent := s.agentFirst + y - s.agentTop
	if s.agents > 0 && y >= s.agentTop && agent < s.agentFirst+s.agents {
		return left
	}
	return left && (y == buttonRow || w.searchButton(side.W).Has(x, y) || w.muteButton(side.W).Has(x, y) ||
		w.soundHit(side.W, x, y) || y == w.logoRow() && x >= side.W-closeWidth-1 ||
		(w.canApply() || w.hasProblem()) && w.updatePlace().Has(x, y))
}
