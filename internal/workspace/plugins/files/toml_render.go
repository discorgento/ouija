// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"math"
	"strconv"
	"strings"

	"github.com/discorgento/ouija/internal/theme"
)

const (
	tomlSizeNote  = "TOML preview limited to 1 MiB."
	tomlEmptyNote = "No TOML content."

	// maxTOMLRows is the most rows a preview draws, as many as a log: 1 MiB of a
	// list would draw half a million. Past it a note says from which line to read
	// in the source.
	maxTOMLRows = maxLogRows

	// tomlIndent is the cells that the keys of a table, the items of a list and
	// the lines of a text go in from what they belong to.
	tomlIndent = 2

	// tomlIndentShare is the part of the width, half, that indentation may take,
	// so that a deep list leaves room for its items.
	tomlIndentShare = 2

	// maxTOMLCellBytes is the most bytes a cell is expected to take when a value
	// is measured: a character has up to four, and an emoji made of several,
	// joined, about a dozen a cell. Text with more than that for each cell left
	// is taken as too long without being read, since every list around a long
	// text asks whether it fits.
	maxTOMLCellBytes = 16
)

// renderTOML draws the statements of a TOML file in source order.
func renderTOML(src string, width int) previewDoc { return drawTOML(src, width, maxTOMLRows) }

// drawTOML is renderTOML with the most rows to draw.
func drawTOML(src string, width, limit int) previewDoc {
	width = max(width, 1)
	if len(src) > maxRead {
		return previewDoc{width: width, warn: true, lines: []string{tomlSizeNote}}
	}
	// A byte that is not text could be read by a terminal as a control.
	src = strings.ToValidUTF8(strings.TrimPrefix(src, bom), "\ufffd")
	d := newTOMLDrawing(width, limit, len(src), strings.Count(src, "\n")+1)
	document := newTOMLDocument(src)
	for {
		item, ok := document.next()
		if !ok || !d.statement(item) {
			return d.finish()
		}
	}
}

// tomlDrawing draws the statements of a file. The rows go to one buffer, parted
// by tabs, which no row has: cleanText and quotedText leave none.
type tomlDrawing struct {
	jsonInks
	date, title string // the other colors

	doc     previewDoc
	out     strings.Builder
	rows    int
	limit   int    // rows to draw before the note that ends the preview
	stopped bool   // a row was refused: there is more than the limit
	spaces  string // the most a row is indented
	indent  int    // of the rows to come
	base    int    // of the pairs, which a header sets
	open    bool   // a row is in course
	cells   int    // taken on it, indentation included
	wrap    []string
}

// newTOMLDrawing is a drawing with room for a file of that many bytes and lines.
func newTOMLDrawing(width, limit, size, lines int) *tomlDrawing {
	d := &tomlDrawing{
		jsonInks: newJSONInks(), date: sgrColor(theme.Orange), title: "\x1b[1m" + sgrColor(theme.Lavender),
		limit: limit, spaces: strings.Repeat(" ", width/tomlIndentShare),
	}
	// Bound the initial allocation even for files made mostly of blank lines.
	d.doc = previewDoc{width: width, discrete: true, spans: make([]span, 0, min(lines, 32<<10))}
	// Room for the two colors of a pair, so that a long file is not copied as it
	// grows, and no more than 8 MiB for one of blank lines.
	d.out.Grow(min(size+lines*2*len(d.key+csvReset), 8<<20))
	return d
}

// statement draws a statement with a span of its own, and reports whether the
// limit let all of it through. The blank row before a header goes with the
// statement above, so that going to the header brings the header.
func (d *tomlDrawing) statement(item tomlItem) bool {
	header := item.kind == tomlHeader || item.kind == tomlEntry
	if header && d.rows > 0 && d.rows < d.limit {
		d.end()
	}
	d.close()
	d.doc.spans = append(d.doc.spans, span{srcFrom: item.line, srcTo: item.last, rowFrom: d.rows})
	switch {
	case header:
		d.header(item)
	case item.kind == tomlPair:
		d.pair(item)
	}
	if item.err != "" {
		d.note(item.err)
	}
	if !d.stopped {
		return true
	}
	// The note that says so goes past the limit.
	d.stopped, d.limit = false, math.MaxInt
	d.note(csvLimitNote("TOML", item.line+1))
	return false
}

