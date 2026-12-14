// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"slices"
	"strings"
	"testing"
)

// rowsOf is the rows of a line as the plain triples start, end, indent.
func rowsOf(s string, width int) (rows [][3]int) {
	for _, r := range wrapLine([]rune(s), width) {
		rows = append(rows, [3]int{r.start, r.end, r.indent})
	}
	return rows
}

// A line breaks after its last space that fits; a word longer than a row breaks
// where the row ends; and what follows is hung under the text of a list item.
func TestWrapLine(t *testing.T) {
	for _, tc := range []struct {
		name  string
		line  string
		width int
		want  [][3]int
	}{
		{"empty", "", 10, [][3]int{{0, 0, 0}}},
		{"short", "short", 10, [][3]int{{0, 5, 0}}},
		{"two words fill a row", "aaaa bbbb cccc", 10, [][3]int{{0, 10, 0}, {10, 14, 0}}},
		{"word longer than a row", "aaaaaaaaaaaaaaa", 10, [][3]int{{0, 10, 0}, {10, 15, 0}}},
		{"word that fills a row exactly", "aaaaaaaaaa bbb", 10, [][3]int{{0, 10, 0}, {10, 14, 0}}},
		{"space past the edge", "word ", 4, [][3]int{{0, 4, 0}, {4, 5, 0}}},
		{"wide letters are not cut", "漢漢漢漢漢漢", 5, [][3]int{{0, 2, 0}, {2, 4, 0}, {4, 6, 0}}},
		{"tab counts its cells", "a\tb", 10, [][3]int{{0, 3, 0}}},
		{"tab that does not fit goes down", "aaaaaaa\tb", 10, [][3]int{{0, 7, 0}, {7, 9, 0}}},
		{"bullet hangs by 2", "- item que e longo demais", 12, [][3]int{{0, 11, 0}, {11, 19, 2}, {19, 25, 2}}},
		{"number hangs by 3", "1. item que e longo demais", 12, [][3]int{{0, 12, 0}, {12, 20, 3}, {20, 26, 3}}},
		{"task hangs by 6", "- [ ] tarefa que e longa demais", 14, [][3]int{{0, 13, 0}, {13, 19, 6}, {19, 25, 6}, {25, 31, 6}}},
		{"hang is at most half the row", "        - fundo", 10, [][3]int{{0, 10, 0}, {10, 15, 5}}},
		{"one cell wide", "ab", 1, [][3]int{{0, 1, 0}, {1, 2, 0}}},
		{"no width at all is one cell", "ab", 0, [][3]int{{0, 1, 0}, {1, 2, 0}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := rowsOf(tc.line, tc.width); !slices.Equal(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// A long line without a space, such as an address, breaks into as many rows as
// it takes and no more.
func TestWrapLineOfFiveThousandLetters(t *testing.T) {
	rows := wrapLine([]rune(strings.Repeat("x", 5000)), 80)
	if len(rows) != 63 {
		t.Fatalf("%d rows", len(rows))
	}
}

// The rows are the whole line, one after the other, and none is wider than the
// width but for the first letter of a row that is wider alone.
func TestWrapLineCoversTheLine(t *testing.T) {
	for _, line := range []string{
		"", "a", "aaaa bbbb cccc", "  - [x] a task  with  spaces   in it   ", "漢字 mixed 漢字 text 漢",
		"\t\ttabs\tinside\tthe\tline", strings.Repeat("word ", 40), "1) one two three four five six",
	} {
		for _, width := range []int{1, 2, 3, 7, 10, 40} {
			runes := []rune(line)
			rows := wrapLine(runes, width)
			if rows[0].start != 0 || rows[len(rows)-1].end != len(runes) || rows[0].indent != 0 {
				t.Fatalf("%q at %d: %v", line, width, rows)
			}
			for i, r := range rows {
				if i > 0 && r.start != rows[i-1].end {
					t.Fatalf("%q at %d: a gap in %v", line, width, rows)
				}
				if i > 0 && r.indent > max(width/2, 0) {
					t.Fatalf("%q at %d: hung by %d", line, width, r.indent)
				}
				if used := cells(runes[r.start:r.end]) + r.indent; used > max(width, 1) && r.end-r.start > 1 {
					t.Fatalf("%q at %d: row %v takes %d cells", line, width, r, used)
				}
			}
		}
	}
}

func lines(texts ...string) (all [][]rune) {
	for _, s := range texts {
		all = append(all, []rune(s))
	}
	return all
}

func TestWrapIndexPositions(t *testing.T) {
	var w wrapIndex
	w.update(lines("aaaa bbbb cccc", "", "xy"), 10)
	if w.total() != 4 {
		t.Fatalf("total %d", w.total())
	}
	for _, tc := range []struct{ line, row, index int }{{0, 0, 0}, {0, 1, 1}, {1, 0, 2}, {2, 0, 3}} {
		if got := w.index(tc.line, tc.row); got != tc.index {
			t.Errorf("index(%d, %d) = %d, want %d", tc.line, tc.row, got, tc.index)
		}
		if line, row := w.at(tc.index); line != tc.line || row != tc.row {
			t.Errorf("at(%d) = %d, %d", tc.index, line, row)
		}
	}
	if line, row := w.at(99); line != 2 || row != 0 {
		t.Errorf("at(99) = %d, %d", line, row)
	}
	if line, row := w.at(-5); line != 0 || row != 0 {
		t.Errorf("at(-5) = %d, %d", line, row)
	}
}

// Only the lines that changed are laid out again: a line replaced, one put in,
// one taken out, and all of them when the width is new.
func TestWrapIndexRecomputesOnlyWhatChanged(t *testing.T) {
	var calls int
	was := wrapOne
	wrapOne = func(line []rune, width int) []vrow { calls++; return was(line, width) }
	defer func() { wrapOne = was }()

	var w wrapIndex
	text := lines("one", "two", "three", "")
	w.update(text, 10)
	if calls != 3 { // the empty line needs none
		t.Fatalf("%d calls for the first layout", calls)
	}
	calls = 0
	w.update(text, 10)
	if calls != 0 {
		t.Fatalf("%d calls with nothing changed", calls)
	}
	text = slices.Clone(text)
	text[1] = []rune("two more")
	w.update(text, 10)
	if calls != 1 {
		t.Fatalf("%d calls for one line replaced", calls)
	}
	calls = 0
	text = slices.Insert(text, 1, []rune("new"))
	w.update(text, 10)
	if calls != 1 || w.total() != 5 {
		t.Fatalf("%d calls for one line put in, %d rows", calls, w.total())
	}
	calls = 0
	text = slices.Delete(slices.Clone(text), 1, 2)
	w.update(text, 10)
	if calls != 0 || w.total() != 4 {
		t.Fatalf("%d calls for one line taken out, %d rows", calls, w.total())
	}
	calls = 0
	w.update(text, 6)
	if calls != 3 {
		t.Fatalf("%d calls for a new width", calls)
	}
}
