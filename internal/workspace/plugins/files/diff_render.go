// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"github.com/discorgento/ouija/internal/theme"
)

const (
	diffSizeNote  = "Diff preview limited to 1 MiB."
	diffEmptyNote = "No diff content."

	// diffNoneNote goes over a text that has no diff in it.
	diffNoneNote = "! no diff found"

	// maxDiffRows is the most rows a preview draws, as many as a log.
	maxDiffRows = maxLogRows

	// minDiffDigits is the least cells of the column of numbers, so that the
	// code of most patches starts at the same place.
	minDiffDigits = 3

	// minDiffCode is the least cells that the column of numbers leaves for the
	// code. With less, the numbers are left out: the source has them.
	minDiffCode = 10

	// minDiffBeside is the least width with the text beside its sign: the sign, a
	// space and a wide character. With less, the sign has a row of its own.
	minDiffBeside = 4

	// diffMinus is the minus sign, as wide as the plus in most fonts.
	diffMinus = "−"

	// maxDiffRoom is the most bytes set aside for the rows before they are drawn.
	// It holds the row limit at a width of about 170 cells; past it they grow.
	maxDiffRoom = 64 << 20
)

// renderDiff draws a patch; folded draws only the list of its files.
func renderDiff(src string, width int, folded bool) previewDoc {
	return drawDiff(src, width, folded, maxDiffRows)
}

// drawDiff is renderDiff with the most rows to draw.
func drawDiff(src string, width int, folded bool, limit int) previewDoc {
	width = max(width, 1)
	if len(src) > maxRead {
		return previewDoc{width: width, warn: true, lines: []string{diffSizeNote}}
	}
	// A byte that is not text could be read by a terminal as a control.
	src = strings.ToValidUTF8(strings.TrimPrefix(src, bom), "\ufffd")
	return drawPatch(readDiff(src), width, folded, limit)
}

// drawPatch draws a patch already read.
func drawPatch(patch diffPatch, width int, folded bool, limit int) previewDoc {
	width = max(width, 1)
	if len(patch.parts) == 0 {
		return previewDoc{width: width, warn: true, lines: csvWrap(nil, diffEmptyNote, width)}
	}
	d := newDiffDrawing(patch, width, folded, limit)
	d.mark(0)
	if diffFound(patch) {
		d.summary(patch)
	} else {
		// There is no list to fold to, so the text shows either way.
		d.note(diffNoneNote, 0)
		folded = false
	}
	for _, part := range patch.parts {
		if d.stopped {
			break
		}
		d.part(part, folded)
	}
	if d.stopped {
		d.stop("Diff", d.line)
	}
	// Every text of the patch went through clean, so onlySGR has nothing to take
	// out, and a long patch is drawn sooner without it.
	return d.parted(d.out.String())
}

// diffFound reports whether a patch has a file or a note, or is only text.
func diffFound(patch diffPatch) bool {
	for _, part := range patch.parts {
		if part.file {
			return true
		}
		for _, line := range part.lines {
			if line.kind == diffNote {
				return true
			}
		}
	}
	return false
}

// diffLook is how a kind of line of a block is drawn.
type diffLook struct {
	paper string // the background, which goes to the edge of every row
	sign  string // in its color, one cell
	ink   string // of the text
}

// diffDrawing draws a patch.
type diffDrawing struct {
	rowSheet
	looks                                        [diffNoEnd + 1]diffLook
	gray, green, red, muted, orange, bold, title string // colors
	blank                                        string // a row of spaces
	digits                                       int    // of the column of numbers, or 0 without it
	code                                         int    // the cell where the text of a line starts
	line                                         int    // of the patch, in course
	number                                       [20]byte
}

