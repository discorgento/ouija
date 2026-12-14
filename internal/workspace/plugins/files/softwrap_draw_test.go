// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/workspace/ui"
)

// sized is a room of a width, to have lines break.
type sized struct {
	room
	w int
}

func (s sized) Area() ui.Rect { return ui.Rect{W: s.w, H: 30} }

// editingAs is editingFile for a file of that name, in a card that is width
// cells wide: the text of its rows is 30 wide at 40.
func editingAs(t *testing.T, name, content string, width int) *Card {
	t.Helper()
	c, dir := open(t)
	c.host = sized{room{dir}, width}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	c.listFolder(dir)
	for i, r := range c.items {
		if r.path == path {
			c.markRow(i, 1)
		}
	}
	c.Update(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
	if !c.editing {
		t.Fatalf("not editing: %q", c.said)
	}
	return c
}

func editingMarkdown(t *testing.T, content string) *Card { return editingAs(t, "a.md", content, 40) }

// strip is what a row says, without its colors.
func strip(rows []string) (out []string) {
	for _, row := range rows {
		out = append(out, ansi.Strip(row))
	}
	return out
}

// painted is the text of a row that is drawn on a background, which in the
// editor is only the selection.
func painted(row string) string {
	var (
		out   strings.Builder
		on    bool
		state byte
		parse = ansi.NewParser()
	)
	for len(row) > 0 {
		seq, _, n, next := ansi.DecodeSequence(row, state, parse)
		state, row = next, row[n:]
		switch {
		case strings.HasPrefix(seq, "\x1b[") && strings.HasSuffix(seq, "m"):
			params := seq[2 : len(seq)-1]
			if params == "" || params == "0" {
				on = false
			} else if strings.Contains(";"+params+";", ";48;") {
				on = true
			}
		case seq != "" && seq[0] != 0x1b && on:
			out.WriteString(seq)
		}
	}
	return out.String()
}

const prose = "palavra palavra palavra palavra palavra palavra palavra palavra palavra palavra palavra palavra"

// A line of a Markdown file breaks in the rows the text has, and only the first
// has its number.
func TestWrappedMarkdownDraws(t *testing.T) {
	c := editingMarkdown(t, "# Title\n"+prose+"\nlast\n")
	at := c.areas().code
	rows := c.drawEditor(at)
	plain := strip(rows)
	if !strings.HasPrefix(plain[0], "  1 │ # Title") || !strings.HasPrefix(plain[1], "  2 │ palavra") {
		t.Fatalf("%q", plain)
	}
	last := -1
	for i, row := range plain {
		if strings.HasPrefix(row, "  3 │ last") {
			last = i
		}
		if got := ansi.StringWidth(rows[i]); got != at.W {
			t.Errorf("row %d is %d cells, not %d", i, got, at.W)
		}
	}
	if last < 4 {
		t.Fatalf("the long line took %d rows: %q", last-1, plain)
	}
	var pieces []string
	for _, row := range plain[1:last] {
		if strings.HasPrefix(row[:4], "  2 ") != (len(pieces) == 0) {
			t.Fatalf("number on the wrong row: %q", row)
		}
		if len(pieces) > 0 && !strings.HasPrefix(row, "    │ ") {
			t.Fatalf("a continuation with a number: %q", row)
		}
		pieces = append(pieces, strings.SplitN(row, "│ ", 2)[1])
	}
	if got, want := strings.Fields(strings.Join(pieces, " ")), strings.Fields(prose); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("text lost: %q", got)
	}
}

// A file that is not Markdown keeps its lines whole and scrolls sideways.
func TestCodeStillScrollsSideways(t *testing.T) {
	for _, name := range []string{"a.txt", "a.go", "a.mdx"} {
		c := editingAs(t, name, prose+"\nnext\n", 40)
		plain := strip(c.drawEditor(c.areas().code))
		if !strings.HasPrefix(plain[1], "  2 │ next") {
			t.Fatalf("%s wrapped: %q", name, plain[:3])
		}
	}
}

