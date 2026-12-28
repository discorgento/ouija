// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
)

// apiDialect is which description of an API a file is.
type apiDialect uint8

const (
	apiNone    apiDialect = iota
	apiOpenAPI            // openapi: 3.x
	apiSwagger            // swagger: "2.0"
)

// apiVersion is the dialect that the root of a file says it is written in, and
// its version as written.
func apiVersion(root yamlNode) (apiDialect, string) {
	if value, _, ok := apiValue(root, "openapi"); ok && apiVersioned(value) {
		if version := apiText(value); strings.HasPrefix(version, "3.") {
			return apiOpenAPI, version
		}
	}
	if value, _, ok := apiValue(root, "swagger"); ok && apiVersioned(value) {
		if version := apiText(value); version == "2.0" {
			return apiSwagger, version
		}
	}
	return apiNone, ""
}

// apiJSONVersion is apiVersion for the root of a JSON file, where the version of
// OpenAPI is a string: only in YAML is a number what 3.0 with no quotes reads as.
func apiJSONVersion(root yamlNode) (apiDialect, string) {
	if value, _, ok := apiValue(root, "openapi"); ok && value.class == yamlNumber {
		return apiNone, ""
	}
	return apiVersion(root)
}

// apiVersioned reports whether a value can be a version: text or a number, since
// 3.0 and 2.0 with no quotes are numbers.
func apiVersioned(n yamlNode) bool { return n.class == yamlString || n.class == yamlNumber }

// apiMentioned reports whether JSON text may be of an API, so that the others
// are not read twice. It is a search for the word and not a reading of the root.
func apiMentioned(src string) bool {
	return strings.Contains(src, `"openapi"`) || strings.Contains(src, `"swagger"`)
}

// apiTree reads JSON into the nodes of the YAML preview, so that one reader
// takes both. It reports false when src is not valid JSON or is too deep. Keys
// and strings stay as written, escapes included, for apiName and apiText to
// decode the few that are shown. Of a repeated key only the last is kept, which
// is what JSON readers take; the tree of the preview still shows them all.
func apiTree(src string) (yamlNode, bool) {
	if !json.Valid([]byte(src)) {
		return yamlNode{}, false
	}
	r := apiReader{src: src}
	root := r.value(0)
	return root, !r.deep
}

// apiReader reads JSON already known to be valid, in one pass. What a container
// holds waits in keys and items until it closes, and is then copied at its size.
// A list keeps no keys, since each value has its line.
type apiReader struct {
	src       string
	pos, line int
	deep      bool // past maxJSONDepth, where the preview of JSON stops too
	keys      []yamlKey
	items     []yamlNode
}

// next goes to the next token, counting the lines on the way.
func (r *apiReader) next() byte {
	for ; r.pos < len(r.src); r.pos++ {
		switch c := r.src[r.pos]; c {
		case '\n':
			r.line++
		case ' ', '\t', '\r', ',', ':':
		default:
			return c
		}
	}
	return 0
}

// value reads the next value, depth containers down.
func (r *apiReader) value(depth int) yamlNode {
	open := r.next()
	n := yamlNode{line: r.line}
	switch open {
	case '{':
		n.kind = yamlMap
	case '[':
		n.kind = yamlSeq
	case '"':
		n.text = r.quoted()
		return n
	default:
		n.text = r.bare()
		switch open {
		case 'n':
			n.class = yamlNull
		case 't', 'f':
			n.class = yamlBool
		default:
			n.class = yamlNumber
		}
		return n
	}
	if depth >= maxJSONDepth {
		r.deep = true
		return n
	}
	r.pos++
	from, keysFrom := len(r.items), len(r.keys)
	for c := r.next(); c != '}' && c != ']' && c != 0; c = r.next() {
		if open == '{' {
			line := r.line
			r.keys = append(r.keys, yamlKey{text: r.quoted(), line: line})
		}
		item := r.value(depth + 1)
		if r.deep {
			return n
		}
		if len(r.items) == cap(r.items) {
			// append grows a long slice by a quarter, which for a list of 500,000
			// numbers makes about twice the garbage.
			r.items = slices.Grow(r.items, max(len(r.items), 1<<10))
		}
		r.items = append(r.items, item)
	}
	r.pos++
	keys, items := r.keys[keysFrom:], r.items[from:]
	if open == '{' {
		keys, items = apiLast(keys, items)
	}
	n.keys, n.items = append([]yamlKey(nil), keys...), append([]yamlNode(nil), items...)
	r.keys, r.items = r.keys[:keysFrom], r.items[:from]
	return n
}

// quoted takes the string that starts here, with its quotes.
func (r *apiReader) quoted() string {
	start := r.pos
	for r.pos++; r.pos < len(r.src) && r.src[r.pos] != '"'; r.pos++ {
		if r.src[r.pos] == '\\' {
			r.pos++
		}
	}
	r.pos = min(r.pos+1, len(r.src))
	return r.src[start:r.pos]
}

// bare takes the number or the word that starts here.
func (r *apiReader) bare() string {
	start := r.pos
	for r.pos < len(r.src) && strings.IndexByte(" \t\r\n,]}", r.src[r.pos]) < 0 {
		r.pos++
	}
	return r.src[start:r.pos]
}

// maxAPIPairs is up to how many keys of an object are compared two by two to
// find repeated ones: the usual object has a few, and a map for each would cost
// more than reading it. Past it a map keeps the cost linear.
const maxAPIPairs = 12

