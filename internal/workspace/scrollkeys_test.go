// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

var (
	keyShiftPgUp   = tea.KeyPressMsg{Code: tea.KeyPgUp, Mod: tea.ModShift}
	keyShiftPgDown = tea.KeyPressMsg{Code: tea.KeyPgDown, Mod: tea.ModShift}
)

// scrolling is a workspace whose terminal is a real pane holding 100 lines of
// output, with the focus on it and in typing mode.
func scrolling(t *testing.T) (*workspace, *Pane, Rect) {
	t.Helper()
	w, _ := testWorkspace()
	press(w, keyEnter)
	p := startPane(t, "sleep", "30")
	feed(p, 1, 100)
	w.projects[0].tabs[0].terms[0].pane = p
	w.View()
	return w, p, inside(w.paneBoxes(1)[0])
}

// Shift+PgUp goes back a page through the output of the terminal, and Shift+PgDn
// forward, in typing and in the menu alike; the program does not hear of them.
func TestShiftPageKeysScrollTheTerminal(t *testing.T) {
	w, p, screen := scrolling(t)
	for _, typing := range []bool{true, false} {
		w.typing = typing
		press(w, keyShiftPgUp)
		if got, want := p.Scrolled(), screen.H-1; got != want {
			t.Fatalf("typing %v: a page back is %d lines, not %d", typing, got, want)
		}
		press(w, keyShiftPgUp)
		if got := p.Scrolled(); got != 2*(screen.H-1) {
			t.Fatalf("typing %v: two pages back is %d lines", typing, got)
		}
		press(w, keyShiftPgDown, keyShiftPgDown)
		if got := p.Scrolled(); got != 0 {
			t.Fatalf("typing %v: it did not come back, %d lines up", typing, got)
		}
		press(w, keyShiftPgDown)
		if got := p.Scrolled(); got != 0 {
			t.Fatalf("typing %v: it went past the present: %d", typing, got)
		}
	}
	if !w.typing && w.focused() == nil {
		t.Fatal("lost the terminal")
	}
}

// A program that asked for the mouse, or that uses the whole screen, has the
// wheel; with shift held the wheel still scrolls the history that ouija keeps, and
// the keys do too.
func TestShiftWheelScrollsWhatTheProgramTakesTheMouseFor(t *testing.T) {
	w, p, screen := scrolling(t)
	p.mouse.Store(1) // as when the program asks for the mouse
	at := func(button tea.MouseButton, mod tea.KeyMod) {
		w.Update(tea.MouseWheelMsg{X: screen.X + 2, Y: screen.Y + 2, Button: button, Mod: mod})
	}
	at(tea.MouseWheelUp, 0)
	if got := p.Scrolled(); got != 0 {
		t.Fatalf("the wheel went to the program, but the pane scrolled %d", got)
	}
	at(tea.MouseWheelUp, tea.ModShift)
	if got := p.Scrolled(); got != wheelLines {
		t.Fatalf("shift+wheel scrolled %d lines, not %d", got, wheelLines)
	}
	at(tea.MouseWheelDown, tea.ModShift)
	if got := p.Scrolled(); got != 0 {
		t.Fatalf("shift+wheel down left it %d lines up", got)
	}
	press(w, keyShiftPgUp) // the keys reach it too
	if p.Scrolled() == 0 {
		t.Fatal("shift+pgup did not scroll a pane that has the mouse")
	}
}

// Over another terminal of a split tab, shift and the wheel scroll that one, not
// the one with the focus.
func TestShiftWheelScrollsTheTerminalUnderTheMouse(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyS)
	tab := w.projects[0].tabs[0]
	var panes []*Pane
	for i := range tab.terms {
		p := startPane(t, "sleep", "30")
		feed(p, 1, 100)
		tab.terms[i].pane = p
		panes = append(panes, p)
	}
	w.View()
	boxes := w.boxes(tab)
	other := 0
	if tab.focus == 0 {
		other = 1
	}
	screen := inside(boxes[other])
	w.Update(tea.MouseWheelMsg{X: screen.X + 1, Y: screen.Y + 1, Button: tea.MouseWheelUp, Mod: tea.ModShift})
	if got := panes[other].Scrolled(); got != wheelLines {
		t.Fatalf("the terminal under the mouse scrolled %d lines", got)
	}
	if got := panes[tab.focus].Scrolled(); got != 0 {
		t.Fatalf("the focused terminal scrolled %d lines", got)
	}
}
