// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

// The terminals of a split tab share its space as its dividers say: the one
// between the rows, and in each row the one between its columns, so that the
// two rows of four terminals are sized apart. A divider is dragged with the left
// button, from the gap or the borders on each side of it, or where two meet to
// move both. From the menu, < and > move the one between the columns of the
// focused terminal's row, - and + the one between the rows, and = puts them all
// back in the middle, as does a double click on a divider. The borders of the
// divider under the mouse light up, for the terminals that keep the shape of
// the pointer. Each tab keeps its own, and they are saved.

// doubleClick is the most time between the two clicks of a double click.
const doubleClick = 400 * time.Millisecond

// Steps of the keys, in cells.
const (
	nudgeCols = 4
	nudgeRows = 2
)

// which says which dividers: col is the one between the columns of the top row
// (or of the only one), low the one of the bottom row, row the one between the
// rows.
type which struct{ col, low, row bool }

// grab is a divider taken, and when.
type grab struct {
	tab *tab
	which
	at time.Time
}

// sizing is a divider held with the left button: one, or two where they meet.
// dx and dy are from the mouse to the divider, so that it does not jump to the
// mouse when taken by a border.
type sizing struct {
	tab *tab
	which
	dx, dy int
}

// shape is the mouse pointer over the divider.
func (s *sizing) shape() string {
	switch {
	case (s.col || s.low) && s.row:
		return "move"
	case s.col || s.low:
		return "col-resize"
	}
	return "row-resize"
}

// sane keeps a saved split within what a divider can be.
func sane(s Split) Split {
	in := func(f float64) float64 {
		if f > 0 && f < 1 {
			return f
		}
		return 0
	}
	return Split{in(s.Col), in(s.Row), in(s.Low)}
}

// cutsAt are where t's dividers stand on the screen: the gap column of the top
// row and of the bottom one, and the last row of the top panes. ok is false for
// a tab with no divider in sight.
type cutsAt struct {
	gap, low, edge int
	ok             bool
}

func (w *workspace) cuts(t *tab) cutsAt {
	if t == nil || t.zoomed() || len(t.terms) < 2 {
		return cutsAt{}
	}
	panes := w.layout().panes
	return cutsAt{
		gap:  panes.X + cut(panes.W, t.split.Col, minPaneCols) - 1,
		low:  panes.X + cut(panes.W, t.split.low(), minPaneCols) - 1,
		edge: panes.Y + cut(panes.H, t.split.Row, minPaneRows) - 1,
		ok:   true,
	}
}

// dividerAt is the divider of the tab in sight under the cell at x, y, as it
// would be taken there, or nil.
func (w *workspace) dividerAt(x, y int) *sizing {
	p := w.selected()
	if p == nil {
		return nil
	}
	t := p.current()
	c := w.cuts(t)
	panes := w.layout().panes
	if !c.ok || !panes.has(x, y) {
		return nil
	}
	n := len(t.terms)
	near := func(gap int) bool { return x >= gap-1 && x <= gap+1 }
	// The left and right borders around a gap, and the bottom and top borders
	// on each side of the cut between the rows. The row of the cut's top
	// border is the bottom row's.
	s := &sizing{tab: t, dx: c.gap - x, dy: c.edge - y}
	s.row = n >= 3 && y >= c.edge && y <= c.edge+1
	s.col = near(c.gap) && (n == 2 || y <= c.edge)
	if n == 4 && y > c.edge && near(c.low) {
		s.low, s.dx = true, c.low-x
	}
	if !s.col && !s.low && !s.row {
		return nil
	}
	return s
}

// grabDivider takes the divider under the cell at x, y of t, and reports
// whether there was one. A second click on it soon after evens the tab out.
func (w *workspace) grabDivider(t *tab, x, y int) bool {
	if p := w.selected(); p == nil || p.current() != t {
		return false
	}
	s := w.dividerAt(x, y)
	if s == nil {
		return false
	}
	now, last := time.Now(), w.grabbed
	w.grabbed = grab{t, s.which, now}
	if last.tab == t && last.which == s.which && now.Sub(last.at) < doubleClick {
		w.grabbed = grab{}
		w.evenOut(t)
		return true
	}
	w.sizing = s
	return true
}