// apiLast leaves out, in place, the entries whose key comes again after them.
func apiLast(keys []yamlKey, items []yamlNode) ([]yamlKey, []yamlNode) {
	again := func(i int) bool {
		for _, key := range keys[i+1:] {
			if apiSameKey(keys[i].text, key.text) {
				return true
			}
		}
		return false
	}
	if len(keys) > maxAPIPairs {
		last := make(map[string]int, len(keys))
		for i, key := range keys {
			last[apiDecoded(key.text)] = i
		}
		if len(last) == len(keys) {
			return keys, items
		}
		again = func(i int) bool { return last[apiDecoded(keys[i].text)] != i }
	}
	kept := 0
	for i := range keys {
		if again(i) {
			continue
		}
		if kept != i {
			keys[kept], items[kept] = keys[i], items[i]
		}
		kept++
	}
	return keys[:kept], items[:kept]
}

// apiSameKey reports whether two keys as written in JSON are the same one.
func apiSameKey(a, b string) bool {
	if a == b {
		return true
	}
	if strings.IndexByte(a, '\\') < 0 && strings.IndexByte(b, '\\') < 0 {
		return false
	}
	return apiDecoded(a) == apiDecoded(b)
}

// apiDecoded is what a key or a scalar says: the text of a node keeps the quotes
// and the escapes of YAML as it is drawn, or of JSON as it is written. It is not
// clean.
func apiDecoded(text string) string {
	if len(text) < 2 || text[len(text)-1] != text[0] {
		return text
	}
	inner := text[1 : len(text)-1]
	switch text[0] {
	case '\'':
		return strings.ReplaceAll(inner, "''", "'")
	case '"':
		if strings.IndexByte(inner, '\\') < 0 {
			return inner
		}
		if s, err := strconv.Unquote(text); err == nil {
			return s
		}
		// Go has no \/ and no pairs of surrogates, which JSON has.
		var s string
		if json.Unmarshal([]byte(text), &s) == nil {
			return s
		}
	}
	return text
}

// apiIsMap reports whether a node has keys, in a block or on one line.
func apiIsMap(n yamlNode) bool { return n.kind == yamlMap || n.kind == yamlFlowMap }

// apiIsList reports whether a node is a list, in a block or on one line.
func apiIsList(n yamlNode) bool { return n.kind == yamlSeq || n.kind == yamlFlowSeq }

// apiItem is the entry at i of a map or a list, and the line of its key or dash.
// What is inside a collection on one line has no line of its own, so it takes
// that of the collection.
func apiItem(n yamlNode, i int) (value yamlNode, line int) {
	value = n.items[i]
	if n.kind == yamlFlowMap || n.kind == yamlFlowSeq {
		value.line = n.line
		return value, n.line
	}
	if i >= len(n.keys) { // a list of JSON, which has no dashes
		return value, value.line
	}
	return value, n.keys[i].line
}

// apiValue is the value of key in a map, and the line of the key.
func apiValue(n yamlNode, key string) (value yamlNode, line int, ok bool) {
	if !apiIsMap(n) {
		return yamlNode{}, 0, false
	}
	for i := range n.keys {
		if text := n.keys[i].text; text != "" && apiDecoded(text) == key {
			value, line = apiItem(n, i)
			return value, line, true
		}
	}
	return yamlNode{}, 0, false
}

// apiClean is s as it may be drawn. A byte that is not UTF-8 goes through cleanText
// as it is, and a terminal may take one such as 0x9b as the start of a sequence.
func apiClean(s string) string { return strings.ToValidUTF8(cleanText(s), "\ufffd") }

// apiName is the key at i of a map, decoded and clean, on one line. It is empty
// for an entry of YAML that is only a note, whose value is of kind yamlSkipped.
func apiName(n yamlNode, i int) string {
	return strings.ReplaceAll(apiClean(apiDecoded(n.keys[i].text)), "\n", " ")
}

// apiFolded is the first line of a > scalar from its first row on: the rows up to
// a blank one are one line, and a row more indented than the rest is one by itself.
func apiFolded(rows []yamlRow) string {
	if strings.HasPrefix(rows[0].text, " ") {
		return rows[0].text
	}
	end := 1
	for end < len(rows) && rows[end].text != "" && rows[end].text[0] != ' ' {
		end++
	}
	if end == 1 {
		return rows[0].text
	}
	parts := make([]string, end)
	for i := range parts {
		parts[i] = rows[i].text
	}
	return strings.Join(parts, " ")
}

// apiText is the first line with text of a scalar, decoded and clean, or
// nothing when n is not one or is null.
func apiText(n yamlNode) string {
	switch {
	case n.kind == yamlBlock:
		folded := strings.HasPrefix(n.header, ">")
		for i, row := range n.rows {
			if strings.TrimSpace(row.text) == "" {
				continue
			}
			text := row.text
			if folded {
				text = apiFolded(n.rows[i:])
			}
			if text = strings.TrimSpace(apiClean(text)); text != "" {
				return text
			}
		}
	case n.kind == yamlScalar && n.class != yamlNull:
		for rest, more := apiDecoded(n.text), true; more; {
			var line string
			line, rest, more = strings.Cut(rest, "\n")
			if line = strings.TrimSpace(apiClean(line)); line != "" {
				return line
			}
		}
	}
	return ""
}

// apiTrue reports whether a value is the boolean true, in any of the spellings
// of YAML.
func apiTrue(n yamlNode) bool {
	return n.kind == yamlScalar && n.class == yamlBool && (n.text[0] == 't' || n.text[0] == 'T')
}
