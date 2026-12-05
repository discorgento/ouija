// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// crowded opens more tabs than the bar has room for, and goes to the first.
func crowded(t *testing.T) (*workspace, *project) {
	t.Helper()
	w, opened := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	p := withTabs(w, opened, "alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf")
	press(w, keyCtrlQ, keyRight) // round to the first
	if p.active != 0 || len(inSight(w, p)) == len(p.tabs) {
		t.Fatalf("active %d, in sight %v:\n%s", p.active, inSight(w, p), text(w))
	}
	return w, p
}

// inSight are the tabs on the bar.
func inSight(w *workspace, p *project) (tabs []int) {
	for _, l := range w.tabLabels(p) {
		if l.tab >= 0 {
			tabs = append(tabs, l.tab)
		}
	}
	return tabs
}

// more is the marker of the tabs out of sight on one side: moreLeft or
// moreRight.
func more(w *workspace, p *project, side int) (tabLabel, bool) {
	for _, l := range w.tabLabels(p) {
		if l.tab == side {
			return l, true
		}
	}
	return tabLabel{}, false
}

// scrollAll clicks the marker of one side until there is none.
func scrollAll(w *workspace, p *project, side int) {
	for range len(p.tabs) {
		l, ok := more(w, p, side)
		if !ok {
			return
		}
		click(w, l.x+1, tabRow)
	}
}

func TestBarCountsTheTabsOutOfSight(t *testing.T) {
	w, p := crowded(t)
	seen := inSight(w, p)
	right, ok := more(w, p, moreRight)
	if want := fmt.Sprintf(" %d› ", len(p.tabs)-1-seen[len(seen)-1]); !ok || right.text != want {
		t.Errorf("right marker %q (%v), want %q", right.text, ok, want)
	}
	if l, ok := more(w, p, moreLeft); ok {
		t.Errorf("a left marker %q with the first tab in sight", l.text)
	}
	if !strings.Contains(text(w), strings.TrimSpace(right.text)) {
		t.Errorf("no %q on the bar:\n%s", right.text, text(w))
	}

	press(w, keyLeft) // round to the last
	seen = inSight(w, p)
	left, ok := more(w, p, moreLeft)
	if want := fmt.Sprintf(" ‹%d ", seen[0]); !ok || left.text != want {
		t.Errorf("left marker %q (%v), want %q", left.text, ok, want)
	}
	if r, ok := more(w, p, moreRight); ok {
		t.Errorf("a right marker %q with the last tab in sight", r.text)
	}
}

func TestNoMarkersWhenEveryTabFits(t *testing.T) {
	w, opened := testWorkspace()
	p := withTabs(w, opened, "a", "b", "c")
	for _, side := range []int{moreLeft, moreRight} {
		if l, ok := more(w, p, side); ok {
			t.Errorf("marker %q with every tab in sight", l.text)
		}
	}
}

// A click on a marker shows the tabs on its side, and leaves the user where
// they are: the active tab may go out of sight.
func TestClickOnAMarkerScrollsTheBar(t *testing.T) {
	w, p := crowded(t)
	before := inSight(w, p)
	right, _ := more(w, p, moreRight)
	click(w, right.x+1, tabRow)
	after := inSight(w, p)
	if p.active != 0 || after[len(after)-1] <= before[len(before)-1] || after[0] == 0 {
		t.Fatalf("active %d, in sight %v, was %v", p.active, after, before)
	}
	if l, ok := more(w, p, moreLeft); !ok || l.text != fmt.Sprintf(" ‹%d ", after[0]) {
		t.Errorf("left marker %q (%v), with %v in sight", l.text, ok, after)
	}

	scrollAll(w, p, moreRight)
	if got := inSight(w, p); got[len(got)-1] != len(p.tabs)-1 || p.active != 0 {
		t.Fatalf("to the end: in sight %v, active %d", got, p.active)
	}
	scrollAll(w, p, moreLeft)
	if got := inSight(w, p); got[0] != 0 || p.active != 0 {
		t.Errorf("back: in sight %v, active %d", got, p.active)
	}
}

