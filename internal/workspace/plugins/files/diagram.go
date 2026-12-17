// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"errors"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/mermaid"
)

// turnedNote is the row that tells a flowchart was drawn top-down although it
// was written left-to-right.
const turnedNote = "\x1b[2m(turned top-down to fit)\x1b[0m"

// Bound the source before parsing, since several preview blocks can render concurrently.
const (
	maxDiagramLines = 100
	maxDiagramBytes = 8 * 1024
)

// mermaidSource is what is inside a fenced block that was written as Mermaid,
// and whether text is such a block.
func mermaidSource(text string) (string, bool) {
	lines := strings.Split(text, "\n")
	fence := fenceOf(lines[0])
	if fence == "" {
		return "", false
	}
	info := strings.Fields(strings.TrimLeft(lines[0], " ")[len(fence):])
	if len(info) == 0 || !strings.EqualFold(info[0], "mermaid") {
		return "", false
	}
	end := closingFence(lines, 0)
	if closing := strings.TrimSpace(lines[end]); end > 0 && strings.HasPrefix(closing, fence) && strings.Trim(closing, fence[:1]) == "" {
		return strings.Join(lines[1:end], "\n"), true
	}
	return strings.Join(lines[1:], "\n"), true
}

// renderDiagram draws a Mermaid source in rows of at most width columns when
// that can be had. A flowchart written left-to-right that is wider than width
// is drawn top-down instead, as the same graph is a lot narrower that way.
func renderDiagram(source string, width int) (rows []string, err error) {
	defer func() {
		if recover() != nil { // a source the drawing cannot take shows as the code it is
			rows, err = nil, errors.New("diagram: the drawing failed")
		}
	}()
	if len(source) > maxDiagramBytes || strings.Count(source, "\n") >= maxDiagramLines {
		return nil, errors.New("diagram: the source is too long to draw")
	}
	out, err := mermaid.Render(source, width)
	if err != nil {
		return nil, err
	}
	turned := false
	if natural := widthOf(out); natural > width {
		if top, ok := topDown(source); ok {
			if again, err := mermaid.Render(top, width); err == nil && widthOf(again) < natural {
				out, turned = again, true
			}
		}
	}
	rows = trimBlank(cleanRows(strings.Join(out, "\n")))
	if len(rows) == 0 {
		return nil, errors.New("diagram: nothing was drawn")
	}
	for i, row := range rows {
		rows[i] = strings.TrimRight(row, " ")
	}
	if turned {
		rows = append(rows, turnedNote)
	}
	return rows, nil
}

// widthOf is the widest row of text, in columns.
func widthOf(rows []string) int {
	widest := 0
	for _, row := range rows {
		widest = max(widest, ansi.StringWidth(row))
	}
	return widest
}

// declaration is the index of the line that says what the diagram is, after the
// front matter, the blank lines and the comments; -1 when there is none.
func declaration(lines []string) int {
	i := 0
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		for i = 1; i < len(lines) && strings.TrimSpace(lines[i]) != "---"; i++ {
		}
		i++
	}
	for ; i < len(lines); i++ {
		if trimmed := strings.TrimSpace(lines[i]); trimmed != "" && !strings.HasPrefix(trimmed, "%%") {
			return i
		}
	}
	return -1
}

// topDown is source with a left-to-right flowchart turned top-down.
func topDown(source string) (string, bool) {
	lines := strings.Split(source, "\n")
	at := declaration(lines)
	if at < 0 {
		return source, false
	}
	fields := strings.Fields(strings.TrimRight(strings.TrimSpace(lines[at]), "; \t"))
	if len(fields) != 2 || (fields[0] != "graph" && fields[0] != "flowchart") || fields[1] != "LR" {
		return source, false
	}
	lines[at] = fields[0] + " TD"
	return strings.Join(lines, "\n"), true
}
