// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package mermaid

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// A reversed edge is routed down the page with its head at the upper end.
type route struct {
	upper, lower        int
	back                bool
	start, finish, lane int
}
type flowBox struct{ x, y, w, h int }

func (b flowBox) right() int  { return b.x + b.w - 1 }
func (b flowBox) bottom() int { return b.y + b.h - 1 }

type flowLayout struct {
	flow
	routes                    []route
	layers                    [][]int
	rank                      []int
	boxes, frames             []flowBox
	incoming, outgoing, loops [][]int
	gaps                      []gap
}

func (l *flowLayout) layerNodes() {
	n := len(l.nodes)
	adjacent := make([][]int, n)
	l.routes = make([]route, len(l.edges))
	for i, e := range l.edges {
		if e.from == e.to {
			l.loops[e.from] = append(l.loops[e.from], i)
			continue
		}
		adjacent[e.from] = append(adjacent[e.from], i)
	}
	state := make([]int, n)
	var order []int
	var visit func(int)
	visit = func(v int) {
		state[v] = 1
		for _, i := range adjacent[v] {
			w := l.edges[i].to
			r := route{upper: v, lower: w}
			if state[w] == 1 {
				r.upper, r.lower, r.back = w, v, true
			}
			l.routes[i] = r
			if state[w] == 0 {
				visit(w)
			}
		}
		state[v] = 2
		order = append(order, v)
	}
	for v := range n {
		if state[v] == 0 {
			visit(v)
		}
	}
	for i, r := range l.routes {
		if r.upper == r.lower {
			continue
		}
		l.outgoing[r.upper] = append(l.outgoing[r.upper], i)
		l.incoming[r.lower] = append(l.incoming[r.lower], i)
	}
	slices.Reverse(order)
	for _, v := range order {
		for _, i := range l.outgoing[v] {
			w := l.routes[i].lower
			l.rank[w] = max(l.rank[w], l.rank[v]+1)
		}
	}
	l.layers = make([][]int, slices.Max(l.rank)+1)
	for v, k := range l.rank {
		l.layers[k] = append(l.layers[k], v)
	}
}

func (l *flowLayout) orderLayers() {
	pos := make([]int, len(l.nodes))
	for _, layer := range l.layers {
		for i, v := range layer {
			pos[v] = i
		}
	}
	score := make([]float64, len(pos))
	// Alternate downward and upward barycentre sweeps with source-order ties.
	for pass := range 4 {
		for j := 1; j < len(l.layers); j++ {
			k := j
			if pass%2 == 1 {
				k = len(l.layers) - 1 - j
			}
			for _, v := range l.layers[k] {
				links := l.incoming[v]
				if pass%2 == 1 {
					links = l.outgoing[v]
				}
				sum := 0
				for _, i := range links {
					r := l.routes[i]
					sum += pos[r.upper+r.lower-v]
				}
				score[v] = float64(pos[v])
				if len(links) > 0 {
					score[v] = float64(sum) / float64(len(links))
				}
			}
			slices.SortFunc(l.layers[k], func(a, b int) int {
				if score[a] < score[b] {
					return -1
				}
				if score[a] > score[b] {
					return 1
				}
				return a - b
			})
			for i, v := range l.layers[k] {
				pos[v] = i
			}
		}
	}
	for v := range l.nodes {
		slices.SortStableFunc(l.outgoing[v], func(a, b int) int { return pos[l.routes[a].lower] - pos[l.routes[b].lower] })
		slices.SortStableFunc(l.incoming[v], func(a, b int) int { return pos[l.routes[a].upper] - pos[l.routes[b].upper] })
	}
}

