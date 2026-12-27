// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/discorgento/ouija/internal/theme"
)

const (
	logSizeNote  = "Only the first 1 MiB is shown."
	logEmptyNote = "No log content."

	// maxLogRows is the most rows a preview draws, as many as a table: a file of
	// 1 MiB of line breaks would draw a million of them and take several times
	// as long as any real log. Past it a note says from which line to read in
	// the source.
	maxLogRows = 1 << 18

	// logBar goes before the lines that belong to the one above. It and the
	// space after it take the first cells of their indentation.
	logBar      = "│"
	logBarCells = 2

	// logIndentShare is the part of the width, one third, that the indentation
	// of a grouped line may take, so that a deep one leaves room for its text.
	logIndentShare = 3
)

// renderLog draws each line of a log under its number, with its time and level
// in color and the lines that go on from another grouped under it. cut says
// that src is only the start of the file. src is the text that the card holds,
// which is without the last line break of the file: one at its end is a blank
// line that the source shows too.
func renderLog(src string, width int, cut bool) previewDoc {
	return drawLog(src, width, cut, maxLogRows)
}

// drawLog is renderLog with the most rows to draw.
func drawLog(src string, width int, cut bool, limit int) previewDoc {
	width = max(width, 1)
	// The length of src does not say that the file was cut: the reader puts three
	// bytes in the place of each one that is not text, and an edit adds more.
	src = strings.TrimPrefix(src, bom)
	// A byte that is not text could be read as the start of a sequence.
	src = strings.ToValidUTF8(src, "\ufffd")
	if logEmpty(src) {
		return logEmptyDoc(width, cut)
	}
	d := newLogDrawing(width, limit, len(src), strings.Count(src, "\n")+1)
	if cut {
		d.note("", logSizeNote)
	}
	d.lines(src)
	d.doc.lines = strings.Split(onlySGR(d.out.String()), "\t")
	return d.doc
}

// logNext parts the first line of src, without its line break, from the rest.
func logNext(src string) (text, rest string, more bool) {
	line, rest, more := strings.Cut(src, "\n")
	return logText(strings.TrimSuffix(line, "\r")), rest, more
}

// logEmpty reports whether every line of src is drawn blank. It stops at the
// first that is not, so it reads little of a real log.
func logEmpty(src string) bool {
	for more := true; more; {
		var text string
		if text, src, more = logNext(src); logIndent(text) < len(text) {
			return false
		}
	}
	return true
}

// logEmptyDoc is the preview of a file with nothing to draw.
func logEmptyDoc(width int, cut bool) previewDoc {
	doc := previewDoc{width: width, warn: true}
	if cut {
		doc.lines = csvWrap(doc.lines, logSizeNote, width)
	}
	doc.lines = csvWrap(doc.lines, logEmptyNote, width)
	return doc
}

// logIndent is how many spaces text starts with.
func logIndent(text string) int { return len(text) - len(strings.TrimLeft(text, " ")) }

// logPiece is a part of a line in one color: it goes from the end of the piece
// before it to the byte to. No ink is the normal color.
type logPiece struct {
	to  int
	ink string
}

// logDrawing draws a log. The rows go to one buffer, parted by tabs, which no
// row has: logText turns those of the file into spaces.
type logDrawing struct {
	doc    previewDoc
	out    strings.Builder
	rows   int
	limit  int // rows to draw before the note that ends the preview
	digits int // of the longest number
	inner  int // cells beside the numbers
	spaces string
	number int // of the line in course, from 1, or 0 once it is drawn
	digit  [20]byte
	pieces []logPiece // of the line in course

	// The group in course: whether a line opened one, the level of that line,
	// and whether the last line was blank, after which only a marked line
	// belongs to it.
	head  bool
	rank  logRank
	blank bool

	gray string
	inks [logFatal + 1]string // by level
	bars [logFatal + 1]string // logBar and its space, in the color of the level
}

