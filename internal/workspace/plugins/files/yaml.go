// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	maxYAMLDepth = 64
	yamlSizeNote = "YAML preview limited to 1 MiB."
)

// yamlLine is one line of a document. A sequence dash is cut off the line it
// opens, so the rest reads as a line of its own, indented past the dash.
type yamlLine struct {
	raw                 string
	n                   int // line of the file, from 0
	indent, off         int
	text                string
	blank, comment, tab bool
}

// newYAMLLine records the indentation and content offset of a source line.
func newYAMLLine(raw string, n int) yamlLine {
	indent := len(raw) - len(strings.TrimLeft(raw, " "))
	l := yamlLine{raw: raw, n: n, indent: indent, off: indent, text: raw[indent:]}
	rest := strings.TrimLeft(l.text, " \t")
	l.blank = rest == ""
	l.comment = rest != "" && rest[0] == '#'
	l.tab = !l.blank && !l.comment && l.text[0] == '\t'
	return l
}

// yamlDocument is the lines between two document markers.
type yamlDocument struct {
	lines    []yamlLine
	notes    []yamlNote
	start    int // line the document shows at: its marker, or its first line
	explicit bool
	content  bool
}

// splitYAML cuts src in documents at `---` and `...` on the start of a line.
// A document with nothing in it that no marker opened is left out.
func splitYAML(src string) []yamlDocument {
	var all []yamlDocument
	cur := yamlDocument{start: -1}
	push := func() {
		if cur.content || cur.explicit {
			all = append(all, cur)
		}
		cur = yamlDocument{start: -1}
	}
	for n, raw := range strings.Split(strings.TrimPrefix(src, bom), "\n") {
		raw = strings.TrimSuffix(raw, "\r")
		switch {
		case raw == "---" || strings.HasPrefix(raw, "--- ") || strings.HasPrefix(raw, "---\t"):
			if cur.content || cur.explicit {
				push()
			}
			cur.explicit = true
			if cur.start < 0 {
				cur.start = n
			}
			if rest := strings.TrimLeft(raw[3:], " \t"); rest != "" && rest[0] != '#' {
				cur.lines = append(cur.lines, newYAMLLine(strings.Repeat(" ", len(raw)-len(rest))+rest, n))
				cur.content = true
			}
			continue
		case raw == "..." || strings.HasPrefix(raw, "... ") || strings.HasPrefix(raw, "...\t"):
			push()
			continue
		case strings.HasPrefix(raw, "%") && !cur.content && !cur.explicit:
			cur.notes = append(cur.notes, yamlNote{unsupported("directive", n), n})
			if cur.start < 0 {
				cur.start = n
			}
			continue
		}
		l := newYAMLLine(raw, n)
		if !l.blank && !l.comment && !cur.content {
			cur.content = true
			if cur.start < 0 {
				cur.start = n
			}
		}
		cur.lines = append(cur.lines, l)
	}
	push()
	return all
}

// unsupported formats a feature warning with its one-based line number.
func unsupported(feature string, line int) string {
	return fmt.Sprintf("! %s not supported (line %d)", feature, line+1)
}

// yamlError is where a document stops being valid, or the limit it passed.
type yamlError struct {
	line, col int
	reason    string
	limit     bool
}

// message formats the first syntax error or depth limit for display.
func (e *yamlError) message() string {
	if e.limit {
		return fmt.Sprintf("YAML preview limited to %d levels.", maxYAMLDepth)
	}
	return fmt.Sprintf("Invalid YAML at %d:%d: %s", e.line, e.col, e.reason)
}

// yamlParser reads the lines of one document. The first error stops it: every
// loop asks peek for the next line, which is nil from then on.
type yamlParser struct {
	lines []yamlLine
	i     int
	depth int
	err   *yamlError
	// falls is how far the level of a flow collection falls from the start of each
	// line to the end, for each of yamlFlowQuotes. Only flowEnd uses it.
	falls [][len(yamlFlowQuotes)]int
}

