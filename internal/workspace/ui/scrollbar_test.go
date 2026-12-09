// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package ui

import "testing"

// The bar is as tall as what is in sight is of all that there is, never less
// than a line, and is at the bottom with the screen at the present and at the top
// with it as far back as it goes.
func TestThumbFollowsTheScreenThroughTheHistory(t *testing.T) {
	cases := []struct {
		history, back, h int
		at, size         int
		ok               bool
	}{
		{0, 0, 20, 0, 0, false},      // no history: no bar
		{100, 0, 20, 17, 3, true},    // at the present: at the bottom
		{100, 100, 20, 0, 3, true},   // as far back as it goes: at the top
		{100, 50, 20, 8, 3, true},    // half way
		{100000, 0, 20, 19, 1, true}, // a long history: a line, not none
		{5, 0, 1, 0, 1, true},        // a screen of a line
		{100, 500, 20, 0, 3, true},   // further back than there is: held at the top
		{100, -4, 20, 17, 3, true},   // and not past the present
		{1, 0, 40, 1, 39, true},      // a screen as tall as nearly all: at the bottom, one line down
	}
	for _, c := range cases {
		at, size, ok := Thumb(c.history, c.back, c.h)
		if ok != c.ok || (ok && (size != c.size || (c.at != 0 && at != c.at))) || at < 0 || at+size > max(c.h, size) {
			t.Errorf("Thumb(%d, %d, %d) = %d, %d, %v; want %d, %d, %v", c.history, c.back, c.h, at, size, ok, c.at, c.size, c.ok)
		}
	}
}

// The mouse at a line of the bar says how far back the screen goes, from the
// present at the bottom to the oldest at the top, and each way back is told by a
// place on the bar that gives it again.
func TestBackGoesBothWays(t *testing.T) {
	const history, h = 100, 20
	if got := Back(history, h, h-1); got != 0 {
		t.Errorf("the bottom of the bar is %d lines back, not the present", got)
	}
	if got := Back(history, h, 0); got != history {
		t.Errorf("the top of the bar is %d lines back, not %d", got, history)
	}
	last := history + 1
	for row := h - 1; row >= 0; row-- {
		got := Back(history, h, row)
		if got < 0 || got > history || got > last+history/(h-3)+1 {
			t.Fatalf("row %d: %d lines back (after %d)", row, got, last)
		}
		if got < last-history/(h-3)-1 && last != history+1 {
			t.Fatalf("row %d jumps from %d to %d", row, last, got)
		}
		last = got
	}
	if got := Back(0, h, 5); got != 0 {
		t.Errorf("no history, and %d lines back", got)
	}
}
