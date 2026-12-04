// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

// maxPanes is how many panes the screen is split into at most.
const maxPanes = 4

// Rect is a place on the screen.
type Rect struct{ X, Y, W, H int }

// Layout splits a w×h screen into n side-by-side columns (n ≤ 2) or a 2×2
// grid (n = 3 or 4). The last column/row takes the leftover cells, and with 3
// panes the last one takes the whole bottom row. It returns nil for n outside
// 1…4.
func Layout(w, h, n int) []Rect {
	if n < 1 || n > maxPanes {
		return nil
	}
	w, h = max(w, 0), max(h, 0)
	left := w / 2
	switch n {
	case 1:
		return []Rect{{0, 0, w, h}}
	case 2:
		return []Rect{{0, 0, left, h}, {left, 0, w - left, h}}
	}
	top := h / 2
	rects := []Rect{
		{0, 0, left, top}, {left, 0, w - left, top},
		{0, top, left, h - top}, {left, top, w - left, h - top},
	}
	if n == 3 {
		rects[2].W = w
	}
	return rects[:n]
}
