// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/discorgento/ouija/internal/termsafe"
)

// errJSONLKey is a member of an object without a string key, which a valid
// line never has.
var errJSONLKey = errors.New("object member without a key")

// jsonlToken is one token of a record, read once and drawn as many ways as
// needed: on one row, or opened one member per row.
type jsonlToken struct {
	open  byte   // '{' or '[' for a container, 0 for a key or a scalar
	key   bool   // a key of an object
	str   bool   // a key or a string, quoted only when it is drawn
	text  string // what a key or a scalar is drawn as, once quoted
	ink   string // its color
	end   int    // for a container, the index of the token after its last member
	count int    // for a container, how many members it has
}

// jsonlRecord draws one record: a value that fits on its row stays on it, and
// one that does not opens as JSON does, one member per row. Nested containers
// are folded to their count when folded.
type jsonlRecord struct {
	rowWriter
	tokens []jsonlToken
	folded bool
	inks   jsonInks
	over   bool // drawing on one row ran past the width
}

// jsonlTokens reads a valid line into its tokens, appended to tokens, keeping
// key order, repeated keys and the spelling of numbers. The closing token of a
// container is not kept: end marks where its members stop. Folded, only what
// is drawn is kept: the first members of the top and the count of the
// containers in them, so a long record costs a count past those.
func jsonlTokens(line string, inks jsonInks, tokens []jsonlToken, folded bool) ([]jsonlToken, error) {
	dec := json.NewDecoder(strings.NewReader(line))
	dec.UseNumber()
	type level struct {
		at      int // its token, or -1 when it is not kept
		object  bool
		wantKey bool
	}
	var stack []level
	// kept reports whether the token read now is kept, its container having
	// counted it already.
	kept := func() bool {
		n := len(stack)
		if n == 0 {
			return true
		}
		parent := stack[n-1].at
		switch {
		case parent < 0:
			return false
		case folded && n >= 2:
			return false
		case folded && tokens[parent].count > maxJSONLMembers:
			return false
		}
		return true
	}
	for {
		token, err := dec.Token()
		if err == io.EOF {
			return tokens, nil
		}
		if err != nil {
			return nil, err
		}
		if delim, ok := token.(json.Delim); ok && (delim == '}' || delim == ']') {
			if at := stack[len(stack)-1].at; at >= 0 {
				tokens[at].end = len(tokens)
			}
			stack = stack[:len(stack)-1]
			continue
		}
		if n := len(stack); n > 0 {
			top := &stack[n-1]
			counts := top.object && top.wantKey || !top.object
			if counts && top.at >= 0 {
				tokens[top.at].count++
			}
			if top.object && top.wantKey {
				key, ok := token.(string)
				if !ok {
					return nil, errJSONLKey
				}
				if kept() {
					tokens = append(tokens, jsonlToken{key: true, str: true, text: key, ink: inks.key})
				}
				top.wantKey = false
				continue
			}
			top.wantKey = top.object
		}
		keep := kept()
		if delim, ok := token.(json.Delim); ok {
			at := -1
			if keep {
				at = len(tokens)
				tokens = append(tokens, jsonlToken{open: byte(delim)})
			}
			stack = append(stack, level{at: at, object: delim == '{', wantKey: delim == '{'})
			continue
		}
		if !keep {
			continue
		}
		switch v := token.(type) {
		case string:
			tokens = append(tokens, jsonlToken{str: true, text: v, ink: inks.str})
		case json.Number:
			tokens = append(tokens, jsonlToken{text: v.String(), ink: inks.number})
		case bool:
			tokens = append(tokens, jsonlToken{text: strconv.FormatBool(v), ink: inks.boolean})
		case nil:
			tokens = append(tokens, jsonlToken{text: "null", ink: inks.null})
		}
	}
}

// text is what the key or scalar at i is drawn as. A string is cleaned and
// quoted the first time, so the members a folded record counts without showing
// cost nothing to quote.
func (r *jsonlRecord) text(i int) string {
	t := &r.tokens[i]
	if t.str {
		t.text, t.str = strconv.Quote(termsafe.Clean(t.text)), false
	}
	return t.text
}

// draw draws the record to the rows of the writer: what fits on the row in
// course stays on it, and what does not opens one member per row.
func (r *jsonlRecord) draw() {
	r.opened(0, 0, "")
	if r.cells > 0 || len(r.doc.lines) == 0 {
		r.flush()
	}
}

// fits draws the container at i on the row in course, with trail after it, and
// reports whether it fitted; when it did not, the row is as it was.
func (r *jsonlRecord) fits(i, depth int, trail string) bool {
	if r.cells == 0 {
		r.row.WriteString(strings.Repeat(" ", r.indent))
		r.cells = r.indent
	}
	saved, cells := r.row.String(), r.cells
	r.inline(i, depth)
	r.put(trail, "")
	if !r.over {
		return true
	}
	r.row.Reset()
	r.row.WriteString(saved)
	r.cells, r.over = cells, false
	return false
}