// newDiffDrawing is a drawing with room for a patch.
func newDiffDrawing(patch diffPatch, width int, folded bool, limit int) *diffDrawing {
	d := &diffDrawing{
		rowSheet: newRowSheet(width, limit),
		gray:     sgrColor(theme.Gray), green: sgrColor(theme.Green), red: sgrColor(theme.Red),
		muted: sgrColor(theme.Muted), orange: sgrColor(theme.Orange),
		bold: "\x1b[1m", title: "\x1b[1m" + sgrColor(theme.Lavender),
		blank: strings.Repeat(" ", width),
	}
	// The backgrounds are dark in every theme, so on a light terminal its own
	// dark text could not be read on them: the text always has a light color.
	bright := sgrColor(theme.Bright)
	d.looks = [...]diffLook{
		diffContext: {ink: d.gray},
		diffAdded:   {paper: diffPaper(theme.DiffAddBg), sign: d.green + "+", ink: bright},
		diffRemoved: {paper: diffPaper(theme.DiffDelBg), sign: d.red + diffMinus, ink: bright},
		diffHunk:    {ink: d.muted},
		diffNoEnd:   {ink: d.muted},
	}
	d.digits = max(len(strconv.Itoa(patch.last)), minDiffDigits)
	d.code = d.digits + len(" + ")
	if width < d.code+minDiffCode {
		d.digits, d.code = 0, len("+ ")
	}
	if width < minDiffBeside {
		d.code = 0
	}
	d.reserve(patch, folded)
	return d
}

// diffPaper encodes a background color as a true-color SGR sequence.
func diffPaper(c color.Color) string {
	r, g, b, _ := c.RGBA()
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", r>>8, g>>8, b>>8)
}

// reserve makes room for the rows and the spans, so that a long patch is not
// copied as it grows. What is not used stays with the preview, so only the lines
// that the limit lets through count.
func (d *diffDrawing) reserve(patch diffPatch, folded bool) {
	added := &d.looks[diffAdded]
	inks := len(added.paper) + len(d.muted) + len(added.sign) + len(added.ink) + len(csvReset) + 1
	spans, rows, size := len(patch.parts)+1, 0, 0
	for _, part := range patch.parts {
		if folded || rows >= d.limit {
			break
		}
		spans += len(part.lines)
		for _, line := range part.lines[:min(len(part.lines), d.limit-rows)] {
			if line.kind != diffAdded && line.kind != diffRemoved {
				rows++
				size += len(line.text) + inks
				continue
			}
			wrapped := 1 + len(line.text)/max(d.doc.width-d.code, 1)
			rows += wrapped
			size += wrapped * (d.doc.width + inks)
		}
	}
	d.doc.spans = make([]span, 0, min(spans, d.limit+1))
	d.out.Grow(min(size, maxDiffRoom))
}

// clean is a text of the patch without anything a terminal would act on. A path
// in quotes is decoded from its escapes, so it can have line breaks and bytes that
// are not text even when the patch has none.
func (d *diffDrawing) clean(s string) string {
	s = cleanText(strings.ToValidUTF8(s, "\ufffd"))
	if strings.IndexByte(s, '\n') >= 0 {
		s = strings.ReplaceAll(s, "\n", "⏎")
	}
	return s
}

// mark starts a span at a line of the patch. A note shares the line of its
// header, and the first part may share line 0 with the summary: they stay in the
// span in course, since the map needs the lines in order.
func (d *diffDrawing) mark(line int) {
	if n := len(d.doc.spans); d.stopped || n > 0 && line <= d.doc.spans[n-1].srcFrom {
		return
	}
	d.close()
	d.line = line
	d.doc.spans = append(d.doc.spans, span{srcFrom: line, srcTo: line, rowFrom: d.rows})
}

// summary draws the totals of the patch.
func (d *diffDrawing) summary(patch diffPatch) {
	files := " files changed"
	if patch.files == 1 {
		files = " file changed"
	}
	d.put(strconv.Itoa(patch.files)+files, d.bold)
	d.beside("+"+strconv.Itoa(patch.added), d.green, 2)
	d.beside(diffMinus+strconv.Itoa(patch.removed), d.red, 1)
	d.end()
}

// beside draws a text after what the row in course has and some spaces, or on
// the next row when it does not fit whole.
func (d *diffDrawing) beside(text, ink string, space int) {
	if d.open && d.cells+space+csvCells(text) > d.doc.width {
		d.end()
	} else if d.open {
		d.to(d.cells + space)
	}
	d.put(text, ink)
}