// litDivider is the divider to light up: the one held, or else the one under
// the mouse while nothing else goes on.
func (w *workspace) litDivider() *sizing {
	busy := w.held != nil || w.selecting != nil || w.passing != nil || w.dialog != nil || w.help || w.tabMenu != nil
	switch {
	case w.sizing != nil:
		return w.sizing
	case busy || w.mouseAt.W == 0:
		return nil
	}
	return w.dividerAt(w.mouseAt.X, w.mouseAt.Y)
}

// lit says which borders of t's box light up, for the divider under the mouse.
func (w *workspace) lit(t *tab, box Rect) (left, right, top, bottom bool) {
	d := w.litDivider()
	if d == nil || d.tab != t {
		return
	}
	c := w.cuts(t)
	gap := c.gap
	if box.Y > c.edge {
		gap = c.low
	}
	cols := d.col && box.Y <= c.edge || d.low && box.Y > c.edge
	// In three, the bottom one is under the gap of the top row, not beside it.
	if len(t.terms) == 3 && box.Y > c.edge {
		cols = false
	}
	return cols && box.X == gap+1, cols && box.X+box.W == gap,
		d.row && box.Y == c.edge+1, d.row && box.Y+box.H-1 == c.edge
}

// sizeMouse moves the divider held after the mouse, and reports whether msg was
// part of that. Any message but the mouse moving with the button down lets go.
func (w *workspace) sizeMouse(msg tea.MouseMsg) bool {
	s := w.sizing
	if s == nil {
		return false
	}
	m := msg.Mouse()
	switch msg.(type) {
	case tea.MouseWheelMsg:
		return true
	case tea.MouseReleaseMsg:
		w.sizing = nil
		return true
	case tea.MouseMotionMsg:
		if m.Button == tea.MouseLeft {
			w.moveDivider(s, m.X+s.dx, m.Y+s.dy)
			return true
		}
	}
	w.sizing = nil // the release did not reach ouija
	return false
}

// moveDivider takes the dividers s holds to the gap column x and the last top
// row y, as near as the panes on each side allow. The rows of four part ways
// the first time one of them moves.
func (w *workspace) moveDivider(s *sizing, x, y int) {
	p := w.selected()
	if p == nil || p.current() != s.tab {
		w.sizing = nil // the tab went out of sight under the mouse
		return
	}
	panes := w.layout().panes
	t, before := s.tab, s.tab.split
	if (s.col || s.low) && len(t.terms) == 4 && t.split.Low == 0 {
		t.split.Low = t.split.Col
	}
	if s.col {
		t.split.Col = share(x-panes.X+1, panes.W, minPaneCols, t.split.Col)
	}
	if s.low {
		t.split.Low = share(x-panes.X+1, panes.W, minPaneCols, t.split.Low)
	}
	if s.row {
		t.split.Row = share(y-panes.Y+1, panes.H, minPaneRows, t.split.Row)
	}
	if t.split != before {
		w.resizeTab(t)
	}
}

// share is the part of size that at cells are, kept to at least least cells on
// each side. With no room for that it is what it was.
func share(at, size, least int, was float64) float64 {
	if size < 2*least {
		return was
	}
	at = min(max(at, least), size-least)
	return float64(at) / float64(size)
}

// nudge moves the divider between the columns of the focused terminal's row by
// dc steps, and the one between the rows by dr, towards the right and the
// bottom.
func (w *workspace) nudge(t *tab, dc, dr int) {
	c := w.cuts(t)
	n := len(t.terms)
	if !c.ok || dr != 0 && n < 3 {
		return
	}
	s := &sizing{tab: t}
	s.row = dr != 0
	s.low = dc != 0 && n == 4 && t.focus >= 2
	s.col = dc != 0 && !s.low
	gap := c.gap
	if s.low {
		gap = c.low
	}
	w.moveDivider(s, gap+dc*nudgeCols, c.edge+dr*nudgeRows)
}

// evenOut puts t's dividers back in the middle.
func (w *workspace) evenOut(t *tab) {
	if t.split != (Split{}) {
		t.split = Split{}
		w.resizeTab(t)
	}
}
