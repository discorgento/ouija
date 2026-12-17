// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package mermaid

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

var lineBreak = regexp.MustCompile(`(?i)<br ?/?>`)

func labelLines(s string) []string {
	return strings.Split(lineBreak.ReplaceAllString(s, "\n"), "\n")
}

func labelWidth(s string) int {
	w := 0
	for _, line := range labelLines(s) {
		w = max(w, ansi.StringWidth(line))
	}
	return w
}

type span struct{ left, right int }

// Shorter spans fix their minimum gaps first. Longer spans add slack only at their right edge.
func centres(d diagram) []int {
	c := make([]int, len(d.people))
	widths := make([]int, len(c))
	for i, p := range d.people {
		// Two borders and two spaces surround a participant name.
		widths[i] = labelWidth(p.label) + 4
		left := (widths[i] - 1) / 2
		c[i] = left
		if i > 0 {
			c[i] += c[i-1] + widths[i-1] - (widths[i-1]-1)/2 + 1
		}
	}
	needs := map[span]int{}
	for _, m := range d.statements {
		if m.kind != message && !m.kind.isNote() {
			continue
		}
		a, b := min(m.from, m.to), max(m.from, m.to)
		// Leave padding around the label and space for the arrow head.
		need := labelWidth(m.label) + 4
		if m.kind == overNote {
			// A shared note can overhang both lifelines.
			if a != b {
				continue
			}

			// Reserve half the centred box on each side, plus a clear column.
			if a > 0 {
				key := span{a - 1, a}
				needs[key] = max(needs[key], (need-1)/2+2)
			}
			if a+1 < len(c) {
				key := span{a, a + 1}
				needs[key] = max(needs[key], need/2+2)
			}
			continue
		}
		if m.kind == leftNote {
			if a == 0 {
				continue
			}
			a--
			need += 3
		} else if a == b {
			b++
			if b == len(c) {
				continue
			}
			// Keep the return loop clear of the next lifeline.
			need = max(6, need)
			if m.kind == rightNote {
				need += 3
			}
		}
		key := span{a, b}
		needs[key] = max(needs[key], need)
	}
	spans := make([]span, 0, len(needs))
	for key := range needs {
		spans = append(spans, key)
	}
	slices.SortFunc(spans, func(a, b span) int {
		if diff := (a.right - a.left) - (b.right - b.left); diff != 0 {
			return diff
		}
		return a.left - b.left
	})
	for _, s := range spans {
		extra := needs[s] - (c[s.right] - c[s.left])
		if extra > 0 {
			for i := s.right; i < len(c); i++ {
				c[i] += extra
			}
		}
	}
	return c
}

type row struct {
	strings.Builder
	column int
}

func (r *row) put(column int, s string) {
	r.WriteString(strings.Repeat(" ", column-r.column))
	r.WriteString(s)
	r.column = column + ansi.StringWidth(s)
}

func headers(d diagram, c []int) []string {
	height := 1
	labels := make([][]string, len(c))
	for i, p := range d.people {
		labels[i] = labelLines(p.label)
		height = max(height, len(labels[i]))
	}
	rows := make([]row, height+2)
	for i, p := range d.people {
		w := labelWidth(p.label) + 2
		left := c[i] - (w+1)/2
		rows[0].put(left, "┌"+strings.Repeat("─", w)+"┐")
		for j := range height {
			s := ""
			if j < len(labels[i]) {
				s = labels[i][j]
			}
			rows[j+1].put(left, "│ "+s+strings.Repeat(" ", w-1-ansi.StringWidth(s))+"│")
		}
		k := c[i] - left - 1
		rows[height+1].put(left, "└"+strings.Repeat("─", k)+"┬"+strings.Repeat("─", w-k-1)+"┘")
	}
	out := make([]string, len(rows))
	for i := range rows {
		out[i] = rows[i].String()
	}
	return out
}

type columns struct {
	posts, centres []int
	active         uint32
}