// newLogDrawing is a drawing with room for a file of that many bytes and lines.
func newLogDrawing(width, limit, size, lines int) *logDrawing {
	gray, red := sgrColor(theme.Gray), sgrColor(theme.Red)
	d := &logDrawing{limit: limit, gray: gray, pieces: make([]logPiece, 0, 4)}
	d.inks = [...]string{
		logNone: gray, logLow: gray, logInfo: sgrColor(theme.Lavender),
		logWarn: sgrColor(theme.Amber), logError: red, logFatal: "\x1b[1m" + red,
	}
	for rank, ink := range d.inks {
		d.bars[rank] = ink + logBar + csvReset + " "
	}
	lines = min(lines, limit)
	d.digits = len(strconv.Itoa(lines))
	d.inner = max(width-d.gutter(), 1)
	d.spaces = strings.Repeat(" ", max(d.gutter(), d.inner))
	d.doc = previewDoc{width: width, discrete: true, spans: make([]span, 0, lines)}
	// Room for the number and the colors of a line, so that a long file is not
	// copied as it grows, and no more than 8 MiB for one of blank lines.
	d.out.Grow(min(size+lines*(d.gutter()+4*len(gray)), 8<<20))
	return d
}

// gutter is the columns of the line number: its mark, the digits and two spaces.
func (d *logDrawing) gutter() int { return len("#") + d.digits + len("  ") }

// lines draws the lines of src, each with a span of its own, up to the limit.
func (d *logDrawing) lines(src string) {
	from := 0 // the note of the size goes with the first line
	for i, more := 0, true; more; i++ {
		var text string
		text, src, more = logNext(src)
		// Spaces at the end would wrap to rows with nothing on them.
		text = strings.TrimRight(text, " ")
		d.number = i + 1
		whole := d.line(text)
		if d.rows > from {
			d.doc.spans = append(d.doc.spans, span{srcFrom: i, srcTo: i, rowFrom: from, rowTo: d.rows})
		}
		if !whole {
			d.note(d.spaces[:d.gutter()], csvLimitNote("Log", i+1))
			return
		}
		from = d.rows
	}
}

// line draws a line of the file in the group it belongs to, and reports whether
// all of it was under the limit.
func (d *logDrawing) line(text string) bool {
	indent := logIndent(text)
	if indent == len(text) {
		d.blank = true
		return d.begin(false)
	}
	read := readLogLine(text)
	if d.head && (read.marked || read.trace && d.rank >= logWarn) {
		d.blank = false
		return d.grouped(text, indent, d.gray)
	}
	switch {
	case read.stamp > 0 || read.rank != logNone:
		d.open(read.rank)
		return d.recognized(text, read)
	case read.trace:
		d.open(logError)
	case d.head && !d.blank:
		return d.grouped(text, indent, "")
	default:
		d.head = false
	}
	d.pieces = append(d.pieces[:0], logPiece{len(text), ""})
	return d.wrapped(text, "", 0)
}

// open starts a group under the line in course.
func (d *logDrawing) open(rank logRank) { d.head, d.rank, d.blank = true, rank, false }

// recognized draws a line with its time in gray and its level in color.
func (d *logDrawing) recognized(text string, read logLine) bool {
	d.pieces = append(d.pieces[:0], logPiece{read.stamp, d.gray})
	if read.rank != logNone {
		d.pieces = append(d.pieces, logPiece{read.from, ""}, logPiece{read.to, d.inks[read.rank]})
	}
	d.pieces = append(d.pieces, logPiece{len(text), ""})
	return d.wrapped(text, "", 0)
}

// grouped draws a line that belongs to the one that opened the group, after a
// bar in the color of its level. The indentation is kept on every row.
func (d *logDrawing) grouped(text string, indent int, ink string) bool {
	text = text[indent:]
	d.pieces = append(d.pieces[:0], logPiece{len(text), ink})
	return d.wrapped(text, d.bars[d.rank], min(max(indent-logBarCells, 0), d.inner/logIndentShare))
}

