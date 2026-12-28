// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

const (
	jsonlSizeNote  = "JSON Lines preview limited to 1 MiB."
	jsonlEmptyNote = "No JSON Lines content."

	// maxJSONLLine is the longest line shown as a record. It is not there for
	// speed: reading a line of 1 MiB takes a few milliseconds. It is there to be
	// read: 256 KiB already wrap to some 3,400 rows of one string at 78 columns,
	// and to tens of thousands when its members open one per row, which pushes
	// the records around it out of sight. It also limits what one record keeps
	// in the cache, though not to its size: opened, each row adds its indent and
	// colors, and a deeply nested record of 256 KiB was measured at about 12 MB
	// of rows. Past it, the source is where to read it.
	maxJSONLLine = 256 << 10

	// maxJSONLMembers is how many members or items of the top level of a record
	// are drawn before "…N more" when nested values are folded: folded, a record
	// is a summary of its line, read whole in the source or opened with the
	// fold button.
	maxJSONLMembers = 20

	// maxCachedRecords is how many records the JSON Lines cache keeps. It holds a
	// file of 100,000 records in about 12 MiB, as measured; the most a file of
	// 1 MiB can have (524,288 lines of "1") would take some 84 MiB, mostly in the
	// cost of each entry that maxCachedBytes does not count. A file with more
	// records than this empties the cache on every render and is read whole each
	// time, off the main loop.
	maxCachedRecords = 1 << 17
)

// jsonlEntry is one record of a render: its source line, its rows, whether
// they are a note, and, for those drawn in this render, the key to keep them
// by, empty when they are not kept.
type jsonlEntry struct {
	line  int
	rows  []string
	note  bool
	drawn bool
	key   string
}

// renderJSONL draws each line of a JSON Lines file as a record of its own, so a
// line that is not JSON is a note and the others are drawn as usual. Records
// are kept in cache without their number, so editing a line reads that line
// only.
func renderJSONL(src string, width int, folded bool, cache *blockCache) previewDoc {
	width = max(width, 1)
	if len(src) > maxRead {
		return previewDoc{width: width, warn: true, lines: []string{jsonlSizeNote}}
	}
	lines := strings.Split(strings.TrimPrefix(src, bom), "\n")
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
	// The key holds what the rows depend on besides the text: their width and
	// whether nested values are folded.
	reader := jsonlReader{width: inner, folded: folded, prefix: strconv.Itoa(inner) + "o\x00", cache: cache, inks: newJSONInks()}
	if folded {
		reader.prefix = strconv.Itoa(inner) + "f\x00"
	}

	// Bound the initial allocation even for files made mostly of blank lines.
	capacity := min(last+1, 32<<10)
	entries := make([]jsonlEntry, 0, capacity)
	drawn := 0
	for i, line := range lines[:last+1] {
		if jsonlBlank(line) {
			continue
		}
		entry := reader.rows(line)
		entry.line = i
		if entry.drawn {
			drawn++
		}
		entries = append(entries, entry)
	}
	jsonlClean(entries, drawn, cache)
	return jsonlDoc(entries, width, digits, reader.inks.null, capacity)
}

// jsonlDoc puts the records together, each after its number, with the rows
// that wrap under the value.
func jsonlDoc(entries []jsonlEntry, width, digits int, ink string, capacity int) previewDoc {
	pad := strings.Repeat(" ", len("#")+digits+len("  "))
	doc := previewDoc{width: width, discrete: true, spans: make([]span, 0, capacity), lines: make([]string, 0, capacity)}
	for _, e := range entries {
		from := len(doc.lines)
		number := strconv.Itoa(e.line + 1)
		label := strings.Repeat(" ", digits-len(number)) + "#" + number + "  "
		// A note row is painted amber whole by drawPreview: a reset after a gray
		// number would end that amber before the message.
		if !e.note {
			label = strings.Repeat(" ", digits-len(number)) + ink + "#" + number + "\x1b[0m  "
		}
		for j, row := range e.rows {
			if j == 0 {
				doc.lines = append(doc.lines, label+row)
			} else {
				doc.lines = append(doc.lines, pad+row)
			}
			if e.note {
				doc.notes = append(doc.notes, len(doc.lines)-1)
			}
		}
		doc.spans = append(doc.spans, span{srcFrom: e.line, srcTo: e.line, rowFrom: from, rowTo: len(doc.lines)})
	}
	return doc
}

