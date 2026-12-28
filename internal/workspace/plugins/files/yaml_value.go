// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/discorgento/ouija/internal/termsafe"
)

// maxYAMLFlow is how deep a flow collection nests on one line; the first is level one.
const maxYAMLFlow = 2

type yamlKind uint8

const (
	yamlScalar yamlKind = iota
	yamlMap
	yamlSeq
	yamlFlowMap
	yamlFlowSeq
	yamlBlock   // a | or > scalar
	yamlSkipped // read but not shown: only its notes are
)

type yamlClass uint8

const (
	yamlString yamlClass = iota
	yamlNumber
	yamlBool
	yamlNull
)

// yamlNode is a value read from a document, with the source line it starts on.
// Maps and flow maps keep their keys beside the values; sequences keep the line
// of each dash in keys.
type yamlNode struct {
	kind   yamlKind
	class  yamlClass
	line   int
	text   string // scalars, as they are shown
	header string // block scalars: the indicator line
	keys   []yamlKey
	items  []yamlNode
	rows   []yamlRow // block scalars
	notes  []yamlNote
}

type yamlKey struct {
	text string // as shown; empty marks an entry that is only a note
	line int
}

type yamlRow struct {
	text string
	line int
}

// yamlNote is a warning shown where something outside the subset was met.
type yamlNote struct {
	text string
	line int
}

// yamlCore matches the numbers of the YAML 1.2 core schema.
var yamlCore = regexp.MustCompile(`^(?:[-+]?(?:\.[0-9]+|[0-9]+(?:\.[0-9]*)?)(?:[eE][-+]?[0-9]+)?|0o[0-7]+|0x[0-9a-fA-F]+|[-+]?\.(?:inf|Inf|INF)|\.(?:nan|NaN|NAN))$`)

// classify is the color class of a plain scalar. Nothing is converted: yes, no,
// on, off, 1_000 and dates are text, as in the core schema.
func classify(s string) yamlClass {
	switch s {
	case "", "~", "null", "Null", "NULL":
		return yamlNull
	case "true", "True", "TRUE", "false", "False", "FALSE":
		return yamlBool
	}
	if s[0] != '.' && s[0] != '-' && s[0] != '+' && (s[0] < '0' || s[0] > '9') {
		return yamlString
	}
	if yamlCore.MatchString(s) {
		return yamlNumber
	}
	return yamlString
}

// cleanText is s without what a terminal would act on, and with tabs spread.
func cleanText(s string) string {
	return strings.ReplaceAll(termsafe.Clean(s), "\t", strings.Repeat(" ", tabWidth))
}

// quotedText is how a decoded quoted scalar is shown: escapes stay visible in
// double quotes, so nothing decoded reaches the terminal.
func quotedText(decoded string, quote byte) string {
	if quote == '"' {
		return strconv.Quote(termsafe.Clean(decoded))
	}
	return "'" + strings.ReplaceAll(cleanText(decoded), "'", "''") + "'"
}

// yamlQuoted decodes the quoted scalar that starts at s[start]. end is just past
// the closing quote, or -1 when the line has none; bad is the offset of an
// invalid escape, or -1.
func yamlQuoted(s string, start int) (text string, end, bad int) {
	part := yamlQuotedLine(nil, s, start+1, s[start])
	if part.end < 0 {
		return "", -1, part.bad
	}
	return string(part.text), part.end, -1
}

// yamlQuotedPart is a quoted scalar decoded up to the end of a line.
type yamlQuotedPart struct {
	text     []byte
	end, bad int  // as in yamlQuoted
	keep     int  // how much of text is left without the spaces that end the line
	joined   bool // a backslash ends the line: nothing stands for its break
}

// yamlQuotedLine decodes s from the offset i on, inside a scalar that quote
// opened, and appends it to text.
func yamlQuotedLine(text []byte, s string, i int, quote byte) yamlQuotedPart {
	keep := len(text)
	for ; i < len(s); i++ {
		c := s[i]
		switch {
		case c == quote:
			if quote == '"' || i+1 == len(s) || s[i+1] != quote {
				return yamlQuotedPart{text: text, end: i + 1, bad: -1}
			}
			text = append(text, quote)
			i++
		case quote == '"' && c == '\\':
			if i+1 == len(s) {
				return yamlQuotedPart{text: text, end: -1, bad: -1, keep: len(text), joined: true}
			}
			r, size, ok := yamlEscape(s[i+1:])
			if !ok {
				return yamlQuotedPart{end: -1, bad: i}
			}
			text = append(text, r...)
			i += size
		default:
			text = append(text, c)
			if c == ' ' || c == '\t' {
				continue
			}
		}
		keep = len(text)
	}
	return yamlQuotedPart{text: text, end: -1, bad: -1, keep: keep}
}

