// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package mermaid

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func drawFlow(g flow) []string {
	n := len(g.nodes)
	l := flowLayout{
		flow: g, rank: make([]int, n),
		boxes: make([]flowBox, n), frames: make([]flowBox, len(g.groups)),
		incoming: make([][]int, n), outgoing: make([][]int, n), loops: make([][]int, n),
	}
	l.layerNodes()
	l.orderLayers()
	l.sizeNodes()
	turns := l.planRoutes(l.placeColumns())
	l.placeRows()
	c := make(canvas)
	for i, b := range l.frames {
		if b.h != 0 {
			c.box(b, false)
			c.put(b.x+1, b.y, "["+g.groups[i].title+"]")
		}
	}
	for i, b := range l.boxes {
		c.node(b, l.nodes[i])
		y := b.y + 1
		for _, j := range l.loops[i] {
			y = c.selfLink(b.right(), y, g.edges[j])
		}
	}
	for i, r := range l.routes {
		if r.upper != r.lower {
			l.drawEdge(c, i, turns[i])
		}
	}
	return c.rows()
}

func (c canvas) box(b flowBox, round bool) {
	c.horizontal(b.x, b.right(), b.y, "")
	c.horizontal(b.x, b.right(), b.bottom(), "")
	c.vertical(b.x, b.y, b.bottom(), "")
	c.vertical(b.right(), b.y, b.bottom(), "")
	if round {
		c.put(b.x, b.y, "╭")
		c.put(b.right(), b.y, "╮")
		c.put(b.x, b.bottom(), "╰")
		c.put(b.right(), b.bottom(), "╯")
	}
}

func (c canvas) node(b flowBox, n flowNode) {
	c.box(b, n.shape == "(" || n.shape == "([" || n.shape == "((" || n.shape == "[(")
	y := b.y + 1
	switch n.shape {
	case "[(":
		c.horizontal(b.x, b.right(), y, "")
		y++
	case "{":
		c.put(b.x, b.y+b.h/2, "{")
		c.put(b.right(), b.y+b.h/2, "}")
	case "((":
		c.put(b.x, b.y+b.h/2, "(")
		c.put(b.right(), b.y+b.h/2, ")")
	}
	lines := labelLines(n.label)
	y += (b.bottom() - y - len(lines)) / 2
	for _, line := range lines {
		c.put(b.x+(b.w-ansi.StringWidth(line))/2, y, line)
		y++
	}
}

func (c canvas) selfLink(x, y int, e flowEdge) int {
	end := x + 4 + labelWidth(e.label)
	bottom := y + 1 + strings.Count(e.label, "\n")
	c.horizontal(x, end, y, e.style)
	c.vertical(end, y, bottom, e.style)
	c.horizontal(x, end, bottom, e.style)
	for i, line := range labelLines(e.label) {
		c.put(x+2, y+i, line)
	}
	if e.arrow {
		c.put(x+1, bottom, "◄")
	}
	return bottom + 1
}

func (l *flowLayout) drawEdge(c canvas, i int, t bends) {
	e, r := l.edges[i], l.routes[i]
	a, b := l.rank[r.upper], l.rank[r.lower]
	top, bottom := l.boxes[r.upper].bottom(), l.boxes[r.lower].y
	y := l.gaps[a].top + t.first
	if r.lane != 0 {
		z := l.gaps[b-1].top + t.last
		c.vertical(r.start, top, y, e.style)
		c.horizontal(r.start, r.lane, y, e.style)
		c.vertical(r.lane, y, z, e.style)
		c.horizontal(r.lane, r.finish, z, e.style)
		c.vertical(r.finish, z, bottom, e.style)
	} else if r.start == r.finish {
		c.vertical(r.start, top, bottom, e.style)
	} else {
		c.vertical(r.start, top, y, e.style)
		c.horizontal(r.start, r.finish, y, e.style)
		c.vertical(r.finish, y, bottom, e.style)
	}
	if e.arrow {
		if r.back {
			c.put(r.start, top+1, "▲")
		} else {
			c.put(r.finish, bottom-1, "▼")
		}
	}
	if e.label != "" {
		g := l.gaps[a]
		for j, line := range labelLines(e.label) {
			c.put(r.start-ansi.StringWidth(line)/2, g.top-g.labels+j, line)
		}
	}
}
