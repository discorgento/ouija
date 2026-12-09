// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func rightEdge(screen Rect) int { return screen.X + screen.W }

// The bar is drawn beside the text of a terminal that has a history, and not
// beside one that has none.
func TestTheBarIsDrawnOnlyWhereThereIsAHistory(t *testing.T) {
	w, p, screen := scrolling(t)
	rows := strings.Split(text(w), "\n")
	count := func() (n int) {
		for y := screen.Y; y < screen.Y+screen.H; y++ {
			if cells := []rune(rows[y]); rightEdge(screen) < len(cells) && cells[rightEdge(screen)] == '┃' {
				n++
			}
		}
		return n
	}
	if got := count(); got == 0 {
		t.Fatalf("no bar beside a terminal of 100 lines of history:\n%s", strings.Join(rows, "\n"))
	}
	before := count()
	p.Roll(60)
	rows = strings.Split(text(w), "\n")
	if got := count(); got != before {
		t.Errorf("the bar changed its height from %d to %d lines when scrolled", before, got)
	}
	// The same terminal with an empty history has none.
	w2, _ := testWorkspace()
	press(w2, keyEnter)
	p2 := startPane(t, "sleep", "30")
	w2.projects[0].tabs[0].terms[0].pane = p2
	w2.View()
	rows = strings.Split(text(w2), "\n")
	if got := count(); got != 0 {
		t.Errorf("a bar beside a terminal with no history: %d lines", got)
	}
}

// A click on the bar scrolls to where it is, with no drag; dragging goes on from
// there and letting go ends it; and it works while the program has the mouse.
func TestClickAndDragOnTheBarScrollTheTerminal(t *testing.T) {
	w, p, screen := scrolling(t)
	p.mouse.Store(1) // a program that took the mouse for itself
	x := rightEdge(screen)

	w.Update(tea.MouseClickMsg{X: x, Y: screen.Y, Button: tea.MouseLeft})
	top := p.Scrolled()
	if top != p.Behind() {
		t.Fatalf("a click at the top of the bar went %d lines back, not all %d", top, p.Behind())
	}
	w.Update(tea.MouseReleaseMsg{X: x, Y: screen.Y, Button: tea.MouseLeft})
	if w.bar != nil {
		t.Fatal("the bar is still held after the release")
	}

	w.Update(tea.MouseClickMsg{X: x, Y: screen.Y + screen.H/2, Button: tea.MouseLeft})
	mid := p.Scrolled()
	if mid <= 0 || mid >= top {
		t.Fatalf("a click in the middle went %d lines back, of %d", mid, top)
	}
	w.Update(tea.MouseMotionMsg{X: x + 3, Y: screen.Y + screen.H + 9, Button: tea.MouseLeft}) // below, off to the side
	if got := p.Scrolled(); got != 0 {
		t.Fatalf("dragging below the bar left it %d lines back, not at the present", got)
	}
	w.Update(tea.MouseMotionMsg{X: x, Y: screen.Y, Button: tea.MouseLeft})
	if got := p.Scrolled(); got != top {
		t.Fatalf("dragging to the top went %d lines back, not %d", got, top)
	}
	w.Update(tea.MouseReleaseMsg{X: x, Y: screen.Y, Button: tea.MouseLeft})
	w.Update(tea.MouseMotionMsg{X: x, Y: screen.Y + screen.H - 1, Button: tea.MouseLeft})
	if got := p.Scrolled(); got != top {
		t.Fatalf("it went on after the release: %d lines back", got)
	}
}

// What is at the right of the text is the bar only where there is one: with no
// history a click there reaches the program as it did, and starts no drag.
func TestNoBarNoDragWithNoHistory(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter)
	p := startPane(t, "sleep", "30")
	w.projects[0].tabs[0].terms[0].pane = p
	w.View()
	screen := inside(w.paneBoxes(1)[0])
	w.Update(tea.MouseClickMsg{X: rightEdge(screen), Y: screen.Y, Button: tea.MouseLeft})
	if w.bar != nil {
		t.Fatal("a bar was held with nothing to scroll")
	}
}

// In a split tab the bar of the terminal at the left is its own, apart from the
// divider between the columns: a click on it scrolls that terminal and does not
// take the divider.
func TestTheBarOfALeftTerminalIsNotTheDivider(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyS)
	tab := w.projects[0].tabs[0]
	for _, term := range tab.terms {
		p := startPane(t, "sleep", "30")
		feed(p, 1, 100)
		term.pane = p
	}
	w.View()
	left := inside(w.boxes(tab)[0])
	x := rightEdge(left)
	w.Update(tea.MouseClickMsg{X: x, Y: left.Y, Button: tea.MouseLeft})
	if w.sizing != nil {
		t.Fatal("the click took the divider")
	}
	if got := tab.terms[0].pane.(*Pane).Scrolled(); got == 0 {
		t.Fatal("the click on the bar did not scroll the terminal")
	}
	if got := tab.terms[1].pane.(*Pane).Scrolled(); got != 0 {
		t.Fatalf("the other terminal scrolled %d lines", got)
	}
}

// The bar does not widen the screen: a row is as wide as before, and the text is
// where it was.
func TestTheBarKeepsTheWidthOfTheRows(t *testing.T) {
	w, _, _ := scrolling(t)
	for y, row := range strings.Split(w.View().Content, "\n") {
		if got := ansi.StringWidth(row); got != 100 {
			t.Fatalf("row %d is %d wide", y, got)
		}
	}
}