// close ends the span in course at the last row drawn.
func (d *tomlDrawing) close() {
	if n := len(d.doc.spans); n > 0 {
		d.doc.spans[n-1].rowTo = d.rows
	}
}

// finish is the preview of what was drawn.
func (d *tomlDrawing) finish() previewDoc {
	if len(d.doc.spans) == 0 {
		return previewDoc{width: d.doc.width, warn: true, lines: csvWrap(nil, tomlEmptyNote, d.doc.width)}
	}
	d.close()
	d.doc.lines = strings.Split(onlySGR(d.out.String()), "\t")
	return d.doc
}

// begin starts a row indented by indent cells, unless the preview has all the
// rows it draws.
func (d *tomlDrawing) begin(indent int) bool {
	if d.rows >= d.limit {
		d.stopped = true
	}
	if d.stopped {
		return false
	}
	if d.rows > 0 {
		d.out.WriteByte('\t')
	}
	d.rows++
	d.out.WriteString(d.spaces[:indent])
	d.open, d.cells = true, indent
	return true
}

// end ends the row in course, or draws a blank one when there is none.
func (d *tomlDrawing) end() {
	if !d.open {
		d.begin(0)
	}
	d.open = false
}

// put writes s in one color, on as many rows as it takes, up to the limit.
func (d *tomlDrawing) put(s, ink string) {
	for len(s) > 0 && (d.open || d.begin(d.indent)) {
		end := d.cut(s)
		if end > 0 {
			d.out.WriteString(ink)
			d.out.WriteString(s[:end])
			if ink != "" {
				d.out.WriteString(csvReset)
			}
		}
		if s = s[end:]; s != "" {
			d.end()
		}
	}
}

// cut takes the cells that the row in course has for s, and returns the bytes
// that go on it: at least one character when the row has only its indentation.
func (d *tomlDrawing) cut(s string) int {
	end := 0
	for end < len(s) {
		size, cells := logGlyph(s[end:])
		if d.cells+cells > d.doc.width && d.cells > d.indent {
			break
		}
		d.cells += cells
		end += size
	}
	return end
}

// note puts a warning on rows of its own, which are drawn in amber.
func (d *tomlDrawing) note(text string) {
	d.wrap = csvWrap(d.wrap[:0], text, d.doc.width)
	for _, row := range d.wrap {
		if !d.begin(0) {
			return
		}
		d.doc.notes = append(d.doc.notes, d.rows-1)
		d.out.WriteString(row)
		d.end()
	}
}

// header draws the name of a table, or of an entry of an array of tables with
// its number. The pairs that follow are indented under it.
func (d *tomlDrawing) header(item tomlItem) {
	d.in(0)
	d.base = tomlIndent
	name := cleanText(item.key)
	if item.kind == tomlHeader {
		d.put("["+name+"]", d.title)
	} else {
		d.put("[["+name+"]]", d.title)
		if item.number > 0 {
			d.put(" #"+strconv.Itoa(item.number), d.null)
		}
	}
	d.end()
}

// pair draws a key and its value.
func (d *tomlDrawing) pair(item tomlItem) {
	d.in(d.base)
	d.member(item.key)
	d.value(item.value, d.base, "")
}

// member draws a key and the sign after it.
func (d *tomlDrawing) member(key string) {
	d.put(cleanText(key), d.key)
	d.put(" = ", "")
}

// in sets the indentation of the rows to come.
func (d *tomlDrawing) in(indent int) { d.indent = min(indent, len(d.spaces)) }

