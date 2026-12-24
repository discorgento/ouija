// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/discorgento/ouija/internal/termsafe"
)

const (
	csvSizeNote  = "CSV preview limited to 1 MiB."
	tsvSizeNote  = "TSV preview limited to 1 MiB."
	csvEmptyNote = "No CSV content."
	tsvEmptyNote = "No TSV content."
)

// csvRecord is one record of the file: the source lines it takes, from 0, and
// its fields, or a note of why it could not be read.
type csvRecord struct {
	from, to int
	fields   []string
	note     string
}

// renderCSV draws a file of comma or tab separated values as a table fitted to
// the width. The delimiter comes from the extension and never from the content,
// so the same file is always read the same way.
func renderCSV(src string, width int, kind previewKind) previewDoc {
	width = max(width, 1)
	name, comma, size, empty := "CSV", ',', csvSizeNote, csvEmptyNote
	if kind == tsvFormat {
		name, comma, size, empty = "TSV", '\t', tsvSizeNote, tsvEmptyNote
	}
	if len(src) > maxRead {
		return previewDoc{width: width, warn: true, lines: []string{size}}
	}
	// A byte that is not UTF-8 could be read by a terminal as a control of the
	// C1 range, which termsafe.Clean only drops as a rune.
	src = strings.ToValidUTF8(strings.TrimPrefix(src, bom), "\ufffd")
	records := readCSV(src, name, comma)
	if len(records) == 0 {
		return previewDoc{width: width, warn: true, lines: []string{empty}}
	}
	return newCSVTable(records, name, width).draw()
}

// csvPlace is a line of the source, from 0, and the byte it starts at.
type csvPlace struct {
	line, offset int
}

// forward moves the place to a later line of src, or to the last one it has.
func (p *csvPlace) forward(src string, line int) {
	for p.line < line {
		i := strings.IndexByte(src[p.offset:], '\n')
		if i < 0 {
			return
		}
		p.offset += i + 1
		p.line++
	}
}

// readCSV reads every record of src. A record that cannot be read is a note, and
// the reading goes on at the line after the one it starts on: encoding/csv goes
// on after the line of the error, which for a quote left open is the end of the
// file, so typing one quote would take the rest of the table away. The lines
// inside a cell that was meant to take several are then read as records.
func readCSV(src, name string, comma rune) []csvRecord {
	records := make([]csvRecord, 0, min(strings.Count(src, "\n")+1, 32<<10))
	text := strings.NewReader("")
	// One buffer for every reader, since a file may need one per line.
	buffer := bufio.NewReader(text)
	open := func(offset int) *csv.Reader {
		text.Reset(src[offset:])
		buffer.Reset(text)
		r := csv.NewReader(buffer)
		r.Comma, r.FieldsPerRecord = comma, -1
		return r
	}
	var start, at csvPlace // where the reader began, and where it is
	r := open(0)
	for {
		fields, err := r.Read()
		if err == io.EOF {
			return records
		}
		var failed *csv.ParseError
		if err != nil && !errors.As(err, &failed) {
			// A string gives no other error; stop rather than read it for ever.
			return append(records, csvRecord{from: at.line, to: at.line, note: "Invalid " + name})
		}
		if failed != nil {
			from := start.line + failed.StartLine - 1
			records = append(records, csvRecord{from: from, to: from, note: csvError(src, name, at, start.line, failed)})
			if failed.Line > failed.StartLine {
				at.forward(src, from+1)
				start = at
				r = open(at.offset)
				continue
			}
		}
		end := start.offset + int(r.InputOffset())
		lines := strings.Count(src[at.offset:end], "\n")
		if failed == nil {
			line, _ := r.FieldPos(0)
			last := at.line + lines
			if src[end-1] == '\n' {
				last--
			}
			records = append(records, csvRecord{from: start.line + line - 1, to: last, fields: fields})
		}
		at = csvPlace{line: at.line + lines, offset: end}
	}
}

