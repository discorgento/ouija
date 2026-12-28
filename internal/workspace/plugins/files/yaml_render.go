// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"sort"
	"strings"

	"github.com/discorgento/ouija/internal/theme"
)

// yamlRender draws the nodes of the documents as rows.
type yamlRender struct {
	rowWriter
	key, str, number, boolean, null string
}

// renderYAML draws the documents of a YAML file, or returns a one-line warning.
func renderYAML(src string, width int) previewDoc { return renderYAMLFile(src, width, true) }

// renderYAMLFile draws a YAML file: the summary of one whose first document
// describes an API, unless its tree is asked for, and the tree of any other.
func renderYAMLFile(src string, width int, tree bool) previewDoc {
	width = max(width, 1)
	if len(src) > maxRead {
		return previewDoc{width: width, warn: true, lines: []string{yamlSizeNote}}
	}
	docs := splitYAML(src)
	if len(docs) == 0 {
		return previewDoc{width: width, warn: true, lines: []string{"No YAML content."}}
	}
	r := yamlRender{
		rowWriter: rowWriter{doc: previewDoc{width: width, discrete: true}},
		key:       sgrColor(theme.Lavender), str: sgrColor(theme.Green), number: sgrColor(theme.Amber),
		boolean: sgrColor(theme.Pink), null: sgrColor(theme.Gray),
	}
	// Bound the initial allocation even for files made mostly of blank lines.
	lines := min(strings.Count(src, "\n")+1, 32<<10)
	r.doc.spans = make([]span, 0, lines)
	r.doc.lines = make([]string, 0, lines)
	for i := range docs {
		parser := yamlParser{lines: docs[i].lines}
		root := parser.document()
		if parser.err != nil && (parser.err.limit || len(docs) == 1) {
			// An API whose later documents stop its tree keeps the way back to the summary.
			return previewDoc{width: width, warn: true, api: r.doc.api, lines: []string{parser.err.message()}}
		}
		if i == 0 && parser.err == nil {
			dialect, version := apiVersion(root)
			if dialect != apiNone && !tree {
				note := ""
				if len(docs) > 1 {
					note = apiManyNote
				}
				return drawAPI(readAPI(root, dialect, version), note, width, maxLogRows)
			}
			r.doc.api = dialect != apiNone
		}
		if len(docs) > 1 {
			r.row(0)
			r.mark(docs[i].start)
			r.write(fmt.Sprintf("── document %d ──", i+1), r.null)
		}
		for _, note := range docs[i].notes {
			r.note(note, 0)
		}
		if parser.err != nil {
			r.note(yamlNote{parser.err.message(), docs[i].start}, 0)
			continue
		}
		r.root(root)
	}
	if r.cells > 0 {
		r.flush()
	}
	r.doc.spans[len(r.doc.spans)-1].rowTo = len(r.doc.lines)
	// Only tabs are left out of the rows, so one can part them for a single pass
	// through onlySGR; when anything else got in the way, each row goes alone.
	rows := strings.Split(onlySGR(strings.Join(r.doc.lines, "\t")), "\t")
	if len(rows) != len(r.doc.lines) {
		rows = make([]string, len(r.doc.lines))
		for i, row := range r.doc.lines {
			rows[i] = onlySGR(row)
		}
	}
	r.doc.lines = rows
	return r.doc
}

// clamp limits indentation to leave room for content.
func (r *yamlRender) clamp(indent int) int { return min(indent, max(r.doc.width-4, 0)) }

// row starts a new row at indent, unless the one in course is empty.
func (r *yamlRender) row(indent int) {
	if r.cells > 0 {
		r.flush()
	}
	r.indent = r.clamp(indent)
}

// mark records that what comes next starts on a line of the file.
func (r *yamlRender) mark(line int) {
	if n := len(r.doc.spans); n > 0 {
		last := &r.doc.spans[n-1]
		// A note can name a line above the value it came with; it stays on the span of the last.
		if line <= last.srcFrom {
			return
		}
		if r.cells > 0 {
			r.flush()
		}
		last.rowTo = len(r.doc.lines)
	}
	r.doc.spans = append(r.doc.spans, span{srcFrom: line, srcTo: line, rowFrom: len(r.doc.lines)})
}

