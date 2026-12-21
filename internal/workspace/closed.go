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
	w.bringBack(c.project, c.at, c.tab)
}

// bringBack puts the tab that st saved back in p at the place at, or the nearest
// one among the tabs that are not pinned, and goes into it. Its agents start in
// the conversations they were in. It returns the tab, or nil with no terminal to
// give it.
func (w *workspace) bringBack(p *project, at int, st savedTab) *tab {
	t, _ := restoredTab(st)
	if t == nil {
		return nil
	}
	if !slices.Contains(w.projects, p) { // it went with its last tab
		p.tabs = nil
		w.projects = append(w.projects, p)
		w.moveProject(p, len(w.projects)-1) // a pinned one goes back among its own
	}
	at = max(min(at, len(p.tabs)), pinned(p.tabs, tabPinned))
	p.tabs = slices.Insert(p.tabs, at, t)
	// The wait in force may be minutes long, and its reminder due now.
	w.rearm = w.rearm || t.remind != nil || t.unread != nil
	p.active = at
	w.cursor, w.typing = slices.Index(w.projects, p)+1, true
	w.resizeTab(t)
	w.reopen()
	w.wake()
	return t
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
