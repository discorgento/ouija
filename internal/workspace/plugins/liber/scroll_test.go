// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package liber

import (
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// longPage is a page of n numbered lines.
func longPage(n int) string {
	lines := make([]string, n)
	for i := range lines {
		lines[i] = "line " + strconv.Itoa(i+1)
	}
	return strings.Join(lines, "\n")
}

func TestTheCrossCloses(t *testing.T) {
	d := &desk{tab: &page{name: "front"}}
	card := open(t, d).(*card)
	x := card.cross()
	if !card.Hand(x.X+1, x.Y) {
		t.Error("the × takes no click")
	}
	card.Update(tea.MouseClickMsg{X: x.X + 1, Y: x.Y, Button: tea.MouseLeft})
	if d.closed != 1 {
		t.Fatalf("closed %d times", d.closed)
	}
}

// A page longer than the box has a bar, which the wheel and the mouse move.
func TestALongPageScrolls(t *testing.T) {
	d := &desk{tab: &page{name: "front", note: longPage(60)}}
	c := open(t, d).(*card)
	s := pageScroll{c}
	if got, want := c.lines(), 60; got != want {
		t.Fatalf("%d lines, want %d", got, want)
	}
	if s.Behind() != 60-c.input.Height() || s.Scrolled() != s.Behind() {
		t.Fatalf("behind %d, scrolled %d, at the top of %d lines", s.Behind(), s.Scrolled(), c.input.Height())
	}
	f := c.field()
	if !strings.Contains(shown(c), "┃") || !c.Hand(f.X+f.W, f.Y) {
		t.Fatalf("no bar\n%s", shown(c))
	}
	c.Update(tea.MouseWheelMsg{X: f.X, Y: f.Y, Button: tea.MouseWheelDown})
	if c.input.ScrollYOffset() != wheelLines || !strings.Contains(shown(c), "line 4") || strings.Contains(shown(c), "line 3\n") {
		t.Fatalf("the wheel went to %d\n%s", c.input.ScrollYOffset(), shown(c))
	}
	// The bar, taken at its bottom, goes to the end.
	c.Update(tea.MouseClickMsg{X: f.X + f.W, Y: f.Y + f.H - 1, Button: tea.MouseLeft})
	if !strings.Contains(shown(c), "line 60") || s.Scrolled() != 0 {
		t.Fatalf("not at the end: scrolled %d\n%s", s.Scrolled(), shown(c))
	}
	c.Update(tea.MouseMotionMsg{X: f.X + f.W, Y: f.Y, Button: tea.MouseLeft})
	c.Update(tea.MouseReleaseMsg{X: f.X + f.W, Y: f.Y, Button: tea.MouseLeft})
	if !strings.Contains(shown(c), "line 1\n") && !strings.Contains(shown(c), "line 1 ") {
		t.Fatalf("not dragged to the top\n%s", shown(c))
	}
	if d.tab.note != longPage(60) || len(d.copied) != 0 {
		t.Fatal("scrolling changed the page or copied")
	}
}

// A page that fits has no bar, and an empty last line counts.
func TestAShortPageHasNoBar(t *testing.T) {
	c := open(t, &desk{tab: &page{name: "front", note: "a\nb\n"}}).(*card)
	if c.lines() != 3 || (pageScroll{c}).Behind() != 0 || strings.Contains(shown(c), "┃") {
		t.Fatalf("%d lines\n%s", c.lines(), shown(c))
	}
}