// yamlFlowQuotes is what a line in a flow collection can start inside of: no
// quote, which is 0, or one of the two.
const yamlFlowQuotes = "\x00\"'"

// failAt records the first error and converts its byte offset to a rune column.
func (p *yamlParser) failAt(l *yamlLine, off int, reason string) {
	if p.err == nil {
		off = max(min(off, len(l.raw)), 0)
		p.err = &yamlError{reason: reason, line: l.n + 1, col: utf8.RuneCountInString(l.raw[:off]) + 1}
	}
}

// enter reserves one nesting level or records the depth limit.
func (p *yamlParser) enter() bool {
	if p.depth >= maxYAMLDepth {
		if p.err == nil {
			p.err = &yamlError{limit: true}
		}
		return false
	}
	p.depth++
	return true
}

// peek is the next line with something in it, or nil at the end or after an error.
func (p *yamlParser) peek() *yamlLine {
	for p.err == nil && p.i < len(p.lines) {
		l := &p.lines[p.i]
		switch {
		case l.blank || l.comment:
			p.i++
		case l.tab:
			p.failAt(l, l.off, "tab in indentation")
		default:
			return l
		}
	}
	return nil
}

// isDash reports whether a line begins with a sequence indicator.
func isDash(text string) bool {
	return text[0] == '-' && (len(text) == 1 || text[1] == ' ' || text[1] == '\t')
}

// isComplexKey reports whether a line begins with an explicit key indicator.
func isComplexKey(text string) bool {
	return text[0] == '?' && (len(text) == 1 || text[1] == ' ' || text[1] == '\t')
}

// splitKey reads the key at the start of text. name is what the key says, shown
// how it is shown, and rest where the value starts. ok is false for a line that
// is no entry; bad is the offset of an invalid escape in a quoted key.
func splitKey(text string) (name, shown string, rest, bad int, ok bool) {
	bad = -1
	switch text[0] {
	case '[', '{', '|', '>':
		return
	case '"', '\'':
		decoded, end, escape := yamlQuoted(text, 0)
		if escape >= 0 {
			return "", "", 0, escape, true
		}
		if end < 0 {
			return
		}
		i := end
		for i < len(text) && (text[i] == ' ' || text[i] == '\t') {
			i++
		}
		if i < len(text) && text[i] == ':' && (i+1 == len(text) || text[i+1] == ' ' || text[i+1] == '\t') {
			return decoded, quotedText(decoded, text[0]), i + 1, -1, true
		}
		return
	}
	for i := 0; i < len(text); i++ {
		switch {
		case text[i] == ':' && (i+1 == len(text) || text[i+1] == ' ' || text[i+1] == '\t'):
			name = strings.TrimRight(text[:i], " \t")
			return name, cleanText(name), i + 1, -1, true
		case text[i] == '#' && i > 0 && (text[i-1] == ' ' || text[i-1] == '\t'):
			return
		}
	}
	return
}

// document reads the whole document.
func (p *yamlParser) document() yamlNode {
	if p.peek() == nil {
		return yamlNode{class: yamlNull}
	}
	n := p.block(-1)
	if l := p.peek(); l != nil {
		p.failAt(l, l.off, "inconsistent indentation")
	}
	return n
}

// block reads what starts at the next line: a sequence, a map or a scalar.
// parent is the indent of what owns it.
func (p *yamlParser) block(parent int) yamlNode {
	l := p.peek()
	switch {
	case l == nil:
		return yamlNode{class: yamlNull}
	case isDash(l.text):
		return p.sequence(l.indent)
	case isComplexKey(l.text):
		return p.mapping(l.indent)
	}
	if _, _, _, bad, ok := splitKey(l.text); ok {
		if bad >= 0 {
			p.failAt(l, l.off+bad, "invalid escape")
			return yamlNode{}
		}
		return p.mapping(l.indent)
	}
	return p.value(l, l.off, parent, false)
}