// The selection is painted in each row only where it is.
func TestWrappedSelectionPaintsItsPart(t *testing.T) {
	c := editingMarkdown(t, "aaaa bbbb cccc dddd eeee ffff gggg hhhh iiii jjjj kkkk llll\n")
	c.layout()
	line := c.doc.lines[0]
	c.doc.move(pos{0, 3}, false)
	c.doc.move(pos{0, 23}, true)
	rows := c.drawEditor(c.areas().code)
	w := c.layout()
	for k, r := range w.of(0) {
		from, to := max(3, r.start), min(23, r.end)
		want := ""
		if from < to {
			want = string(line[from:to])
		}
		if got := painted(rows[k]); got != want {
			t.Errorf("row %d (%d-%d) painted %q, want %q", k, r.start, r.end, got, want)
		}
	}
}

// The bar of the file counts the rows, not the lines.
func TestWrappedScrollbarCountsRows(t *testing.T) {
	c := editingMarkdown(t, strings.Repeat(prose+"\n", 10))
	s := c.bars(c.areas())[1]
	if want := c.layout().total(); s.rows != want || want <= 10 {
		t.Fatalf("%d rows in the bar, %d in the text of 10 lines", s.rows, want)
	}
}

// A list item has its rows hung under its text.
func TestWrappedItemIsHung(t *testing.T) {
	c := editingMarkdown(t, "- "+prose+"\n")
	plain := strip(c.drawEditor(c.areas().code))
	if !strings.HasPrefix(plain[0], "  1 │ - palavra") || !strings.HasPrefix(plain[1], "    │   palavra") {
		t.Fatalf("%q", plain[:3])
	}
}

// What is in sight follows the cursor, in rows, and the cursor is where the
// text is.
func TestWrappedFollowsTheCursor(t *testing.T) {
	c := editingMarkdown(t, strings.Repeat(prose+"\n", 30))
	c.drawEditor(c.areas().code)
	c.doc.move(pos{29, 40}, false)
	c.follow = true
	rows := c.drawEditor(c.areas().code)
	x, y, ok := c.Cursor()
	if !ok {
		t.Fatalf("no cursor: at %d skip %d", c.at, c.skip)
	}
	a := c.areas().code
	r := strip(rows)[y-a.Y]
	if !strings.HasPrefix(r, "    │ ") && !strings.HasPrefix(r, " 30 │ ") {
		t.Fatalf("the cursor is on %q", r)
	}
	line := c.doc.lines[29]
	row := c.layout().of(29)[rowIn(c.layout().of(29), 40, false)]
	if want := a.X + c.gutter() + cells(line[row.start:40]); x != want {
		t.Fatalf("cursor at %d, want %d", x, want)
	}
}

// Scrolling goes by rows, and keeps the place when the text above changes.
func TestWrappedScrollsByRows(t *testing.T) {
	c := editingMarkdown(t, strings.Repeat(prose+"\n", 10))
	w := c.layout()
	c.scrollRows(5)
	line, row := w.at(5)
	if c.at != line || c.skip != row || row == 0 {
		t.Fatalf("at %d skip %d, want %d %d", c.at, c.skip, line, row)
	}
	c.scrollRows(-99)
	if c.at != 0 || c.skip != 0 {
		t.Fatalf("at %d skip %d", c.at, c.skip)
	}
	c.scrollRows(9999)
	if c.vtop(w) != w.total()-1 {
		t.Fatalf("top %d of %d", c.vtop(w), w.total())
	}
}

// at puts the cursor at a place, in a text that has been drawn.
func at(c *Card, line, col int) {
	c.layout()
	c.doc.move(pos{line, col}, false)
	c.atEnd, c.wantX = false, -1
}

const (
	words = "aaaa bbbb cccc dddd eeee ffff gggg hhhh iiii jjjj kkkk llll mmmm nnnn" // rows of 30: 25-26 letters
)

// Down goes to the next row of the same line, to the same cell of it.
func TestDownMovesByWrappedRow(t *testing.T) {
	c := editingMarkdown(t, words+"\nshort\n")
	w := c.layout()
	rows := w.of(0)
	if len(rows) < 3 {
		t.Fatalf("%d rows", len(rows))
	}
	at(c, 0, 7)
	c.editKey(keys1("down"))
	if got, want := c.doc.cur, (pos{0, rows[1].start + 7}); got != want {
		t.Fatalf("at %v, want %v", got, want)
	}
	c.editKey(keys1("up"))
	if c.doc.cur != (pos{0, 7}) {
		t.Fatalf("up went to %v", c.doc.cur)
	}
	for range len(rows) - 1 {
		c.editKey(keys1("down"))
	}
	c.editKey(keys1("down"))
	if c.doc.cur.line != 1 {
		t.Fatalf("down off the last row went to %v", c.doc.cur)
	}
}