func TestWheelOverTheBarScrollsIt(t *testing.T) {
	w, p := crowded(t)
	x := labelAt(t, w, 0).x + 2
	wheel := func(b tea.MouseButton) { w.Update(tea.MouseWheelMsg{X: x, Y: tabRow, Button: b}) }
	for _, down := range []tea.MouseButton{tea.MouseWheelDown, tea.MouseWheelRight} {
		w, p = crowded(t)
		wheel(down)
		if got := inSight(w, p); got[0] == 0 || p.active != 0 {
			t.Errorf("%v: in sight %v, active %d", down, got, p.active)
		}
	}
	for _, up := range []tea.MouseButton{tea.MouseWheelUp, tea.MouseWheelLeft} {
		scrollAll(w, p, moreRight)
		first := inSight(w, p)[0]
		wheel(up)
		if got := inSight(w, p); got[0] != first-1 {
			t.Errorf("%v: in sight %v, was from %d", up, got, first)
		}
	}
}

// Once the user goes to a tab, the bar follows the active tab again.
func TestGoingToATabBringsTheBarBackToIt(t *testing.T) {
	w, p := crowded(t)
	scrollAll(w, p, moreRight)
	if slices.Contains(inSight(w, p), 0) {
		t.Fatalf("the active tab is still in sight: %v", inSight(w, p))
	}
	press(w, keyRight)
	if got := inSight(w, p); p.active != 1 || !slices.Contains(got, 1) {
		t.Errorf("active %d, in sight %v", p.active, got)
	}

	// A tab clicked where it is goes active, and the bar holds still.
	scrollAll(w, p, moreRight)
	seen := inSight(w, p)
	click(w, labelAt(t, w, seen[1]).x+2, tabRow)
	w.Update(tea.MouseReleaseMsg{X: labelAt(t, w, seen[1]).x + 2, Y: tabRow, Button: tea.MouseLeft})
	if got := inSight(w, p); p.active != seen[1] || !slices.Equal(got, seen) {
		t.Errorf("active %d, in sight %v, was %v", p.active, got, seen)
	}
}

// On its way to the moon a tab crosses the end of the bar: it goes no further
// than the last tab in sight, and the bar holds still.
func TestDragPastTheLastTabInSightHoldsTheBar(t *testing.T) {
	w, p := crowded(t)
	seen, held := inSight(w, p), p.tabs[0]
	var plus tabLabel
	for _, l := range w.tabLabels(p) {
		if l.tab == addTab {
			plus = l
		}
	}
	click(w, labelAt(t, w, 0).x+2, tabRow)
	for range 4 {
		w.Update(tea.MouseMotionMsg{X: plus.x, Y: tabRow, Button: tea.MouseLeft})
	}
	w.Update(barEdgeMsg{w.held}) // as if the mouse waited there
	last := seen[len(seen)-1]
	if at := slices.Index(p.tabs, held); at != last || !slices.Equal(inSight(w, p), seen) {
		t.Fatalf("the tab went to %d, in sight %v; want %d, %v", at, inSight(w, p), last, seen)
	}
	w.Update(tea.MouseReleaseMsg{X: plus.x, Y: tabRow, Button: tea.MouseLeft})
}

