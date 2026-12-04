// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"slices"
	"testing"
)

func TestLayout(t *testing.T) {
	tests := []struct {
		name    string
		w, h, n int
		want    []Rect
	}{
		{"one", 100, 30, 1, []Rect{{0, 0, 100, 30}}},
		{"two columns", 101, 30, 2, []Rect{{0, 0, 50, 30}, {50, 0, 51, 30}}},
		{"three", 100, 30, 3, []Rect{{0, 0, 50, 15}, {50, 0, 50, 15}, {0, 15, 100, 15}}},
		{"four", 100, 30, 4, []Rect{{0, 0, 50, 15}, {50, 0, 50, 15}, {0, 15, 50, 15}, {50, 15, 50, 15}}},
		{"odd grid", 101, 31, 4, []Rect{{0, 0, 50, 15}, {50, 0, 51, 15}, {0, 15, 50, 16}, {50, 15, 51, 16}}},
		{"none", 100, 30, 0, nil},
		{"too many", 100, 30, 5, nil},
	}
	for _, tt := range tests {
		if got := Layout(tt.w, tt.h, tt.n); !slices.Equal(got, tt.want) {
			t.Errorf("%s: Layout(%d, %d, %d) = %v, want %v", tt.name, tt.w, tt.h, tt.n, got, tt.want)
		}
	}
}

// Every cell belongs to exactly one pane.
func TestLayoutCoversTheScreen(t *testing.T) {
	for n := 1; n <= maxPanes; n++ {
		for _, size := range [][2]int{{100, 31}, {101, 32}, {3, 3}, {1, 1}, {0, 0}} {
			w, h := size[0], size[1]
			seen := map[[2]int]int{}
			for _, r := range Layout(w, h, n) {
				for y := r.Y; y < r.Y+r.H; y++ {
					for x := r.X; x < r.X+r.W; x++ {
						seen[[2]int{x, y}]++
					}
				}
			}
			if want := w * h; len(seen) != want {
				t.Errorf("Layout(%d, %d, %d) covers %d cells, want %d", w, h, n, len(seen), want)
			}
			for cell, times := range seen {
				if times != 1 || cell[0] >= w || cell[1] >= h {
					t.Errorf("Layout(%d, %d, %d): cell %v covered %d times", w, h, n, cell, times)
				}
			}
		}
	}
}
