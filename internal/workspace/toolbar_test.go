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
	since := time.UnixMilli(10 * blinkEvery.Milliseconds())
	at := since.Add(ui.ScrambleDur) // the blinking begins after the name is put together
	if !blinkOn(at, since) || blinkOn(at.Add(blinkEvery), since) || !blinkOn(at.Add(2*blinkEvery), since) {
		t.Fatal("the cursor does not go lit, dark, lit")
	}
	old := theme.NoMotion
	t.Cleanup(func() { theme.NoMotion = old })
	theme.NoMotion = true
	if !blinkOn(at.Add(blinkEvery), since) || blinkTick(since) != nil {
		t.Fatal("without motion it must stay lit, with no clock")
	}
}

// The mouse coming onto the credit starts the effect on its name; moving over it
// starts nothing, leaving it plays nothing, and the frames stop by themselves when
// the effect is over.
func TestMouseOverAndOutOfTheCreditPlayTheEffect(t *testing.T) {
	w, _ := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	press(w, keyEnter) // the credit is on a project's screen
	skipCreditIntro(w)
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
	if cmd := w.creditMouse(tea.Mouse{X: 0, Y: 0}); cmd != nil || w.creditOn || w.creditHover() >= 0 {
		t.Fatal("leaving the credit played the effect")
	}
}

// The underscore goes dark three times and then stays lit and still: after the third
// blink the credit settles and its clock stops asking for the next beat.
func TestCreditBlinksThreeTimesAndSettles(t *testing.T) {
	old := theme.NoMotion
	t.Cleanup(func() { theme.NoMotion = old })
	theme.NoMotion = false
	since := time.Now()
	dark := 0
	for i := 0; i < 2*blinkTimes; i++ {
		at := since.Add(ui.ScrambleDur + time.Duration(i)*blinkEvery + blinkEvery/2)
		if !blinkOn(at, since) {
			dark++
		}
		if blinkSettled(at, since) {
			t.Fatalf("settled after %d beats", i)
		}
	}
	if dark != blinkTimes {
		t.Fatalf("it went dark %d times, want %d", dark, blinkTimes)
	}
	if !blinkOn(since.Add(ui.ScrambleDur/2), since) {
		t.Fatal("the underscore went dark while the name was being put together")
	}
	over := since.Add(ui.ScrambleDur + blinkFor)
	if !blinkSettled(over, since) || !blinkOn(over, since) {
		t.Fatal("it did not settle lit after the third blink")
	}
	w, _ := testWorkspace()
	w.blinkSince = time.Now().Add(-ui.ScrambleDur - blinkFor)
	if _, cmd := w.Update(blinkMsg{}); cmd != nil {
		t.Fatal("the clock goes on after the blinking is over")
	}
}

// The credit plays when it is first on the screen, not when the app opens: on the
// home there is no credit, and the name is put together and the three blinks wait
// for the project.
func TestCreditBlinkingBeginsWhenItIsFirstSeen(t *testing.T) {
	old := theme.NoMotion
	t.Cleanup(func() { theme.NoMotion = old })
	theme.NoMotion = false
	w, _ := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	w.View() // the home: no credit
	if !w.blinkSince.IsZero() {
		t.Fatal("the blinking began before the credit was on the screen")
	}
	if blinkSettled(time.Now().Add(time.Hour), w.blinkSince) {
		t.Fatal("it settled before it was seen")
	}
	if _, cmd := w.Update(blinkMsg{}); cmd == nil {
		t.Fatal("the clock stopped before the credit was seen")
	}
	_, cmd := w.Update(keyEnter) // a project's screen shows the credit
	w.View()
	if w.blinkSince.IsZero() || time.Since(w.blinkSince) > time.Second {
		t.Fatalf("the blinking did not begin with the credit: %v", w.blinkSince)
	}
	if cmd == nil || w.creditHover() < 0 {
		t.Fatal("the name is not put together when the credit first shows")
	}
}

// skipCreditIntro lets the credit's first play pass, so that a test sees it at rest.
func skipCreditIntro(w *workspace) {
	w.blinkSince = time.Now().Add(-ui.ScrambleDur - blinkFor)
	w.creditAt = time.Time{}
}