// sequence reads consecutive block items at the given indentation.
func (p *yamlParser) sequence(ind int) yamlNode {
	n := yamlNode{kind: yamlSeq, line: p.lines[p.i].n}
	if !p.enter() {
		return n
	}
	defer func() { p.depth-- }()
	for {
		l := p.peek()
		if l == nil || l.indent < ind || !isDash(l.text) && l.indent == ind {
			break
		}
		if l.indent > ind {
			p.failAt(l, l.off, "inconsistent indentation")
			break
		}
		skip := 1
		for skip < len(l.text) && (l.text[skip] == ' ' || l.text[skip] == '\t') {
			skip++
		}
		n.keys = append(n.keys, yamlKey{line: l.n})
		if rest := l.text[skip:]; rest == "" || rest[0] == '#' {
			p.i++
			if next := p.peek(); next != nil && next.indent > ind {
				n.items = append(n.items, p.block(ind))
			} else {
				n.items = append(n.items, yamlNode{line: l.n, class: yamlNull})
			}
			continue
		}
		l.indent, l.off, l.text = l.indent+skip, l.off+skip, l.text[skip:]
		n.items = append(n.items, p.block(ind))
	}
	return n
}

// mapping reads block entries at one indentation and checks for repeated keys.
func (p *yamlParser) mapping(ind int) yamlNode {
	n := yamlNode{kind: yamlMap, line: p.lines[p.i].n}
	if !p.enter() {
		return n
	}
	defer func() { p.depth-- }()
	seen := map[string]struct{}{}
	for {
		l := p.peek()
		if l == nil || l.indent < ind {
			break
		}
		if l.indent > ind || isDash(l.text) {
			p.failAt(l, l.off, "inconsistent indentation")
			break
		}
		if isComplexKey(l.text) {
			p.skipEntry(&n, l, "complex key", ind)
			continue
		}
		name, shown, rest, bad, ok := splitKey(l.text)
		switch {
		case bad >= 0:
			p.failAt(l, l.off+bad, "invalid escape")
		case !ok:
			if l.text[0] == '"' || l.text[0] == '\'' {
				if _, end, _ := yamlQuoted(l.text, 0); end < 0 {
					p.failAt(l, l.off, "unclosed quote")
					break
				}
			}
			p.failAt(l, l.off+len(strings.TrimRight(l.text, " \t")), "missing \":\"")
		}
		if p.err != nil {
			break
		}
		feature := keyFeature(name, l.text[0])
		if feature == "" && shown == "" {
			feature = "empty key" // drawn with no key, the value would be left out unsaid
		}
		if feature != "" {
			p.skipEntry(&n, l, feature, ind)
			continue
		}
		if _, dup := seen[name]; dup {
			p.failAt(l, l.off, "duplicate key")
			break
		}
		seen[name] = struct{}{}
		n.keys = append(n.keys, yamlKey{text: shown, line: l.n})
		n.items = append(n.items, p.value(l, l.off+rest, ind, true))
	}
	return n
}

// keyFeature names what a plain key uses that the preview does not read.
func keyFeature(name string, first byte) string {
	switch {
	case name == "<<" && first != '"' && first != '\'':
		return "merge key"
	case first == '&':
		return "anchor"
	case first == '*':
		return "alias"
	case first == '!':
		return "tag"
	}
	return ""
}

// skipEntry leaves out an entry that uses something outside the subset, with
// what is under it, and puts a note where it was.
func (p *yamlParser) skipEntry(n *yamlNode, l *yamlLine, feature string, ind int) {
	note := yamlNote{unsupported(feature, l.n), l.n}
	n.keys = append(n.keys, yamlKey{line: l.n})
	n.items = append(n.items, yamlNode{kind: yamlSkipped, line: l.n, notes: []yamlNote{note}})
	for p.i++; p.i < len(p.lines); p.i++ {
		m := &p.lines[p.i]
		if m.blank || m.comment || m.indent > ind {
			continue
		}
		if m.indent == ind && (isDash(m.text) ||
			feature == "complex key" && m.text[0] == ':' && (len(m.text) == 1 || m.text[1] == ' ')) {
			continue
		}
		break
	}
}

