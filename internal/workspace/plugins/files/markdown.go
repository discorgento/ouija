// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

// mdBlock is a piece of a Markdown file that is rendered on its own: a heading,
// a paragraph, a table, a code block, or one item of a list.
type mdBlock struct {
	from, to int    // the lines of the file it takes, from 0, both in
	text     string // what is rendered: those lines, or the front matter as YAML
	item     bool   // an item of a list
	heading  bool   // a heading
}

// isMarkdown tells the files that get the preview and the wrapped editor.
func isMarkdown(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown":
		return true
	}
	return false
}

// mdParser reads Markdown the way the renderer does: with GitHub's tables, task
// lists and strikethrough.
var mdParser = goldmark.New(goldmark.WithExtensions(extension.GFM)).Parser()

// mdBlocks cuts source, which has only \n for line breaks, into blocks in order.
func mdBlocks(source string) []mdBlock {
	lines := strings.Split(source, "\n")
	// Front matter is not Markdown: read as such, its first --- is a rule and its
	// keys a heading. It is shown as YAML instead.
	if len(lines) > 1 && strings.TrimRight(lines[0], " \t") == "---" {
		for i := 1; i < len(lines); i++ {
			if strings.TrimRight(lines[i], " \t") != "---" {
				continue
			}
			front := mdBlock{from: 0, to: i, text: "```yaml\n" + strings.Join(lines[1:i], "\n") + "\n```"}
			return append([]mdBlock{front}, blocksOf(lines[i+1:], i+1)...)
		}
	}
	return blocksOf(lines, 0)
}

// blocksOf cuts lines, which start at line base of the file, into blocks.
func blocksOf(lines []string, base int) []mdBlock {
	source := []byte(strings.Join(lines, "\n"))
	starts := lineStarts(source)
	doc := mdParser.Parse(text.NewReader(source))
	var units []ast.Node
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		if list, ok := n.(*ast.List); ok { // a long list is cut by its items
			for item := list.FirstChild(); item != nil; item = item.NextSibling() {
				units = append(units, item)
			}
			continue
		}
		units = append(units, n)
	}
	// The line each begins at, and the last one it surely has.
	begin := make([]int, len(units))
	last := make([]int, len(units))
	for i, n := range units {
		begin[i] = beginOf(n, source, starts, lines)
		if begin[i] < 0 { // a rule or an empty fence has no text: it is the next thing there is
			prev := -1
			if i > 0 {
				prev = last[i-1]
			}
			begin[i] = nextFilled(lines, prev+1)
		}
		last[i] = max(lastOf(n, source, starts, lines, begin[i]), begin[i])
	}
	var blocks []mdBlock
	for i, n := range units {
		to := len(lines) - 1
		if i+1 < len(units) {
			to = begin[i+1] - 1
		}
		for to > begin[i] && strings.TrimSpace(lines[to]) == "" {
			to--
		}
		if begin[i] < 0 || begin[i] >= len(lines) || strings.TrimSpace(lines[begin[i]]) == "" {
			continue
		}
		_, item := n.(*ast.ListItem)
		_, heading := n.(*ast.Heading)
		blocks = append(blocks, mdBlock{
			from: base + begin[i], to: base + to,
			text: strings.Join(lines[begin[i]:to+1], "\n"), item: item, heading: heading,
		})
	}
	return blocks
}

// lineStarts is the offset each line of source begins at.
func lineStarts(source []byte) []int {
	starts := []int{0}
	for i, c := range source {
		if c == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}

// lineAt is the line that holds an offset of the source.
func lineAt(starts []int, offset int) int {
	return sort.Search(len(starts), func(i int) bool { return starts[i] > offset }) - 1
}

// nextFilled is the first line from i on that has something on it, or past the
// end.
func nextFilled(lines []string, i int) int {
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	return i
}

// firstOffset is where the text of a node begins in the source, or -1 for a node
// that holds none.
func firstOffset(n ast.Node) int {
	if t, ok := n.(*ast.Text); ok {
		return t.Segment.Start
	}
	if n.Type() == ast.TypeBlock {
		if segments := n.Lines(); segments != nil && segments.Len() > 0 {
			return segments.At(0).Start
		}
	}
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		if at := firstOffset(c); at >= 0 {
			return at
		}
	}
	return -1
}

// lastOffset is where the text of a node ends in the source, or -1 for a node
// that holds none.
func lastOffset(n ast.Node) int {
	for c := n.LastChild(); c != nil; c = c.PreviousSibling() {
		if at := lastOffset(c); at >= 0 {
			return at
		}
	}
	if t, ok := n.(*ast.Text); ok {
		return t.Segment.Stop - 1
	}
	if n.Type() == ast.TypeBlock {
		if segments := n.Lines(); segments != nil && segments.Len() > 0 {
			return segments.At(segments.Len()-1).Stop - 1
		}
	}
	return -1
}

// beginOf is the line a node begins at, or -1 if it holds no text.
func beginOf(n ast.Node, source []byte, starts []int, lines []string) int {
	at := firstOffset(n)
	if at < 0 {
		return -1
	}
	line := lineAt(starts, at)
	if _, ok := n.(*ast.FencedCodeBlock); ok { // the text is what is inside: the fence is above it
		for line > 0 && fenceOf(lines[line]) == "" {
			line--
		}
	}
	return line
}

// lastOf is the last line of a node that it surely takes, from where it begins.
func lastOf(n ast.Node, source []byte, starts []int, lines []string, begin int) int {
	if _, ok := n.(*ast.FencedCodeBlock); ok {
		return closingFence(lines, begin)
	}
	if at := lastOffset(n); at >= 0 {
		return lineAt(starts, at)
	}
	return begin
}

// fenceOf is the fence a line opens a code block with, or "".
func fenceOf(line string) string {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 {
		return ""
	}
	for _, mark := range []byte{'`', '~'} {
		run := len(trimmed) - len(strings.TrimLeft(trimmed, string(mark)))
		if run >= 3 {
			return trimmed[:run]
		}
	}
	return ""
}

// closingFence is the line that closes the code block that opens at line begin,
// or the last line if it is never closed.
func closingFence(lines []string, begin int) int {
	open := fenceOf(lines[begin])
	if open == "" {
		return begin
	}
	for i := begin + 1; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if strings.HasPrefix(trimmed, open) && strings.Trim(trimmed, open[:1]) == "" {
			return i
		}
	}
	return len(lines) - 1
}
