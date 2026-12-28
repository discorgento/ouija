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
	// apiManyNote is the note of a YAML file with more than one document.
	apiManyNote = "Only the first document is shown."

	// apiTreeNote ends the components, of which only counts are drawn.
	apiTreeNote = "Open tree to see them."

	// apiIndent is the cells that the methods of a path, and what does not fit
	// beside the thing it belongs to, go in.
	apiIndent = 2

	// apiColumn is the cell where the text of a method and its parts start. It
	// leaves a space after OPTIONS, the longest one.
	apiColumn = 10

	// apiSpace parts two texts of a row, so that they do not read as one.
	apiSpace = 2
)

// apiDrawing draws the summary of an API.
type apiDrawing struct {
	rowSheet
	jsonInks
	title, change, bad string // the other colors: bad is for DELETE, 5xx and "*"
	from               int    // the last line that nothing before it is left out of
}

// drawAPI draws the summary of an API, after a note when there is one, with at
// most limit rows.
func drawAPI(spec apiSpec, note string, width, limit int) previewDoc {
	width = max(width, 1)
	d := &apiDrawing{
		rowSheet: newRowSheet(width, limit), jsonInks: newJSONInks(),
		title: "\x1b[1m" + sgrColor(theme.Lavender), change: sgrColor(theme.Orange), bad: sgrColor(theme.Red),
	}
	d.doc.api = true
	d.start(spec.line)
	if note != "" {
		d.note(note, 0)
	}
	d.header(spec)
	for _, section := range spec.sections {
		d.section(section)
	}
	if d.stopped {
		d.stop("OpenAPI", d.from)
	}
	d.trim()
	return d.preview()
}

// mark starts a span at a line of the file. A line that is not past the last one
// stays in the span in course, since the map needs them in order: the parameters
// of a path are drawn in each of its operations, and the parts of an operation
// always in the same order.
func (d *apiDrawing) mark(line int) {
	if n := len(d.doc.spans); d.stopped || n > 0 && line <= d.doc.spans[n-1].srcFrom {
		return
	}
	d.trim()
	d.doc.spans = append(d.doc.spans, span{srcFrom: line, srcTo: line, rowFrom: d.rows})
}

// start marks the line of a part that is drawn in the order of the file, which is
// where the note of the limit sends to when the rows end in it.
func (d *apiDrawing) start(line int) {
	if !d.stopped {
		d.from = max(d.from, line)
	}
	d.mark(line)
}

// trim ends the span in course, or takes it away when nothing was drawn in it.
func (d *apiDrawing) trim() {
	d.close()
	if n := len(d.doc.spans); n > 0 && d.doc.spans[n-1].rowFrom == d.rows {
		d.doc.spans = d.doc.spans[:n-1]
	}
}

// done ends the row in course, if there is one.
func (d *apiDrawing) done() {
	if d.open {
		d.end()
	}
}

// beside places a text at a column of the row in course, where its rows line up.
// Past half of the width they would be too narrow, so there a text that does not
// fit whole goes under, indented by under cells. With no row in course it starts
// one where the rows do.
func (d *apiDrawing) beside(text string, column, under int) {
	if !d.open {
		return
	}
	if column > len(d.spaces) && !apiFits(text, d.doc.width-column) {
		d.end()
		d.in(under)
		return
	}
	d.put(strings.Repeat(" ", column-d.cells), "")
	d.in(column)
}

// apiFits reports whether text takes no more than width cells. No text does
// with less than two, which a wide character needs.
func apiFits(text string, width int) bool {
	if width < 2 {
		return false
	}
	end, _ := logCut(text, width)
	return end == len(text)
}

// after draws a text in one color after what the row in course has, or on a row
// of its own when there is none.
func (d *apiDrawing) after(text, ink string, under int) {
	if text == "" {
		return
	}
	d.beside(text, d.cells+apiSpace, under)
	d.words(text, ink)
}

// refer draws where a reference points to, as after does. It is only text:
// nothing is opened.
func (d *apiDrawing) refer(ref string, under int) { d.referAt(ref, d.cells+apiSpace, under) }

// referAt is refer from a column of the row in course.
func (d *apiDrawing) referAt(ref string, column, under int) {
	if ref == "" {
		return
	}
	ref = "→ " + ref
	d.beside(ref, column, under)
	// Cut where the row ends: at its space, the arrow would be left alone.
	d.put(ref, d.null)
}

// warn draws the note of a part, if it has one, on rows of its own.
func (d *apiDrawing) warn(note string, indent int) {
	d.done()
	if note != "" {
		d.note(note, indent)
	}
}

// header draws the name of the API, its version, the dialect and the servers.
func (d *apiDrawing) header(spec apiSpec) {
	d.in(0)
	d.words(spec.title, d.title)
	dialect := "OpenAPI"
	if spec.dialect == apiSwagger {
		dialect = "Swagger"
	}
	d.after(spec.release, d.number, apiIndent)
	d.after(strings.TrimSpace(dialect+" "+spec.version), d.null, apiIndent)
	d.done()
	for _, note := range spec.notes {
		d.note(note, 0)
	}
	for _, server := range spec.servers {
		d.start(server.line)
		d.in(0)
		d.words(server.url, d.str)
		d.after(server.text, "", apiIndent)
		d.warn(server.note, 0)
	}
}