// value reads the value that starts at off in line l, which is the current one.
// parent is the indent of its owner; compact lets a sequence stand at that indent.
func (p *yamlParser) value(l *yamlLine, off, parent int, compact bool) yamlNode {
	var notes []yamlNote
	tagged := false
	for {
		for off < len(l.raw) && (l.raw[off] == ' ' || l.raw[off] == '\t') {
			off++
		}
		if off >= len(l.raw) || l.raw[off] != '&' && l.raw[off] != '!' {
			break
		}
		feature := "anchor"
		if l.raw[off] == '!' {
			feature, tagged = "tag", true
		}
		end := strings.IndexAny(l.raw[off:], " \t")
		if end < 0 {
			end = len(l.raw) - off
		}
		if end == 1 && feature == "anchor" {
			p.failAt(l, off, "missing anchor name")
			return yamlNode{}
		}
		notes = append(notes, yamlNote{unsupported(feature, l.n), l.n})
		off += end
	}
	var n yamlNode
	switch rest := l.raw[min(off, len(l.raw)):]; {
	case rest == "" || rest[0] == '#':
		// Properties on a line of their own recurse without gaining indent.
		if len(notes) > 0 && !p.enter() {
			return yamlNode{}
		}
		n = p.nested(l, parent, compact)
		if len(notes) > 0 {
			p.depth--
		}
	case rest[0] == '*':
		p.i++
		notes = append(notes, yamlNote{unsupported("alias", l.n), l.n})
		n = yamlNode{kind: yamlSkipped, line: l.n}
	case rest[0] == '|' || rest[0] == '>':
		n = p.blockScalar(l, off, parent)
	case rest[0] == '[' || rest[0] == '{':
		n = p.flow(l, off, parent)
	case rest[0] == '"' || rest[0] == '\'':
		n = p.quoted(l, off, parent)
	default:
		n = p.plain(l, off, parent)
	}
	// A tag over a block under it keeps the block: only an inline value is left out.
	if tagged && n.kind != yamlMap && n.kind != yamlSeq {
		n = yamlNode{kind: yamlSkipped, line: l.n, notes: n.notes}
	}
	n.notes = append(notes, n.notes...)
	return n
}

// nested reads what is under a line that holds no value on it.
func (p *yamlParser) nested(l *yamlLine, parent int, compact bool) yamlNode {
	p.i++
	next := p.peek()
	switch {
	case next == nil:
	case next.indent > parent:
		return p.block(parent)
	case compact && next.indent == parent && isDash(next.text):
		return p.sequence(parent)
	}
	return yamlNode{line: l.n, class: yamlNull}
}

// trailing checks that only a comment follows what a line held, and that nothing
// deeper follows it.
func (p *yamlParser) trailing(l *yamlLine, from, parent int) {
	if rest := strings.TrimLeft(l.raw[from:], " \t"); rest != "" && rest[0] != '#' {
		p.failAt(l, len(l.raw)-len(rest), "unexpected trailing text")
		return
	}
	p.i++
	if next := p.peek(); next != nil && next.indent > parent {
		p.failAt(next, next.off, "inconsistent indentation")
	}
}

// quoted reads a quoted value, which may go on for several lines, and checks the
// text that follows it. The lines are folded as YAML does: a break is a space,
// and each blank line is a line break.
func (p *yamlParser) quoted(l *yamlLine, off, parent int) yamlNode {
	quote := l.raw[off]
	last := l // the line in course
	part := yamlQuotedLine(nil, l.raw, off+1, quote)
	for blanks := 0; part.end < 0 && part.bad < 0; {
		p.i++
		// A line that is not deeper than the owner is not part of the value: the
		// quote was left open, and the rest of the file is not text.
		if p.i == len(p.lines) || p.lines[p.i].indent <= parent && !p.lines[p.i].blank && !yamlCloses(p.lines[p.i].text, quote) {
			p.failAt(l, off, "unclosed quote")
			return yamlNode{}
		}
		last = &p.lines[p.i]
		if last.blank {
			blanks++
			continue
		}
		text := part.text[:part.keep]
		if blanks == 0 && !part.joined {
			text = append(text, ' ')
		}
		for ; blanks > 0; blanks-- {
			text = append(text, '\n')
		}
		from := len(last.raw) - len(strings.TrimLeft(last.raw, " \t"))
		part = yamlQuotedLine(text, last.raw, from, quote)
	}
	if part.bad >= 0 {
		p.failAt(last, part.bad, "invalid escape")
		return yamlNode{}
	}
	p.trailing(last, part.end, parent)
	if bytes.IndexByte(part.text, '\n') >= 0 {
		quote = '"' // the only quotes in which a line break can be seen on a row
	}
	return yamlNode{line: l.n, text: quotedText(string(part.text), quote)}
}

