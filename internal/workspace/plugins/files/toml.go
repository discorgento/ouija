// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// tomlItemKind is what a statement of the file is.
type tomlItemKind uint8

const (
	tomlPair   tomlItemKind = iota // key = value
	tomlHeader                     // [table]
	tomlEntry                      // [[array of tables]]
	tomlBroken                     // something that could not be read
)

// maxTOMLRereads is how many times the size of the file may be read again after
// statements that could not be read. Each of them can run far before it fails,
// and reading resumes on its second line: a file where every line opens one more
// table would be read once for each of the maxTOMLDepth levels, on every key
// typed. Once is enough for a text left open at the top, which runs to the end
// of the file, and twice took 1 MiB of such lines past 100 ms. Past the bound,
// reading resumes where the statement failed, and what it had gone over is not
// shown.
const maxTOMLRereads = 1

// minTOMLRereads is how many bytes may be read again however small the file is.
// They cost less than a millisecond, and without them a few broken lines of a
// short file would use up the bound and take good ones with them.
const minTOMLRereads = 64 << 10

// tomlItem is a statement of the file, in source order.
type tomlItem struct {
	kind   tomlItemKind
	line   int    // where it starts, from 0
	last   int    // where its value ends, or line when it has none
	key    string // as written, without the brackets of a header
	value  tomlNode
	number int    // of an entry in its array, from 1, or 0 when err is set
	err    string // the whole note, "Invalid TOML at 3:1: duplicate key", or empty
}

// tomlDocument reads the statements of a file one at a time.
type tomlDocument struct {
	reader tomlReader
	root   tomlTable
	table  *tomlTable // the one the keys go to, or nil for root
	broken bool       // the last statement could not be read
	reread int        // bytes read again so far, see maxTOMLRereads
	seen   int        // the byte that line was counted up to
	line   int        // the line seen is on, from 0
}

// newTOMLDocument reads src, which has no byte order mark.
func newTOMLDocument(src string) *tomlDocument { return &tomlDocument{reader: tomlReader{src: src}} }

// next is the next statement, or false at the end of the file. Statements in a
// row that cannot be read give one item, the first: a broken list would
// otherwise give an error for each of its lines.
func (d *tomlDocument) next() (tomlItem, bool) {
	for {
		var start int
		if d.reader.gap() {
			start = d.reader.pos
			if start >= len(d.reader.src) {
				return tomlItem{}, false
			}
			if item, ok := d.statement(); ok {
				d.broken = false
				return item, true
			}
			if d.reader.src[start] == '[' {
				// A header still being typed over keys that are there: they are not
				// of the table above, and would be reported as repeated in it.
				d.table = &tomlTable{}
			}
		} else {
			// Only a comment fails here, and it is alone on its line.
			start = strings.LastIndexByte(d.reader.src[:d.reader.err.at], '\n') + 1
		}
		failure := *d.reader.err
		d.resume(start)
		if d.broken {
			continue
		}
		d.broken = true
		line := d.lineAt(start)
		return tomlItem{kind: tomlBroken, line: line, last: line, err: d.note(failure.at, failure.reason)}, true
	}
}

// resume moves the reader past a statement that failed: to the line after the
// one it started on or, when too much was read again already, to the first line
// that it did not read.
func (d *tomlDocument) resume(start int) {
	d.reader.err = nil
	failed := d.reader.pos
	following := tomlNextLine(d.reader.src, start)
	again := max(failed-following, 0)
	if d.reread+again <= max(maxTOMLRereads*len(d.reader.src), minTOMLRereads) {
		d.reread += again
		d.reader.pos = following
		return
	}
	// The line it failed at the very start of was not read.
	d.reader.pos = tomlNextLine(d.reader.src, failed-1)
}

// tomlNextLine is where the line after the one of the byte at starts.
func tomlNextLine(src string, at int) int {
	if n := strings.IndexByte(src[at:], '\n'); n >= 0 {
		return at + n + 1
	}
	return len(src)
}