var (
	yamlSimpleEscapes = map[byte]string{
		'0': "\x00", 'a': "\a", 'b': "\b", 't': "\t", '\t': "\t", 'n': "\n", 'v': "\v", 'f': "\f",
		'r': "\r", 'e': "\x1b", ' ': " ", '"': `"`, '/': "/", '\\': `\`, 'N': "\u0085",
		'_': "\u00a0", 'L': string(rune(0x2028)), 'P': string(rune(0x2029)),
	}
	yamlHexEscapes = map[byte]int{'x': 2, 'u': 4, 'U': 8}
)

// yamlEscape decodes the escape that follows a backslash and says how many
// bytes it took.
func yamlEscape(s string) (decoded string, size int, ok bool) {
	if r, found := yamlSimpleEscapes[s[0]]; found {
		return r, 1, true
	}
	digits := yamlHexEscapes[s[0]]
	if digits == 0 || len(s) < 1+digits {
		return "", 0, false
	}
	code, err := strconv.ParseUint(s[1:1+digits], 16, 32)
	if err != nil || !utf8.ValidRune(rune(code)) {
		return "", 0, false
	}
	return string(rune(code)), digits + 1, true
}

// yamlFlow reads a flow collection that sits on one line.
type yamlFlow struct {
	s        string
	pos      int
	bad      int // offset of a syntax error, or -1
	reason   string
	unclosed bool
	unsup    string
}

// ok reports whether parsing the flow collection can continue.
func (f *yamlFlow) ok() bool { return f.bad < 0 && !f.unclosed && f.unsup == "" }

// space advances past horizontal whitespace.
func (f *yamlFlow) space() {
	for f.pos < len(f.s) && (f.s[f.pos] == ' ' || f.s[f.pos] == '\t') {
		f.pos++
	}
}

// separator reports whether the colon at i ends a key.
func (f *yamlFlow) separator(i int) bool {
	return i < len(f.s) && f.s[i] == ':' && (i+1 == len(f.s) || strings.IndexByte(" \t,]}", f.s[i+1]) >= 0)
}

// node reads the next flow value at the given nesting depth.
func (f *yamlFlow) node(depth int) yamlNode {
	f.space()
	if f.pos >= len(f.s) {
		f.unclosed = true
		return yamlNode{}
	}
	switch c := f.s[f.pos]; c {
	case '[', '{':
		if depth >= maxYAMLFlow {
			f.unsup = "flow nested deeper than 2 levels"
			return yamlNode{}
		}
		return f.collection(c, depth)
	case '"', '\'':
		return f.quoted()
	case '&':
		f.unsup = "anchor"
	case '*':
		f.unsup = "alias"
	case '!':
		f.unsup = "tag"
	case ',', ']', '}', ':':
		f.bad = f.pos
	default:
		return f.plain()
	}
	return yamlNode{}
}

// quoted decodes a quoted flow scalar and advances past its closing quote.
func (f *yamlFlow) quoted() yamlNode {
	text, end, bad := yamlQuoted(f.s, f.pos)
	switch {
	case bad >= 0:
		f.bad, f.reason = bad, "invalid escape"
	case end < 0:
		f.unclosed, f.reason = true, "unclosed quote"
	default:
		quote := f.s[f.pos]
		f.pos = end
		return yamlNode{text: quotedText(text, quote)}
	}
	return yamlNode{}
}

// plain reads and classifies a scalar up to the next flow delimiter.
func (f *yamlFlow) plain() yamlNode {
	start := f.pos
	for f.pos < len(f.s) && strings.IndexByte(",]}[{", f.s[f.pos]) < 0 && !f.separator(f.pos) &&
		!(f.s[f.pos] == '#' && f.pos > start && (f.s[f.pos-1] == ' ' || f.s[f.pos-1] == '\t')) {
		f.pos++
	}
	text := strings.TrimRight(f.s[start:f.pos], " \t")
	if text == "" {
		f.bad = start
		return yamlNode{}
	}
	return yamlNode{text: cleanText(text), class: classify(text)}
}

// collection reads comma-separated items or entries through the matching delimiter.
func (f *yamlFlow) collection(open byte, depth int) yamlNode {
	closing, kind := byte(']'), yamlFlowSeq
	if open == '{' {
		closing, kind = '}', yamlFlowMap
	}
	n := yamlNode{kind: kind}
	seen := map[string]struct{}{} // the keys of a map, as they are read
	f.pos++
	for first := true; ; first = false {
		f.space()
		if f.pos >= len(f.s) {
			f.unclosed = true
			return n
		}
		if f.s[f.pos] == closing {
			f.pos++
			return n
		}
		if !first {
			if f.s[f.pos] != ',' {
				f.bad = f.pos
				return n
			}
			f.pos++
			f.space()
			if f.pos < len(f.s) && f.s[f.pos] == closing {
				f.pos++
				return n
			}
		}
		if kind == yamlFlowSeq {
			item := f.node(depth + 1)
			f.space()
			if f.ok() && f.separator(f.pos) {
				f.unsup = "single-pair mapping in a flow sequence"
			}
			if !f.ok() {
				return n
			}
			n.items = append(n.items, item)
			continue
		}
		if !f.entry(&n, depth, seen) {
			return n
		}
	}
}

// entry reads one key and its value of a flow map; false when reading stops.
func (f *yamlFlow) entry(n *yamlNode, depth int, seen map[string]struct{}) bool {
	f.space()
	if f.pos >= len(f.s) {
		f.unclosed = true
		return false
	}
	if f.s[f.pos] == '[' || f.s[f.pos] == '{' {
		f.unsup = "complex key"
		return false
	}
	start := f.pos
	key := f.node(depth + 1)
	if !f.ok() {
		return false
	}
	// "a" and a are one key, as in a block map.
	name := strings.TrimRight(f.s[start:f.pos], " \t")
	if name[0] == '"' || name[0] == '\'' {
		name, _, _ = yamlQuoted(name, 0)
	}
	if _, dup := seen[name]; dup {
		f.bad, f.reason = start, "duplicate key"
		return false
	}
	seen[name] = struct{}{}
	f.space()
	value := yamlNode{class: yamlNull}
	if f.separator(f.pos) {
		f.pos++
		f.space()
		if f.pos < len(f.s) && f.s[f.pos] != ',' && f.s[f.pos] != '}' {
			if value = f.node(depth + 1); !f.ok() {
				return false
			}
		}
	}
	n.keys = append(n.keys, yamlKey{text: key.text})
	n.items = append(n.items, value)
	return true
}
