package workspace

import (
	"slices"

	tea "charm.land/bubbletea/v2"
)

// Projects and tabs change places by dragging them or from the keys. Only the
// order changes: names, folders and what is selected stay.

// drag is a tab or a project held with the left button, to be moved along its
// list.
type drag struct {
	project *project
	tab     *tab // nil when it is the project that moves
	moved   bool // the mouse moved with it: it is a drag, not a click
}

// carried is what is being dragged, to be shown as such; its fields are nil
// with nothing.
func (w *workspace) carried() drag {
	switch {
	case w.held == nil || !w.held.moved:
		return drag{}
	case w.held.tab != nil:
		return drag{tab: w.held.tab}
	}
	return drag{project: w.held.project}
}

// move takes the item at from to the place to, or to the nearest one there is,
// shifting those between.
func move[T any](s []T, from, to int) []T {
	item := s[from]
	s = slices.Delete(s, from, from+1)
	return slices.Insert(s, max(min(to, len(s)), 0), item)
}

// moveProject takes p to the place to of the list.
func (w *workspace) moveProject(p *project, to int) {
	selected := w.selected()
	w.projects = move(w.projects, slices.Index(w.projects, p), to)
	if selected != nil {
		w.cursor = slices.Index(w.projects, selected) + 1
	}
}

// moveTab takes t to the place to among p's tabs. The project keeps its name,
// folder and branch, even with another tab first.
func (w *workspace) moveTab(p *project, t *tab, to int) {
	p.named = p.namesake()
	active := p.current()
	p.tabs = move(p.tabs, slices.Index(p.tabs, t), to)
	p.active = slices.Index(p.tabs, active)
}

// dragMouse moves what is held after the mouse, and reports whether msg was part
// of that, and so for nothing else. Any message but the wheel and the mouse
// moving with the button down lets go.
func (w *workspace) dragMouse(msg tea.MouseMsg) bool {
	if w.held == nil {
		return false
	}
	m := msg.Mouse()
	switch msg.(type) {
	case tea.MouseWheelMsg: // the lists hold still under what is held
		return true
	case tea.MouseReleaseMsg:
		w.held = nil
		return true
	case tea.MouseMotionMsg:
		if m.Button == tea.MouseLeft {
			w.held.moved = true
			w.dragTo(m.X, m.Y)
			return true
		}
	}
	w.held = nil // the release did not reach ouija
	return false
}

// dragTo takes what is held to where the cell at x, y asks.
func (w *workspace) dragTo(x, y int) {
	p, t := w.held.project, w.held.tab
	switch {
	case !slices.Contains(w.projects, p): // gone since it was taken
	case t == nil:
		w.moveProject(p, w.projectPlace(y))
	case slices.Contains(p.tabs, t):
		w.moveTab(p, t, w.tabPlace(p, slices.Index(p.tabs, t), x))
	}
}

// projectPlace is the place in the list that the row y of the sidebar stands
// for. Above and below the projects in sight it is the next one out of it, so
// that the list scrolls.
func (w *workspace) projectPlace(y int) int {
	s := w.sidebarRows()
	if y < listRow {
		return s.first - 1
	}
	return s.first + min((y-listRow)/cardRows, s.count)
}

// tabPlace is the place among p's tabs that dragging the one at from to the
// column x asks for. Past the tabs in sight it is the next one out of it, so that
// the bar scrolls. Tabs differ in width, so one moves only once the mouse is
// where it will then be: or else two of them would keep trading places.
func (w *workspace) tabPlace(p *project, from, x int) int {
	labels := slices.DeleteFunc(w.tabLabels(p), func(l tabLabel) bool { return l.tab < 0 })
	held := slices.IndexFunc(labels, func(l tabLabel) bool { return l.tab == from })
	if held < 0 {
		return from
	}
	first, last := labels[0], labels[len(labels)-1]
	switch {
	case x < first.x && first.tab > 0:
		return first.tab - 1
	case x >= last.x+last.width() && last.tab < len(p.tabs)-1:
		return last.tab + 1
	}
	size, to := labels[held].width(), from
	for _, l := range labels {
		switch end := l.x + l.width(); {
		case l.tab < from && x < min(end, l.x+size):
			return l.tab
		case l.tab > from && x >= max(l.x, end-size):
			to = l.tab
		}
	}
	return to
}
