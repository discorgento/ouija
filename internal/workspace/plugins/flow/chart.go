// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package flow

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// The chart is the flow drawn: a box for each agent and an arrow for each flow,
// from the one whose answers go to the one they go to. The boxes stand in
// layers, each below those its arrows come from. An arrow to the next layer
// goes down between them, on a row of its own; any other, such as one that
// closes a loop, goes around the right of the boxes and comes in from above.
// No arrow crosses a box.
// The layout is automatic: the user only draws the arrows.

const (
	boxW = 20 // a box, border included
	boxH = 4
	gapX = 3
)

// node is a box of the chart.
type node struct {
	spirit plugins.Spirit
	layer  int
	x, y   int // the box's corner, in cells of the chart
}

func (n *node) center() int { return n.x + boxW/2 }

// side is where the arrows that go around leave and come in.
func (n *node) side() int { return n.x + boxW - 4 }

// edge is an arrow, and how it goes.
type edge struct {
	from, to *node
	down     bool // to the next layer, between the boxes; else around them
	both     bool // the answers go both ways: one line, an arrowhead at each end
	row      int  // the row it crosses on, going down to the next layer
	// An arrow around the boxes leaves on a row under its layer, goes up or
	// down a column at the right, and comes in on a row above the other's.
	out, col, in int
}

// chart is the boxes and arrows laid out.
type chart struct {
	nodes  []*node
	edges  []*edge
	boxesW int // the width of the boxes, without the arrows around them
	w, h   int
}

// layout lays out the agents and their flows.
func layout(spirits []plugins.Spirit) *chart {
	c := &chart{}
	byID := map[string]*node{}
	for _, s := range spirits {
		n := &node{spirit: s}
		c.nodes = append(c.nodes, n)
		byID[s.ID] = n
	}
	back := backEdges(spirits)
	// Each box is one layer below the lowest of those its arrows come from,
	// leaving out the arrows that close a loop.
	for range c.nodes {
		for _, n := range c.nodes {
			for _, to := range n.spirit.Flows {
				if m := byID[to]; m != nil && !back[[2]string{n.spirit.ID, to}] {
					m.layer = max(m.layer, n.layer+1)
				}
			}
		}
	}
	for _, n := range c.nodes {
		for _, to := range n.spirit.Flows {
			m := byID[to]
			if m == nil {
				continue
			}
			// Two agents that answer each other are one line with two heads,
			// drawn once, from the one higher up.
			mutual := slices.Contains(m.spirit.Flows, n.spirit.ID)
			if mutual && back[[2]string{n.spirit.ID, to}] {
				continue
			}
			c.edges = append(c.edges, &edge{from: n, to: m, down: m.layer == n.layer+1, both: mutual})
		}
	}
	c.place()
	return c
}

// backEdges are the flows that close a loop: found by a walk along the flows,
// each one that comes back to a box still on the way.
func backEdges(spirits []plugins.Spirit) map[[2]string]bool {
	flows := map[string][]string{}
	for _, s := range spirits {
		flows[s.ID] = s.Flows
	}
	back, state := map[[2]string]bool{}, map[string]int{} // 1 on the way, 2 done
	var walk func(id string)
	walk = func(id string) {
		state[id] = 1
		for _, to := range flows[id] {
			switch state[to] {
			case 1:
				back[[2]string{id, to}] = true
			case 0:
				if _, ok := flows[to]; ok {
					walk(to)
				}
			}
		}
		state[id] = 2
	}
	for _, s := range spirits {
		if state[s.ID] == 0 {
			walk(s.ID)
		}
	}
	return back
}

