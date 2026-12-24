// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"

	"github.com/discorgento/ouija/internal/theme"
)

// maxCSVRows is the most rows a preview draws: this many of a narrow table take
// about as long as the densest JSON of 1 MiB, and a file of 1 MiB of empty cells
// would take four times as many. Past it a note says from which line to read in
// the source.
const maxCSVRows = 1 << 18

// maxCSVBytes is the most text a preview draws, colors included. Every row pays
// for the separators of every column and each record drawn as one field per row
// repeats the names, so a file under both 1 MiB and maxCSVRows could still take
// hundreds of megabytes. Tables of 1 MiB with all their cells stay under it.
const maxCSVBytes = 32 << 20

// csvLayout is a way of parting the columns of a table.
type csvLayout struct {
	separator, cross string
	// least is the narrowest a column that had to shrink may be. Counted on
	// real files, narrower ones break almost every value and take more rows
	// than one field per row does.
	least int
}

// csvLayouts are tried in order: the space around the separator is given up
// before the columns get too narrow to read.
var csvLayouts = []csvLayout{
	{" │ ", "─┼─", 8},
	{"│", "┼", 6},
}

// csvDrawing draws a table. The rows go to one buffer, parted by tabs, which no
// row has: those of the cells are drawn as a symbol.
type csvDrawing struct {
	*csvTable
	doc    previewDoc
	out    []byte
	rows   int
	start  int // of the row in course, in out
	layout csvLayout
	limit  int // cells of the widest column
	widest int // cells of the longest name, for one field per row
	wraps  [][]string
	line   int // of the source, from 0, of the record in course
	// stopped is set once the note of maxCSVRows or maxCSVBytes is drawn.
	stopped bool

	gray, amber, title string // colors
	separator          string // of the columns, in its color
}

const (
	csvReset         = "\x1b[0m"
	csvCardSeparator = " │ "
)

// draw draws the table, or one field per row when the columns do not fit.
func (t *csvTable) draw() previewDoc {
	d := csvDrawing{
		csvTable: t,
		gray:     sgrColor(theme.Gray), amber: sgrColor(theme.Amber), title: "\x1b[1m" + sgrColor(theme.Lavender),
	}
	d.doc = previewDoc{width: t.width, discrete: true, spans: make([]span, 0, len(t.records))}
	d.line = t.records[0].from
	table := d.fit()
	d.parted(d.layout.separator)
	// Room for a row per record, so that a long file is not copied as it grows.
	row := t.width + len(d.separator)*len(t.names) + len(d.gray)
	d.out = make([]byte, 0, min(len(t.records)*row, 8<<20))
	d.wraps = make([][]string, 2)
	if table {
		d.wraps = make([][]string, len(t.names))
		if !t.header && len(t.names) > 0 {
			d.tableRow(d.pad(), t.names, true)
			d.rule()
		}
	}
	if !table {
		d.parted(csvCardSeparator)
		for _, name := range t.names {
			d.widest = max(d.widest, csvCells(name))
		}
	}
	for i, r := range t.records {
		from := d.rows
		if i == 0 {
			from = 0 // the numbers of the columns go with the first record
		}
		d.line = r.from
		if d.full() {
			break
		}
		switch {
		case r.note != "":
			d.note(d.number(r, "#", ""), r.note)
		case i == 0 && t.header && table:
			d.tableRow(d.number(r, "#", d.gray), t.names, true)
			d.rule()
		case i == 0 && t.header:
			d.text(d.number(r, "#", d.gray), csvCount(len(t.names), "column"), d.gray)
		default:
			d.record(r, table)
		}
		d.doc.spans = append(d.doc.spans, span{srcFrom: r.from, srcTo: r.to, rowFrom: from, rowTo: d.rows})
	}
	d.doc.lines = strings.Split(onlySGR(string(bytes.TrimSuffix(d.out, []byte("\t")))), "\t")
	return d.doc
}

// nameInk is the color of the name of a column: gray for the number of one that
// has no name in the file, so that it is not read as if it were there.
func (d *csvDrawing) nameInk(i int) string {
	if d.named[i] {
		return d.title
	}
	return d.gray
}