// A short row between long ones does not lose the cell that was wanted.
func TestDownKeepsTheColumnPastAShortRow(t *testing.T) {
	c := editingMarkdown(t, "0123456789012345678901234567\nab\n0123456789012345678901234567\n")
	at(c, 0, 20)
	c.editKey(keys1("down"))
	if c.doc.cur != (pos{1, 2}) {
		t.Fatalf("on the short line: %v", c.doc.cur)
	}
	c.editKey(keys1("down"))
	if c.doc.cur != (pos{2, 20}) {
		t.Fatalf("after it: %v", c.doc.cur)
	}
}

// Home goes to the start of the row, then to that of the line; End to the end of
// the row, then of the line.
func TestHomeAndEndOnAWrappedRow(t *testing.T) {
	c := editingMarkdown(t, words+"\n")
	rows := c.layout().of(0)
	at(c, 0, rows[1].start+5)
	c.editKey(keys1("home"))
	if c.doc.cur.col != rows[1].start {
		t.Fatalf("home: %v", c.doc.cur)
	}
	c.editKey(keys1("home"))
	if c.doc.cur.col != 0 {
		t.Fatalf("home again: %v", c.doc.cur)
	}
	at(c, 0, 3)
	c.editKey(keys1("end"))
	if c.doc.cur.col != rows[0].end || !c.atEnd {
		t.Fatalf("end: %v, at the end of the row %v", c.doc.cur, c.atEnd)
	}
	if line, row := c.cursorRow(); line != 0 || row != 0 {
		t.Fatalf("the cursor is shown on row %d", row)
	}
	c.editKey(keys1("end"))
	if c.doc.cur.col != len(c.doc.lines[0]) {
		t.Fatalf("end again: %v", c.doc.cur)
	}
}

// Page down moves by the rows in sight.
func TestPageDownByWrappedRows(t *testing.T) {
	c := editingMarkdown(t, strings.Repeat(prose+"\n", 12))
	w := c.layout()
	c.drawEditor(c.areas().code)
	c.editKey(keys1("pgdown"))
	line, row := c.cursorRow()
	if got, want := w.index(line, row), c.areas().code.H-1; got != want {
		t.Fatalf("row %d, want %d", got, want)
	}
}

// A file that is not Markdown keeps moving by lines, however long.
func TestCodeKeepsLogicalMoves(t *testing.T) {
	c := editingAs(t, "a.txt", words+"\nnext\n", 40)
	c.editKey(keys1("down"))
	if c.doc.cur.line != 1 {
		t.Fatalf("%v", c.doc.cur)
	}
	c.editKey(keys1("end"))
	c.editKey(keys1("up"))
	c.editKey(keys1("end"))
	if c.doc.cur.col != len(c.doc.lines[0]) {
		t.Fatalf("%v", c.doc.cur)
	}
}

// Moving along a line of five thousand letters stays inside it, row by row.
func TestWrappedMovesOnALongLine(t *testing.T) {
	c := editingMarkdown(t, strings.Repeat("x", 5000)+"\n")
	w := c.layout()
	for range w.total() - 1 {
		c.editKey(keys1("down"))
	}
	if line, row := c.cursorRow(); line != 0 || row != w.total()-1 {
		t.Fatalf("on %d, %d", line, row)
	}
	c.editKey(keys1("down"))
	if c.doc.cur != c.doc.end() {
		t.Fatalf("%v", c.doc.cur)
	}
}

func keys1(key string) tea.KeyPressMsg {
	switch key {
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "home":
		return tea.KeyPressMsg{Code: tea.KeyHome}
	case "end":
		return tea.KeyPressMsg{Code: tea.KeyEnd}
	case "pgdown":
		return tea.KeyPressMsg{Code: tea.KeyPgDown}
	}
	return tea.KeyPressMsg{}
}
