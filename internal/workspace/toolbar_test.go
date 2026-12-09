// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"testing"
	"time"

	"github.com/discorgento/ouija/internal/theme"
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