// note puts a warning on rows of its own, which are drawn in amber.
func (r *yamlRender) note(n yamlNote, indent int) {
	r.row(indent)
	r.mark(n.line)
	first := len(r.doc.lines)
	r.write(n.text, "")
	r.flush()
	for i := first; i < len(r.doc.lines); i++ {
		r.doc.notes = append(r.doc.notes, i)
	}
}

// notes draws each warning at the supplied indentation.
func (r *yamlRender) notes(all []yamlNote, indent int) {
	for _, n := range all {
		r.note(n, indent)
	}
}

// ink selects the text color for a scalar class.
func (r *yamlRender) ink(class yamlClass) string {
	switch class {
	case yamlNumber:
		return r.number
	case yamlBool:
		return r.boolean
	case yamlNull:
		return r.null
	}
	return r.str
}

// root draws the value of a document.
func (r *yamlRender) root(n yamlNode) {
	switch n.kind {
	case yamlMap, yamlSeq:
		r.notes(n.notes, 0)
		r.container(n, 0, false)
	case yamlSkipped:
		r.notes(n.notes, 0)
	default:
		r.row(0)
		r.mark(n.line)
		if n.kind == yamlScalar && n.text == "" {
			r.write("null", r.null)
			r.notes(n.notes, 0)
			return
		}
		r.body(n, 0, false, true)
	}
}

// container draws a block mapping or sequence.
func (r *yamlRender) container(n yamlNode, indent int, inline bool) {
	if n.kind == yamlMap {
		r.mapping(n, indent, inline)
		return
	}
	r.sequence(n, indent, inline)
}

// mapping draws each key and its value in source order.
func (r *yamlRender) mapping(n yamlNode, indent int, inline bool) {
	for i, value := range n.items {
		key := n.keys[i]
		if !inline || i > 0 {
			r.row(indent)
		}
		r.mark(key.line)
		if key.text == "" {
			r.notes(value.notes, indent)
			continue
		}
		r.write(key.text, r.key)
		r.write(":", "")
		r.body(value, indent, false, false)
	}
}

// sequence draws each item after its dash and records the source line.
func (r *yamlRender) sequence(n yamlNode, indent int, inline bool) {
	for i, item := range n.items {
		if !inline || i > 0 {
			r.row(indent)
		}
		r.mark(n.keys[i].line)
		r.write("-", "")
		r.body(item, indent, true, false)
	}
}

// body draws a value after the marker of its owner, "key:" or "-", is on the
// row. A container hangs from the dash on the same row; under a key it goes
// to the rows below.
func (r *yamlRender) body(v yamlNode, indent int, dash, bare bool) {
	child := indent + 2
	switch v.kind {
	case yamlMap, yamlSeq:
		if dash && len(v.notes) == 0 {
			r.write(" ", "")
			r.indent = r.clamp(child)
			r.container(v, child, true)
			return
		}
		r.notes(v.notes, child)
		r.container(v, child, false)
	case yamlBlock:
		if !bare {
			r.write(" ", "")
		}
		r.write(v.header, "")
		r.notes(v.notes, child)
		for _, line := range v.rows {
			r.row(child)
			r.mark(line.line)
			if line.text == "" {
				r.flush()
				continue
			}
			r.write(line.text, r.str)
		}
	case yamlSkipped:
		r.notes(v.notes, child)
	default:
		if !bare && (v.text != "" || v.kind != yamlScalar) {
			r.write(" ", "")
		}
		r.inline(v)
		r.notes(v.notes, child)
	}
}

// inline draws a scalar or a flow collection on the row in course.
func (r *yamlRender) inline(v yamlNode) {
	switch v.kind {
	case yamlFlowSeq, yamlFlowMap:
		open, closing := "[", "]"
		if v.kind == yamlFlowMap {
			open, closing = "{", "}"
		}
		r.write(open, "")
		for i, item := range v.items {
			if i > 0 {
				r.write(", ", "")
			}
			if v.kind == yamlFlowMap {
				r.write(v.keys[i].text, r.key)
				if item.kind == yamlScalar && item.text == "" {
					continue
				}
				r.write(": ", "")
			}
			r.inline(item)
		}
		r.write(closing, "")
	default:
		if v.text != "" {
			r.write(v.text, r.ink(v.class))
		}
	}
}

// isNote reports whether a row of the preview is a warning.
func (d previewDoc) isNote(row int) bool {
	i := sort.SearchInts(d.notes, row)
	return i < len(d.notes) && d.notes[i] == row
}
