// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// The lists of the sidebar take the scrollbar of the terminals: it is drawn in
// the last column, and the mouse can take it and drag it.

// sideList is a list of the sidebar, or the one of its rail, as the scrollbar
// sees it. It counts in rows of the screen: per is how many an item takes.
type sideList struct {
	w      *workspace
	agents bool
	rail   bool
	per    int
}

// state is the list's first item in sight and how many are out of sight.
func (l sideList) state() (first, hidden int) {
	if l.rail {
		s := l.w.railRows()
		return s.first, len(s.tree) - s.count
	}
	s := l.w.sidebarRows()
	if l.agents {
		return s.agentFirst, len(l.w.agentLines()) - s.agents
	}
	return s.first, len(l.w.projects) - s.count
}

// Behind, Scrolled and Roll make it a ui.Scroller: back is towards the top.
func (l sideList) Behind() int {
	_, hidden := l.state()
	return max(hidden, 0) * l.per
}

func (l sideList) Scrolled() int {
	first, hidden := l.state()
	return max(hidden-first, 0) * l.per
}

func (l sideList) Roll(n int) bool {
	first, hidden := l.state()
	back := hidden - first
	// To the nearest item.
	to := (l.Scrolled() + n + l.per/2) / l.per
	to = max(min(to, hidden), 0)
	if to == back {
		return false
	}
	hand := &handScroll{l.w.cursor, l.w.focused()}
	switch {
	case l.rail:
		l.w.railFrom, l.w.railHand = hidden-to, hand
	case l.agents:
		l.w.agentFrom, l.w.agentHand = hidden-to, hand
	default:
		l.w.top, l.w.listHand = hidden-to, hand
	}
	return true
}

// screen is the rows of the list, without the column of its bar.
func (l sideList) screen() Rect {
	if l.rail {
		s := l.w.railRows()
		return Rect{X: 0, Y: s.top, W: railW - 1, H: s.count}
	}
	s := l.w.sidebarRows()
	width := l.w.layout().side.W
	if l.agents {
		if !s.showAgents {
			return Rect{}
		}
		return Rect{X: 0, Y: s.agentTop, W: width - 1, H: s.agents}
	}
	return Rect{X: 0, Y: listRow, W: width - 1, H: s.count * l.per}
}

// drawSideBars draws the bar of each list with more than what shows, in the last
// column of a sidebar that wide.
func (w *workspace) drawSideBars(rows []string, width int) {
	for _, l := range w.sideLists() {
		at := l.screen()
		first, hidden := l.state()
		top, size, ok := ui.Thumb(hidden*l.per, (hidden-first)*l.per, at.H)
		if !ok || width < 2 {
			continue
		}
		for y := at.Y + top; y < at.Y+top+size && y < len(rows); y++ {
			rows[y] = fit(rows[y], width-1, 1) + paint(theme.Lavender).Render("┃")
		}
	}
}

// sideLists are the lists on the screen: the two of the sidebar, or the one of
// the rail that takes its place.
func (w *workspace) sideLists() []sideList {
	if w.railShown() {
		return []sideList{{w: w, rail: true, per: 1}}
	}
	return []sideList{{w: w, per: cardRows}, {w: w, agents: true, per: 1}}
}

// grabSideBar takes the scrollbar under a click, and reports whether there was
// one.
func (w *workspace) grabSideBar(m tea.Mouse) bool {
	for _, l := range w.sideLists() {
		var bar ui.Scrollbar
		if at := l.screen(); at.H > 0 && bar.Grab(l, at, m) {
			w.sideBar = &sideDrag{bar: bar, list: l}
			return true
		}
	}
	return false
}

// sideDrag is a scrollbar of the sidebar held.
type sideDrag struct {
	bar  ui.Scrollbar
	list sideList
}

// sideBarMouse moves the bar held after the mouse, and reports whether msg was
// part of that.
func (w *workspace) sideBarMouse(msg tea.MouseMsg) bool {
	d := w.sideBar
	if d == nil {
		return false
	}
	m := msg.Mouse()
	switch msg.(type) {
	case tea.MouseWheelMsg:
		return true
	case tea.MouseReleaseMsg:
		w.sideBar = nil
		return true
	case tea.MouseMotionMsg:
		if m.Button == tea.MouseLeft {
			d.bar.Drag(d.list, d.list.screen(), m)
			return true
		}
	}
	w.sideBar = nil // the release did not reach ouija
	return false
}