// jsonlClean passes the rows drawn in this render through onlySGR and keeps them
// in the cache. They go joined, so the rows kept share one text: with a text for
// each, the cache of 1 MiB of short records took 3 MiB more.
func jsonlClean(entries []jsonlEntry, drawn int, cache *blockCache) {
	if drawn == 0 {
		return
	}
	var all []string
	for _, e := range entries {
		if e.drawn {
			all = append(all, e.rows...)
		}
	}
	// strconv.Quote escapes tabs in both keys and string values, and notes are
	// fixed text, so literal tabs can separate rows for a single pass; when
	// anything else got in the way, each row goes alone.
	clean := strings.Split(onlySGR(strings.Join(all, "\t")), "\t")
	if len(clean) != len(all) {
		clean = make([]string, len(all))
		for i, row := range all {
			clean[i] = onlySGR(row)
		}
	}
	for i := range entries {
		e := &entries[i]
		if !e.drawn {
			continue
		}
		n := len(e.rows)
		e.rows, clean = clean[:n:n], clean[n:]
		if e.key != "" {
			cache.put(e.key, e.rows)
		}
	}
}

// jsonlBlank reports whether a line has only JSON whitespace, which the preview
// leaves out and the source keeps.
func jsonlBlank(line string) bool { return strings.Trim(line, " \t\r") == "" }

// jsonlReader draws the records of one render. Its tokens are reused from one
// record to the next, since the rows drawn keep none of them.
type jsonlReader struct {
	width  int
	folded bool
	prefix string // what the rows depend on besides the line, in front of it in the key
	cache  *blockCache
	inks   jsonInks
	tokens []jsonlToken
}

// rows is the rows of one record drawn to width, from the cache when it
// was drawn before. A note is kept under its own key, which no record has, so
// a line that stays invalid is not checked again on every key either.
func (d *jsonlReader) rows(line string) jsonlEntry {
	width, cache := d.width, d.cache
	if len(line) > maxJSONLLine {
		return jsonlEntry{rows: jsonlNote(fmt.Sprintf("line over %d KiB not shown", maxJSONLLine>>10), width), note: true, drawn: true}
	}
	key := d.prefix + line
	if rows, ok := cache.get(key); ok {
		return jsonlEntry{rows: rows}
	}
	if rows, ok := cache.get("!" + key); ok {
		return jsonlEntry{rows: rows, note: true}
	}
	invalid := func() jsonlEntry {
		_, column := jsonErrorAt(line, 0)
		return jsonlEntry{rows: jsonlNote(fmt.Sprintf("Invalid JSON at column %d", column), width), note: true, drawn: true, key: "!" + key}
	}
	if !json.Valid([]byte(line)) {
		return invalid()
	}
	tokens, err := jsonlTokens(line, d.inks, d.tokens[:0], d.folded)
	if err != nil || len(tokens) == 0 {
		return invalid()
	}
	d.tokens = tokens
	r := jsonlRecord{rowWriter: rowWriter{doc: previewDoc{width: width}}, tokens: tokens, folded: d.folded, inks: d.inks}
	r.draw()
	// The space after a colon stays when the value after it does not fit beside
	// it and starts the next row: no row ends with it. Spaces inside a string
	// are followed by the reset of its color, so only the ones left over are cut.
	for i, row := range r.doc.lines {
		r.doc.lines[i] = strings.TrimRight(row, " ")
	}
	return jsonlEntry{rows: r.doc.lines, drawn: true, key: key}
}

// jsonlNote is a note wrapped to width, with nothing of the file in it.
func jsonlNote(text string, width int) []string {
	w := rowWriter{doc: previewDoc{width: width}}
	w.write(text, "")
	w.flush()
	return w.doc.lines
}
