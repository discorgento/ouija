// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/theme"
)

const (
	maxJSONDepth = 64
	jsonSizeNote = "JSON preview limited to 1 MiB."
)

// jsonInks are the colors of the JSON tokens, shared by the JSON and JSON Lines previews.
type jsonInks struct {
	key, str, number, boolean, null string
}

// newJSONInks is the palette of the JSON tokens.
func newJSONInks() jsonInks {
	return jsonInks{
		key: sgrColor(theme.Lavender), str: sgrColor(theme.Green), number: sgrColor(theme.Amber),
		boolean: sgrColor(theme.Pink), null: sgrColor(theme.Gray),
	}
}

// jsonPreview collects rows and source positions during one pass over JSON tokens.
type jsonPreview struct {
	rowWriter
	jsonInks
	src          string
	dec          *json.Decoder
	offset, line int
}

// renderJSONFile draws a JSON file: the summary of one that describes an API,
// unless its tree is asked for, and the tree of any other. An invalid file goes
// to renderJSON too, which says where the error is.
func renderJSONFile(src string, width int, tree bool) previewDoc {
	if len(src) > maxRead || !apiMentioned(src) {
		return renderJSON(src, width)
	}
	root, ok := apiTree(src)
	if !ok {
		return renderJSON(src, width)
	}
	dialect, version := apiJSONVersion(root)
	if dialect != apiNone && !tree {
		return drawAPI(readAPI(root, dialect, version), "", width, maxLogRows)
	}
	doc := renderJSON(src, width)
	doc.api = dialect != apiNone
	return doc
}

// renderJSON draws a single JSON value or returns a one-line warning.
func renderJSON(src string, width int) previewDoc {
	width = max(width, 1)
	if len(src) > maxRead {
		return previewDoc{width: width, warn: true, lines: []string{jsonSizeNote}}
	}
	p := jsonPreview{
		rowWriter: rowWriter{doc: previewDoc{width: width, discrete: true}}, jsonInks: newJSONInks(),
		src: src, dec: json.NewDecoder(strings.NewReader(src)),
	}
	// Bound the initial allocation even for files made mostly of blank lines.
	lines := min(strings.Count(src, "\n")+1, 32<<10)
	p.doc.spans = make([]span, 0, lines)
	p.doc.lines = make([]string, 0, lines)
	p.dec.UseNumber()
	if note := p.value(0); note != "" {
		return previewDoc{width: width, warn: true, lines: []string{note}}
	}
	if _, err := p.dec.Token(); err != io.EOF {
		return previewDoc{width: width, warn: true, lines: []string{p.invalid()}}
	}
	p.flush()
	p.doc.spans[len(p.doc.spans)-1].rowTo = len(p.doc.lines)
	// strconv.Quote escapes tabs in both keys and string values, so literal
	// tabs can separate rows for a single pass through onlySGR.
	p.doc.lines = strings.Split(onlySGR(strings.Join(p.doc.lines, "\t")), "\t")
	return p.doc
}

// Token errors can point before the separator. Validate the original bytes
// on failure to locate the offending character without showing its value.
func (p *jsonPreview) invalid() string {
	line, column := jsonErrorAt(p.src, int(p.dec.InputOffset()))
	return fmt.Sprintf("Invalid JSON at %d:%d", line, column)
}

// jsonErrorAt is where the first syntax error of src is, as a line and a column
// of runes, both from 1, without reading its value; fallback is the byte offset
// used when encoding/json reports none.
func jsonErrorAt(src string, fallback int) (line, column int) {
	offset := fallback
	var raw json.RawMessage
	if err, ok := json.Unmarshal([]byte(src), &raw).(*json.SyntaxError); ok {
		offset = max(int(err.Offset)-1, 0)
	}
	prefix := src[:offset]
	return strings.Count(prefix, "\n") + 1, utf8.RuneCountInString(prefix[strings.LastIndexByte(prefix, '\n')+1:]) + 1
}

func (p *jsonPreview) value(depth int) string {
	p.member()
	token, err := p.dec.Token()
	if err != nil {
		return p.invalid()
	}
	switch v := token.(type) {
	case json.Delim:
		if depth >= maxJSONDepth {
			return fmt.Sprintf("JSON preview limited to %d levels.", maxJSONDepth)
		}
		p.write(v.String(), "")
		first := true
		for p.dec.More() {
			if !first {
				p.write(",", "")
			}
			first = false
			p.flush()
			p.indent = min(2*(depth+1), max(p.doc.width-4, 0))
			if v == '{' {
				p.member()
				token, err := p.dec.Token()
				key, ok := token.(string)
				if err != nil || !ok {
					return p.invalid()
				}
				p.write(strconv.Quote(termsafe.Clean(key)), p.key)
				p.write(":", "")
			}
			if note := p.value(depth + 1); note != "" {
				return note
			}
		}
		end, err := p.dec.Token()
		close, ok := end.(json.Delim)
		if err != nil || !ok {
			return p.invalid()
		}
		if !first {
			p.flush()
			p.indent = min(2*depth, max(p.doc.width-4, 0))
		}
		p.write(close.String(), "")
	case string:
		p.write(strconv.Quote(termsafe.Clean(v)), p.str)
	case json.Number:
		p.write(v.String(), p.number)
	case bool:
		p.write(strconv.FormatBool(v), p.boolean)
	case nil:
		p.write("null", p.null)
	}
	return ""
}

// member records the first key or value starting on each source line.
// The decoder has yet to consume the comma or colon preceding the token.
func (p *jsonPreview) member() {
	start := int(p.dec.InputOffset())
	for start < len(p.src) && strings.ContainsRune(",: \t\r\n", rune(p.src[start])) {
		start++
	}
	p.line += strings.Count(p.src[p.offset:start], "\n")
	p.offset = start
	if n := len(p.doc.spans); n > 0 {
		last := &p.doc.spans[n-1]
		if last.srcFrom == p.line {
			if p.cells > 0 { // the value follows its key
				p.write(" ", "")
			}
			return
		}
		if p.cells > 0 {
			p.flush()
		}
		last.rowTo = len(p.doc.lines)
	}
	row := len(p.doc.lines)
	p.doc.spans = append(p.doc.spans, span{srcFrom: p.line, srcTo: p.line, rowFrom: row})
}
