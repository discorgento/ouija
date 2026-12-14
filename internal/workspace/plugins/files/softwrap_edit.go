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

// drawWrapped draws the text being edited with its lines broken in rows, scrolled
// to keep the cursor in sight.
func (p *Card) drawWrapped(at ui.Rect) (lines []string) {
	d := p.doc
	w := p.layout()
	p.left = 0
	top := p.vtop(w)
	if p.follow {
		line, row := p.cursorRow()
		i := w.index(line, row)
		top = max(min(top, i), i-at.H+1)
		p.follow = false
	}
	p.setVTop(w, max(min(top, w.total()-1), 0))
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
