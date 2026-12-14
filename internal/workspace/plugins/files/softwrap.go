// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"slices"
	"sort"
	"unicode"
)

// A Markdown file is prose, and prose is read and edited where it wraps: the
// editor breaks the lines of a .md file to the width it has, the way people's
// editors do, and keeps them whole in the text.

// vrow is a row of a line on the screen: the letters start to end of it, and the
// cells the row is hung by.
type vrow struct{ start, end, indent int }

// wrapOne lays a line out; a variable so a test can count what is laid out.
var wrapOne = wrapLine

// wrapLine breaks a line into rows of at most width cells. A row ends after the
// last space that fits in it, or, with none, where the next letter would not fit
// (a word longer than a row). The rows after the first are hung under the text
// of a list item, by at most half the width, so that in a narrow column the text
// does not run out.
func wrapLine(line []rune, width int) []vrow {
	width = max(width, 1)
	hang := min(hangOf(line), width/2)
	var rows []vrow
	start, indent := 0, 0
	for {
		room := max(width-indent, 1)
		end, used, lastSpace := start, 0, -1
		for end < len(line) {
			w := cellsOf(line[end])
			if used+w > room && end > start { // a row has at least one letter
				break
			}
			used += w
			end++
			if line[end-1] == ' ' {
				lastSpace = end
			}
		}
		if end < len(line) && lastSpace > start {
			end = lastSpace
		}
		rows = append(rows, vrow{start, end, indent})
		if end >= len(line) {
			return rows
		}
		start, indent = end, hang
	}
}

// hangOf is how far the rows after the first of a line are to be hung: the
// blanks it starts with, and the mark of a list item or of a task.
func hangOf(line []rune) int {
	blanks := len(indent(line))
	hang, rest := cells(line[:blanks]), line[blanks:]
	switch {
	case len(rest) >= 2 && (rest[0] == '-' || rest[0] == '*' || rest[0] == '+') && rest[1] == ' ':
		hang, rest = hang+2, rest[2:]
	default:
		digits := 0
		for digits < len(rest) && digits < 9 && unicode.IsDigit(rest[digits]) {
			digits++
		}
		if digits == 0 || len(rest) < digits+2 || rest[digits] != '.' && rest[digits] != ')' || rest[digits+1] != ' ' {
			return hang
		}
		hang, rest = hang+digits+2, rest[digits+2:]
	}
	if len(rest) >= 4 && rest[0] == '[' && (rest[1] == ' ' || rest[1] == 'x' || rest[1] == 'X') && rest[2] == ']' && rest[3] == ' ' {
		hang += 4
	}
	return hang
}

// lineKey tells a line apart from another: lines are replaced, never changed
// where they are, so the address of the first letter and the length are enough.
type lineKey struct {
	first *rune
	n     int
}

func keyOf(line []rune) lineKey {
	if len(line) == 0 {
		return lineKey{}
	}
	return lineKey{&line[0], len(line)}
}

// wrapIndex holds how every line of a text is broken for a width, and where each
// begins when the rows are counted from the top.
type wrapIndex struct {
	width  int
	rows   [][]vrow
	keys   []lineKey
	starts []int // the row each line begins at, and at the end the total
}

var oneRow = []vrow{{}}

// update lays out again only the lines that are not as they were: those between
// the lines at the start and at the end of the text that did not change. A line
// is laid out again when it is a new one, and all of them when the width is.
func (w *wrapIndex) update(lines [][]rune, width int) {
	width = max(width, 1)
	if width != w.width {
		w.width, w.rows, w.keys = width, nil, nil
	}
	n, old := len(lines), len(w.keys)
	head := 0
	for head < n && head < old && w.keys[head] == keyOf(lines[head]) {
		head++
	}
	tail := 0
	for tail < n-head && tail < old-head && w.keys[old-1-tail] == keyOf(lines[n-1-tail]) {
		tail++
	}
	if head+tail != n || head+tail != old {
		w.rows = slices.Replace(w.rows, head, old-tail, make([][]vrow, n-head-tail)...)
		w.keys = slices.Replace(w.keys, head, old-tail, make([]lineKey, n-head-tail)...)
		for i := head; i < n-tail; i++ {
			w.keys[i] = keyOf(lines[i])
			w.rows[i] = oneRow
			if len(lines[i]) > 0 {
				w.rows[i] = wrapOne(lines[i], width)
			}
		}
		w.count()
	}
	if len(w.starts) != n+1 {
		w.count()
	}
}

// count adds up the rows.
func (w *wrapIndex) count() {
	w.starts = slices.Grow(w.starts[:0], len(w.rows)+1)
	total := 0
	for _, rows := range w.rows {
		w.starts = append(w.starts, total)
		total += len(rows)
	}
	w.starts = append(w.starts, total)
}

// total is how many rows the text takes.
func (w *wrapIndex) total() int { return w.starts[len(w.starts)-1] }

// of is the rows of a line.
func (w *wrapIndex) of(line int) []vrow { return w.rows[line] }

// index is the place of a row of a line among all of them.
func (w *wrapIndex) index(line, row int) int { return w.starts[line] + row }

// at is the line and the row of it that are the place i, kept inside the text.
func (w *wrapIndex) at(i int) (line, row int) {
	i = max(min(i, w.total()-1), 0)
	line = sort.Search(len(w.rows), func(k int) bool { return w.starts[k+1] > i })
	return line, i - w.starts[line]
}

// wrapping reports whether the text being edited breaks its lines.
func (p *Card) wrapping() bool { return p.editing && isMarkdown(p.path) }

// wrapWidth is the cells a row of the text has.
func (p *Card) wrapWidth() int { return max(p.areas().code.W-p.gutter()-1, 1) }

// layout is how the text being edited breaks, up to date.
func (p *Card) layout() *wrapIndex {
	p.wraps.update(p.doc.lines, p.wrapWidth())
	return &p.wraps
}

// rowIn is the row of a line that holds a letter: one that ends where a row
// ends is at the start of the next, unless upstream, which is where the cursor
// is after End.
func rowIn(rows []vrow, col int, upstream bool) int {
	for k := range len(rows) - 1 {
		if col < rows[k].end || upstream && col == rows[k].end {
			return k
		}
	}
	return len(rows) - 1
}

// cursorRow is the line of the cursor and the row of it that holds it.
func (p *Card) cursorRow() (line, row int) {
	d := p.doc
	return d.cur.line, rowIn(p.layout().of(d.cur.line), d.cur.col, p.atEnd)
}

// vtop is the place, among all the rows, of the first one in sight.
func (p *Card) vtop(w *wrapIndex) int {
	line := max(min(p.at, len(w.rows)-1), 0)
	return w.index(line, max(min(p.skip, len(w.rows[line])-1), 0))
}

// setVTop puts the first row in sight at the place i.
func (p *Card) setVTop(w *wrapIndex, i int) { p.at, p.skip = w.at(i) }

// scrollRows scrolls the text by rows, up when by is less than zero.
func (p *Card) scrollRows(by int) {
	w := p.layout()
	p.setVTop(w, p.vtop(w)+by)
}

// scrollBy scrolls what is in sight by n rows, up when n is less than zero.
func (p *Card) scrollBy(n int) {
	if p.wrapping() {
		p.scrollRows(n)
		return
	}
	p.at = max(p.at+n, 0)
}