// yamlCloses reports whether a line has only the closing quote of a scalar. YAML
// wants that one indented too, but many people leave it at the margin.
func yamlCloses(text string, quote byte) bool {
	rest := strings.TrimLeft(text, " \t")
	if rest == "" || rest[0] != quote {
		return false
	}
	after := strings.TrimLeft(rest[1:], " \t")
	return after == "" || after[0] == '#'
}

// flow reads an inline collection or locates the end of an unsupported multiline collection.
func (p *yamlParser) flow(l *yamlLine, off, parent int) yamlNode {
	f := yamlFlow{s: l.raw, pos: off, bad: -1, reason: "invalid flow collection"}
	n := f.node(0)
	switch {
	case f.bad >= 0:
		p.failAt(l, f.bad, f.reason)
	case f.unsup != "":
		// What it is may be met before the collection closes, lines below.
		if end := p.flowEnd(off); end >= 0 {
			p.i = end + 1
		} else {
			p.i++
		}
		n = yamlNode{kind: yamlSkipped, notes: []yamlNote{{unsupported(f.unsup, l.n), l.n}}}
	case f.unclosed:
		end := p.flowEnd(off)
		if end < 0 {
			if f.reason == "unclosed quote" {
				p.failAt(l, f.pos, f.reason)
			} else {
				p.failAt(l, off, "unclosed flow collection")
			}
			break
		}
		p.i = end + 1
		n = yamlNode{kind: yamlSkipped, notes: []yamlNote{{unsupported("multi-line flow", l.n), l.n}}}
	default:
		p.trailing(l, f.pos, parent)
	}
	n.line = l.n
	return n
}

// flowEnd is the line where the flow collection that starts at off in the
// current line closes, or -1 when the document ends first.
//
// A file can open a collection on every line and close none. So that each one
// does not read the rest of the document to find that out, the first that goes
// over its line fills falls for all the lines below, which are read from then on
// only up to where a collection does close.
func (p *yamlParser) flowEnd(off int) int {
	level, fall, quote := yamlFlowLevel(p.lines[p.i].raw[off:], 1, 0)
	if level++; fall < 0 {
		return p.i
	}
	if p.falls == nil {
		p.falls = make([][len(yamlFlowQuotes)]int, len(p.lines)+1)
		for i := len(p.lines) - 1; i > p.i; i-- {
			for q := range yamlFlowQuotes {
				change, fall, next := yamlFlowLevel(p.lines[i].raw, 0, yamlFlowQuotes[q])
				p.falls[i][q] = min(fall, change+p.falls[i+1][strings.IndexByte(yamlFlowQuotes, next)])
			}
		}
	}
	if level+p.falls[p.i+1][strings.IndexByte(yamlFlowQuotes, quote)] > 0 {
		return -1
	}
	for i := p.i + 1; ; i++ {
		var change int
		change, fall, quote = yamlFlowLevel(p.lines[i].raw, 0, quote)
		if level+fall <= 0 {
			return i
		}
		level += change
	}
}

