// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"slices"

	tea "charm.land/bubbletea/v2"
)

// maxClosed is how many closed tabs are kept to bring back.
const maxClosed = 10

// closedTab is a tab that was closed: what it ran, and where it was.
type closedTab struct {
	project *project // it may have gone with its last tab
	at      int
	tab     savedTab
}

// remember keeps p's tab i, about to be closed, to bring back. Like a saved
// workspace it has the folders and the agents' conversations, not the screens.
func (w *workspace) remember(p *project, i int) {
	w.closed = append(w.closed, closedTab{p, i, savedTabOf(p.tabs[i])})
	if len(w.closed) > maxClosed {
		w.closed = slices.Delete(w.closed, 0, len(w.closed)-maxClosed)
	}
}

// reopenClosed brings back the tab that was closed last. Its agents start in
// the conversations they were in.
func (w *workspace) reopenClosed() {
	if len(w.closed) == 0 {
		w.note = "No closed tab to bring back."
		return
	}
	w.reopenAt(len(w.closed) - 1)
}

// reopenAt brings back the closed tab i, in its place, and goes into it.
func (w *workspace) reopenAt(i int) {
	c := w.closed[i]
	w.closed = slices.Delete(w.closed, i, i+1)
	t, _ := restoredTab(c.tab)
	if t == nil {
		return
	}
	p := c.project
	if !slices.Contains(w.projects, p) { // it went with its last tab
		p.tabs = nil
		w.projects = append(w.projects, p)
	}
	at := min(c.at, len(p.tabs))
	p.tabs = slices.Insert(p.tabs, at, t)
	p.active = at
	w.cursor, w.typing = slices.Index(w.projects, p)+1, true
	w.resizeTab(t)
	w.reopen()
	w.wake()
}

// clickReopen is the button of the tab bar: with one closed tab it brings it
// back, with more it asks which.
func (w *workspace) clickReopen() tea.Cmd {
	if len(w.closed) > 1 {
		return w.askReopen()
	}
	w.reopenClosed()
	return nil
}