// record draws a record of data, marked when it has not the fields expected.
func (d *csvDrawing) record(r csvRecord, table bool) {
	label := d.number(r, "#", d.gray)
	odd := len(r.fields) != d.want
	if odd {
		label = d.number(r, "≠", d.amber)
	}
	if table {
		d.tableRow(label, r.fields, false)
	} else {
		d.card(label, r)
	}
	if odd && !d.stopped {
		d.note(d.pad(), fmt.Sprintf("%s, expected %d", csvCount(len(r.fields), "field"), d.want))
	}
}

// csvCount is a number of things, in the singular for one.
func csvCount(n int, noun string) string {
	if n != 1 {
		noun += "s"
	}
	return strconv.Itoa(n) + " " + noun
}

// gutter is the columns of the line number: its mark, the digits and two spaces.
func (t *csvTable) gutter() int { return 1 + t.digits + 2 }

// pad is the gutter of a row without a number.
func (d *csvDrawing) pad() string { return strings.Repeat(" ", d.gutter()) }

// number is the gutter with the source line of a record after a mark. It has no
// color for a note, whose row drawPreview paints amber whole: a reset after the
// number would end that amber.
func (d *csvDrawing) number(r csvRecord, mark, ink string) string {
	number := strconv.Itoa(r.from + 1)
	label := strings.Repeat(" ", d.digits-len(number))
	if ink == "" {
		return label + mark + number + "  "
	}
	return label + ink + mark + number + csvReset + "  "
}

// fit chooses how the columns are parted and the widest one, and reports whether
// they fit as a table at all.
func (d *csvDrawing) fit() bool {
	if len(d.cells) == 0 {
		return true
	}
	for _, layout := range csvLayouts {
		room := d.width - d.gutter() - csvCells(layout.separator)*(len(d.cells)-1)
		limit, whole := csvShare(d.cells, room)
		if whole || limit >= layout.least {
			d.layout, d.limit = layout, limit
			return true
		}
	}
	return false
}

// csvShare is the widest a column may be for all to fit in room: those below it
// keep their width and the others share the rest. It reports whether every
// column has all the width it wants.
func csvShare(cells []int, room int) (limit int, whole bool) {
	if room < len(cells) { // not one cell for each
		return 0, false
	}
	taken := func(limit int) (sum int) {
		for _, n := range cells {
			sum += min(n, limit)
		}
		return sum
	}
	widest := 0
	for _, n := range cells {
		widest = max(widest, n)
	}
	if taken(widest) <= room {
		return widest, true
	}
	low, high := 1, room
	for low < high {
		middle := (low + high + 1) / 2
		if taken(middle) <= room {
			low = middle
		} else {
			high = middle - 1
		}
	}
	return low, false
}

// tableRow draws one record across the columns, as tall as its tallest cell; a
// column it has no field for is left blank. With names, the fields are the names
// of the columns.
func (d *csvDrawing) tableRow(label string, fields []string, names bool) {
	height := 1
	for i := range d.names {
		d.wraps[i] = d.wraps[i][:0]
		if i >= len(fields) {
			continue
		}
		d.wraps[i] = csvWrap(d.wraps[i], fields[i], d.limit)
		height = max(height, len(d.wraps[i]))
	}
	for row := range height {
		if row > 0 {
			if d.full() {
				return
			}
			label = d.pad()
		}
		d.out = append(d.out, label...)
		blank := 0 // cells to fill before the next separator
		for i, wrap := range d.wraps {
			if i > 0 {
				d.separate(blank)
			}
			blank = min(d.cells[i], d.limit)
			if row < len(wrap) {
				ink := ""
				if names {
					ink = d.nameInk(i)
				}
				d.cell(wrap[row], ink)
				blank -= csvCells(wrap[row])
			}
		}
		d.end()
	}
}

// separate fills blank cells and draws the separator between two columns.
func (d *csvDrawing) separate(blank int) {
	for range blank {
		d.out = append(d.out, ' ')
	}
	d.out = append(d.out, d.separator...)
}

