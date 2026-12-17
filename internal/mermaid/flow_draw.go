// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package mermaid

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func drawFlow(g flow, width int) ([]string, error) {
	n := len(g.nodes)
	l := flowLayout{
		flow: g, rank: make([]int, n),
		boxes: make([]flowBox, n), frames: make([]flowBox, len(g.groups)),
		incoming: make([][]int, n), outgoing: make([][]int, n), loops: make([][]int, n),
	}
	l.nodes = slices.Clone(g.nodes)
	l.layerNodes()
	l.orderLayers()
	turns := l.arrange(30)
	if l.bounds().w > width && slices.ContainsFunc(g.nodes, func(n flowNode) bool { return labelWidth(n.label) > 12 }) {
		copy(l.nodes, g.nodes)
		turns = l.arrange(12)
	}
	if !l.withinBudget() {
		return nil, fmt.Errorf("line %d: %w", g.header, ErrUnsupported)
	}
	return l.paint(turns), nil
}

func (l *flowLayout) arrange(limit int) []bends {
	l.sizeNodes(limit)
	turns := l.planRoutes(l.placeColumns())
	l.placeRows()
	return turns
}

func (l *flowLayout) screen(b flowBox) flowBox {
	if l.direction == "LR" {
		return flowBox{b.y, b.x, b.h, b.w}
	}
	return b
}

func (l *flowLayout) paint(turns []bends) []string {
	c := make(canvas)
	for i, b := range l.frames {
		b = l.screen(b)
		if b.h != 0 {
			c.box(b, false)
			c.put(b.x+1, b.y, "["+l.groups[i].title+"]")
		}
	}
	for i, b := range l.boxes {
		b = l.screen(b)
		c.node(b, l.nodes[i])
		y, x := b.y+1, b.x+1
		for _, j := range l.loops[i] {
			if l.direction == "LR" {
				x = c.bottomLoop(x, b.bottom(), l.edges[j])
			} else {
				y = c.selfLink(b.right(), y, l.edges[j])
			}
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
	path := []point{{r.start, top}}
	if r.lane != 0 {
		z := l.gaps[b-1].top + t.last
		path = append(path, point{r.start, y}, point{r.lane, y}, point{r.lane, z}, point{r.finish, z})
	} else if r.start != r.finish {
		path = append(path, point{r.start, y}, point{r.finish, y})
	}
	path = append(path, point{r.finish, bottom})
	for j, p := range path {
		if l.direction == "LR" {
			p.x, p.y = p.y, p.x
			path[j] = p
		}
		if j == 0 {
			continue
		}
		prev := path[j-1]
		if p.x == prev.x {
			c.vertical(p.x, prev.y, p.y, e.style)
		} else {
			c.horizontal(prev.x, p.x, p.y, e.style)
		}
	}
	if e.arrow {
		switch {
		case l.direction == "LR" && r.back:
			c.put(top+1, r.start, "◄")
		case l.direction == "LR":
			c.put(bottom-1, r.finish, "►")
		case r.back:
			c.put(r.start, top+1, "▲")
		default:
			c.put(r.finish, bottom-1, "▼")
		}
	}
	if e.label != "" {
		g := l.gaps[a]
		lines := labelLines(e.label)
		for j, line := range lines {
			if l.direction == "LR" {
				c.put(g.top-g.labels, r.start-len(lines)/2+j, line)
			} else {
				c.put(r.start-ansi.StringWidth(line)/2, g.top-g.labels+j, line)
			}
		}
	}
}

func (c canvas) bottomLoop(x, y int, e flowEdge) int {
	end := x + 1 + labelWidth(e.label)
	lines := labelLines(e.label)
	bottom := y + 2 + len(lines)
	c.vertical(x, y, bottom, e.style)
	c.horizontal(x, end, bottom, e.style)
	c.vertical(end, y, bottom, e.style)
	for i, line := range lines {
		c.put(x+1, y+2+i, line)
	}
	if e.arrow {
		c.put(end, y+1, "▲")
	}
	return end + 1
}
