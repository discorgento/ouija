// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"slices"
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"
)

// pos is a place in a text: a line, and the rune of it, both from 0.
type pos struct{ line, col int }

func (a pos) before(b pos) bool { return a.line < b.line || a.line == b.line && a.col < b.col }

// buffer is a text being edited, with what is selected of it: from anchor to
// cur, nothing while they are the same. A line is never changed in place, only
// replaced, so that what was kept to undo stays as it was.
type buffer struct {
	lines       [][]rune
	cur, anchor pos
	undos       []snapshot
	redos       []snapshot
	typing      bool // the last change was a letter typed: one undo takes the run
}

type snapshot struct {
	lines [][]rune
	cur   pos
	bytes int // of the lines the change replaced, which only this still holds
}

// Each change kept to undo holds the list of lines, and the lines it replaced:
// the bounds are on how many changes, on how many lines the lists add up to,
// and on the size of what was replaced.
const (
	maxUndos    = 200
	minUndos    = 20
	maxUndoRows = 1 << 20
	// A minified file is one line of up to maxRead runes, copied by every
	// change to it.
	maxUndoBytes = 64 << 20
)

func newBuffer(text string) buffer {
	var b buffer
	for _, line := range strings.Split(text, "\n") {
		b.lines = append(b.lines, []rune(line))
	}
	return b
}

func (b *buffer) String() string {
	var s strings.Builder
	for i, line := range b.lines {
		if i > 0 {
			s.WriteByte('\n')
		}
		s.WriteString(string(line))
	}
	return s.String()
}

// clamp is at brought inside the text.
func (b *buffer) clamp(at pos) pos {
	at.line = max(min(at.line, len(b.lines)-1), 0)
	at.col = max(min(at.col, len(b.lines[at.line])), 0)
	return at
}

// end is the place after the last rune.
func (b *buffer) end() pos { return pos{len(b.lines) - 1, len(b.lines[len(b.lines)-1])} }

// span is what is selected, its start first; ok is false with nothing.
func (b *buffer) span() (from, to pos, ok bool) {
	from, to = b.anchor, b.cur
	if to.before(from) {
		from, to = to, from
	}
	return from, to, from != to
}

// selected is the text selected, or "".
func (b *buffer) selected() string {
	from, to, ok := b.span()
	switch {
	case !ok:
		return ""
	case from.line == to.line:
		return string(b.lines[from.line][from.col:to.col])
	}
	parts := []string{string(b.lines[from.line][from.col:])}
	for _, line := range b.lines[from.line+1 : to.line] {
		parts = append(parts, string(line))
	}
	return strings.Join(append(parts, string(b.lines[to.line][:to.col])), "\n")
}

// move puts the cursor at a place, taking the selection there if extend.
func (b *buffer) move(to pos, extend bool) {
	b.cur, b.typing = b.clamp(to), false
	if !extend {
		b.anchor = b.cur
	}
}

func (b *buffer) keep() snapshot { return snapshot{lines: slices.Clone(b.lines), cur: b.cur} }

// splice puts s where the text from one place to another was, and the cursor
// after it.
func (b *buffer) splice(from, to pos, s string) {
	head, tail := b.lines[from.line][:from.col], b.lines[to.line][to.col:]
	var lines [][]rune
	for _, part := range strings.Split(s, "\n") {
		lines = append(lines, []rune(part))
	}
	lines[0] = append(slices.Clone(head), lines[0]...)
	last := len(lines) - 1
	after := pos{from.line + last, len(lines[last])}
	lines[last] = append(lines[last], tail...)
	b.lines = slices.Replace(b.lines, from.line, to.line+1, lines...)
	b.cur, b.anchor = after, after
}

// replaced is the size of the lines of was that now does not have: those
// between what the two start and end with alike.
func replaced(was, now [][]rune) (bytes int) {
	same := func(a, b []rune) bool { return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0]) }
	from, end := 0, 0
	for from < min(len(was), len(now)) && same(was[from], now[from]) {
		from++
	}
	for end < min(len(was), len(now))-from && same(was[len(was)-1-end], now[len(now)-1-end]) {
		end++
	}
	for _, line := range was[from : len(was)-end] {
		bytes += 4 * len(line)
	}
	return bytes
}

// remember keeps a change just made to be undone, within the bounds.
func (b *buffer) remember(s snapshot) {
	s.bytes = replaced(s.lines, b.lines)
	b.undos = append(b.undos, s)
	if most := max(min(maxUndos, maxUndoRows/len(b.lines)), minUndos); len(b.undos) > most {
		b.undos = slices.Delete(b.undos, 0, len(b.undos)-most)
	}
	bytes := 0
	for _, kept := range b.undos {
		bytes += kept.bytes
	}
	for len(b.undos) > minUndos && bytes > maxUndoBytes {
		bytes -= b.undos[0].bytes
		b.undos = slices.Delete(b.undos, 0, 1)
	}
}

// edit is a splice that can be undone.
func (b *buffer) edit(from, to pos, s string) {
	was := b.keep()
	b.redos, b.typing = nil, false
	b.splice(from, to, s)
	b.remember(was)
}

// insert puts s at the cursor, in place of what is selected.
func (b *buffer) insert(s string) {
	from, to, _ := b.span()
	b.edit(from, to, s)
}