// lineAt is the line of the byte at, from 0. It counts on from the last call,
// so at never goes back.
func (d *tomlDocument) lineAt(at int) int {
	d.line += strings.Count(d.reader.src[d.seen:at], "\n")
	d.seen = at
	return d.line
}

// note is the text of an error at a byte of the statement that lineAt was last
// asked about. It reads no more than the statement did to get there.
func (d *tomlDocument) note(at int, reason string) string {
	src := d.reader.src
	line := d.line + strings.Count(src[d.seen:at], "\n")
	column := utf8.RuneCountInString(src[strings.LastIndexByte(src[:at], '\n')+1 : at])
	return fmt.Sprintf("Invalid TOML at %d:%d: %s", line+1, column+1, reason)
}

// expect reads text, or fails when something else is there.
func (d *tomlDocument) expect(text string) bool {
	r := &d.reader
	if !strings.HasPrefix(r.src[r.pos:], text) {
		return r.fail(r.pos, "expected "+text)
	}
	r.pos += len(text)
	return true
}

// statement reads the header or the pair at the reader, up to the next line.
func (d *tomlDocument) statement() (tomlItem, bool) {
	if d.reader.peek() == '[' {
		return d.header()
	}
	return d.pair()
}

// pair reads key = value and defines the key in the table of the last header.
func (d *tomlDocument) pair() (tomlItem, bool) {
	r := &d.reader
	start := r.pos
	parts, shown, ok := r.key()
	if !ok || !d.expect("=") {
		return tomlItem{}, false
	}
	r.space()
	r.clash = nil
	value, ok := r.value(0)
	end := r.pos
	if !ok || !r.end() {
		return tomlItem{}, false
	}
	item := tomlItem{kind: tomlPair, line: d.lineAt(start), key: shown, value: value}
	item.last = item.line + strings.Count(r.src[start:end], "\n")
	table := d.table
	if table == nil {
		table = &d.root
	}
	if reason := table.set(parts); reason != "" {
		item.err = d.note(start, reason)
	} else if r.clash != nil {
		item.err = d.note(r.clash.at, r.clash.reason)
	}
	return item, true
}

// header reads [table] or [[array of tables]] and opens what it names. After
// one that clashes the keys go to a table of their own, so that they are not
// reported as repeated too.
func (d *tomlDocument) header() (tomlItem, bool) {
	r := &d.reader
	start := r.pos
	kind, closing := tomlHeader, "]"
	if strings.HasPrefix(r.src[start:], "[[") {
		kind, closing = tomlEntry, "]]"
	}
	r.pos += len(closing)
	r.space()
	at := r.pos
	parts, shown, ok := r.key()
	if !ok || !d.expect(closing) || !r.end() {
		return tomlItem{}, false
	}
	item := tomlItem{kind: kind, line: d.lineAt(start), key: shown}
	item.last = item.line
	table, reason := d.root.parent(parts)
	if reason == "" {
		name := parts[len(parts)-1]
		if kind == tomlEntry {
			table, item.number, reason = table.entry(name)
		} else {
			table, reason = table.open(name)
		}
	}
	if reason != "" {
		table = &tomlTable{}
		item.err = d.note(at, reason)
	}
	d.table = table
	return item, true
}

// tomlOrigin is how a table came to be, which decides what may add to it.
type tomlOrigin uint8

const (
	tomlDefined  tomlOrigin = iota // by its own header, or the root: never again by a header
	tomlImplicit                   // by the header of a table inside it: once by its own header
	tomlDotted                     // by a dotted key: only by more dotted keys
	tomlEntries                    // an array of tables: by more entries
	tomlValue                      // not a table, or an inline one: closed
)

// maxTOMLScan is how many names a table looks through one by one before it
// keeps a map of them. Most tables have fewer, and a map for each would take
// most of the memory of a lock file of thousands.
const maxTOMLScan = 8