// section draws paths, webhooks or components.
func (d *apiDrawing) section(section apiSection) {
	indent := 0
	if section.title != "" {
		indent = apiIndent
		d.gap()
		d.start(section.line)
		d.in(0)
		d.words(section.title, d.title)
		d.done()
	}
	if section.note != "" {
		if section.title == "" {
			d.gap()
			d.start(section.line)
		}
		d.note(section.note, indent)
	}
	for _, path := range section.paths {
		if d.stopped {
			return
		}
		d.path(path)
	}
	for _, count := range section.counts {
		if d.stopped {
			return
		}
		d.start(count.line)
		d.in(apiIndent)
		d.words(count.name, "")
		d.refer(count.ref, 2*apiIndent)
		// Of a reference, or of a shape that cannot be read, there is no count.
		if count.ref == "" && (count.note == "" || count.count > 0) {
			d.after(strconv.Itoa(count.count), d.number, 2*apiIndent)
		}
		d.warn(count.note, apiIndent)
	}
	if len(section.counts) > 0 {
		d.in(apiIndent)
		d.words(apiTreeNote, d.null)
		d.done()
	}
}

// path draws a path, or a webhook, and its operations under it.
func (d *apiDrawing) path(path apiPath) {
	d.gap()
	d.start(path.line)
	d.in(0)
	d.words(path.name, d.title)
	d.done()
	d.in(apiIndent)
	d.refer(path.ref, apiIndent)
	d.done()
	for _, note := range path.notes {
		d.note(note, apiIndent)
	}
	for _, operation := range path.operations {
		if d.stopped {
			return
		}
		d.operation(operation)
	}
}

// operation draws a method and what it takes and answers, always in the same
// order. A note goes before the first part that starts past its line.
func (d *apiDrawing) operation(o apiOperation) {
	d.start(o.line)
	d.in(apiIndent)
	d.put(o.method, "\x1b[1m"+d.methodInk(o.method))
	column := max(apiColumn, d.cells+1)
	if o.deprecated {
		d.beside("deprecated", column, 2*apiIndent)
		d.put("deprecated", d.boolean)
		column = d.cells + apiSpace
	}
	if o.text != "" {
		d.beside(o.text, column, 2*apiIndent)
		d.words(o.text, "")
		column = d.cells + apiSpace
	}
	d.referAt(o.ref, column, 2*apiIndent)
	d.done()

	// The parts are drawn by kind, and the file may have them in another order: the
	// note of the limit sends to the first line of what is left out.
	responses := math.MaxInt
	if len(o.responses) > 0 {
		responses = o.responses[0].line
	}
	afterParameters := responses
	if o.body != nil {
		afterParameters = min(o.body.line, responses)
	}
	notes := o.notes
	reach := func(line int) {
		if d.stopped {
			return
		}
		if len(notes) > 0 {
			line = min(line, notes[0].line)
		}
		d.from = max(o.line, line)
	}
	before := func(line int) {
		for len(notes) > 0 && notes[0].line < line && !d.stopped {
			d.mark(notes[0].line)
			d.note(notes[0].text, apiColumn)
			notes = notes[1:]
		}
	}
	for _, parameter := range o.parameters {
		if d.stopped {
			return
		}
		reach(min(parameter.line, afterParameters))
		before(parameter.line)
		d.parameter(parameter)
	}
	if o.body != nil {
		reach(min(o.body.line, responses))
		before(o.body.line)
		d.body(*o.body)
	}
	for _, response := range o.responses {
		if d.stopped {
			return
		}
		reach(response.line)
		before(response.line)
		d.response(response)
	}
	for _, note := range notes {
		if d.stopped {
			return
		}
		d.start(note.line)
		d.note(note.text, apiColumn)
	}
}

// parameter draws the name of a parameter, with "*" when it is required, and
// where it goes.
func (d *apiDrawing) parameter(p apiParameter) {
	d.mark(p.line)
	d.in(apiColumn)
	d.words(p.name, d.str)
	if p.required {
		d.put("*", d.bad)
	}
	d.after(p.in, d.null, apiColumn+apiIndent)
	d.refer(p.ref, apiColumn+apiIndent)
	d.warn(p.note, apiColumn)
}

// body draws the content types an operation takes.
func (d *apiDrawing) body(b apiBody) {
	d.mark(b.line)
	d.in(apiColumn)
	d.put("body", d.boolean)
	d.after(strings.Join(b.types, ", "), "", apiColumn+apiIndent)
	d.refer(b.ref, apiColumn+apiIndent)
	d.warn(b.note, apiColumn)
}

// response draws a code and what it means.
func (d *apiDrawing) response(r apiResponse) {
	d.mark(r.line)
	d.in(apiColumn)
	d.words(r.code, d.codeInk(r.code))
	d.after(r.text, "", apiColumn+apiIndent)
	d.refer(r.ref, apiColumn+apiIndent)
	d.warn(r.note, apiColumn)
}

// methodInk is the color of a method: one for reading, one for adding, one for
// changing and one for deleting, as tools for APIs show them.
func (d *apiDrawing) methodInk(method string) string {
	switch method {
	case "GET":
		return d.str
	case "POST":
		return d.number
	case "PUT", "PATCH":
		return d.change
	case "DELETE":
		return d.bad
	}
	return d.null
}

// codeInk is the color of a response, by the class its code starts with: it can
// be a range, "4XX", or "default".
func (d *apiDrawing) codeInk(code string) string {
	switch {
	case strings.HasPrefix(code, "2"):
		return d.str
	case strings.HasPrefix(code, "4"):
		return d.number
	case strings.HasPrefix(code, "5"):
		return d.bad
	}
	return d.null
}