func (l *flowLayout) sizeNodes(limit int) {
	for v, n := range l.nodes {
		label := wrapLabel(n.label, limit)
		l.nodes[v].label = label
		// The first axis runs across a layer, the second follows the edges.
		w, h := labelWidth(label)+4, strings.Count(label, "\n")+3
		if n.shape == "[(" {
			h++
		}
		if l.direction == "LR" {
			w, h = h, w
		}
		w = max(w, 2*len(l.incoming[v])+1)
		ports := 0
		for _, i := range l.outgoing[v] {
			size := labelWidth(l.edges[i].label)
			if l.direction == "LR" {
				size = strings.Count(l.edges[i].label, "\n") + 1
			}
			space := 2 * (size/2 + 1)
			l.routes[i].start = ports + space/2
			ports += space
		}
		w = max(w, ports+1)
		for _, i := range l.loops[v] {
			if l.direction == "LR" {
				h += labelWidth(l.edges[i].label) + 2
			} else {
				h += strings.Count(l.edges[i].label, "\n") + 2
			}
		}
		l.boxes[v] = flowBox{w: w, h: h}
		for _, i := range l.outgoing[v] {
			l.routes[i].start += (w - ports) / 2
		}
		for j, i := range l.incoming[v] {
			l.routes[i].finish = w/2 + 2*j - len(l.incoming[v]) + 1
		}
	}
}

func (l *flowLayout) loopWidth(v int) int {
	width := 0
	for _, i := range l.loops[v] {
		if l.direction == "LR" {
			width = max(width, 3+strings.Count(l.edges[i].label, "\n"))
		} else {
			width = max(width, 4+labelWidth(l.edges[i].label))
		}
	}
	return width
}

func (l *flowLayout) placeColumns() int {
	// Groups sharing a rank need disjoint horizontal space throughout their lifetime.
	bands := make([]int, len(l.groups)+1)
	for _, layer := range l.layers {
		widths := make([]int, len(bands))
		for _, v := range layer {
			k := l.nodes[v].group + 1
			widths[k] += l.boxes[v].w + l.loopWidth(v) + 4
		}
		for k, w := range widths {
			bands[k] = max(bands[k], w)
		}
	}
	// Share a centre only when each group's descendants occupy consecutive ranks.
	aligned := true
	for group := range l.groups {
		started, finished := false, false
		for _, layer := range l.layers {
			members := 0
			for _, v := range layer {
				for k := l.nodes[v].group; k >= 0; k = l.groups[k].parent {
					if k == group {
						members++
						break
					}
				}
			}
			if members == 0 {
				finished = started
				continue
			}
			if finished || members != len(layer) {
				aligned = false
				break
			}
			started = true
		}
	}
	offset := make([]int, len(bands))
	total := 0
	for k, w := range bands {
		if k > 0 {
			total += 6
			if l.direction != "LR" {
				total += ansi.StringWidth(l.groups[k-1].title)
			}
		}
		offset[k] = total
		total += w
	}
	if aligned {
		total = slices.Max(bands)
		for k, w := range bands {
			offset[k] = total/2 - w/2
		}
	}
	for _, layer := range l.layers {
		cursor := slices.Clone(offset)
		for k, w := range bands {
			cursor[k] += w / 2
		}
		widths := make([]int, len(bands))
		for _, v := range layer {
			widths[l.nodes[v].group+1] += l.boxes[v].w + l.loopWidth(v) + 4
		}
		for k, w := range widths {
			cursor[k] -= w / 2
		}
		for _, v := range layer {
			k := l.nodes[v].group + 1
			b := &l.boxes[v]
			b.x = cursor[k] + 2
			// Absorb one column of rounding in the gutter to keep the middle link vertical.
			if aligned && len(layer)%2 == 1 && v == layer[len(layer)/2] {
				delta := total/2 - (b.x + b.w/2)
				if delta == 1 || delta == -1 {
					b.x += delta
				}
			}
			cursor[k] += b.w + l.loopWidth(v) + 4
			for _, i := range l.outgoing[v] {
				l.routes[i].start += b.x
			}
			for _, i := range l.incoming[v] {
				l.routes[i].finish += b.x
			}
		}
	}
	return total
}
