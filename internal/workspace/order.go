// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"iter"
	"slices"

	tea "charm.land/bubbletea/v2"
)

// Projects and tabs change places by dragging them or from the keys. Only the
// order changes: names, folders and what is selected stay.

// drag is a tab, a project or an agent held with the left button, to be moved
// along its list.
type drag struct {
	project *project
	tab     *tab      // nil when it is the project or an agent that moves
	agent   *terminal // of an agent taken in the sidebar or on the rail
	header  bool      // the project was taken by its name over its agents
	from    int       // the place of the tab when it was taken, where the moon puts it back
	moved   bool      // the mouse moved with it: it is a drag, not a click
	edge    int       // the end of the bar a tab waits at to go on, -1 or 1, or 0
	waiting bool      // the clock of that wait runs
}

// carried is what is being dragged, to be shown as such; its fields are nil
// with nothing.
func (w *workspace) carried() drag {
	switch {
	case w.held == nil || !w.held.moved:
		return drag{}
	case w.held.agent != nil:
		return drag{agent: w.held.agent}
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

// group is the places of s that item may take: the pinned ones come first, and
// each kind stays among its own.
func group[T any](s []T, item T, is func(T) bool) (first, last int) {
	n := pinned(s, is)
	if is(item) {
		return 0, n - 1
	}
	return n, len(s) - 1
}

func projectPinned(p *project) bool { return p.pinned }
func tabPinned(t *tab) bool         { return t.pinned }

// moveProject takes p to the place to of the list, or to the nearest one of its
// group, pinned or not.
func (w *workspace) moveProject(p *project, to int) {
	selected := w.selected()
	first, last := group(w.projects, p, projectPinned)
	to = max(min(to, last), first)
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
	first, last := group(p.tabs, t, tabPinned)
	to = max(min(to, last), first)
	p.tabs = move(p.tabs, slices.Index(p.tabs, t), to)
	p.active = slices.Index(p.tabs, active)
}

// dragMouse moves what is held after the mouse, and reports whether msg was part
// of that, and so for nothing else. Any message but the wheel and the mouse
// moving with the button down lets go. A tab let go over the moon is laid to
// rest, if it can be.
func (w *workspace) dragMouse(msg tea.MouseMsg) (tea.Cmd, bool) {
	if w.held == nil {
		return nil, false
	}
	m := msg.Mouse()
	switch msg.(type) {
	case tea.MouseWheelMsg: // the lists hold still under what is held
		return nil, true
	case tea.MouseReleaseMsg:
		if p, i, _, ok := w.carriedTab(); ok && w.hovered(w.limboRect()) {
			w.askRest(p, i)
		}
		w.held = nil
		return nil, true
	case tea.MouseMotionMsg:
		if m.Button == tea.MouseLeft {
			w.held.moved = true
			w.dragTo(m.X, m.Y)
			return w.waitAtEnd(), true
		}
	}
	w.held = nil // the release did not reach ouija
	return nil, false
}

// dragTo takes what is held to where the cell at x, y asks. A tab goes no
// further than the tabs in sight, and waits at an end of the bar to go on past
// them. Over the moon it goes back to where it was taken from, to rest from
// there.
func (w *workspace) dragTo(x, y int) {
	p, t := w.held.project, w.held.tab
	w.held.edge = 0
	switch {
	case !slices.Contains(w.projects, p): // gone since it was taken
	case w.limboRect().Has(x, y):
		if slices.Contains(p.tabs, t) {
			w.moveTab(p, t, w.held.from)
		}
	case w.held.agent != nil:
		w.dragAgent(p, w.held.agent, y)
	case w.held.header:
		w.dragHeader(p, y)
	case t == nil && w.railShown():
		w.moveProject(p, w.railPlace(p, y))
	case t == nil:
		w.moveProject(p, w.projectPlace(y))
	case slices.Contains(p.tabs, t):
		w.moveTab(p, t, w.tabPlace(p, slices.Index(p.tabs, t), x))
		w.held.edge = w.barEnd(p, x, y)
	}
}

// span is the rows of a list that one of its items takes, up to end.
type span struct{ start, end int }

// placeAt is the place among blocks, those of a list in order, that dragging the
// one at from to the row y asks for. They differ in height, so one moves only
// once the mouse is where it will then be: or else two would keep trading places.
func placeAt(blocks []span, from, y int) int {
	size, to := blocks[from].end-blocks[from].start, from
	for i, b := range blocks {
		switch {
		case i < from && y < min(b.end, b.start+size):
			return i
		case i > from && y >= max(b.start, b.end-size):
			to = i
		}
	}
	return to
}

// dragHeader takes p up or down the list of agents, by its name over them. Only
// the projects with agents are there to trade places with.
func (w *workspace) dragHeader(p *project, y int) {
	s := w.sidebarRows()
	var blocks []span
	var projects []*project // the one of each block
	for i, l := range w.agentLines() {
		row := s.agentTop + i - s.agentFirst
		if l.folder {
			blocks, projects = append(blocks, span{start: row}), append(projects, l.project)
		}
		blocks[len(blocks)-1].end = row + 1
	}
	from := slices.Index(projects, p)
	if from < 0 { // it has no agents anymore
		return
	}
	if to := placeAt(blocks, from, y); to != from {
		w.moveProject(p, slices.Index(w.projects, projects[to]))
	}
}

// dragAgent takes the tab of the agent in t up or down among those of its project
// that have agents, after the row y of the list of them. The list follows the
// order of the tabs, which is what changes; agents of a split move together, and
// none goes to another project.
func (w *workspace) dragAgent(p *project, t *terminal, y int) {
	var blocks []span
	var tabs []int // the one of each block
	from := -1
	for row, term := range w.agentRowsOf(p) {
		ti := slices.IndexFunc(p.tabs, func(tb *tab) bool { return slices.Contains(tb.terms, term) })
		if ti < 0 {
			continue
		}
		if len(tabs) == 0 || tabs[len(tabs)-1] != ti {
			blocks, tabs = append(blocks, span{start: row}), append(tabs, ti)
		}
		blocks[len(blocks)-1].end = row + 1
		if term == t {
			from = len(tabs) - 1
		}
	}
	if from < 0 { // gone since it was taken
		return
	}
	if to := placeAt(blocks, from, y); to != from {
		w.moveTab(p, p.tabs[tabs[from]], tabs[to])
	}
}

// agentRowsOf goes through the rows of the agents of p, on the rail or in the
// sidebar, with the terminal of each.
func (w *workspace) agentRowsOf(p *project) iter.Seq2[int, *terminal] {
	return func(yield func(int, *terminal) bool) {
		if w.railShown() {
			s := w.railRows()
			for i, it := range s.tree {
				a := it.agent
				if it.kind == railAgent && a.project == p && !yield(s.top+i-s.first, a.project.tabs[a.tab].terms[a.term]) {
					return
				}
			}
			return
		}
		s := w.sidebarRows()
		for i, l := range w.agentLines() {
			if !l.folder && l.project == p && !yield(s.agentTop+i-s.agentFirst, p.tabs[l.tab].terms[l.term]) {
				return
			}
		}
	}
}

// carriedTab is the tab the mouse carries, where it is, and why it cannot rest,
// or "" when it can. ok is false when no tab is carried.
func (w *workspace) carriedTab() (p *project, i int, refused string, ok bool) {
	if w.carried().tab == nil {
		return nil, 0, "", false
	}
	p = w.held.project
	i = slices.Index(p.tabs, w.held.tab)
	if i < 0 || !slices.Contains(w.projects, p) { // gone since it was taken
		return nil, 0, "", false
	}
	return p, i, w.restBlock(p, i), true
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
// column x asks for. Past the tabs in sight it is the last one in sight: the bar
// scrolls only for a tab held at its end, see stepEnd. Tabs differ in width, so one moves only once the mouse is
// where it will then be: or else two of them would keep trading places.
func (w *workspace) tabPlace(p *project, from, x int) int {
	labels := slices.DeleteFunc(w.tabLabels(p), func(l tabLabel) bool { return l.tab < 0 })
	held := slices.IndexFunc(labels, func(l tabLabel) bool { return l.tab == from })
	if held < 0 {
		return from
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

// pinned counts the pinned ones of s.
func pinned[T any](s []T, is func(T) bool) (n int) {
	for _, item := range s {
		if is(item) {
			n++
		}
	}
	return n
}

// edge is the place that an item just pinned or let go takes: the end of the
// pinned ones, or the start of the others.
func edge(n int, nowPinned bool) int {
	if nowPinned {
		return n - 1
	}
	return n
}

// pinProject pins p, or lets it go.
func (w *workspace) pinProject(p *project) {
	p.pinned = !p.pinned
	w.moveProject(p, edge(pinned(w.projects, projectPinned), p.pinned))
}

// pinTab pins t, or lets it go.
func (w *workspace) pinTab(p *project, t *tab) {
	t.pinned = !t.pinned
	w.moveTab(p, t, edge(pinned(p.tabs, tabPinned), t.pinned))
}