// parted keeps a separator in its color, with the spaces around it out of the
// color so that end can cut the last ones.
func (d *csvDrawing) parted(separator string) {
	d.separator = strings.Replace(separator, "│", d.gray+"│"+csvReset, 1)
}

// rule draws the line under the names of the columns.
func (d *csvDrawing) rule() {
	if d.stopped {
		return
	}
	d.out = append(d.out, d.pad()...)
	d.out = append(d.out, d.gray...)
	for i, n := range d.cells {
		if i > 0 {
			d.out = append(d.out, d.layout.cross...)
		}
		for range min(n, d.limit) {
			d.out = append(d.out, "─"...)
		}
	}
	d.out = append(d.out, csvReset...)
	d.end()
}

// cell draws a piece of a value in ink. A line break and a tab of the file are
// drawn as gray symbols, so that a cell stays in its column and the symbols are
// not taken for the same ones written in the file.
func (d *csvDrawing) cell(s, ink string) {
	for len(s) > 0 {
		i := strings.IndexAny(s, "\n\t")
		text := s
		if i >= 0 {
			text = s[:i]
		}
		if text != "" && ink != "" {
			d.out = append(d.out, ink...)
			d.out = append(d.out, text...)
			d.out = append(d.out, csvReset...)
		} else {
			d.out = append(d.out, text...)
		}
		if i < 0 {
			return
		}
		symbol := "⏎"
		if s[i] == '\t' {
			symbol = "⇥"
		}
		d.out = append(d.out, d.gray...)
		d.out = append(d.out, symbol...)
		d.out = append(d.out, csvReset...)
		s = s[i+1:]
	}
}

// card draws a record as one field per row, after the name of its column. Names
// take up to a third of the width and wrap, as the values do.
func (d *csvDrawing) card(label string, r csvRecord) {
	room := d.width - d.gutter()
	names := min(d.widest, max(room/3, 1))
	values := max(room-names-csvCells(csvCardSeparator), 1)
	for i, field := range r.fields {
		// A record of a million fields is over the limit on its own.
		if d.full() {
			return
		}
		name := csvWrap(d.wraps[0][:0], d.names[i], names)
		value := csvWrap(d.wraps[1][:0], field, values)
		d.wraps[0], d.wraps[1] = name, value
		for row := range max(len(name), len(value)) {
			d.out = append(d.out, label...)
			label = d.pad()
			blank := names
			if row < len(name) {
				d.cell(name[row], d.nameInk(i))
				blank -= csvCells(name[row])
			}
			d.separate(blank)
			if row < len(value) {
				d.cell(value[row], "")
			}
			d.end()
		}
	}
}

// note draws a note, which drawPreview paints amber, wrapped to the width.
func (d *csvDrawing) note(label, text string) {
	first := d.rows
	d.text(label, text, "")
	for row := first; row < d.rows; row++ {
		d.doc.notes = append(d.doc.notes, row)
	}
}

// text draws text of ouija after a label, wrapped to the width.
func (d *csvDrawing) text(label, text, ink string) {
	for _, row := range csvWrap(nil, text, max(d.width-d.gutter(), 1)) {
		d.out = append(d.out, label...)
		d.cell(row, ink)
		d.end()
		label = d.pad()
	}
}

// full reports whether the preview has all the rows it draws, and says so once,
// with the source line to read from.
func (d *csvDrawing) full() bool {
	if d.rows < maxCSVRows && len(d.out) < maxCSVBytes {
		return false
	}
	if !d.stopped {
		d.stopped = true
		d.note(d.pad(), csvLimitNote(d.name, d.line+1))
	}
	return true
}

// csvLimitNote says that the preview ends before the file, and the line, from 1,
// to go on from.
func csvLimitNote(name string, line int) string {
	return fmt.Sprintf("%s preview stops at its limit: read from line %d on in the source.", name, line)
}

// end ends the row in course, with no space after its last text.
func (d *csvDrawing) end() {
	row := bytes.TrimRight(d.out[d.start:], " ")
	d.out = append(d.out[:d.start+len(row)], '\t')
	d.start = len(d.out)
	d.rows++
}
