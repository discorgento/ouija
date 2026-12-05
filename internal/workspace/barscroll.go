// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"fmt"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"
)

// A bar with more tabs than it has room for counts at each end those out of
// sight on that side: ‹2 before the tabs and 3› after them. A click on one, or
// the wheel over the bar, shows the next tab on its side and leaves the user
// where they are, even with the active tab out of sight; going to a tab brings
// the bar back to it. A tab carried to an end of the bar and held there goes on
// past the tabs in sight, a place at a time, and the bar scrolls with it; one
// that only crosses the end, on its way to the moon, stays among them.

// endWait is how long a tab held at an end of the bar waits before each place
// it goes on: long enough that one carried past the end does not.
const endWait = 400 * time.Millisecond

// barEdgeMsg is the clock of a tab held at an end of the bar.
type barEdgeMsg struct{ held *drag }

func endTick(d *drag) tea.Cmd {
	return tea.Tick(endWait, func(time.Time) tea.Msg { return barEdgeMsg{d} })
}

// tabsInSight are the first and last of p's tabs on the bar; ok is false with
// none.
func (w *workspace) tabsInSight(p *project) (first, last int, ok bool) {
	for _, l := range w.tabLabels(p) {
		if l.tab < 0 {
			continue
		}
		if !ok {
			first, ok = l.tab, true
		}
		last = l.tab
	}
	return first, last, ok
}

// scrollBar shows the next of p's tabs out of sight on the side d, -1 before
// those in sight or 1 after them, and keeps the bar there.
func (w *workspace) scrollBar(p *project, d int) {
	first, last, ok := w.tabsInSight(p)
	if !ok {
		return
	}
	switch {
	case d < 0 && first > 0:
		p.scrolled, p.scrolledAt = p.current(), p.active
		p.top = first - 1
	case d > 0 && last < len(p.tabs)-1:
		p.scrolled, p.scrolledAt = p.current(), p.active
		// As many leave on the left as it takes for the next one to fit.
		for p.top = first + 1; p.top <= last; p.top++ {
			if _, now, _ := w.tabsInSight(p); now > last {
				break
			}
		}
	}
}

// wheelBar scrolls p's bar with the wheel: up or left shows the tabs before,
// down or right those after.
func (w *workspace) wheelBar(p *project, b tea.MouseButton) {
	switch b {
	case tea.MouseWheelUp, tea.MouseWheelLeft:
		w.scrollBar(p, -1)
	case tea.MouseWheelDown, tea.MouseWheelRight:
		w.scrollBar(p, 1)
	}
}

// barEnd is the end of p's bar that the cell at x, y is on, where tabs are out
// of sight past it: -1 from the start of the bar to the first tab in sight, 1
// from the last one to the end of its marker; or 0.
func (w *workspace) barEnd(p *project, x, y int) int {
	if bar := w.layout().tabs; y != bar.Y || x < bar.X {
		return 0
	}
	labels := w.tabLabels(p)
	tabs := slices.DeleteFunc(slices.Clone(labels), func(l tabLabel) bool { return l.tab < 0 })
	if len(tabs) == 0 {
		return 0
	}
	first, last := tabs[0], tabs[len(tabs)-1]
	for _, l := range labels {
		switch {
		case l.tab == moreLeft && x < first.x:
			return -1
		case l.tab == moreRight && x >= last.x+last.width() && x < l.x+l.width():
			return 1
		}
	}
	return 0
}

// waitAtEnd starts the clock of the tab held at an end of the bar, if it is not
// running.
func (w *workspace) waitAtEnd() tea.Cmd {
	d := w.held
	if d == nil || d.edge == 0 || d.waiting {
		return nil
	}
	d.waiting = true
	return endTick(d)
}

// stepEnd takes the tab held at an end of the bar a place further, and sets the
// next turn. It stops once the mouse moves off the end, the tab is let go or it
// can go no further.
func (w *workspace) stepEnd(d *drag) tea.Cmd {
	p, i, _, ok := w.carriedTab()
	if w.held != d || d.edge == 0 || !ok {
		d.waiting = false
		return nil
	}
	w.moveTab(p, d.tab, i+d.edge)
	if slices.Index(p.tabs, d.tab) == i {
		d.waiting = false
		return nil
	}
	return endTick(d)
}

// moreHint says what a marker of the tabs out of sight does.
func (w *workspace) moreHint(p *project, side int) string {
	first, last, _ := w.tabsInSight(p)
	n := first
	if side == moreRight {
		n = len(p.tabs) - 1 - last
	}
	tabs := "tabs"
	if n == 1 {
		tabs = "tab"
	}
	return fmt.Sprintf("%d more %s · click or wheel to scroll", n, tabs)
}
