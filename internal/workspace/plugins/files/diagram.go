// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/diagram"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/render"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/mermaid"
)

// turnedNote is the row that tells a flowchart was drawn top-down although it
// was written left-to-right.
const turnedNote = "\x1b[2m(turned top-down to fit)\x1b[0m"

// flowArrows are the link operators of a flowchart; a line that starts or ends
// with one has a node missing.
var flowArrows = []string{"-->", "---", "==>", "-.->", "-.-", "--", "==", "-."}

// labelAtEnd is the label of a link when the node after it is missing.
var labelAtEnd = regexp.MustCompile(`\|[^|]*\|\s*$`)

// quoted is a quoted label, where brackets are text and not shape.
var quoted = regexp.MustCompile(`"[^"]*"`)

// pipeLabel is the label written between bars on a link, where brackets are text.
var pipeLabel = regexp.MustCompile(`\|[^|]*\|`)

// asymmetric is the shape that opens with a node name and a ">" and closes with
// a "]", which has no "[" to match.
var asymmetric = regexp.MustCompile(`[A-Za-z0-9_]>[^\]]*\]`)

// linkOperator is a link of a flowchart, in any of its strokes.
var linkOperator = regexp.MustCompile(`-\.+->|-\.-|-{2,}>?|={2,}>?`)

// What a diagram may ask of the drawing. The drawing grows faster than the
// source and the preview draws again at every change of width or of text, because
// the cache is by both, so a diagram that is too big must stay as code instead
// of making the preview lag or take the memory of the machine. Measured in the
// drawing of a flowchart (time, and the most memory the process held):
// 60 links, one hub to sixty nodes: 125 ms and 125 MB; 98 links of the same
// shape: 356 ms and 316 MB; 399 links in a single line of 3.5 KB: 1.05 s and
// 1.1 GB; one label of 200 KB: 343 ms and 300 MB. The number of lines alone does
// not bound it, as one line can hold hundreds of links. A hand-written flow of
// services is far under these.
const (
	maxDiagramLines = 100
	maxDiagramBytes = 8 * 1024
	maxFlowLinks    = 60
)

// diagramLock lets one diagram be drawn at a time: the preview renders its blocks in
// several goroutines, and the biggest drawing allowed still takes memory that
// several of them at once would add up.
var diagramLock sync.Mutex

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
	out, err := drawForPreview(source, width)
	if err != nil {
		return nil, err
	}
	turned := false
	if widthOf(out) > width {
		if top, ok := topDown(source); ok {
			if again, err := drawForPreview(top, width); err == nil && widthOf(again) < widthOf(out) {
				out, turned = again, true
			}
		}
	}
	rows = trimBlank(cleanRows(out))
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

func drawForPreview(source string, width int) (string, error) {
	lines := strings.Split(source, "\n")
	if at := declaration(lines); at >= 0 {
		kind := strings.Fields(lines[at])[0]
		flowchart := kind == "flowchart" || kind == "graph"
		if flowchart && len(linkOperator.FindAllStringIndex(quoted.ReplaceAllString(source, ""), -1)) > maxFlowLinks {
			return "", errors.New("diagram: the flowchart has too many links to draw")
		}
		if kind == "sequenceDiagram" || flowchart {
			rows, err := mermaid.Render(source, width)
			if err == nil {
				return strings.Join(rows, "\n"), nil
			}
			if !errors.Is(err, mermaid.ErrUnsupported) {
				return "", err
			}
		}
	}
	cleaned, err := cleanFlowchart(source)
	if err != nil {
		return "", err
	}
	return drawDiagram(cleaned)
}

// drawDiagram is the drawing of source, in Unicode and without colors.
func drawDiagram(source string) (string, error) {
	diagramLock.Lock()
	defer diagramLock.Unlock()
	out, _, err := render.RenderDiagramWithStatus(source, diagram.DefaultConfig())
	if err != nil {
		return "", fmt.Errorf("diagram: %w", err)
	}
	return out, nil
}

// widthOf is the widest row of text, in columns.
func widthOf(text string) int {
	widest := 0
	for _, row := range strings.Split(text, "\n") {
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
	if len(fields) != 2 || (fields[0] != "graph" && fields[0] != "flowchart") || (fields[1] != "LR" && fields[1] != "RL") {
		return source, false
	}
	lines[at] = fields[0] + " TD"
	return strings.Join(lines, "\n"), true
}

// cleanFlowchart is source with the ";" that ends each line of a flowchart left
// out, as Mermaid allows it and the drawing would keep it in the name of the
// node. A flowchart with a link that has no node at one end, a shape that is not
// closed or two statements on a line is refused: the drawing takes such a line
// without a word and draws something else, and a wrong diagram is worse than the
// code it came from. Another kind of diagram comes back as it was.
func cleanFlowchart(source string) (string, error) {
	lines := strings.Split(source, "\n")
	at := declaration(lines)
	if at < 0 {
		return source, nil
	}
	if kind := strings.Fields(lines[at]); len(kind) == 0 || (kind[0] != "graph" && kind[0] != "flowchart") {
		return source, nil
	}
	for i := at + 1; i < len(lines); i++ {
		lines[i] = strings.TrimRight(lines[i], "; \t\r")
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" || strings.HasPrefix(trimmed, "%%") {
			continue
		}
		if strings.Contains(quoted.ReplaceAllString(trimmed, ""), ";") {
			return "", fmt.Errorf("diagram: two statements on one line in %q", trimmed)
		}
		if unclosed(trimmed) {
			return "", fmt.Errorf("diagram: a shape is not closed in %q", trimmed)
		}
		if loose(trimmed) {
			return "", fmt.Errorf("diagram: a link has no node at one end in %q", trimmed)
		}
	}
	return strings.Join(lines, "\n"), nil
}

// unclosed tells whether a line has a bracket that is never closed, or one
// closed that was never opened.
func unclosed(line string) bool {
	line = asymmetric.ReplaceAllString(pipeLabel.ReplaceAllString(quoted.ReplaceAllString(line, ""), ""), "")
	for _, pair := range []string{"[]", "()", "{}"} {
		if strings.Count(line, pair[:1]) != strings.Count(line, pair[1:]) {
			return true
		}
	}
	return false
}

// loose tells whether a line is a link with nothing before or after it.
func loose(line string) bool {
	line = strings.TrimSpace(labelAtEnd.ReplaceAllString(line, ""))
	for _, arrow := range flowArrows {
		if strings.HasPrefix(line, arrow) || strings.HasSuffix(line, arrow) {
			return true
		}
	}
	return false
}