// csvError is the note of a record that cannot be read: where, as a line and a
// column of runes from 1, and why, with nothing of the file in it. The place at
// is before the error, and the lines of failed are counted from start.
func csvError(src, name string, at csvPlace, start int, failed *csv.ParseError) string {
	at.forward(src, start+failed.Line-1)
	end := min(at.offset+failed.Column-1, len(src))
	before := src[at.offset:end]
	reason := "quote in an unquoted field"
	if errors.Is(failed.Err, csv.ErrQuote) {
		reason = "text after a closing quote"
		// The reader gives one error for both: at the end of the file there is
		// no quote at the column, since none closed the field.
		if end == len(src) || src[end] != '"' {
			reason = "quote not closed"
			before = strings.TrimRight(before, "\r\n")
		}
	}
	return fmt.Sprintf("Invalid %s at %d:%d: %s", name, start+failed.Line, utf8.RuneCountInString(before)+1, reason)
}

// csvTable is the records of a file laid out to a width.
type csvTable struct {
	name    string
	records []csvRecord
	width   int
	most    int      // bytes drawn before the preview stops
	digits  int      // of the largest line number
	want    int      // fields a record is expected to have
	header  bool     // the first record names the columns
	names   []string // of the columns
	named   []bool   // whether the name of each is in the file, and not its number
	cells   []int    // the widest value of each column, with its name
}

// newCSVTable cleans the fields and measures the columns.
func newCSVTable(records []csvRecord, name string, width int) *csvTable {
	t := &csvTable{name: name, records: records, width: width, most: maxCSVBytes}
	t.digits = len(strconv.Itoa(records[len(records)-1].from + 1))
	columns, read := 0, 0
	counts := map[int]int{}
	for _, r := range records {
		if r.note != "" {
			continue
		}
		for i, field := range r.fields {
			r.fields[i] = termsafe.Clean(field)
		}
		read++
		counts[len(r.fields)]++
		columns = max(columns, len(r.fields))
	}
	// The expected number of fields is the most common one, and the first of
	// them on a tie. Taking that of the first record would mark a whole file
	// whose first line is a title or a comment, which exported files often have.
	for _, r := range records {
		if n := len(r.fields); counts[n] > counts[t.want] {
			t.want = n
		}
	}
	t.header = read > 1 && t.isHeader(records[0])
	t.names = make([]string, columns)
	t.named = make([]bool, columns)
	t.cells = make([]int, columns)
	for i := range t.names {
		t.names[i] = strconv.Itoa(i + 1)
		t.cells[i] = len(t.names[i])
	}
	for n, r := range records {
		for i, field := range r.fields {
			if n == 0 && t.header {
				t.cells[i] = 1
				if strings.TrimSpace(field) != "" {
					t.names[i], t.named[i] = field, true
				}
			}
			// A value never takes more cells than it has bytes, so most are not measured.
			if len(field) > t.cells[i] {
				t.cells[i] = max(t.cells[i], csvCells(field))
			}
		}
	}
	return t
}

// isHeader reports whether the first record names the columns: it has the
// number of fields expected, none is a number and none is empty, but for the
// first, which tools that write an index column leave without a name. It is a
// rule on that line alone, so a header of years is taken for data, and a first
// record with only text for a header; nothing is hidden either way.
func (t *csvTable) isHeader(r csvRecord) bool {
	if r.note != "" || len(r.fields) != t.want {
		return false
	}
	for i, field := range r.fields {
		field = strings.TrimSpace(field)
		if field == "" && (i > 0 || len(r.fields) == 1) || csvNumber(field) {
			return false
		}
	}
	return true
}

// csvNumber reports whether a field is a number. ParseFloat also takes words
// such as "nan" and "inf", which here are text.
func csvNumber(field string) bool {
	if !strings.ContainsAny(field, "0123456789") {
		return false
	}
	_, err := strconv.ParseFloat(field, 64)
	return err == nil
}