func (c columns) stroke(col int) string {
	if c.active != 0 {
		if i, ok := slices.BinarySearch(c.centres, col); ok && c.active&(1<<i) != 0 {
			return "┃"
		}
	}
	return "│"
}
func lifeRow(c columns, start int, s string) string {
	var r row
	for _, col := range c.posts {
		if start >= 0 && start <= col {
			r.put(start, s)
			start = -1
		}
		if col >= r.column {
			r.put(col, c.stroke(col))
		}
	}
	if start >= 0 {
		r.put(start, s)
	}
	return strings.TrimRight(r.String(), " ")
}

func arrowParts(arrow string, reverse bool) (string, string) {
	line := "─"
	if strings.HasPrefix(arrow, "--") {
		line = "┈"
	}
	head := line
	switch {
	case strings.HasSuffix(arrow, ">>"):
		head = "►"
		if reverse {
			head = "◄"
		}
	case strings.HasSuffix(arrow, "x"):
		head = "x"
	case strings.HasSuffix(arrow, ")"):
		head = "»"
		if reverse {
			head = "«"
		}
	}
	return line, head
}

// Render draws a Mermaid source as rows of text no wider than width columns
// when that can be had; the rows have no trailing spaces and no control characters.
func Render(source string, width int) ([]string, error) {
	for raw := range strings.SplitSeq(source, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		switch strings.Fields(line)[0] {
		case "graph", "flowchart":
			g, err := parseFlow(source)
			if err != nil {
				return nil, err
			}
			if g.direction != "TD" {
				return nil, fmt.Errorf("line 1: %w", ErrUnsupported)
			}
			return drawFlow(g), nil
		}
		break
	}
	d, err := parse(source)
	if err != nil {
		return nil, err
	}
	if len(d.people) == 0 {
		return nil, fmt.Errorf("line %d: %w", d.declaration, ErrUnsupported)
	}
	d, layout := fit(d, width)
	c := layout.centres
	out := headers(d, c)
	if d.title != "" {
		var title []string
		for _, line := range labelLines(d.title) {
			title = append(title, strings.Repeat(" ", max(0, (ansi.StringWidth(out[0])-ansi.StringWidth(line))/2))+strings.TrimRight(line, " "))
		}
		out = append(append(title, ""), out...)
	}
	out = append(out, lifeRow(columns{posts: c, centres: c, active: d.initial}, -1, ""))
	return drawStatements(d, c, layout.frames, out), nil
}

func drawMessage(out []string, c []int, cols columns, m statement) []string {
	from, to := c[m.from], c[m.to]
	left := min(from, to)
	if m.label != "" {
		cols.active = m.before
		for _, s := range labelLines(m.label) {
			// One blank cell separates the label from the lifeline.
			out = append(out, lifeRow(cols, left+2, s))
		}
	}
	cols.active = m.active
	line, head := arrowParts(m.arrow, from >= to)
	sourceLeft, sourceRight := "├", "┤"
	if cols.stroke(from) == "┃" {
		sourceLeft, sourceRight = "┠", "┨"
	}
	if from == to {
		// The loop turns three columns beyond its lifeline.
		out = append(out, lifeRow(cols, left, sourceLeft+line+line+"┐"), lifeRow(cols, left+3, "│"), lifeRow(cols, left, cols.stroke(to)+head+line+"┘"))
	} else {
		body := strings.Repeat(line, max(from, to)-left-2)
		arrow := sourceLeft + body + head
		if from > to {
			arrow = cols.stroke(to) + head + body + sourceRight
		}
		// Crossings keep intermediate lifelines visible through the arrow.
		strokes := []rune(arrow)
		for _, col := range c {
			if col > left && col < max(from, to) {
				strokes[col-left] = '┼'
			}
		}
		out = append(out, lifeRow(cols, left, string(strokes)))
	}
	cols.active = m.after
	return append(out, lifeRow(cols, -1, ""))
}
