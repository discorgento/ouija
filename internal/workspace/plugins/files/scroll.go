// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/ui"
)

// The list and the file have a bar at their right, as the other cards do, to
// see where they are and drag them by.

// scrolled is one of them seen as something to scroll through: top is the first
// row in sight, and at the place of the rows, without the column of the bar.
type scrolled struct {
	rows int
	top  *int
	at   ui.Rect

	// A text that breaks its lines is scrolled by rows that are not its lines:
	// these tell and set the first one in sight.
	view func() int
	to   func(int)
}

// first is the first row in sight.
func (s *scrolled) first() int {
	if s.view != nil {
		return s.view()
	}
	return *s.top
}

// put sets the first row in sight.
func (s *scrolled) put(row int) {
	if s.to != nil {
		s.to(row)
		return
	}
	*s.top = row
}

func (s *scrolled) Behind() int { return max(s.rows-s.at.H, 0) }

func (s *scrolled) Scrolled() int {
	if s.top == nil {
		return 0
	}
	return s.Behind() - max(min(s.first(), s.Behind()), 0)
}

// Roll goes n rows back up.
func (s *scrolled) Roll(n int) bool {
	if s.top == nil {
		return false
	}
	before := s.first()
	s.put(max(min(before-n, s.Behind()), 0))
	return s.first() != before
}

// bars are those of the list, of the file and of the rendered file, as they are
// now.
func (p *Card) bars(a peekAreas) [3]scrolled {
	var all [3]scrolled
	if a.list.W > 0 {
		at := a.list
		at.W--
		all[0] = scrolled{rows: len(p.items), top: &p.top, at: at}
	}
	r, ok := p.current()
	if !ok || r.dir || a.code.W == 0 {
		return all
	}
	switch p.view() {
	case modePreview:
		all[2] = p.previewBar(a.code)
		return all
	case modeSplit:
		all[2] = p.previewBar(a.view)
	}
	all[1] = p.fileBar(a)
	return all
}

// fileBar is the bar of the file as text.
func (p *Card) fileBar(a peekAreas) scrolled {
	if p.wrapping() {
		w := p.layout()
		return scrolled{
			rows: w.total(), top: &p.at, at: a.code,
			view: func() int { return p.vtop(w) }, to: func(i int) { p.setVTop(w, i) },
		}
	}
	rows := len(p.wrapped)
	if p.editing {
		rows = len(p.doc.lines)
	} else if p.note != "" {
		rows++
	}
	return scrolled{rows: rows, top: &p.at, at: a.code}
}

// cells is the column of the bar of s.
func (p *Card) cells(s scrolled, held int) []string {
	return ui.ScrollCells(&s, s.at.H, p.bar.Held() && p.barOf == held)
}

// grab takes the bar under the mouse, if there is one.
func (p *Card) grab(a peekAreas, m tea.Mouse) bool {
	for i, s := range p.bars(a) {
		if s.top != nil && p.bar.Grab(&s, s.at, m) {
			p.barOf = i
			return true
		}
	}
	return false
}

// pull follows the mouse with the bar held.
func (p *Card) pull(a peekAreas, m tea.Mouse) {
	if s := p.bars(a)[p.barOf]; s.top != nil {
		p.bar.Drag(&s, s.at, m)
	}
}

// onBar reports whether the cell at x, y is on a bar that can be taken.
func (p *Card) onBar(a peekAreas, x, y int) bool {
	for _, s := range p.bars(a) {
		if s.top != nil && s.Behind() > 0 && p.bar.Column(s.at).Has(x, y) {
			return true
		}
	}
	return false
}
