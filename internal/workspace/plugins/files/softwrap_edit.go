// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// settleTop brings the first row in sight where it goes: the cursor in sight when
// it was just moved, and no further than the last row.
func (p *Card) settleTop(w *wrapIndex, height int) {
	top := p.vtop(w)
	if p.follow {
		line, row := p.cursorRow()
		i := w.index(line, row)
		top = max(min(top, i), i-height+1)
		p.follow = false
	}
	p.setVTop(w, max(min(top, w.total()-1), 0))
}

// drawWrapped draws the text being edited with its lines broken in rows, scrolled
// to keep the cursor in sight.
func (p *Card) drawWrapped(at ui.Rect) (lines []string) {
	d := p.doc
	w := p.layout()
	p.left = 0
	p.settleTop(w, at.H)
	line, first := w.at(p.vtop(w))
	from, to, selected := d.span()
	for len(lines) < at.H {
		if line >= len(d.lines) {
			lines = append(lines, ui.Line("", at.W, nil))
			continue
		}
		rows, runes := w.of(line), d.lines[line]
		text := spread(string(runes))
		if line < len(p.colored) && ansi.Strip(p.colored[line]) == text {
			text = p.colored[line]
		}
		start, end := 0, 0
		if selected && line >= from.line && line <= to.line {
			end = ansi.StringWidth(ansi.Strip(text))
			if line == from.line {
				start = cells(runes[:from.col])
			}
			if line == to.line {
				end = cells(runes[:to.col])
			}
		}
		for k := first; k < len(rows) && len(lines) < at.H; k++ {
			r := rows[k]
			a, b := cells(runes[:r.start]), cells(runes[:r.end])
			seg := p.light(ansi.Cut(text, a, b), runes, line, r.start, r.end)
			lo, hi := max(start, a)-a, min(end, b)-a
			last := k == len(rows)-1
			newline := selected && line >= from.line && line < to.line && last
			switch {
			case lo < hi:
				mark := ansi.Strip(ansi.Cut(seg, lo, hi))
				if newline && hi == b-a { // the line break shows as one more cell
					mark += " "
				}
				seg = ansi.Truncate(seg, lo, "") + ansi.ResetStyle +
					ui.Ink(theme.Bright, theme.Purple).Render(mark) + ansi.TruncateLeft(seg, hi, "")
			case newline:
				seg = seg + ansi.ResetStyle + ui.Ink(theme.Bright, theme.Purple).Render(" ")
			}
			lines = append(lines, ui.Line(p.wrappedGutter(line, k)+
				strings.Repeat(" ", r.indent)+seg+ansi.ResetStyle, at.W, nil))
		}
		line, first = line+1, 0
	}
	return lines
}

// wrappedGutter is the margin of a row: the number only on the first of a line.
func (p *Card) wrappedGutter(line, row int) string {
	digits, rule := p.gutter()-4, ui.Paint(ui.Border).Render(" │ ")
	number := strings.Repeat(" ", digits)
	if row == 0 {
		ink := ui.Paint(theme.Muted)
		if line == p.doc.cur.line {
			ink = ui.Paint(theme.Bright).Bold(true)
		}
		number = ink.Render(fmt.Sprintf("%*d", digits, line+1))
	}
	return p.doc.bar(line) + number + rule
}

// wrappedCursor is the cursor on the screen, if its row is in sight.
func (p *Card) wrappedCursor() (x, y int, ok bool) {
	a, d := p.areas(), p.doc
	w := p.layout()
	line, row := p.cursorRow()
	r := w.of(line)[row]
	y = w.index(line, row) - p.vtop(w)
	col := r.indent + cells(d.lines[line][r.start:d.cur.col])
	if y < 0 || y >= a.code.H || col+p.gutter() >= a.code.W {
		return 0, 0, false
	}
	return a.code.X + p.gutter() + col, a.code.Y + y, true
}

// cursorRowAt is cursorRow for a cursor that may be at the end of its row.
func (p *Card) cursorRowAt(upstream bool) (line, row int) {
	was := p.atEnd
	p.atEnd = upstream
	defer func() { p.atEnd = was }()
	return p.cursorRow()
}

// wrappedVertical moves the cursor by rows, keeping the cell it is at in its row.
func (p *Card) wrappedVertical(by int, extend bool) {
	d, w := p.doc, p.layout()
	line, row := p.cursorRow()
	rows := w.of(line)
	if p.wantX < 0 {
		r := rows[row]
		p.wantX = r.indent + cells(d.lines[line][r.start:d.cur.col])
	}
	p.atEnd = false
	i := w.index(line, row) + by
	switch {
	case i < 0:
		d.move(pos{}, extend)
		return
	case i >= w.total():
		d.move(d.end(), extend)
		return
	}
	line, row = w.at(i)
	rows = w.of(line)
	r := rows[row]
	col := r.start + runeAt(d.lines[line][r.start:r.end], max(p.wantX-r.indent, 0))
	if row < len(rows)-1 && col >= r.end { // past the end of a row that goes on: it ends the row
		col, p.atEnd = r.end, true
	}
	d.move(pos{line, col}, extend)
}

// wrappedHome goes to the start of the row, and from there to what Home does in a
// line; it reports whether it moved.
func (p *Card) wrappedHome(upstream, extend bool) bool {
	d := p.doc
	line, row := p.cursorRowAt(upstream)
	if start := p.layout().of(line)[row].start; row > 0 && d.cur.col != start {
		d.move(pos{line, start}, extend)
		return true
	}
	return false
}

// wrappedEnd goes to the end of the row, and from there to the end of the line;
// it reports whether it moved.
func (p *Card) wrappedEnd(upstream, extend bool) bool {
	d := p.doc
	line, row := p.cursorRowAt(upstream)
	rows := p.layout().of(line)
	if end := rows[row].end; row < len(rows)-1 && !(d.cur.col == end && upstream) {
		d.move(pos{line, end}, extend)
		p.atEnd = true
		return true
	}
	return false
}

// wrappedSpot is the place of the text at the cell x, y of the screen; a cell
// past the end of a row that goes on is the end of that row.
func (p *Card) wrappedSpot(a peekAreas, x, y int) pos {
	w := p.layout()
	line, row := w.at(p.vtop(w) + y - a.code.Y)
	rows := w.of(line)
	r, runes := rows[row], p.doc.lines[line]
	col := r.start + runeAt(runes[r.start:r.end], max(x-a.code.X-p.gutter()-r.indent, 0))
	p.atEnd = row < len(rows)-1 && col >= r.end
	return pos{line, min(col, r.end)}
}