// tomlTable is what a table of the file has defined so far. The zero value is
// an empty table.
type tomlTable struct {
	origin  tomlOrigin
	names   []string
	tables  []*tomlTable   // what each of names is
	index   map[string]int // where each of names is, past maxTOMLScan of them
	last    *tomlTable     // the last entry of an array of tables
	entries int            // how many entries it has
}

// tomlClosed stands for every value, since nothing is ever defined in one.
var tomlClosed = &tomlTable{origin: tomlValue}

// child is what name is in t, or nil.
func (t *tomlTable) child(name string) *tomlTable {
	if t.index != nil {
		if i, ok := t.index[name]; ok {
			return t.tables[i]
		}
		return nil
	}
	for i, other := range t.names {
		if other == name {
			return t.tables[i]
		}
	}
	return nil
}

// add defines name in t, which does not have it.
func (t *tomlTable) add(name string, child *tomlTable) *tomlTable {
	t.names = append(t.names, name)
	t.tables = append(t.tables, child)
	switch {
	case t.index != nil:
		t.index[name] = len(t.names) - 1
	case len(t.names) > maxTOMLScan:
		t.index = make(map[string]int, 2*len(t.names))
		for i, other := range t.names {
			t.index[other] = i
		}
	}
	return child
}

// set defines the key parts under t and returns why it could not, or nothing.
// A table made by a dotted key can only be extended from the section it was made
// in, which needs no check: the table that a header opens gets no keys once the
// next one comes, and neither do those inside it.
func (t *tomlTable) set(parts []string) string {
	last := len(parts) - 1
	// Nothing changes until the whole key is known to fit.
	table := t
	for i, name := range parts {
		child := table.child(name)
		if child == nil {
			break
		}
		switch {
		case i == last:
			return "duplicate key"
		case child.origin == tomlValue:
			return "the key already has a value"
		case child.origin == tomlImplicit, child.origin == tomlDotted:
		default:
			return "the table is already defined"
		}
		table = child
	}
	table = t
	for _, name := range parts[:last] {
		child := table.child(name)
		if child == nil {
			child = table.add(name, &tomlTable{})
		}
		// One that only a header below it had implied is now defined here, so
		// its own header can no longer come.
		child.origin = tomlDotted
		table = child
	}
	table.add(parts[last], tomlClosed)
	return ""
}

// parent is the table that the last of parts is in, for a header, made along
// the way when it is not there. In an array of tables it is the last entry.
func (t *tomlTable) parent(parts []string) (*tomlTable, string) {
	for _, name := range parts[:len(parts)-1] {
		child := t.child(name)
		switch {
		case child == nil:
			child = t.add(name, &tomlTable{origin: tomlImplicit})
		case child.origin == tomlEntries:
			child = child.last
		case child.origin == tomlValue:
			return nil, "the key already has a value"
		}
		t = child
	}
	return t, ""
}

// open defines the table name in t by its own header.
func (t *tomlTable) open(name string) (*tomlTable, string) {
	child := t.child(name)
	if child == nil {
		return t.add(name, &tomlTable{}), ""
	}
	switch child.origin {
	case tomlImplicit:
		child.origin = tomlDefined
		return child, ""
	case tomlEntries:
		return nil, "already defined as an array of tables"
	case tomlValue:
		return nil, "the key already has a value"
	default:
		return nil, "the table is already defined"
	}
}

// entry adds an entry to the array of tables name in t and returns its number,
// from 1.
func (t *tomlTable) entry(name string) (*tomlTable, int, string) {
	array := t.child(name)
	switch {
	case array == nil:
		array = t.add(name, &tomlTable{origin: tomlEntries})
	case array.origin == tomlValue:
		return nil, 0, "the key already has a value"
	case array.origin != tomlEntries:
		return nil, 0, "already defined, and not as an array of tables"
	}
	array.last = &tomlTable{}
	array.entries++
	return array.last, array.entries, ""
}
