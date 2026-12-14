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
