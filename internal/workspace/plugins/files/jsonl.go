// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/discorgento/ouija/internal/termsafe"
)

const (
	jsonlSizeNote  = "JSON Lines preview limited to 1 MiB."
	jsonlEmptyNote = "No JSON Lines content."

	// maxJSONLLine is the longest line shown as a record. It is not there for
	// speed: reading a line of 1 MiB takes a few milliseconds. It is there to be
	// read: 256 KiB already wrap to some 3,400 rows of one record at 78 columns,
	// which pushes the records around it out of sight, and it bounds what one
	// record can keep in the cache. Past it, the source is where to read it.
	maxJSONLLine = 256 << 10

	// maxJSONLMembers is how many members or items of the top level of a record
	// are drawn before "…N more": a record is one line of the source, and its
	// preview is a summary of it, read whole in the source.
	maxJSONLMembers = 20

	// maxCachedRecords is how many records the JSON Lines cache keeps. It holds a
	// file of 100,000 records in about 12 MiB, as measured; the most a file of
	// 1 MiB can have (524,288 lines of "1") would take some 84 MiB, mostly in the
	// cost of each entry that maxCachedBytes does not count. A file with more
	// records than this empties the cache on every render and is read whole each
	// time, off the main loop.
	maxCachedRecords = 1 << 17
)

// errJSONLKey is a member of an object without a string key, which a valid
// line never has.
var errJSONLKey = errors.New("object member without a key")

// jsonlRecord draws one record in its compact form.
type jsonlRecord struct {
	rowWriter
	jsonInks
	dec *json.Decoder
}

// renderJSONL draws each line of a JSON Lines file as a record of its own, so a
// line that is not JSON is a note and the others are drawn as usual. Valid
// records are kept in cache without their number, so editing a line reads that
// line only.
func renderJSONL(src string, width int, cache *blockCache) previewDoc {
	width = max(width, 1)
	if len(src) > maxRead {
		return previewDoc{width: width, warn: true, lines: []string{jsonlSizeNote}}
	}
	lines := strings.Split(strings.TrimPrefix(src, "\ufeff"), "\n")
	last := -1
	for i, line := range lines {
		lines[i] = strings.TrimSuffix(line, "\r")
		if !jsonlBlank(lines[i]) {
			last = i
		}
	}
	if last < 0 {
		return previewDoc{width: width, warn: true, lines: []string{jsonlEmptyNote}}
	}
	digits := len(strconv.Itoa(last + 1))
	gutter := len("#") + digits + len("  ")
	inner := max(width-gutter, 1)
	prefix := strconv.Itoa(inner) + "\x00"
	inks := newJSONInks()
	pad := strings.Repeat(" ", gutter)

	// Bound the initial allocation even for files made mostly of blank lines.
	capacity := min(last+1, 32<<10)
	doc := previewDoc{width: width, discrete: true, spans: make([]span, 0, capacity), lines: make([]string, 0, capacity)}
	for i, line := range lines[:last+1] {
		if jsonlBlank(line) {
			continue
		}
		rows, note := jsonlRows(line, inner, prefix, cache, inks)
		from := len(doc.lines)
		number := strconv.Itoa(i + 1)
		label := strings.Repeat(" ", digits-len(number)) + inks.null + "#" + number + "\x1b[0m  "
		for j, row := range rows {
			if j == 0 {
				doc.lines = append(doc.lines, label+row)
			} else {
				doc.lines = append(doc.lines, pad+row)
			}
			if note {
				doc.notes = append(doc.notes, len(doc.lines)-1)
			}
		}
		doc.spans = append(doc.spans, span{srcFrom: i, srcTo: i, rowFrom: from, rowTo: len(doc.lines)})
	}
	return doc
}

// jsonlBlank reports whether a line has only JSON whitespace, which the preview
// leaves out and the source keeps.
func jsonlBlank(line string) bool { return strings.Trim(line, " \t\r") == "" }

// jsonlRows is the rows of one record drawn to width, from the cache when it
// was drawn before, and whether they are a note instead of a value.
func jsonlRows(line string, width int, prefix string, cache *blockCache, inks jsonInks) ([]string, bool) {
	if len(line) > maxJSONLLine {
		return jsonlNote(fmt.Sprintf("line over %d KiB not shown", maxJSONLLine>>10), width), true
	}
	key := prefix + line
	if rows, ok := cache.get(key); ok {
		return rows, false
	}
	if !json.Valid([]byte(line)) {
		_, column := jsonErrorAt(line, 0)
		return jsonlNote(fmt.Sprintf("Invalid JSON at column %d", column), width), true
	}
	r := jsonlRecord{rowWriter: rowWriter{doc: previewDoc{width: width}}, jsonInks: inks, dec: json.NewDecoder(strings.NewReader(line))}
	r.dec.UseNumber()
	if err := r.value(true); err != nil {
		_, column := jsonErrorAt(line, int(r.dec.InputOffset()))
		return jsonlNote(fmt.Sprintf("Invalid JSON at column %d", column), width), true
	}
	if r.cells > 0 || len(r.doc.lines) == 0 {
		r.flush()
	}
	// strconv.Quote escapes tabs in both keys and string values, so literal
	// tabs can separate rows for a single pass through onlySGR.
	rows := strings.Split(onlySGR(strings.Join(r.doc.lines, "\t")), "\t")
	cache.put(key, rows)
	return rows, false
}

