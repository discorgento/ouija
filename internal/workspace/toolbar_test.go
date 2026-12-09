// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// The underscore of the credit blinks by its own clock, which goes on by itself
// with nothing else running: each beat asks for the next, and the cursor is dark
// half of the time.
func TestCreditBlinkKeepsItsOwnClock(t *testing.T) {
	w, _ := testWorkspace()
	if _, cmd := w.Update(blinkMsg{}); cmd == nil {
		t.Fatal("the beat did not ask for the next one")
	}
	at := time.UnixMilli(10 * blinkEvery.Milliseconds())
	if !blinkOn(at) || blinkOn(at.Add(blinkEvery)) || !blinkOn(at.Add(2*blinkEvery)) {
		t.Fatal("the cursor does not go lit, dark, lit")
	}
	old := theme.NoMotion
	t.Cleanup(func() { theme.NoMotion = old })
	theme.NoMotion = true
	if !blinkOn(at.Add(blinkEvery)) || blinkTick() != nil {
		t.Fatal("without motion it must stay lit, with no clock")
	}
}

// The mouse coming onto the credit starts the effect on its name, and leaving it
// plays it again; moving over it starts nothing, and the frames stop by
// themselves when the effect is over.
func TestMouseOverAndOutOfTheCreditPlayTheEffect(t *testing.T) {
	w, _ := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	press(w, keyEnter) // the credit is on a project's screen
	w.View()
	r := w.creditRect()
	if r.W == 0 {
		t.Fatal("no credit on the screen")
	}
	if w.creditHover() >= 0 {
		t.Fatal("an effect before the mouse came")
	}
	if cmd := w.creditMouse(tea.Mouse{X: r.X, Y: r.Y}); cmd == nil || !w.creditOn || w.creditHover() < 0 {
		t.Fatal("coming onto the credit did not start the effect")
	}
	if cmd := w.creditMouse(tea.Mouse{X: r.X + 1, Y: r.Y}); cmd != nil {
		t.Fatal("moving over the credit started the effect again")
	}
	w.creditAt = time.Now().Add(-ui.ScrambleDur)
	if w.scrambleStep() != nil || w.creditHover() >= 0 {
		t.Fatal("the effect goes on after it ended")
	}
	if cmd := w.creditMouse(tea.Mouse{X: 0, Y: 0}); cmd == nil || w.creditOn || w.creditHover() < 0 {
		t.Fatal("leaving the credit did not play the effect")
	}
	w.creditAt = time.Now().Add(-ui.ScrambleDur)
	if w.scrambleStep() != nil || w.creditHover() >= 0 {
		t.Fatal("the effect goes on after the mouse left")
	}
}
