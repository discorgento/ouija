// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"math"
	"strings"
	"testing"
)

// Three blocks: lines 0-1 are rows 0-3, line 3 is row 5, lines 5-9 are rows
// 7-29; rows 4, 6 are the blank ones between them.
func mapped() previewDoc {
	return previewDoc{
		lines: make([]string, 30),
		spans: []span{{0, 1, 0, 4}, {3, 3, 5, 6}, {5, 9, 7, 30}},
	}
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestRowOf(t *testing.T) {
	d := mapped()
	for _, tc := range []struct{ line, row float64 }{
		{-3, 0}, {0, 0}, {1, 2}, {2, 4}, {2.5, 4.5}, {3, 5}, {4, 6}, {5, 7},
		{7.5, 7 + 2.5/5*23}, {10, 30}, {100, 30},
	} {
		if got := d.rowOf(tc.line); !near(got, tc.row) {
			t.Errorf("rowOf(%v) = %v, want %v", tc.line, got, tc.row)
		}
	}
}

func TestLineOf(t *testing.T) {
	d := mapped()
	for _, tc := range []struct{ row, line float64 }{
		{-2, 0}, {0, 0}, {2, 1}, {4, 2}, {4.5, 2.5}, {5, 3}, {6, 4}, {7, 5},
		{7 + 2.5/5*23, 7.5}, {30, 10}, {99, 10},
	} {
		if got := d.lineOf(tc.row); !near(got, tc.line) {
			t.Errorf("lineOf(%v) = %v, want %v", tc.row, got, tc.line)
		}
	}
}

// Going to the preview and back lands within a line of where it started, and
// neither way ever goes backwards.
func TestMapRoundTrip(t *testing.T) {
	d := mapped()
	prevRow, prevLine := -1.0, -1.0
	for x := 0.0; x < 10; x += 0.25 {
		row := d.rowOf(x)
		if math.Abs(d.lineOf(row)-x) >= 1 {
			t.Errorf("line %v -> row %v -> line %v", x, row, d.lineOf(row))
		}
		if row < prevRow {
			t.Errorf("rowOf went back at %v", x)
		}
		prevRow = row
	}
	for row := 0.0; row < 30; row += 0.5 {
		line := d.lineOf(row)
		if line < prevLine {
			t.Errorf("lineOf went back at %v", row)
		}
		prevLine = line
	}
}

func TestMapOfAnEmptyDoc(t *testing.T) {
	var d previewDoc
	if d.rowOf(5) != 0 || d.lineOf(5) != 0 {
		t.Fatalf("%v %v", d.rowOf(5), d.lineOf(5))
	}
	if _, ok := d.blockAt(0); ok {
		t.Fatal("a block in nothing")
	}
}

// Where the preview lists no blank row between the blocks, as under a heading,
// both ways still give one answer.
func TestMapWithBlocksTouching(t *testing.T) {
	d := previewDoc{lines: make([]string, 6), spans: []span{{0, 0, 0, 1}, {2, 4, 1, 6}}}
	if got := d.rowOf(2); !near(got, 1) {
		t.Errorf("rowOf(2) = %v", got)
	}
	if got := d.lineOf(1); !near(got, 2) {
		t.Errorf("lineOf(1) = %v", got)
	}
	if got := d.rowOf(1.5); got < 1-1e-9 || got > 1+1e-9 {
		t.Errorf("rowOf(1.5) = %v", got)
	}
}

func TestBlockAt(t *testing.T) {
	d := mapped()
	if s, ok := d.blockAt(7); !ok || s != (span{5, 9, 7, 30}) {
		t.Fatalf("%+v %v", s, ok)
	}
	if s, ok := d.blockAt(3); !ok || s != (span{3, 3, 5, 6}) {
		t.Fatalf("%+v %v", s, ok)
	}
	for _, line := range []int{2, 4, 10, -1} {
		if _, ok := d.blockAt(line); ok {
			t.Fatalf("a block at %d", line)
		}
	}
}

func TestJSONLineMap(t *testing.T) {
	d := renderJSON(`{"a":[1,2,3],"b":true}`, 40)
	if len(d.spans) != 1 || d.rowOf(0) != 0 {
		t.Fatal(d.spans)
	}
	for row := range d.lines {
		if d.lineOf(float64(row)) != 0 {
			t.Fatalf("row %d left source line", row)
		}
	}
	d = renderJSON(`{
 "a": [
  1,2
 ],
 "b": 3, "c": 4,
 "d": {}
}`, 40)
	if len(d.spans) != 5 || d.rowOf(1) != 1 || d.rowOf(2) != 2 || d.rowOf(4) != 5 || d.rowOf(5) != 7 {
		t.Fatal(d.spans)
	}
	for i := 1; i < len(d.lines); i++ {
		if d.lineOf(float64(i)) < d.lineOf(float64(i-1)) || d.rowOf(float64(i)) < d.rowOf(float64(i-1)) {
			t.Fatal("map went backwards")
		}
	}
}

func TestJSONNestedLineMap(t *testing.T) {
	t.Parallel()
	d := renderJSON(`{
  "a": {
    "x": 1,
    "y": [
      1,
      2
    ]
  },
  "b": 2
}`, 40)
	for _, line := range []int{0, 1, 2, 3, 4, 5, 8} {
		x := float64(line)
		if d.lineOf(x) != x || d.rowOf(x) != x {
			t.Fatalf("line %d maps to row %v, row maps to line %v", line, d.rowOf(x), d.lineOf(x))
		}
	}
	d = renderJSON("{\n \"key\":\n [1,2]\n}", 40)
	if len(d.spans) != 3 || d.rowOf(2) != 2 || d.lineOf(2) != 2 || d.lineOf(3) != 2 {
		t.Fatal(d.spans)
	}
}

func TestJSONLargeArrayLineMap(t *testing.T) {
	t.Parallel()
	const count = 5000
	const item = "{\n  \"x\": 1, \"y\": [1,2]\n}"
	src := "[\n" + strings.Repeat(item+",\n", count-1) + item + "\n]"
	d := renderJSON(src, 40)
	if len(d.spans) != 1+2*count {
		t.Fatalf("got %d spans", len(d.spans))
	}
	for i := range count {
		line, row := float64(1+3*i), float64(1+7*i)
		if d.rowOf(line) != row || d.lineOf(row) != line || d.rowOf(line+1) != row+1 || d.lineOf(row+4) != line+1 {
			t.Fatalf("incorrect mapping at object %d", i)
		}
	}
}