// jsonlNote is a note wrapped to width, with nothing of the file in it.
func jsonlNote(text string, width int) []string {
	w := rowWriter{doc: previewDoc{width: width}}
	w.write(text, "")
	w.flush()
	return w.doc.lines
}

// value draws the next value of the record: the top level shows its first
// members, and a container below it is folded to the count of its members.
func (r *jsonlRecord) value(top bool) error {
	token, err := r.dec.Token()
	if err != nil {
		return err
	}
	// A comma after a member stays on its row: room is kept for it.
	trail := ""
	if !top && r.dec.More() {
		trail = ","
	}
	switch v := token.(type) {
	case json.Delim:
		if !top {
			return r.folded(v, trail)
		}
		return r.members(v)
	case string:
		r.token(strconv.Quote(termsafe.Clean(v)), r.str, trail)
	case json.Number:
		r.token(v.String(), r.number, trail)
	case bool:
		r.token(strconv.FormatBool(v), r.boolean, trail)
	case nil:
		r.token("null", r.null, trail)
	}
	return nil
}

// token writes s on the row in course, or starts the next row with it when it
// would be cut there and fits whole on a row, with room for the punctuation
// in trail that follows it; longer ones are cut by width.
func (r *jsonlRecord) token(s, ink, trail string) {
	r.room(s, trail)
	r.write(s, ink)
}

// room starts a new row when s and the trail after it would be cut on the row
// in course and fit whole on a row of their own; when only s fits a row, the
// trail is not counted.
func (r *jsonlRecord) room(s, trail string) {
	need := jsonlCells(s)
	if with := need + jsonlCells(trail); with <= r.doc.width {
		need = with
	}
	if r.cells > 0 && r.cells+need > r.doc.width && need <= r.doc.width {
		r.flush()
	}
}

// jsonlCells is the terminal cells s takes.
func jsonlCells(s string) int {
	cells := 0
	for _, c := range s {
		cells += runeCells(c)
	}
	return cells
}

// separator writes a comma or a colon and the space after it, which is left
// out when the row is full, so no row starts with a space.
func (r *jsonlRecord) separator(mark string) {
	r.token(mark, "", "")
	if r.cells < r.doc.width {
		r.write(" ", "")
	}
}

// members draws the first members of the top level container and counts the
// rest, after its opening token was read.
func (r *jsonlRecord) members(open json.Delim) error {
	object := open == '{'
	r.token(open.String(), "", "")
	shown, more := 0, 0
	for r.dec.More() {
		if shown == maxJSONLMembers {
			n, err := r.count(object)
			if err != nil {
				return err
			}
			more = n
			break
		}
		if shown > 0 {
			r.separator(",")
		}
		if object {
			token, err := r.dec.Token()
			key, ok := token.(string)
			if err != nil || !ok {
				return fmt.Errorf("read key: %w", errJSONLKey)
			}
			r.token(strconv.Quote(termsafe.Clean(key)), r.key, ":")
			r.separator(":")
		}
		if err := r.value(false); err != nil {
			return err
		}
		shown++
	}
	if more > 0 {
		r.separator(",")
		r.token(fmt.Sprintf("…%d more", more), r.null, "")
	} else if _, err := r.dec.Token(); err != nil {
		return err
	}
	r.token(jsonlClose(open), "", "")
	return nil
}

// folded draws a container below the top level as the count of its members,
// after its opening token was read, with room for the punctuation in trail.
func (r *jsonlRecord) folded(open json.Delim, trail string) error {
	object := open == '{'
	n, err := r.count(object)
	if err != nil {
		return err
	}
	if n == 0 {
		r.token(open.String()+jsonlClose(open), "", trail)
		return nil
	}
	noun := "items"
	if object {
		noun = "keys"
	}
	if n == 1 {
		noun = strings.TrimSuffix(noun, "s")
	}
	count := fmt.Sprintf("…%d %s", n, noun)
	r.room(open.String()+count+jsonlClose(open), trail)
	r.write(open.String(), "")
	r.write(count, r.null)
	r.write(jsonlClose(open), "")
	return nil
}

// count reads the members left in a container up to its closing token, that
// one included, and reports how many there were. It keeps a depth instead of
// recursing, so nesting costs no stack.
func (r *jsonlRecord) count(object bool) (int, error) {
	starts, depth := 0, 0
	for {
		token, err := r.dec.Token()
		if err != nil {
			return 0, err
		}
		delim, isDelim := token.(json.Delim)
		if isDelim && (delim == '}' || delim == ']') {
			if depth == 0 {
				if object { // a key and its value start at the top of an object
					return starts / 2, nil
				}
				return starts, nil
			}
			depth--
			continue
		}
		if depth == 0 {
			starts++
		}
		if isDelim {
			depth++
		}
	}
}

// jsonlClose is the token that closes a container opened by open.
func jsonlClose(open json.Delim) string {
	if open == '{' {
		return "}"
	}
	return "]"
}
