// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import "github.com/discorgento/ouija/internal/workspace/ui"

import "math"

// maxPanes is how many panes the screen is split into at most.
const maxPanes = 4

// The least a pane is given when a divider is dragged, border included, so that
// it still shows a few columns and rows of its terminal.
const (
	minPaneCols = 16
	minPaneRows = 7
)

// Rect is a place on the screen.
type Rect = ui.Rect

// Split is where the dividers of a split tab stand: Col is the share of the
// width the left pane of the top row takes, Low that of the bottom row's, and
// Row the share of the height the top row takes. Zero is half, as it is in a
// new tab, but a zero Low follows Col: the rows go together until one of them
// is moved on its own.
type Split struct{ Col, Row, Low float64 }

// low is the share of the bottom row's left pane.
func (s Split) low() float64 {
	if s.Low == 0 {
		return s.Col
	}
	return s.Low
}

// cut is where a divider at the share f of size falls, keeping at least least
// cells on each side when there is room for that.
func cut(size int, f float64, least int) int {
	if f <= 0 || f >= 1 {
		return size / 2
	}
	if size < 2*least {
		return size / 2
	}
	return min(max(int(math.Round(float64(size)*f)), least), size-least)
}

// Layout splits a w×h screen into n panes in halves; see SplitLayout.
func Layout(w, h, n int) []Rect { return SplitLayout(w, h, n, Split{}) }

// SplitLayout splits a w×h screen into n side-by-side columns (n ≤ 2) or a 2×2
// grid (n = 3 or 4), with the dividers where s puts them, each row's columns
// apart. With 3 panes the last one takes the whole bottom row. It returns nil
// for n outside 1…4.
func SplitLayout(w, h, n int, s Split) []Rect {
	if n < 1 || n > maxPanes {
		return nil
	}
	w, h = max(w, 0), max(h, 0)
	left := cut(w, s.Col, minPaneCols)
	switch n {
	case 1:
		return []Rect{{X: 0, Y: 0, W: w, H: h}}
	case 2:
		return []Rect{{X: 0, Y: 0, W: left, H: h}, {X: left, Y: 0, W: w - left, H: h}}
	}
	top := cut(h, s.Row, minPaneRows)
	low := cut(w, s.low(), minPaneCols)
	rects := []Rect{
		{X: 0, Y: 0, W: left, H: top}, {X: left, Y: 0, W: w - left, H: top},
		{X: 0, Y: top, W: low, H: h - top}, {X: low, Y: top, W: w - low, H: h - top},
	}
	if n == 3 {
		rects[2].W = w
	}
	return rects[:n]
}
