// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import "math"

// syncState is where the two columns of the split were when last drawn. Only a
// difference from it is something the user did, so what the sync itself moves is
// taken as the new place and never moves the other column back.
type syncState struct {
	set  bool
	doc  *previewDoc
	left float64 // the line of the text at the top, with the fraction of its rows over it
	view int     // the row of the preview at the top
}

// record takes where the two columns are as the place they are aligned at.
func (s *syncState) record(p *Card) {
	if !p.editing || p.pv.doc == nil {
		*s = syncState{}
		return
	}
	*s = syncState{set: true, doc: p.pv.doc, left: p.sourceAnchor(), view: p.pv.top}
}

// align brings the column that the user did not move to the place of the one
// that they did. The text goes first where both moved, as it is what is typed in.
func (p *Card) align(a peekAreas) {
	if !p.editing || p.pv.doc == nil {
		p.sy = syncState{}
		return
	}
	if p.wrapping() {
		p.settleTop(p.layout(), a.code.H)
	} else {
		p.settleUnwrapped(a.code.H)
	}
	p.pv.top = p.previewClamped(a.view.H) // the wheel and End go past it, and the text must not follow
	switch {
	case !p.sy.set: // the first look: each stays where it was put
	case p.pv.doc != p.sy.doc || p.sourceAnchor() != p.sy.left:
		p.followSource()
	case p.pv.top != p.sy.view:
		p.followPreview()
	}
}

// sourceAnchor is the line of the text at the top, and how far through its rows
// the top is: the place of the text that does not depend on how it breaks.
func (p *Card) sourceAnchor() float64 {
	if !p.wrapping() {
		return float64(p.at)
	}
	w := p.layout()
	line := max(min(p.at, len(w.rows)-1), 0)
	return float64(line) + float64(max(min(p.skip, len(w.rows[line])-1), 0))/float64(len(w.rows[line]))
}

// followSource puts the preview at the place of the text.
func (p *Card) followSource() {
	d, height := p.pv.doc, p.areas().view.H
	p.pv.top = int(math.Round(d.rowOf(p.sourceAnchor())))
	p.pv.top = p.previewClamped(height)
}

// followPreview puts the text at the place of the preview.
func (p *Card) followPreview() {
	where := max(p.pv.doc.lineOf(float64(p.pv.top)), 0)
	if !p.wrapping() {
		p.at = min(int(where), len(p.doc.lines)-1)
		return
	}
	w := p.layout()
	line := min(int(where), len(w.rows)-1)
	rows := len(w.of(line))
	p.at, p.skip = line, min(int(math.Round((where-float64(line))*float64(rows))), rows-1)
}
