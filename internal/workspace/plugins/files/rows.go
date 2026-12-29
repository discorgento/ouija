// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"unicode"
)

// rowWriter builds the rows of a data preview: colors, indentation and the
// break of a long token by width. The readers of each format drive it.
type rowWriter struct {
	doc           previewDoc
	row           strings.Builder
	cells, indent int
}

// sgrColor encodes a foreground color as a true-color SGR sequence.
func sgrColor(c color.Color) string {
	r, g, b, _ := c.RGBA()
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", r>>8, g>>8, b>>8)
}

// flush appends the current row and resets its cell count.
func (w *rowWriter) flush() {
	w.doc.lines = append(w.doc.lines, w.row.String())
	w.row.Reset()
	w.cells = 0
}

// write wraps styled text to the available width using terminal cells.
func (w *rowWriter) write(s, ink string) {
	for len(s) > 0 {
		if w.cells == 0 {
			// Leave room for the color reset and a trailing comma.
			w.row.Grow(w.indent + min(len(s), w.doc.width) + len(ink) + len("\x1b[0m,"))
			w.row.WriteString(strings.Repeat(" ", w.indent))
			w.cells = w.indent
		}
		end := 0
		for end < len(s) {
			// An invalid byte is one rune of one byte, which RuneLen does not say.
			// By glyph, as an emoji sequence takes its cells as one and is not cut.
			size, cells := logGlyph(s[end:])
			if w.cells+cells > w.doc.width && w.cells > w.indent {
				break
			}
			w.cells += cells
			end += size
		}
		if end > 0 {
			w.row.WriteString(ink)
			w.row.WriteString(s[:end])
			if ink != "" {
				w.row.WriteString("\x1b[0m")
			}
			s = s[end:]
		}
		if len(s) > 0 {
			w.flush()
		}
	}
}

// runeCells estimates the number of terminal cells occupied by a rune.
func runeCells(r rune) int {
	switch {
	case r < 128:
		return 1
	case unicode.Is(unicode.Mn, r), unicode.Is(unicode.Me, r), r == 0x200d:
		return 0
	case r >= 0x1100 && r <= 0x115f, r >= 0x2e80 && r <= 0xa4cf, r >= 0xac00 && r <= 0xd7a3,
		r >= 0xf900 && r <= 0xfaff, r >= 0xfe10 && r <= 0xfe6f, r >= 0xff01 && r <= 0xff60,
		r >= 0xffe0 && r <= 0xffe6, r >= 0x1f300 && r <= 0x1faff, r >= 0x20000 && r <= 0x3fffd:
		return 2
	}
	return 1
}

// sheetIndentShare is the part of the width, half, that indentation may take on
// a rowSheet, so that what is deep in it still has room for its text.
const sheetIndentShare = 2

// rowSheet is the rows of a preview that stops at a limit of them. They go to
// one buffer, parted by tabs, which no row has: cleanText and quotedText leave
// none.
type rowSheet struct {
	doc     previewDoc
	out     strings.Builder
	rows    int
	limit   int    // rows to draw before the note that ends the preview
	stopped bool   // a row was refused: there is more than the limit
	spaces  string // the most a row is indented
	indent  int    // of the rows to come
	open    bool   // a row is in course
	cells   int    // taken on it, indentation included
	wrap    []string
}

// newRowSheet is a sheet with no rows, for a map of token starts.
func newRowSheet(width, limit int) rowSheet {
	return rowSheet{
		doc: previewDoc{width: width, discrete: true}, limit: limit,
		spaces: strings.Repeat(" ", width/sheetIndentShare),
	}
}

// close ends the span in course at the last row drawn.
func (d *rowSheet) close() {
	if n := len(d.doc.spans); n > 0 {
		d.doc.spans[n-1].rowTo = d.rows
	}
}

// preview is what was drawn.
func (d *rowSheet) preview() previewDoc { return d.parted(onlySGR(d.out.String())) }

// parted is the preview of out, the rows drawn. A caller that gives them without
// onlySGR answers for each text it wrote having nothing a terminal would act on.
func (d *rowSheet) parted(out string) previewDoc {
	d.close()
	d.doc.lines = strings.Split(out, "\t")
	return d.doc
}

// stop puts the note of a preview that ends at the limit, which goes past it:
// line, from 0, is where to go on reading.
func (d *rowSheet) stop(name string, line int) {
	d.stopped, d.limit = false, math.MaxInt
	d.note(csvLimitNote(name, line+1), 0)
}

// in sets the indentation of the rows to come.
func (d *rowSheet) in(indent int) { d.indent = min(indent, len(d.spaces)) }

// begin starts a row indented by indent cells, unless the preview has all the
// rows it draws.
func (d *rowSheet) begin(indent int) bool {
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
func (d *rowSheet) end() {
	if !d.open {
		d.begin(0)
	}
	d.open = false
}

// gap draws a blank row before a header, unless it would be the first or the
// last.
func (d *rowSheet) gap() {
	if d.rows > 0 && d.rows < d.limit {
		d.end()
	}
}

// put writes s in one color, on as many rows as it takes, up to the limit.
func (d *rowSheet) put(s, ink string) {
	for len(s) > 0 && (d.open || d.begin(d.indent)) {
		end := d.cut(s)
		d.paint(s[:end], ink)
		if s = s[end:]; s != "" {
			d.end()
		}
	}
}

// words is put for prose: it breaks the rows at spaces where they have one.
func (d *rowSheet) words(s, ink string) {
	for len(s) > 0 && (d.open || d.begin(d.indent)) {
		end, next := logCut(s, d.doc.width-d.cells)
		d.paint(s[:end], ink)
		d.cells += csvCells(s[:end])
		if s = s[next:]; s != "" {
			d.end()
		}
	}
}

// paint writes s on the row in course in one color.
func (d *rowSheet) paint(s, ink string) {
	if s == "" {
		return
	}
	d.out.WriteString(ink)
	d.out.WriteString(s)
	if ink != "" {
		d.out.WriteString(csvReset)
	}
}

// cut takes the cells that the row in course has for s, and returns the bytes
// that go on it: at least one character when the row has only its indentation.
func (d *rowSheet) cut(s string) int {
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
func (d *rowSheet) note(text string, indent int) {
	d.in(indent)
	d.wrap = csvWrap(d.wrap[:0], text, d.doc.width-d.indent)
	for _, row := range d.wrap {
		if !d.begin(d.indent) {
			return
		}
		d.doc.notes = append(d.doc.notes, d.rows-1)
		d.out.WriteString(row)
		d.end()
	}
}
