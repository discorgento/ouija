// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package mermaid

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

type gap struct {
	tracks      [][]span
	labels, top int
}

func (g *gap) track(a, b int) int {
	if a == b {
		return -1
	}
	s := span{min(a, b), max(a, b)}
	for i, row := range g.tracks {
		free := true
		for _, t := range row {
			if s.left <= t.right && t.left <= s.right {
				free = false
				break
			}
		}
		if free {
			g.tracks[i] = append(row, s)
			return i
		}
	}
	g.tracks = append(g.tracks, []span{s})
	return len(g.tracks) - 1
}

type bends struct{ first, last int }

func (l *flowLayout) planRoutes(right int) []bends {
	turns := make([]bends, len(l.routes))
	l.gaps = make([]gap, len(l.layers))
	// Route outer turns first so parallel paths bend without crossing twice.
	var order []int
	for i, r := range l.routes {
		if r.upper != r.lower {
			order = append(order, i)
		}
	}
	slices.SortStableFunc(order, func(a, b int) int {
		x, y := l.routes[a], l.routes[b]
		if x.start < x.finish && y.start < y.finish {
			return y.start - x.start
		}
		if x.start >= x.finish && y.start >= y.finish {
			return x.start - y.start
		}
		if x.start < x.finish {
			return -1
		}
		return 1
	})
	for _, i := range order {
		r := l.routes[i]

		a, b := l.rank[r.upper], l.rank[r.lower]
		g := &l.gaps[a]
		if label := l.edges[i].label; label != "" {
			if l.direction == "LR" {
				g.labels = max(g.labels, labelWidth(label))
			} else {
				g.labels = max(g.labels, 1+strings.Count(label, "\n"))
			}
		}
		if b == a+1 {
			turns[i].first = g.track(r.start, r.finish)
		} else {
			// Long links travel outside the node columns, each in its own lane.
			right += 2
			l.routes[i].lane = right
			turns[i] = bends{g.track(r.start, right), l.gaps[b-1].track(right, r.finish)}
		}
	}
	return turns
}

func (l *flowLayout) placeRows() {
	first, last := make([]int, len(l.groups)), make([]int, len(l.groups))
	for i := range first {
		first[i] = len(l.layers)
	}
	for v, n := range l.nodes {
		for k := n.group; k >= 0; k = l.groups[k].parent {
			first[k] = min(first[k], l.rank[v])
			last[k] = max(last[k], l.rank[v])
		}
	}
	y := 0
	for k, layer := range l.layers {
		for i, at := range first {
			if at == k {
				l.frames[i].y = y
				y += 2
			}
		}
		bottom := y
		for _, v := range layer {
			b := &l.boxes[v]
			b.y = y
			bottom = max(bottom, b.bottom())
		}
		y = bottom + 2
		for i := len(last) - 1; i >= 0; i-- {
			if last[i] == k && first[i] <= k {
				if l.direction == "LR" {
					y = max(y, l.frames[i].y+ansi.StringWidth(l.groups[i].title)+4)
				}
				l.frames[i].h = y - l.frames[i].y + 1
				y += 2
			}
		}
		g := &l.gaps[k]
		g.top = y + g.labels
		y = g.top + len(g.tracks) + 1
	}
	// Keep the title to the left of all incoming links.
	for i := len(l.frames) - 1; i >= 0; i-- {
		b := &l.frames[i]
		if b.h == 0 {
			continue
		}
		left, right := int(^uint(0)>>1), 0
		for v, n := range l.nodes {
			if n.group == i {
				left = min(left, l.boxes[v].x)
				right = max(right, l.boxes[v].right()+l.loopWidth(v))
			}
		}
		for j, g := range l.groups {
			if g.parent == i && l.frames[j].h > 0 {
				left = min(left, l.frames[j].x)
				right = max(right, l.frames[j].right())
			}
		}
		title := ansi.StringWidth(l.groups[i].title) + 2
		b.x = left - 2
		if l.direction == "LR" {
			b.w = right + 3 - b.x
			continue
		}
		for _, r := range l.routes {
			if r.lower != r.upper && l.boxes[r.upper].bottom() < b.y && l.boxes[r.lower].y > b.y && l.rank[r.lower] == first[i] && r.finish >= left && r.finish <= right {
				b.x = min(b.x, r.finish-title-2)
			}
		}
		b.w = max(right+3-b.x, title+3)
	}
}
