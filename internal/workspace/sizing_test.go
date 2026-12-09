// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"encoding/json"
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestSplitLayout(t *testing.T) {
	tests := []struct {
		name    string
		w, h, n int
		s       Split
		want    []Rect
	}{
		{"wider left", 100, 30, 2, Split{Col: 0.7}, []Rect{{X: 0, Y: 0, W: 70, H: 30}, {X: 70, Y: 0, W: 30, H: 30}}},
		{"kept from the edge", 100, 30, 2, Split{Col: 0.99}, []Rect{{X: 0, Y: 0, W: 84, H: 30}, {X: 84, Y: 0, W: 16, H: 30}}},
		{"taller top", 100, 30, 3, Split{Row: 0.7}, []Rect{{X: 0, Y: 0, W: 50, H: 21}, {X: 50, Y: 0, W: 50, H: 21}, {X: 0, Y: 21, W: 100, H: 9}}},
		{"no room to move", 20, 10, 2, Split{Col: 0.9}, []Rect{{X: 0, Y: 0, W: 10, H: 10}, {X: 10, Y: 0, W: 10, H: 10}}},
	}
	for _, tt := range tests {
		if got := SplitLayout(tt.w, tt.h, tt.n, tt.s); !slices.Equal(got, tt.want) {
			t.Errorf("%s: SplitLayout = %v, want %v", tt.name, got, tt.want)
		}
	}
}

// splitThree opens a project and splits its tab in three terminals.
func splitThree(t *testing.T) (*workspace, *tab) {
	t.Helper()
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyS, keyCtrlQ, keyS)
	tb := w.projects[0].current()
	if len(tb.terms) != 3 {
		t.Fatalf("%d terminals, want 3", len(tb.terms))
	}
	return w, tb
}

func TestDragTheDividerBetweenColumns(t *testing.T) {
	w, tb := splitThree(t)
	before := w.boxes(tb)
	gap := w.cuts(tb).gap
	y := before[0].Y + 4
	click(w, gap, y)
	if w.sizing == nil || !w.sizing.col || w.sizing.row {
		t.Fatalf("clicking the gap took %+v, want the column divider", w.sizing)
	}
	w.Update(tea.MouseMotionMsg{X: gap + 10, Y: y, Button: tea.MouseLeft})
	w.Update(tea.MouseReleaseMsg{X: gap + 10, Y: y, Button: tea.MouseLeft})
	after := w.boxes(tb)
	if after[0].W != before[0].W+10 || after[1].W != before[1].W-10 {
		t.Errorf("widths %d and %d after dragging 10 cells, want %d and %d",
			after[0].W, after[1].W, before[0].W+10, before[1].W-10)
	}
	if after[2] != before[2] || w.sizing != nil {
		t.Errorf("the bottom pane moved to %v, or the divider is still held", after[2])
	}
	size := tb.terms[0].pane.(*terminalFake).sizes
	w0, h0 := inside(after[0]).Size()
	if got, want := size[len(size)-1], [2]int{w0, h0}; got != want {
		t.Errorf("the left terminal was resized to %v, want %v", got, want)
	}
}

func TestDragTheDividerBetweenRowsStopsShort(t *testing.T) {
	w, tb := splitThree(t)
	edge := w.cuts(tb).edge
	x := w.boxes(tb)[2].X + 20
	click(w, x, edge+1) // the top border of the bottom pane
	w.Update(tea.MouseMotionMsg{X: x, Y: w.height + 10, Button: tea.MouseLeft})
	if got := w.boxes(tb)[2].H; got != minPaneRows {
		t.Errorf("the bottom pane is %d rows, want the least, %d", got, minPaneRows)
	}
}

func TestDividerKeys(t *testing.T) {
	w, tb := splitThree(t)
	left, top := w.boxes(tb)[0].W, w.boxes(tb)[0].H
	press(w, keyCtrlQ, tea.KeyPressMsg{Code: '>', Text: ">"}, tea.KeyPressMsg{Code: '+', Text: "+"})
	if b := w.boxes(tb)[0]; b.W != left+nudgeCols || b.H != top+nudgeRows {
		t.Errorf("after > and + the top left pane is %dx%d, want %dx%d", b.W, b.H, left+nudgeCols, top+nudgeRows)
	}
	press(w, tea.KeyPressMsg{Code: '=', Text: "="})
	if tb.split != (Split{}) {
		t.Errorf("= left the split at %+v", tb.split)
	}
}

func TestSplitIsSaved(t *testing.T) {
	w, tb := splitThree(t)
	tb.split = Split{0.3, 0.6, 0.55}
	data, err := json.Marshal(w.snapshot())
	if err != nil {
		t.Fatal(err)
	}
	var st savedState
	if err := json.Unmarshal(data, &st); err != nil {
		t.Fatal(err)
	}
	back, _ := restoredTab(st.Projects[0].Tabs[0])
	if back.split != tb.split {
		t.Errorf("restored split %+v, want %+v", back.split, tb.split)
	}
	if got := sane(Split{1.5, -1, 2}); got != (Split{}) {
		t.Errorf("a split out of range is %+v, want halves", got)
	}
}