// value draws a value after its key, or as an item of a list, and ends its last
// row. indent is where the row in course starts and trail the comma of an item.
// A list or an inline table that does not fit on the row opens one item per row.
func (d *tomlDrawing) value(n tomlNode, indent int, trail string) {
	used := d.indent
	if d.open {
		used = d.cells
	}
	switch {
	case n.kind == tomlText && strings.Contains(n.text, "\n"):
		d.text(n.text, indent)
		return
	case len(n.items) == 0 || tomlLeft(n, d.doc.width-used-len(trail)) >= 0:
		d.inline(n)
		d.put(trail, "")
		d.end()
		return
	}
	open, closing := tomlBrackets(n.kind)
	d.put(open, "")
	d.end()
	for i, item := range n.items {
		if d.stopped {
			return
		}
		d.in(indent + tomlIndent)
		if n.kind == tomlInline {
			d.member(n.keys[i])
		}
		d.value(item, indent+tomlIndent, ",")
	}
	d.in(indent)
	d.put(closing+trail, "")
	d.end()
}

// text draws a text of several lines under the quotes that open it. The line
// break that ends it is not drawn as one more line. No comma follows it in a
// list, since it would read as part of the text.
func (d *tomlDrawing) text(text string, indent int) {
	d.put(`"""`, d.null)
	d.end()
	d.in(indent + tomlIndent)
	text = strings.TrimSuffix(text, "\n")
	for more := true; more && !d.stopped; {
		var line string
		line, text, more = strings.Cut(text, "\n")
		d.put(cleanText(line), d.str)
		d.end()
	}
}

// inline draws a value on the row in course.
func (d *tomlDrawing) inline(n tomlNode) {
	if n.kind != tomlArray && n.kind != tomlInline {
		d.put(tomlShown(n), d.ink(n.kind))
		return
	}
	open, closing := tomlBrackets(n.kind)
	if n.kind == tomlInline && len(n.items) > 0 {
		open, closing = "{ ", " }"
	}
	d.put(open, "")
	for i, item := range n.items {
		if i > 0 {
			d.put(", ", "")
		}
		if n.kind == tomlInline {
			d.member(n.keys[i])
		}
		d.inline(item)
	}
	d.put(closing, "")
}

// ink is the color of a value that is not a list or an inline table.
func (d *tomlDrawing) ink(kind tomlKind) string {
	switch kind {
	case tomlNumber:
		return d.number
	case tomlBool:
		return d.boolean
	case tomlDate:
		return d.date
	}
	return d.str
}

// tomlBrackets are the ones around a list or an inline table.
func tomlBrackets(kind tomlKind) (open, closing string) {
	if kind == tomlInline {
		return "{", "}"
	}
	return "[", "]"
}

// tomlShown is a value that is not a list or an inline table as it is drawn on
// a row. The escapes of a string stay visible, except in a literal one, which
// has none.
func tomlShown(n tomlNode) string {
	switch n.kind {
	case tomlString, tomlText:
		return quotedText(n.text, '"')
	case tomlLiteral:
		return quotedText(n.text, '\'')
	}
	return cleanText(n.text)
}

// tomlLeft is what is left of a row with room for left cells after n is drawn
// on it by inline, or less than zero when n does not fit. It stops there, so a
// long list costs no more than a row.
func tomlLeft(n tomlNode, left int) int {
	if n.kind != tomlArray && n.kind != tomlInline {
		if len(n.text) > left*maxTOMLCellBytes {
			return -1
		}
		return left - csvCells(tomlShown(n))
	}
	left -= len("[]")
	if n.kind == tomlInline && len(n.items) > 0 {
		left -= len("  ")
	}
	for i, item := range n.items {
		if i > 0 {
			left -= len(", ")
		}
		if n.kind == tomlInline {
			if len(n.keys[i]) > left*maxTOMLCellBytes {
				return -1
			}
			left -= csvCells(cleanText(n.keys[i])) + len(" = ")
		}
		if left < 0 {
			return left
		}
		if left = tomlLeft(item, left); left < 0 {
			return left
		}
	}
	return left
}
