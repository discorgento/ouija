// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestDividerFollowsTheMouseAndStaysInBounds(t *testing.T) {
	var d Divider
	list, rest := Rect{X: 1, Y: 3, W: 34, H: 20}, Rect{X: 36, Y: 3, W: 80, H: 20}
	if got := d.Width(34, 116); got != 34 {
		t.Fatalf("before any drag the card chooses: %d", got)
	}
	// The divider is the column after the list, and one on each side of it.
	for _, x := range []int{33, 37, 0} {
		if d.Take(tea.Mouse{X: x, Y: 5, Button: tea.MouseLeft}, list, rest) {
			t.Fatalf("took the divider at x=%d", x)
		}
	}
	if d.Take(tea.Mouse{X: 35, Y: 5, Button: tea.MouseRight}, list, rest) {
		t.Fatal("took the divider with the right button")
	}
	for _, x := range []int{34, 35, 36} {
		if !d.Take(tea.Mouse{X: x, Y: 5, Button: tea.MouseLeft}, list, rest) {
			t.Fatalf("did not take the divider at x=%d", x)
		}
	}
	d.Move(tea.Mouse{X: 51, Y: 9, Button: tea.MouseLeft}, list)
	if got := d.Width(34, 116); got != 50 {
		t.Fatalf("width after the drag = %d, want 50", got)
	}
	// Too far either way, the lists and the detail keep a place.
	d.Move(tea.Mouse{X: 400, Button: tea.MouseLeft}, list)
	if got := d.Width(34, 116); got != 116-leastRest-1 {
		t.Fatalf("dragged far right = %d", got)
	}
	d.Move(tea.Mouse{X: 0, Button: tea.MouseLeft}, list)
	if got := d.Width(34, 116); got != leastList {
		t.Fatalf("dragged far left = %d", got)
	}
	// Let go, and the mouse moving does nothing.
	d.Release()
	d.Move(tea.Mouse{X: 70, Button: tea.MouseLeft}, list)
	if got := d.Width(34, 116); got != leastList {
		t.Fatalf("moved after release: %d", got)
	}
	// A card too narrow to share keeps its own choice, and a reset gives it back.
	if got := d.Width(34, 40); got != 34 {
		t.Fatalf("narrow card = %d", got)
	}
	d.Reset()
	if got := d.Width(34, 116); got != 34 {
		t.Fatalf("after reset = %d", got)
	}
	// Nothing beside the list, no divider.
	if d.On(list, Rect{}, 35, 5) {
		t.Fatal("a divider with nothing beside it")
	}
}
