// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"encoding/json"
	"fmt"
	"image/color"
	"io"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/theme"
)

const (
	maxJSONDepth = 64
	jsonSizeNote = "JSON preview limited to 1 MiB."
)

// jsonPreview collects rows and source positions during one pass over JSON tokens.
type jsonPreview struct {
	doc                             previewDoc
	src                             string
	dec                             *json.Decoder
	row                             strings.Builder
	cells, indent                   int
	offset, line                    int
	key, str, number, boolean, null string
}

func jsonColor(c color.Color) string {
	r, g, b, _ := c.RGBA()
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", r>>8, g>>8, b>>8)
}

// renderJSON draws a single JSON value or returns a one-line warning.
func renderJSON(src string, width int) previewDoc {
	width = max(width, 1)
	if len(src) > maxRead {
		return previewDoc{width: width, warn: true, lines: []string{jsonSizeNote}}
	}
	p := jsonPreview{
		doc: previewDoc{width: width, json: true}, src: src, dec: json.NewDecoder(strings.NewReader(src)),
		key: jsonColor(theme.Lavender), str: jsonColor(theme.Green), number: jsonColor(theme.Amber),
		boolean: jsonColor(theme.Pink), null: jsonColor(theme.Gray),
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
	offset := int(p.dec.InputOffset())
	var raw json.RawMessage
	if err, ok := json.Unmarshal([]byte(p.src), &raw).(*json.SyntaxError); ok {
		offset = max(int(err.Offset)-1, 0)
	}
	prefix := p.src[:offset]
	return fmt.Sprintf("Invalid JSON at %d:%d", strings.Count(prefix, "\n")+1, utf8.RuneCountInString(prefix[strings.LastIndexByte(prefix, '\n')+1:])+1)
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

func (p *jsonPreview) flush() {
	p.doc.lines = append(p.doc.lines, p.row.String())
	p.row.Reset()
	p.cells = 0
}

func (p *jsonPreview) write(s, ink string) {
	for len(s) > 0 {
		if p.cells == 0 {
			// Leave room for the color reset and a trailing comma.
			p.row.Grow(p.indent + min(len(s), p.doc.width) + len(ink) + len("\x1b[0m,"))
			p.row.WriteString(strings.Repeat(" ", p.indent))
			p.cells = p.indent
		}
		end := 0
		for i, r := range s {
			w := jsonCells(r)
			if p.cells+w > p.doc.width && p.cells > p.indent {
				break
			}
			p.cells += w
			end = i + utf8.RuneLen(r)
		}
		if end > 0 {
			p.row.WriteString(ink)
			p.row.WriteString(s[:end])
			if ink != "" {
				p.row.WriteString("\x1b[0m")
			}
			s = s[end:]
		}
		if len(s) > 0 {
			p.flush()
		}
	}
}

func jsonCells(r rune) int {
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