// A tab held over a marker goes on, a place at a time while the mouse waits
// there, and the bar scrolls with it.
func TestHoldingATabOverAMarkerScrollsTheBar(t *testing.T) {
	for _, side := range []int{moreRight, moreLeft} {
		w, p := crowded(t)
		if side == moreLeft {
			press(w, keyLeft) // round to the last
		}
		held, d, end := p.current(), 1, len(p.tabs)-1
		if side == moreLeft {
			d, end = -1, 0
		}
		marker, _ := more(w, p, side)
		click(w, labelAt(t, w, p.active).x+2, tabRow)
		w.Update(tea.MouseMotionMsg{X: marker.x + 1, Y: tabRow, Button: tea.MouseLeft})
		if w.held.edge != d {
			t.Fatalf("side %d: waits at %d", side, w.held.edge)
		}
		for want := slices.Index(p.tabs, held) + d; want != end+d; want += d {
			w.Update(barEdgeMsg{w.held})
			if got := slices.Index(p.tabs, held); got != want || !slices.Contains(inSight(w, p), got) {
				t.Fatalf("side %d, step to %d: at %d, in sight %v", side, want, got, inSight(w, p))
			}
		}
		w.Update(barEdgeMsg{w.held}) // at the end it stays
		if got := slices.Index(p.tabs, held); got != end {
			t.Errorf("side %d: past the end, at %d", side, got)
		}
		w.Update(tea.MouseReleaseMsg{X: marker.x + 1, Y: tabRow, Button: tea.MouseLeft})
		if w.held != nil {
			t.Errorf("side %d: still held after the release", side)
		}
	}
}

// The left end of the bar starts where the bar does: a tab carried over the
// sidebar, on the bar's row, is not held at the marker before the tabs.
func TestTabOverTheSidebarDoesNotScrollTheBar(t *testing.T) {
	w, p := crowded(t)
	press(w, keyLeft) // round to the last: tabs out of sight on the left
	if _, ok := more(w, p, moreLeft); !ok {
		t.Fatalf("no left marker:\n%s", text(w))
	}
	bar := w.layout().tabs
	click(w, labelAt(t, w, p.active).x+2, tabRow)
	w.Update(tea.MouseMotionMsg{X: bar.X - 2, Y: tabRow, Button: tea.MouseLeft})
	if w.held.edge != 0 {
		t.Errorf("held at the end %d over the sidebar, at column %d (the bar starts at %d)", w.held.edge, bar.X-2, bar.X)
	}
}

func TestMovingAwayFromAMarkerStopsTheScroll(t *testing.T) {
	w, p := crowded(t)
	held := p.tabs[0]
	right, _ := more(w, p, moreRight)
	click(w, labelAt(t, w, 0).x+2, tabRow)
	w.Update(tea.MouseMotionMsg{X: right.x + 1, Y: tabRow, Button: tea.MouseLeft})
	d := w.held
	at := slices.Index(p.tabs, held)
	w.Update(tea.MouseMotionMsg{X: labelAt(t, w, at).x + 2, Y: tabRow, Button: tea.MouseLeft})
	w.Update(barEdgeMsg{d})
	if got := slices.Index(p.tabs, held); got != at || d.edge != 0 {
		t.Errorf("moved on to %d, waits at %d", got, d.edge)
	}
}

// The markers take room from the tabs: on a narrow bar, with the moon and the
// split beside them, there are fewer markers, then none, before the active tab
// leaves the bar.
func TestActiveTabStaysOnANarrowBar(t *testing.T) {
	names := []string{"alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf", "hotel"}
	for width := 50; width <= 220; width++ {
		for n := 2; n <= len(names); n++ {
			w, opened := testWorkspace()
			w.Update(tea.WindowSizeMsg{Width: width, Height: 30})
			p := withTabs(w, opened, names[:n]...)
			for active := range n {
				p.active, p.scrolled = active, nil
				w.keepScroll()
				if seen := inSight(w, p); !slices.Contains(seen, active) {
					t.Fatalf("width %d, %d tabs: tab %d active, %v in sight:\n%s", width, n, active, seen, text(w))
				}
			}
		}
	}
}

func TestHintSaysWhatAMarkerDoes(t *testing.T) {
	w, p := crowded(t)
	seen := inSight(w, p)
	right, _ := more(w, p, moreRight)
	hover(w, right.x+1, tabRow)
	n := len(p.tabs) - 1 - seen[len(seen)-1]
	if want := fmt.Sprintf("%d more tabs", n); !strings.Contains(hintRow(w), want) {
		t.Errorf("hint row %q, want %q", hintRow(w), want)
	}
	for _, x := range []int{right.x, right.x + right.width() - 1} {
		if !w.onIcon(x, tabRow) {
			t.Errorf("no hand at %d, on %q", x, right.text)
		}
	}
}
