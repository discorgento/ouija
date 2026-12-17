// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package mermaid

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func (k kind) isNote() bool { return k == leftNote || k == rightNote || k == overNote }

func noteBounds(m statement, c []int) span {
	a, b := min(c[m.from], c[m.to]), max(c[m.from], c[m.to])
	width := labelWidth(m.label) + 4
	switch m.kind {
	case leftNote:
		return span{a - 1 - width, a - 2}
	case rightNote:
		return span{a + 2, a + 1 + width}
	default:
		width = max(width, b-a+1)
		left := a - (width-1-(b-a))/2
		return span{left, left + width - 1}
	}
}

func (s span) include(t span) span { return span{min(s.left, t.left), max(s.right, t.right)} }

func caption(m statement) string { return "[" + strings.TrimSpace(string(m.kind)+" "+m.label) + "]" }

type frame struct {
	start, titleWidth int
	bounds            span
}

// Measure children before their parents so nested borders have a column of their own.
func frames(d diagram, c []int) (map[int]span, int) {
	result := make(map[int]span)
	var stack []frame
	margin := 0
	for i, m := range d.statements {
		var bounds span
		switch m.kind {
		case loop, alt, opt, par, critical, interrupt:
			stack = append(stack, frame{i, labelWidth(caption(m)), span{1, 0}})
			continue
		case alternative, parallel, option:
			f := &stack[len(stack)-1]
			f.titleWidth = max(f.titleWidth, labelWidth(caption(m)))
			continue
		case end:
			f := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			bounds = f.bounds
			if bounds.left > bounds.right {
				bounds = span{c[0], c[len(c)-1]}
			}
			bounds.left -= 2
			bounds.right = max(bounds.right+2, bounds.left+f.titleWidth+2)
			// Keep borders clear of neighbouring lifelines as well as the contents.
			for j := len(c) - 1; j >= 0; j-- {
				if c[j] >= bounds.left-1 && c[j] <= bounds.left+1 {
					bounds.left = c[j] - 2
				}
			}
			for _, col := range c {
				if col >= bounds.right-1 && col <= bounds.right+1 {
					bounds.right = col + 2
				}
			}
			result[f.start] = bounds
		case message:
			bounds = span{min(c[m.from], c[m.to]), max(c[m.from], c[m.to])}
			if m.from == m.to {
				bounds.right += max(3, 1+labelWidth(m.label))
			}
		default:
			bounds = noteBounds(m, c)
		}
		margin = max(margin, -bounds.left)
		if len(stack) > 0 {
			f := &stack[len(stack)-1]
			if f.bounds.left > f.bounds.right {
				f.bounds = bounds
			} else {
				f.bounds = f.bounds.include(bounds)
			}
		}
	}
	return result, margin
}

func posts(c []int, stack []span) []int {
	if len(stack) == 0 {
		return c
	}
	cols := slices.Clone(c)
	for _, f := range stack {
		cols = append(cols, f.left, f.right)
	}
	slices.Sort(cols)
	return slices.Compact(cols)
}

func boxRow(cols columns, b span, left, fill, right, text string) string {
	n := b.right - b.left - 1 - ansi.StringWidth(text)
	return lifeRow(cols, b.left, left+text+strings.Repeat(fill, n)+right)
}

func drawStatements(d diagram, c []int, boxes map[int]span, out []string) []string {
	var stack []span
	for i, m := range d.statements {
		cols := columns{posts(c, stack), c, m.active}
		switch m.kind {
		case message:
			out = drawMessage(out, c, cols, m)
		case leftNote, rightNote, overNote:
			b := noteBounds(m, c)
			out = append(out, boxRow(cols, b, "┌", "─", "┐", ""))
			for _, s := range labelLines(m.label) {
				out = append(out, boxRow(cols, b, "│", " ", "│", " "+s))
			}
			out = append(out, boxRow(cols, b, "└", "─", "┘", ""), lifeRow(cols, -1, ""))
		case end:
			b := stack[len(stack)-1]
			out = append(out, boxRow(cols, b, "└", "─", "┘", ""))
			stack = stack[:len(stack)-1]
		default:
			b := boxes[i]
			left, fill, right := "┌", "─", "┐"
			if m.kind == alternative || m.kind == parallel || m.kind == option {
				b = stack[len(stack)-1]
				left, fill, right = "├", "┈", "┤"
			} else {
				stack = append(stack, b)
			}
			for _, s := range labelLines(caption(m)) {
				out = append(out, boxRow(cols, b, left, fill, right, s))
				left, right = "│", "│"
			}
		}
	}
	return out
}