// fold reports whether a container depth levels down is drawn as the count of
// its members: below the top when folded, and past the depth JSON draws when
// not.
func (r *jsonlRecord) fold(depth int) bool {
	return depth > 0 && r.folded || depth >= maxJSONDepth
}

// shown is how many members of the container at depth are drawn: when folded,
// the top shows its first ones and counts the rest.
func (r *jsonlRecord) shown(t jsonlToken, depth int) int {
	if r.folded && depth == 0 {
		return min(t.count, maxJSONLMembers)
	}
	return t.count
}

// jsonlFolded is a container drawn as the count of its members: its brackets
// and, when it has members, the count between them.
func jsonlFolded(t jsonlToken) (open, count, closing string) {
	open, closing = "{", "}"
	noun := "keys"
	if t.open == '[' {
		open, closing, noun = "[", "]", "items"
	}
	if t.count == 0 {
		return open, "", closing
	}
	if t.count == 1 {
		noun = strings.TrimSuffix(noun, "s")
	}
	return open, fmt.Sprintf("…%d %s", t.count, noun), closing
}

// put writes s on the row unless it would run past the width, which marks the
// record as not fitting on one row.
func (r *jsonlRecord) put(s, ink string) {
	if r.over || r.cells+jsonlCells(s) > r.doc.width {
		r.over = true
		return
	}
	r.write(s, ink)
}

// inline draws the value at i on the row and returns the index after it. It
// stops as soon as the row is full, so a long record costs no more than a row.
func (r *jsonlRecord) inline(i, depth int) int {
	t := r.tokens[i]
	if t.open == 0 {
		r.put(r.text(i), t.ink)
		return i + 1
	}
	if r.fold(depth) || t.count == 0 {
		open, count, closing := jsonlFolded(t)
		r.put(open, "")
		r.put(count, r.inks.null)
		r.put(closing, "")
		return t.end
	}
	open, _, closing := jsonlFolded(t)
	r.put(open, "")
	j := i + 1
	for n := range r.shown(t, depth) {
		if r.over {
			return t.end
		}
		if n > 0 {
			r.put(", ", "")
		}
		if t.open == '{' {
			r.put(r.text(j), r.tokens[j].ink)
			r.put(": ", "")
			j++
		}
		j = r.inline(j, depth+1)
	}
	if more := t.count - r.shown(t, depth); more > 0 {
		r.put(", ", "")
		r.put(fmt.Sprintf("…%d more", more), r.inks.null)
	}
	r.put(closing, "")
	return t.end
}

// opened draws the value at i as JSON is drawn, one member per row indented by
// its depth, and returns the index after it; trail is the comma that follows
// it, kept on its row.
func (r *jsonlRecord) opened(i, depth int, trail string) int {
	t := r.tokens[i]
	if t.open == 0 {
		r.token(r.text(i), t.ink, trail)
		r.write(trail, "")
		return i + 1
	}
	open, count, closing := jsonlFolded(t)
	if r.fold(depth) || t.count == 0 {
		r.room(open+count+closing, trail)
		r.write(open, "")
		r.write(count, r.inks.null)
		r.write(closing+trail, "")
		return t.end
	}
	if r.fits(i, depth, trail) {
		return t.end
	}
	r.write(open, "")
	shown := r.shown(t, depth)
	j := i + 1
	for n := range shown {
		r.newRow(depth + 1)
		if t.open == '{' {
			r.token(r.text(j), r.tokens[j].ink, ":")
			r.write(":", "")
			// The space after the colon is left out when the row is full, so
			// that no row starts with a space.
			if r.cells < r.doc.width {
				r.write(" ", "")
			}
			j++
		}
		comma := ""
		if n < t.count-1 {
			comma = ","
		}
		j = r.opened(j, depth+1, comma)
	}
	if more := t.count - shown; more > 0 {
		r.newRow(depth + 1)
		r.token(fmt.Sprintf("…%d more", more), r.inks.null, "")
	}
	r.newRow(depth)
	r.write(closing+trail, "")
	return t.end
}

// newRow starts a row indented for depth, leaving room on narrow widths.
func (r *jsonlRecord) newRow(depth int) {
	if r.cells > 0 {
		r.flush()
	}
	// Two columns a level, as JSON indents, but never so deep that fewer than
	// four columns are left: past that, a deep member would get one or two
	// columns a row and its text would run down the screen a letter at a time.
	r.indent = min(2*depth, max(r.doc.width-4, 0))
}

// token writes s on the row in course, or starts the next row with it when it
// would be cut there and fits whole on a row; longer ones are cut by width.
func (r *jsonlRecord) token(s, ink, trail string) {
	r.room(s, trail)
	r.write(s, ink)
}

// room starts a new row when s and the punctuation in trail after it would be
// cut on the row in course and fit whole on a row of their own; when only s
// fits a row, trail is not counted.
func (r *jsonlRecord) room(s, trail string) {
	free := r.doc.width - r.indent
	need := jsonlCells(s)
	if with := need + jsonlCells(trail); with <= free {
		need = with
	}
	if r.cells > r.indent && r.cells+need > r.doc.width && need <= free {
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
