// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func TestMovesOfTheMouseShareAFrame(t *testing.T) {
	w, _ := testWorkspace()
	skipCreditIntro(w) // two screens are compared, and the credit moves by the clock
	w.Update(tea.WindowSizeMsg{Width: 150, Height: 31})
	press(w, keyN)
	w.moves.every = time.Hour
	before := w.View().Content
	bell := w.bellRect()
	w.Update(tea.MouseMotionMsg{X: bell.X + 1, Y: bell.Y})
	if w.View().Content != before || !w.moves.due {
		t.Fatal("a move right after a frame waits for the next one")
	}
	w.Update(motionMsg{})
	if w.View().Content == before || w.moves.due {
		t.Fatal("where the mouse came to rest is drawn")
	}
}