// yamlFlowLevel reads s from the offset j on, inside a flow collection and, when
// quote is not 0, inside a quoted text. change is how many levels it opens less
// those it closes, and fall the lowest that count gets, never over 0; next is the
// quote that is still open at the end.
func yamlFlowLevel(s string, j int, quote byte) (change, fall int, next byte) {
	for ; j < len(s); j++ {
		switch c := s[j]; {
		case quote == '"' && c == '\\':
			j++
		case quote != 0 && c == quote:
			quote = 0
		case quote != 0:
		// Inside a word, as in don't, a quote opens nothing.
		case (c == '"' || c == '\'') && (j == 0 || strings.IndexByte(" \t[{,:", s[j-1]) >= 0):
			quote = c
		case c == '#' && (j == 0 || s[j-1] == ' ' || s[j-1] == '\t'):
			return change, fall, 0
		case c == '[' || c == '{':
			change++
		case c == ']' || c == '}':
			change--
			fall = min(fall, change)
		}
	}
	return change, fall, quote
}

// plain reads a plain scalar. Lines more indented than its owner that go on
// with it are a multi-line scalar, which is noted and left out.
func (p *yamlParser) plain(l *yamlLine, off, parent int) yamlNode {
	rest := l.raw[off:]
	text := rest
	for i := 1; i < len(rest); i++ {
		if rest[i] == '#' && (rest[i-1] == ' ' || rest[i-1] == '\t') {
			text = rest[:i]
			break
		}
	}
	text = strings.TrimRight(text, " \t")
	n := yamlNode{line: l.n, text: cleanText(text), class: classify(text)}
	switch {
	case strings.IndexByte("@`,]}%", text[0]) >= 0:
		p.failAt(l, off, "invalid plain scalar")
	case len(text) == 1 && strings.IndexByte("-?:", text[0]) >= 0,
		len(text) > 1 && strings.IndexByte("-?:", text[0]) >= 0 && (text[1] == ' ' || text[1] == '\t'):
		p.failAt(l, off, "invalid plain scalar")
	}
	for i := 0; i < len(text) && p.err == nil; i++ {
		if text[i] == ':' && (i+1 == len(text) || text[i+1] == ' ' || text[i+1] == '\t') {
			p.failAt(l, off+i, "unexpected colon")
		}
	}
	if p.err != nil {
		return n
	}
	p.i++
	next := p.peek()
	if next == nil || next.indent <= parent {
		return n
	}
	if _, _, _, _, entry := splitKey(next.text); entry {
		p.failAt(next, next.off, "inconsistent indentation")
		return n
	}
	n.notes = []yamlNote{{unsupported("multi-line plain scalar", next.n), next.n}}
	for p.i < len(p.lines) && (p.lines[p.i].blank || p.lines[p.i].indent > parent) {
		p.i++
	}
	return n
}

// blockScalar reads a | or > scalar: its lines are kept as they are written,
// each with the line of the file it is on.
func (p *yamlParser) blockScalar(l *yamlLine, off, parent int) yamlNode {
	header := strings.TrimRight(l.raw[off:], " \t")
	if i := strings.Index(header, " #"); i > 0 {
		header = strings.TrimRight(header[:i], " \t")
	}
	keep, explicit := false, 0
	for _, c := range header[1:] {
		switch {
		case c == '+':
			keep = true
		case c == '-':
		case c >= '1' && c <= '9' && explicit == 0:
			explicit = int(c - '0')
		default:
			p.failAt(l, off, "invalid block header")
			return yamlNode{}
		}
	}
	n := yamlNode{kind: yamlBlock, line: l.n, header: header}
	contentIndent := -1
	if explicit > 0 {
		contentIndent = max(parent, 0) + explicit
	}
	var pending []yamlRow
	p.i++
	for ; p.i < len(p.lines); p.i++ {
		m := &p.lines[p.i]
		if m.blank {
			pending = append(pending, yamlRow{line: m.n})
			continue
		}
		if contentIndent < 0 && m.indent > parent {
			contentIndent = m.indent
		}
		if contentIndent < 0 || m.indent < contentIndent {
			break
		}
		n.rows = append(n.rows, pending...)
		pending = pending[:0]
		n.rows = append(n.rows, yamlRow{text: cleanText(m.raw[contentIndent:]), line: m.n})
	}
	if keep {
		n.rows = append(n.rows, pending...)
	}
	return n
}
