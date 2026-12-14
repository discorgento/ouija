// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"strconv"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// The file is selected and copied from as in the editors people know: drag,
// shift+click, a double click for a word, ctrl+a for all, and ctrl+c.

// tabWidth is the cells a tab takes on screen.
const tabWidth = 4

// spot is a place in the file shown: a line, from 0, and a cell of it, with its
// tabs as they are printed.
type spot struct{ line, x int }

// selection is what is selected of the file shown.
type selection struct {
	from, to spot // where the button went down, and where the mouse is
	held     bool // the button is down on the file
	moved    bool // it is a drag, not a click
	marked   int  // the line marked before the button went down
	when     time.Time
}

// span is what is selected, its start first; ok is false with nothing.
func (s *selection) span() (from, to spot, ok bool) {
	from, to = s.from, s.to
	if to.line < from.line || to.line == from.line && to.x < from.x {
		from, to = to, from
	}
	return from, to, s.moved
}

// tabbed is the cells from a up to b of a line as printed, with its tabs back.
func tabbed(line string, a, b int) string {
	var out strings.Builder
	x := 0
	for _, r := range line {
		w := ansi.StringWidth(string(r))
		if r == '\t' {
			w = tabWidth
		}
		if x+w > a && x < b {
			out.WriteRune(r)
		}
		x += w
	}
	return out.String()
}

// selected is the text selected, or "".
func (v *viewer) selected() string {
	from, to, ok := v.pick.span()
	if !ok {
		return ""
	}
	var lines []string
	for n := from.line; n <= to.line && n < len(v.raw); n++ {
		a, b := 0, 1<<30
		if n == from.line {
			a = from.x
		}
		if n == to.line {
			b = to.x + 1
		}
		lines = append(lines, tabbed(v.raw[n], a, b))
	}
	return strings.Join(lines, "\n")
}

// starts is the cell of its line where each row begins: wrapping may drop the
// blank it breaks at.
func (v *viewer) starts() []int {
	if v.cellsAt != nil {
		return v.cellsAt
	}
	out := make([]int, len(v.wrapped))
	line, rest, used := 0, "", 0
	for i, r := range v.wrapped {
		if r.line != line {
			line, rest, used = r.line, ansi.Strip(v.lines[r.line-1]), 0
		}
		text := ansi.Strip(r.text)
		if at := strings.Index(rest, text); at > 0 {
			used += ansi.StringWidth(rest[:at])
			rest = rest[at:]
		}
		out[i] = used
		used += ansi.StringWidth(text)
		rest = strings.TrimPrefix(rest, text)
	}
	v.cellsAt = out
	return out
}

// under is the spot of the file at the cell x, y of the screen.
func (p *Card) under(a peekAreas, x, y int) (spot, bool) {
	row := p.at + y - a.code.Y
	if len(p.wrapped) == 0 || row < 0 || row >= len(p.wrapped) {
		return spot{}, false
	}
	r := p.wrapped[row]
	gutter := max(len(strconv.Itoa(len(p.lines))), 2) + 4
	in := max(min(x-a.code.X-gutter, ansi.StringWidth(r.text)-1), 0)
	return spot{r.line - 1, p.starts()[row] + in}, true
}

const doubleClick = 400 * time.Millisecond

// press takes the left button going down on the file being read. On the number
// of a line, it marks it; on its text, the editor starts there, to type at
// once. A file that cannot be edited is only selected from.
func (p *Card) press(m tea.Mouse) {
	a := p.areas()
	if m.X < a.code.X+p.gutter() {
		p.markLine(m.Y - a.code.Y)
		return
	}
	at, ok := p.under(a, m.X, m.Y)
	if ok && p.typeAt(a, at, m) {
		return
	}
	if ok && m.Mod&tea.ModShift != 0 {
		p.pick.to, p.pick.moved, p.mark = at, true, 0
		return
	}
	if ok && at == p.pick.from && time.Since(p.pick.when) < doubleClick {
		if from, to, found := wordAt(ansi.Strip(p.lines[at.line]), at.x); found {
			p.pick = selection{from: spot{at.line, from}, to: spot{at.line, to}, moved: true}
			p.mark = 0
			return
		}
	}
	p.pick = selection{from: at, to: at, held: ok, marked: p.mark, when: time.Now()}
	p.markLine(m.Y - a.code.Y)
}

// wordAt is the first and last cells of the word at the cell x of a line.
func wordAt(line string, x int) (from, to int, ok bool) {
	in := func(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }
	cell, start, found := 0, -1, false
	for _, r := range line {
		w := ansi.StringWidth(string(r))
		switch {
		case !in(r) && found:
			return start, cell - 1, true
		case !in(r):
			start = -1
		default:
			if start < 0 {
				start = cell
			}
			found = found || x >= cell && x < cell+w
		}
		cell += w
	}
	return start, cell - 1, found
}

// selectAll selects the whole file shown.
func (p *Card) selectAll() {
	if n := len(p.lines); n > 0 {
		last := max(ansi.StringWidth(p.lines[n-1])-1, 0)
		p.pick = selection{to: spot{n - 1, last}, moved: true}
		p.mark = 0
	}
}

// drag takes the selection with the mouse, scrolling past the edges.
func (p *Card) drag(m tea.Mouse) {
	a := p.areas()
	switch {
	case m.Y < a.code.Y:
		p.at = max(p.at-1, 0)
		m.Y = a.code.Y
	case m.Y >= a.code.Y+a.code.H:
		p.at = max(min(p.at+1, len(p.wrapped)-a.code.H), 0)
		m.Y = a.code.Y + a.code.H - 1
	}
	at, ok := p.under(a, m.X, min(m.Y, a.code.Y+len(p.wrapped)-p.at-1))
	if !ok || at == p.pick.to {
		return
	}
	if !p.pick.moved {
		p.pick.moved, p.mark = true, p.pick.marked // a drag marks no line
	}
	p.pick.to = at
}

// copyOut copies what is selected, or else the line marked, or the whole file.
func (p *Card) copyOut() tea.Cmd {
	if len(p.raw) == 0 {
		return nil
	}
	text := p.selected()
	if shown := p.previewSelected(); text == "" && p.showsPreview() {
		text = shown
	}
	switch {
	case text != "":
	case p.mark > 0 && p.mark <= len(p.raw):
		text = p.raw[p.mark-1]
	default:
		text = strings.Join(p.raw, "\n")
	}
	return p.host.Copy(text)
}

// highlight marks what is selected on a row that starts at a cell of its line.
func (v *viewer) highlight(row, line, start int) string {
	text := v.wrapped[row].text
	if v.wrapped[row].first {
		text = guided(text)
	}
	from, to, ok := v.pick.span()
	if !ok || line < from.line || line > to.line {
		return text
	}
	width := ansi.StringWidth(text)
	a, b := 0, width
	if line == from.line {
		a = max(from.x-start, 0)
	}
	if line == to.line {
		b = min(to.x+1-start, width)
	}
	if a >= b {
		return text
	}
	return ansi.Truncate(text, a, "") + ansi.ResetStyle +
		ui.Ink(theme.Bright, theme.Purple).Render(ansi.Strip(ansi.Cut(text, a, b))) +
		ansi.TruncateLeft(text, b, "")
}