func TestDoubleClickEvensOut(t *testing.T) {
	w, tb := splitThree(t)
	tb.split = Split{Col: 0.3}
	w.resizeTab(tb)
	gap := w.cuts(tb).gap
	y := w.boxes(tb)[0].Y + 4
	for range 2 {
		click(w, gap, y)
		w.Update(tea.MouseReleaseMsg{X: gap, Y: y, Button: tea.MouseLeft})
	}
	if tb.split != (Split{}) {
		t.Errorf("a double click left the split at %+v", tb.split)
	}
}

func TestTheDividerLightsUp(t *testing.T) {
	w, tb := splitThree(t)
	gap := w.cuts(tb).gap
	y := w.boxes(tb)[0].Y + 4
	w.Update(tea.MouseMotionMsg{X: gap, Y: y})
	if d := w.litDivider(); d == nil || !d.col {
		t.Fatalf("over the gap the lit divider is %+v, want the column one", d)
	}
	w.Update(tea.MouseMotionMsg{X: gap - 10, Y: y})
	if d := w.litDivider(); d != nil {
		t.Errorf("away from it the lit divider is %+v, want none", d)
	}
}

func TestANewSplitStartsAtItsSize(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyS)
	tb := w.projects[0].current()
	tb.split = Split{Row: 0.3}
	w.resizeTab(tb)
	start := w.start
	var at [2]int
	w.start = func(argv []string, dir string, width, height int, changed chan<- struct{}) paneView {
		at = [2]int{width, height}
		return start(argv, dir, width, height, changed)
	}
	press(w, keyCtrlQ, keyS)
	if x, y := inside(w.boxes(tb)[2]).Size(); at != [2]int{x, y} {
		t.Errorf("the new terminal started at %v, want %v", at, [2]int{x, y})
	}
}

// splitFour opens a project and splits its tab in four terminals.
func splitFour(t *testing.T) (*workspace, *tab) {
	t.Helper()
	w, tb := splitThree(t)
	press(w, keyCtrlQ, keyS)
	if len(tb.terms) != 4 {
		t.Fatalf("%d terminals, want 4", len(tb.terms))
	}
	return w, tb
}

func TestTheRowsOfFourMoveApart(t *testing.T) {
	w, tb := splitFour(t)
	before := w.boxes(tb)
	c := w.cuts(tb)
	y := before[2].Y + 4 // in the bottom row
	click(w, c.low, y)
	if w.sizing == nil || !w.sizing.low || w.sizing.col {
		t.Fatalf("the bottom gap took %+v, want the bottom row's divider", w.sizing)
	}
	w.Update(tea.MouseMotionMsg{X: c.low - 8, Y: y, Button: tea.MouseLeft})
	w.Update(tea.MouseReleaseMsg{X: c.low - 8, Y: y, Button: tea.MouseLeft})
	after := w.boxes(tb)
	if after[0] != before[0] || after[1] != before[1] {
		t.Errorf("the top row moved: %v %v, was %v %v", after[0], after[1], before[0], before[1])
	}
	if after[2].W != before[2].W-8 || after[3].W != before[3].W+8 {
		t.Errorf("the bottom row is %d and %d wide, want %d and %d", after[2].W, after[3].W, before[2].W-8, before[3].W+8)
	}
	// Then the top one goes alone too.
	top := before[0].Y + 4
	click(w, c.gap, top)
	w.Update(tea.MouseMotionMsg{X: c.gap + 6, Y: top, Button: tea.MouseLeft})
	w.Update(tea.MouseReleaseMsg{X: c.gap + 6, Y: top, Button: tea.MouseLeft})
	if got := w.boxes(tb); got[0].W != before[0].W+6 || got[2] != after[2] {
		t.Errorf("after the top drag the boxes are %v", got)
	}
}

func TestTheKeysMoveTheFocusedRow(t *testing.T) {
	w, tb := splitFour(t) // the last one, at the bottom right, has the focus
	before := w.boxes(tb)
	press(w, keyCtrlQ, tea.KeyPressMsg{Code: '<', Text: "<"})
	after := w.boxes(tb)
	if after[0] != before[0] || after[2].W != before[2].W-nudgeCols {
		t.Errorf("< from the bottom row gave %v, was %v", after, before)
	}
}

func TestTheBottomGapLightsUpAlone(t *testing.T) {
	w, tb := splitFour(t)
	tb.split.Low = 0.3
	w.resizeTab(tb)
	c := w.cuts(tb)
	boxes := w.boxes(tb)
	w.Update(tea.MouseMotionMsg{X: c.low, Y: boxes[2].Y + 4})
	if _, r, _, _ := w.lit(tb, boxes[2]); !r {
		t.Error("the bottom left box's right border is not lit")
	}
	if _, r, _, _ := w.lit(tb, boxes[0]); r {
		t.Error("the top left box's right border is lit with the bottom divider")
	}
}