// place gives each box and arrow its place. Under each layer come the rows
// of the arrows that leave it to go around, those going down to the next
// layer, those coming around into the next one, and one for the arrowheads;
// over the first layer, those coming around into it.
func (c *chart) place() {
	layers := 0
	for _, n := range c.nodes {
		layers = max(layers, n.layer+1)
	}
	rows := make([][]*node, layers)
	for _, n := range c.nodes {
		rows[n.layer] = append(rows[n.layer], n)
	}
	for _, row := range rows {
		c.boxesW = max(c.boxesW, len(row)*(boxW+gapX)-gapX)
	}
	c.boxesW = max(c.boxesW, boxW)
	y := 0
	cols := 0
	for _, e := range c.edges { // coming into the first layer
		if !e.down && e.to.layer == 0 {
			e.in, y = y, y+1
		}
	}
	for i, row := range rows {
		x := (c.boxesW - (len(row)*(boxW+gapX) - gapX)) / 2
		for _, n := range row {
			n.x, n.y = x, y
			x += boxW + gapX
		}
		y += boxH
		for _, e := range c.edges {
			if !e.down && e.from.layer == i {
				e.out, e.col, y, cols = y, c.boxesW+2+2*cols, y+1, cols+1
			}
		}
		if i == layers-1 {
			break
		}
		gap := y
		for _, e := range c.edges {
			if e.down && e.from.layer == i {
				e.row, y = y, y+1
			}
		}
		for _, e := range c.edges {
			if !e.down && e.to.layer == i+1 {
				e.in, y = y, y+1
			}
		}
		y = max(y+1, gap+2) // the arrowheads' row, and room to breathe
	}
	c.w, c.h = c.boxesW+1+2*cols, max(y, boxH)
	if cols == 0 {
		c.w = c.boxesW
	}
}

// at is the box at x, y of the chart, nil with none.
func (c *chart) at(x, y int) *node {
	for _, n := range c.nodes {
		if x >= n.x && x < n.x+boxW && y >= n.y && y < n.y+boxH {
			return n
		}
	}
	return nil
}

// Lines are drawn as the directions each cell joins, then turned into glyphs,
// so that two lines that meet or cross are drawn as such.
const (
	up = 1 << iota
	down
	left
	right
)

var joins = map[int]string{
	0: " ", up: "│", down: "│", up | down: "│", left: "─", right: "─", left | right: "─",
	down | right: "┌", down | left: "┐", up | right: "└", up | left: "┘",
	up | down | right: "├", up | down | left: "┤", down | left | right: "┬", up | left | right: "┴",
	up | down | left | right: "┼",
}

// canvas is cells to paint, each in a style of its own, and the lines on them.
type canvas struct {
	cells [][]string
	inks  [][]lipgloss.Style
	lines [][]int
}

func newCanvas(w, h int) *canvas {
	c := &canvas{cells: make([][]string, h), inks: make([][]lipgloss.Style, h), lines: make([][]int, h)}
	for y := range h {
		c.cells[y] = slices.Repeat([]string{" "}, w)
		c.inks[y] = make([]lipgloss.Style, w)
		c.lines[y] = make([]int, w)
	}
	return c
}

func (c *canvas) in(x, y int) bool {
	return y >= 0 && y < len(c.cells) && x >= 0 && x < len(c.cells[y])
}

func (c *canvas) put(x, y int, s string, ink lipgloss.Style) {
	for _, r := range s {
		if c.in(x, y) {
			c.cells[y][x], c.inks[y][x], c.lines[y][x] = string(r), ink, 0
		}
		x++
	}
}

// join adds directions to the line through x, y.
func (c *canvas) join(x, y, dirs int, ink lipgloss.Style) {
	if c.in(x, y) {
		c.lines[y][x] |= dirs
		c.cells[y][x], c.inks[y][x] = joins[c.lines[y][x]], ink
	}
}

func (c *canvas) hline(y, x1, x2 int, ink lipgloss.Style) {
	from, to := min(x1, x2), max(x1, x2)
	for x := from; x <= to; x++ {
		dirs := 0
		if x > from {
			dirs |= left
		}
		if x < to {
			dirs |= right
		}
		c.join(x, y, dirs, ink)
	}
}

func (c *canvas) vline(x, y1, y2 int, ink lipgloss.Style) {
	from, to := min(y1, y2), max(y1, y2)
	for y := from; y <= to; y++ {
		dirs := 0
		if y > from {
			dirs |= up
		}
		if y < to {
			dirs |= down
		}
		c.join(x, y, dirs, ink)
	}
}

func (c *canvas) render() []string {
	out := make([]string, len(c.cells))
	for y, row := range c.cells {
		var b strings.Builder
		for x, cell := range row {
			b.WriteString(c.inks[y][x].Render(cell))
		}
		out[y] = b.String()
	}
	return out
}

