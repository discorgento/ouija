// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

// A terminal reports the mouse hundreds of times a second as it moves, and a
// frame costs more than that leaves for it: drawn for each one, they queue up
// and everything answers late. A move alone only lights what it is over, so it
// is drawn at most once every motionEvery.
const motionEvery = 33 * time.Millisecond

type motion struct {
	every time.Duration // zero draws every move
	drawn tea.View
	at    time.Time // when drawn was made
	skip  bool      // the last message changes nothing worth a frame yet
	due   bool      // a frame is on its way for the moves skipped
}

// motionMsg draws where the mouse came to rest.
type motionMsg struct{}

// pace decides whether msg gets a frame at once.
func (w *workspace) pace(msg tea.Msg) tea.Cmd {
	m := &w.moves
	m.skip = false
	if _, ok := msg.(motionMsg); ok {
		m.due = false
		return nil
	}
	move, ok := msg.(tea.MouseMotionMsg)
	if !ok || move.Button != tea.MouseNone || time.Since(m.at) >= m.every {
		return nil
	}
	m.skip = true
	if m.due {
		return nil
	}
	m.due = true
	return tea.Tick(m.every, func(time.Time) tea.Msg { return motionMsg{} })
}
