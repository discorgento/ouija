// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package mermaid

import (
	"slices"
	"strings"
)

type point struct{ x, y int }
type cell struct {
	mask        int
	style, text string
}
type canvas map[point]cell

const (
	up = 1 << iota
	right
	down
	left
)

func (c canvas) connect(p point, mask int, style string) {
	v := c[p]
	v.mask |= mask
	v.style = style
	c[p] = v
}
func (c canvas) horizontal(a, b, y int, style string) {
	for x := min(a, b); x < max(a, b); x++ {
		c.connect(point{x, y}, right, style)
		c.connect(point{x + 1, y}, left, style)
	}
}
func (c canvas) vertical(x, a, b int, style string) {
	for y := min(a, b); y < max(a, b); y++ {
		c.connect(point{x, y}, down, style)
		c.connect(point{x, y + 1}, up, style)
	}
}
func (c canvas) put(x, y int, text string) {
	if text != "" {
		c[point{x, y}] = cell{text: text}
	}
}
func (v cell) glyph() string {
	if v.text != "" {
		return v.text
	}
	switch v.mask {
	case up, down, up | down:
		if v.style == "dotted" {
			return "┊"
		}
		if v.style == "thick" {
			return "┃"
		}
		return "│"
	case left, right, left | right:
		if v.style == "dotted" {
			return "┈"
		}
		if v.style == "thick" {
			return "━"
		}
		return "─"
	}
	return [...]string{"", "", "", "└", "", "", "┌", "├", "", "┘", "", "┴", "┐", "┤", "┬", "┼"}[v.mask]
}
func (c canvas) rows() []string {
	var points []point
	for p := range c {
		points = append(points, p)
	}
	slices.SortFunc(points, func(a, b point) int {
		if a.y != b.y {
			return a.y - b.y
		}
		return a.x - b.x
	})
	if len(points) == 0 {
		return nil
	}
	start := points[0].x
	for _, p := range points {
		start = min(start, p.x)
	}
	top := points[0].y
	rows := make([]string, points[len(points)-1].y-top+1)
	var line row
	y := top
	for _, p := range points {
		if p.y != y {
			rows[y-top] = strings.TrimRight(line.String(), " ")
			line = row{}
			y = p.y
		}
		if p.x-start >= line.column {
			line.put(p.x-start, c[p].glyph())
		}
	}
	rows[y-top] = strings.TrimRight(line.String(), " ")
	return rows
}