// paint draws the chart. chosen is the id of the box chosen, moving that of
// the one being dragged, and over the box under the mouse.
func (c *chart) paint(chosen, moving string, over *node) *canvas {
	cv := newCanvas(c.w, c.h)
	line, head := ui.Paint(theme.Muted), ui.Paint(theme.Lavender).Bold(true)
	for _, e := range c.edges {
		ink := line
		if e.from.spirit.ID == chosen || e.to.spirit.ID == chosen {
			ink = ui.Paint(theme.Lavender)
		}
		from, to := e.from.center(), e.to.center()
		if e.down {
			// Down from the box, along its row, and down into the other.
			cv.vline(from, e.from.y+boxH-1, e.row, ink)
			cv.hline(e.row, from, to, ink)
			cv.vline(to, e.row, e.to.y, ink)
			continue
		}
		// Down out of the box, right to its column, up or down it, left over the
		// other, and down into it: at the right of the boxes, away from the
		// arrows that go down their middle.
		from, to = e.from.side(), e.to.side()
		cv.vline(from, e.from.y+boxH-1, e.out, ink)
		cv.hline(e.out, from, e.col, ink)
		cv.vline(e.col, e.out, e.in, ink)
		cv.hline(e.in, e.col, to, ink)
		cv.vline(to, e.in, e.to.y, ink)
	}
	for _, n := range c.nodes {
		id := n.spirit.ID
		box(cv, n, id == chosen || moving != "" && n == over, id == moving, n == over)
	}
	for _, e := range c.edges {
		from, to := e.from.center(), e.to.center()
		if !e.down {
			from, to = e.from.side(), e.to.side()
		}
		tail := "┬"
		if e.both {
			tail = "▲" // the answers come back up it too
		}
		cv.put(from, e.from.y+boxH-1, tail, head)
		cv.put(to, e.to.y, "▼", head)
	}
	return cv
}

// box draws a box: the name, and what the agent does.
func box(cv *canvas, n *node, chosen, moving, over bool) {
	edgeInk := theme.Lavender
	switch {
	case chosen || moving:
		edgeInk = theme.Pink
	case over:
		edgeInk = theme.Blush
	}
	edge := ui.Paint(edgeInk).Bold(chosen || moving)
	in := boxW - 2
	cv.put(n.x, n.y, "╭"+strings.Repeat("─", in)+"╮", edge)
	cv.put(n.x, n.y+3, "╰"+strings.Repeat("─", in)+"╯", edge)
	for y := n.y + 1; y < n.y+3; y++ {
		cv.put(n.x, y, "│", edge)
		cv.put(n.x+1, y, strings.Repeat(" ", in), lipgloss.NewStyle())
		cv.put(n.x+boxW-1, y, "│", edge)
	}
	s := n.spirit
	sub, ink := stateWord(s.State)
	if s.Agent != "" && s.Agent != s.Name {
		sub += " · " + s.Agent
	}
	if s.Waiting > 0 {
		sub += fmt.Sprintf("  ✉%d", s.Waiting)
	}
	name := ansi.Truncate(s.Name, in-2, "…")
	cv.put(n.x+2, n.y+1, name, ui.Paint(theme.Bright).Bold(true))
	// Its role, after the name where there is room: pink when the user chose it.
	if room := in - 2 - ansi.StringWidth(name) - 3; room >= 4 && s.Role != "" {
		ink := theme.Muted
		if s.Chosen {
			ink = theme.Pink
		}
		cv.put(n.x+2+ansi.StringWidth(name), n.y+1, " · "+ansi.Truncate(s.Role, room, "…"), ui.Paint(ink))
	}
	cv.put(n.x+2, n.y+2, ansi.Truncate(sub, in-2, "…"), ui.Paint(ink).Bold(s.State != "idle"))
}

func stateWord(state string) (string, color.Color) {
	switch state {
	case "working":
		return "● working", theme.Lavender
	case "done":
		return "✓ done", theme.Green
	case "failed":
		return "✗ error", theme.Red
	case "waiting":
		return "! waiting you", theme.Amber
	}
	return "○ idle", theme.Silver
}
