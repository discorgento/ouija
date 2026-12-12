// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package liber

import (
	"sort"

	"github.com/discorgento/ouija/internal/workspace/ui"
)

// The page scrolls by the wheel and by the bar at its right, as a terminal does,
// and closes by the × of its title. The field follows its cursor, so scrolling
// takes the cursor to the line that comes into sight.

// wheelLines is how many lines a turn of the wheel scrolls.
const wheelLines = 3

// cross is where the × of the title is.
func (c *card) cross() ui.Rect {
	r := c.Place(c.host.Area())
	return ui.Rect{X: r.X + r.W - 1 - ui.CloseWidth, Y: r.Y + 1, W: ui.CloseWidth, H: 1}
}

// lines is how many lines the page takes on the screen, wrapped: the first one
// past the end is where every line after it starts.
func (c *card) lines() int {
	in := &c.input
	if in.Value() == "" {
		return 1
	}
	off, end := in.ScrollYOffset(), in.PositionAt(1<<20, 1<<20)
	at := func(x, y int) bool { return in.PositionAt(x, y-off) == end }
	// Past the last line every one is the end; the last line itself starts there
	// too only when it is empty.
	n := sort.Search(len(in.Value())+2, func(y int) bool { return at(0, y) })
	if n > 0 && !at(1<<20, n-1) {
		n++ // an empty last line, after a line that ends elsewhere
	}
	return max(n, 1)
}

// pageScroll is the page seen as something to scroll through, for its bar.
type pageScroll struct{ c *card }

func (p pageScroll) Behind() int {
	return max(p.c.lines()-p.c.input.Height(), 0)
}

func (p pageScroll) Scrolled() int {
	return max(p.Behind()-p.c.input.ScrollYOffset(), 0)
}

// Roll scrolls n lines back, towards the top, by taking the cursor to the line at
// the edge of what will be in sight.
func (p pageScroll) Roll(n int) bool {
	in := &p.c.input
	top := in.ScrollYOffset()
	want := max(min(top-n, p.Behind()), 0)
	if want == top {
		return false
	}
	y := want - top // the new top, from the current one
	if want > top {
		y += in.Height() - 1 // down: the new bottom
	}
	in.BeginSelection(0, y)
	in.ClearSelection()
	in.SetCursorColumn(in.Column())
	*in, _ = in.Update(nil) // the field follows its cursor
	return in.ScrollYOffset() != top
}