// part draws a file, or the text around files. Folded, only the row of the file
// and the notes are drawn. The blank row before it goes with what is above, so
// that going to a file brings its path.
func (d *diffDrawing) part(part diffPart, folded bool) {
	if !folded {
		d.gap()
	}
	d.in(0)
	if part.file {
		d.mark(part.src)
		d.file(part)
	}
	for _, line := range part.lines {
		if d.stopped {
			return
		}
		if folded && line.kind != diffNote {
			continue
		}
		d.mark(line.src)
		d.draw(line)
	}
}

// file draws the path of a file, what happened to it and its totals.
func (d *diffDrawing) file(part diffPart) {
	if part.from != "" {
		d.put(d.clean(part.from)+" → ", d.gray)
	}
	if path := d.clean(part.path); path != "" {
		d.put(path, d.title)
	} else {
		d.put("(no name)", d.gray)
	}
	for _, tag := range part.tags {
		d.beside(tag, d.orange, 2)
	}
	if part.added > 0 {
		d.beside("+"+strconv.Itoa(part.added), d.green, 2)
	}
	if part.removed > 0 {
		d.beside(diffMinus+strconv.Itoa(part.removed), d.red, 2)
	}
	d.end()
}

// draw draws a line of a part.
func (d *diffDrawing) draw(line diffLine) {
	text := d.clean(line.text)
	switch line.kind {
	case diffNote:
		d.note(text, 0)
	case diffSubject, diffProse:
		ink := d.gray
		if line.kind == diffSubject {
			ink = d.bold
		}
		d.in(0)
		d.words(text, ink)
		d.end()
	default:
		d.block(line, text)
	}
}

// block draws a line of a block on as many rows as text takes, each starting
// under the code and with the background of its kind to the edge.
func (d *diffDrawing) block(line diffLine, text string) {
	if !d.begin(0) {
		return
	}
	look := &d.looks[line.kind]
	d.out.WriteString(look.paper)
	d.gutter(line, look)
	if d.cells > d.code && text != "" {
		d.edge(look)
		if !d.begin(0) {
			return
		}
		d.out.WriteString(look.paper)
	}
	d.indent = d.code
	for text != "" {
		d.to(d.code)
		end := d.fit(text)
		d.out.WriteString(look.ink)
		d.out.WriteString(text[:end])
		if d.cells == 0 { // only marks that take no cell: edge would not close the color
			d.out.WriteString(csvReset)
		}
		if text = text[end:]; text == "" {
			break
		}
		d.edge(look)
		if !d.begin(0) {
			return
		}
		d.out.WriteString(look.paper)
	}
	d.edge(look)
}

// gutter draws what goes before the text of a line: its number and its sign, or
// the mark of a block.
func (d *diffDrawing) gutter(line diffLine, look *diffLook) {
	switch {
	case line.kind == diffHunk:
		d.to(d.digits - 1)
		d.out.WriteString(d.muted)
		d.out.WriteString("⋯")
		d.cells++
	case line.kind != diffNoEnd && d.digits > 0:
		number := strconv.AppendInt(d.number[:0], int64(line.number), 10)
		d.to(d.digits - len(number))
		d.out.WriteString(d.muted)
		d.out.Write(number)
		d.cells += len(number)
	}
	if look.sign != "" {
		d.to(d.code - 2)
		d.out.WriteString(look.sign)
		d.cells++
	}
}

// to puts spaces on the row in course up to a cell.
func (d *diffDrawing) to(cell int) {
	if cell > d.cells {
		d.out.WriteString(d.blank[:cell-d.cells])
		d.cells = cell
	}
}

// fit is cut with a short way for text that takes no more than the row has: no
// character takes more cells than bytes.
func (d *diffDrawing) fit(text string) int {
	if len(text) > d.doc.width-d.cells {
		return d.cut(text)
	}
	d.cells += csvCells(text)
	return len(text)
}

// edge ends the row in course, with its background to the last cell.
func (d *diffDrawing) edge(look *diffLook) {
	if look.paper != "" {
		d.to(d.doc.width)
	}
	if d.cells > 0 {
		d.out.WriteString(csvReset)
	}
	d.end()
}