// typed is insert for a letter: a word is undone at once.
func (b *buffer) typed(s string) {
	_, _, selected := b.span()
	if b.typing && !selected && strings.TrimSpace(s) != "" {
		b.splice(b.cur, b.cur, s)
		return
	}
	b.insert(s)
	b.typing = true
}

// erase takes out what is selected, or what is from the cursor to the place.
func (b *buffer) erase(to pos) {
	from, end, ok := b.span()
	if !ok {
		from, end = b.cur, b.clamp(to)
		if end.before(from) {
			from, end = end, from
		}
		if from == end {
			return
		}
	}
	b.edit(from, end, "")
}

func (b *buffer) undo() { b.travel(&b.undos, &b.redos) }
func (b *buffer) redo() { b.travel(&b.redos, &b.undos) }

func (b *buffer) travel(from, to *[]snapshot) {
	n := len(*from) - 1
	if n < 0 {
		return
	}
	s := (*from)[n]
	now := b.keep()
	now.bytes = replaced(now.lines, s.lines)
	*to = append(*to, now)
	*from = (*from)[:n]
	b.lines, b.typing = s.lines, false
	b.cur = b.clamp(s.cur)
	b.anchor = b.cur
}

// left and right are the places a rune before and after.
func (b *buffer) left(at pos) pos {
	switch {
	case at.col > 0:
		at.col--
	case at.line > 0:
		at = pos{at.line - 1, len(b.lines[at.line-1])}
	}
	return at
}

func (b *buffer) right(at pos) pos {
	switch {
	case at.col < len(b.lines[at.line]):
		at.col++
	case at.line < len(b.lines)-1:
		at = pos{at.line + 1, 0}
	}
	return at
}

func inWord(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

// wordLeft and wordRight are the starts of the word before and the end of the
// one after.
func (b *buffer) wordLeft(at pos) pos {
	if at.col == 0 {
		return b.left(at)
	}
	line := b.lines[at.line]
	for at.col > 0 && !inWord(line[at.col-1]) {
		at.col--
	}
	for at.col > 0 && inWord(line[at.col-1]) {
		at.col--
	}
	return at
}

func (b *buffer) wordRight(at pos) pos {
	line := b.lines[at.line]
	if at.col == len(line) {
		return b.right(at)
	}
	for at.col < len(line) && !inWord(line[at.col]) {
		at.col++
	}
	for at.col < len(line) && inWord(line[at.col]) {
		at.col++
	}
	return at
}

// selectWord selects the word at a place.
func (b *buffer) selectWord(at pos) {
	at = b.clamp(at)
	line, from, to := b.lines[at.line], at.col, at.col
	for from > 0 && inWord(line[from-1]) {
		from--
	}
	for to < len(line) && inWord(line[to]) {
		to++
	}
	b.anchor, b.cur, b.typing = pos{at.line, from}, pos{at.line, to}, false
}

// indent is the blanks a line starts with.
func indent(line []rune) string {
	n := 0
	for n < len(line) && (line[n] == ' ' || line[n] == '\t') {
		n++
	}
	return string(line[:n])
}

// indentUnit is what one level of the text's indentation is made of.
func (b *buffer) indentUnit() string {
	spaces := 0
	for _, line := range b.lines[:min(len(b.lines), 500)] {
		switch s := indent(line); {
		case strings.HasPrefix(s, "\t"):
			return "\t"
		case len(s) >= 2 && len(s) < len(line) && (spaces == 0 || len(s) < spaces):
			spaces = len(s)
		}
	}
	if spaces == 0 {
		spaces = 4
	}
	return strings.Repeat(" ", min(spaces, 8))
}

// shift indents the lines selected, or takes a level out of them.
func (b *buffer) shift(out bool) {
	from, to, ok := b.span()
	if !ok {
		from, to = b.cur, b.cur
	}
	last := to.line
	if to.col == 0 && last > from.line {
		last--
	}
	unit, before, cur, anchor := b.indentUnit(), b.keep(), b.cur, b.anchor
	changed := false
	for i := from.line; i <= last; i++ {
		line, by := b.lines[i], 0
		if out {
			have := len(indent(line))
			by = -min(have, len(unit))
			if have > 0 && line[0] == '\t' {
				by = -1
			}
			b.lines[i] = line[-by:]
		} else if len(line) > 0 {
			by = len(unit)
			b.lines[i] = append([]rune(unit), line...)
		}
		changed = changed || by != 0
		if cur.line == i && cur.col > 0 {
			cur.col += by
		}
		if anchor.line == i && anchor.col > 0 {
			anchor.col += by
		}
	}
	if changed {
		b.remember(before)
		b.redos, b.typing = nil, false
		b.cur, b.anchor = b.clamp(cur), b.clamp(anchor)
	}
}

func cellsOf(r rune) int {
	switch {
	case r == '\t':
		return tabWidth
	case r < 0x80:
		return 1
	}
	return ansi.StringWidth(string(r))
}

// cells is the width of a piece of a line.
func cells(line []rune) (n int) {
	for _, r := range line {
		n += cellsOf(r)
	}
	return n
}

// runeAt is the rune of a line that is at the cell x of it.
func runeAt(line []rune, x int) int {
	for i, r := range line {
		if x -= cellsOf(r); x < 0 {
			return i
		}
	}
	return len(line)
}