// wrapped draws the pieces of text on as many rows as it takes, each after bar
// and indent spaces, and reports whether the limit let all of them through.
func (d *logDrawing) wrapped(text, bar string, indent int) bool {
	width := d.inner - indent
	if bar != "" {
		width -= logBarCells
	}
	width = max(width, 1)
	piece := 0
	for from := 0; from < len(text); {
		if !d.begin(true) {
			return false
		}
		d.out.WriteString(bar)
		d.out.WriteString(d.spaces[:indent])
		end, next := logCut(text[from:], width)
		piece = d.paint(text, from, from+end, piece)
		from += next
	}
	return true
}

// paint draws the bytes of text between two offsets in the color of their
// pieces. It looks for them from piece on and returns the one it ended at,
// where the next row starts to look.
func (d *logDrawing) paint(text string, from, to, piece int) int {
	for from < to {
		for d.pieces[piece].to <= from {
			piece++
		}
		ink, end := d.pieces[piece].ink, min(d.pieces[piece].to, to)
		d.out.WriteString(ink)
		d.out.WriteString(text[from:end])
		if ink != "" {
			d.out.WriteString(csvReset)
		}
		from = end
	}
	return piece
}

// begin starts a row of the line in course, the first with its number, unless
// the preview has all the rows it draws. The gutter ends in spaces only when
// there is text after it.
func (d *logDrawing) begin(text bool) bool {
	if d.rows >= d.limit {
		return false
	}
	d.next()
	if d.number == 0 {
		d.out.WriteString(d.spaces[:d.gutter()])
		return true
	}
	number := strconv.AppendInt(d.digit[:0], int64(d.number), 10)
	d.number = 0
	d.out.WriteString(d.spaces[:d.digits-len(number)])
	d.out.WriteString(d.gray)
	d.out.WriteByte('#')
	d.out.Write(number)
	d.out.WriteString(csvReset)
	if text {
		d.out.WriteString("  ")
	}
	return true
}

// next parts the row to come from the one before it.
func (d *logDrawing) next() {
	if d.rows > 0 {
		d.out.WriteByte('\t')
	}
	d.rows++
}

// note draws a note, which drawPreview paints amber, wrapped to the width.
func (d *logDrawing) note(label, text string) {
	for _, row := range csvWrap(nil, text, max(d.doc.width-len(label), 1)) {
		d.doc.notes = append(d.doc.notes, d.rows)
		d.next()
		d.out.WriteString(label)
		d.out.WriteString(row)
	}
}

// logCut is where the first row of s ends and where the next one starts, which
// is after the space it is cut at. A word that fits on a row goes whole to the
// next; a longer one, as a path or a hash is, fills this row, which would
// otherwise be left with little on it. It reads no more than two rows of s.
func logCut(s string, width int) (end, next int) {
	// No character takes more cells than bytes.
	if len(s) <= width {
		return len(s), len(s)
	}
	cells, space := 0, 0
	text := false // the row has more than spaces, so that a cut leaves something on it
	for end < len(s) {
		size, n := logGlyph(s[end:])
		if cells+n > width && end > 0 {
			break
		}
		if s[end] != ' ' {
			text = true
		} else if text {
			space = end
		}
		cells += n
		end += size
	}
	switch {
	case end == len(s):
		return end, end
	case s[end] == ' ':
		return end, end + 1
	case space > 0 && logWordFits(s[space+1:], width):
		return space, space + 1
	}
	return end, end
}

// logWordFits reports whether the word s starts with takes one row at most.
func logWordFits(s string, width int) bool {
	cells := 0
	for i := 0; i < len(s) && s[i] != ' '; {
		size, n := logGlyph(s[i:])
		if cells += n; cells > width {
			return false
		}
		i += size
	}
	return true
}

// logGlyph is csvGlyph with a short way for plain text, which most logs are.
func logGlyph(s string) (size, cells int) {
	if s[0] < utf8.RuneSelf && (len(s) == 1 || s[1] < utf8.RuneSelf) {
		return 1, 1
	}
	return csvGlyph(s)
}
