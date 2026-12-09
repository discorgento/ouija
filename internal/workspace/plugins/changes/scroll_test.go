// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package changes

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/ui"
)

// A block that starts at its first row is as far back as it goes, and one that
// shows the last row is at the present, as the scrollbar expects.
func TestListScrollCountsFromTheEnd(t *testing.T) {
	top := 0
	l := &listScroll{rows: 100, top: &top, at: ui.Rect{X: 5, Y: 10, W: 30, H: 10}}
	if l.Behind() != 90 || l.Scrolled() != 90 {
		t.Fatalf("at the first row: behind %d, scrolled %d", l.Behind(), l.Scrolled())
	}
	top = 90
	if l.Scrolled() != 0 {
		t.Fatalf("at the last rows: scrolled %d", l.Scrolled())
	}
	if !l.Roll(25) || top != 65 {
		t.Fatalf("rolling 25 back left the first row at %d", top)
	}
	if l.Roll(-1000); top != 90 {
		t.Fatalf("rolling past the present left the first row at %d", top)
	}
	if l.Roll(1000); top != 0 {
		t.Fatalf("rolling past the start left the first row at %d", top)
	}
}

// A block whose rows fit has nothing to scroll through, and no bar to take.
func TestListThatFitsHasNoBar(t *testing.T) {
	top := 0
	l := &listScroll{rows: 4, top: &top, at: ui.Rect{X: 5, Y: 10, W: 30, H: 10}}
	var bar ui.Scrollbar
	if bar.Grab(l, l.at, tea.Mouse{X: 35, Y: 10, Button: tea.MouseLeft}) {
		t.Fatal("took a bar with nothing behind")
	}
}

// The bar of a block takes the click and follows the mouse along its rows.
func TestListBarFollowsTheMouse(t *testing.T) {
	top := 0
	l := &listScroll{rows: 100, top: &top, at: ui.Rect{X: 5, Y: 10, W: 30, H: 10}}
	var bar ui.Scrollbar
	x := l.at.X + l.at.W
	if !bar.Grab(l, l.at, tea.Mouse{X: x, Y: l.at.Y + l.at.H - 1, Button: tea.MouseLeft}) {
		t.Fatal("the bar was not taken")
	}
	if top != 90 {
		t.Fatalf("the bottom of the bar left the first row at %d, not the last rows", top)
	}
	bar.Drag(l, l.at, tea.Mouse{X: x, Y: l.at.Y, Button: tea.MouseLeft})
	if top != 0 {
		t.Fatalf("the top of the bar left the first row at %d", top)
	}
}
