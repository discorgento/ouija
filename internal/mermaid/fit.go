// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package mermaid

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

type layout struct {
	centres []int
	frames  map[int]span
	width   int
}

func measure(d diagram) layout {
	c := centres(d)
	boxes, margin := frames(d, c)
	last := len(c) - 1
	headerWidth := labelWidth(d.people[last].label) + 4
	right := c[last] + headerWidth/2
	for _, b := range boxes {
		right = max(right, b.right)
	}
	for _, m := range d.statements {
		if m.kind.isNote() {
			right = max(right, noteBounds(m, c).right)
		}
		if m.kind == message && m.from == m.to {
			right = max(right, c[m.from]+max(3, 1+labelWidth(m.label)))
		}
	}
	for i := range c {
		c[i] += margin
	}
	for i, b := range boxes {
		boxes[i] = span{b.left + margin, b.right + margin}
	}
	return layout{c, boxes, right + margin + 1}
}

func wrapLabel(label string, limit int) string {
	var lines []string
	for _, s := range labelLines(label) {
		if ansi.StringWidth(s) <= limit {
			lines = append(lines, s)
			continue
		}
		var line strings.Builder
		used := 0
		for word := range strings.FieldsSeq(s) {
			w := ansi.StringWidth(word)
			if used > 0 && used+1+w > limit {
				lines = append(lines, line.String())
				line.Reset()
				used = 0
			}
			if used > 0 {
				line.WriteByte(' ')
				used++
			}
			if w > limit {
				for len(word) > 0 {
					chunk, _ := ansi.FirstGraphemeCluster(word, ansi.GraphemeWidth)
					cw := ansi.StringWidth(chunk)
					if used > 0 && used+cw > limit {
						lines = append(lines, line.String())
						line.Reset()
						used = 0
					}
					line.WriteString(chunk)
					used += cw
					word = word[len(chunk):]
				}
				continue
			}
			line.WriteString(word)
			used += w
		}
		lines = append(lines, line.String())
	}
	return strings.Join(lines, "\n")
}

func wrapped(d diagram, limit int) diagram {
	d.statements = slices.Clone(d.statements)
	for i, m := range d.statements {
		if m.kind == message || m.kind.isNote() {
			d.statements[i].label = wrapLabel(m.label, limit)
		}
	}
	return d
}

func fit(d diagram, width int) (diagram, layout) {
	natural := measure(d)
	if natural.width <= width {
		return d, natural
	}
	best := wrapped(d, 1)
	drawing := measure(best)
	target := max(width, drawing.width)
	if natural.width <= target {
		return d, natural
	}
	// Keep as much label text together as the available columns allow.
	lo, hi := 2, min(natural.width, target)
	for lo <= hi {
		mid := lo + (hi-lo)/2
		trial := wrapped(d, mid)
		size := measure(trial)
		if size.width <= target {
			best, drawing = trial, size
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return best, drawing
}
