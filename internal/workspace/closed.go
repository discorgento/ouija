package workspace

import "slices"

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

// reopenClosed brings back the tab that was closed last, in its place, and goes
// into it. Its agents start in the conversations they were in.
func (w *workspace) reopenClosed() {
	if len(w.closed) == 0 {
		w.note = "No closed tab to bring back."
		return
	}
	c := w.closed[len(w.closed)-1]
	w.closed = w.closed[:len(w.closed)-1]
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
