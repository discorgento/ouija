// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// maxTOMLDepth is how many arrays and inline tables a value nests, which bounds
// the recursion: a file of only brackets would exhaust the stack.
const maxTOMLDepth = 32

// tomlLongArray is how many items an array has when its room starts to double.
// append then adds only a quarter each time, and copying a list of 1 MiB over
// and over took most of the time of reading it.
const tomlLongArray = 256

// tomlKind is the class of a TOML value.
type tomlKind uint8

const (
	tomlString  tomlKind = iota // "basic", on one line
	tomlLiteral                 // 'literal', on one line
	tomlText                    // """ or ''', which may take many lines
	tomlNumber
	tomlBool
	tomlDate // dates, times and both
	tomlArray
	tomlInline // an inline table
)

// tomlNode is a value of the file. text is a string decoded, or a number, a
// boolean or a date as written.
type tomlNode struct {
	kind  tomlKind
	text  string
	keys  []string // of an inline table, as written, one for each item
	items []tomlNode
}

// tomlError is why something could not be read, and the byte it was met at.
type tomlError struct {
	at     int
	reason string
}

// tomlReader reads keys and values from pos on. After a failure err says why.
type tomlReader struct {
	src string
	pos int
	err *tomlError

	// clash is the first key that an inline table of the value in course has
	// twice. It is no failure: the value is read whole, and shown with a note.
	clash *tomlError

	// Where a """ and a ''' with no close were met, or 0. One opened further on
	// has none either, and knowing it saves reading to the end of the file again.
	openBasic, openLiteral int
}

// fail records why the byte at could not be read. It is always false, for the
// caller to return.
func (r *tomlReader) fail(at int, reason string) bool {
	r.err = &tomlError{at: at, reason: reason}
	return false
}

// peek is the byte at pos, or 0 at the end of the file.
func (r *tomlReader) peek() byte {
	if r.pos < len(r.src) {
		return r.src[r.pos]
	}
	return 0
}

// key reads a key, bare, quoted or dotted: its parts decoded and how it is
// written. It leaves pos after the spaces that follow, on the = or the bracket.
func (r *tomlReader) key() (parts []string, shown string, ok bool) {
	r.space()
	from := r.pos
	for {
		part, ok := r.keyPart()
		if !ok {
			return nil, "", false
		}
		parts = append(parts, part)
		end := r.pos
		r.space()
		if r.peek() != '.' {
			return parts, r.src[from:end], true
		}
		r.pos++
		r.space()
	}
}

// keyPart reads what is between the dots of a key.
func (r *tomlReader) keyPart() (string, bool) {
	if c := r.peek(); c == '"' || c == '\'' {
		if r.tripled(c) {
			return "", r.fail(r.pos, "multi-line key")
		}
		return r.quoted(c)
	}
	from := r.pos
	for r.pos < len(r.src) && tomlBare(r.src[r.pos]) {
		r.pos++
	}
	if r.pos == from {
		return "", r.fail(from, "expected a key")
	}
	return r.src[from:r.pos], true
}

// value reads a value nested depth levels down.
func (r *tomlReader) value(depth int) (tomlNode, bool) {
	switch c := r.peek(); c {
	case '"', '\'':
		if r.tripled(c) {
			text, ok := r.text(c)
			return tomlNode{kind: tomlText, text: text}, ok
		}
		kind := tomlString
		if c == '\'' {
			kind = tomlLiteral
		}
		text, ok := r.quoted(c)
		return tomlNode{kind: kind, text: text}, ok
	case '[', '{':
		if depth >= maxTOMLDepth {
			return tomlNode{}, r.fail(r.pos, "nested deeper than "+strconv.Itoa(maxTOMLDepth)+" levels")
		}
		if c == '[' {
			return r.array(depth)
		}
		return r.inline(depth)
	}
	from := r.pos
	word := r.word()
	if word == "" {
		return tomlNode{}, r.fail(from, "expected a value")
	}
	kind, reason := tomlClass(word)
	if reason != "" {
		return tomlNode{}, r.fail(from, reason)
	}
	return tomlNode{kind: kind, text: word}, true
}

// array reads an array, whose items may be on many lines.
func (r *tomlReader) array(depth int) (tomlNode, bool) {
	node := tomlNode{kind: tomlArray}
	open := r.pos
	r.pos++
	for {
		if !r.gap() {
			return tomlNode{}, false
		}
		if r.pos == len(r.src) {
			return tomlNode{}, r.fail(open, "array not closed")
		}
		if r.peek() == ']' {
			r.pos++
			return node, true
		}
		item, ok := r.value(depth + 1)
		if !ok {
			return tomlNode{}, false
		}
		if len(node.items) == cap(node.items) && len(node.items) >= tomlLongArray {
			// An item takes two bytes at least, with its comma.
			node.items = slices.Grow(node.items, min(len(node.items), (len(r.src)-r.pos)/2+1))
		}
		node.items = append(node.items, item)
		if !r.separator(open, ']', "array not closed", "expected , or ]") {
			return tomlNode{}, false
		}
	}
}

// inline reads an inline table, which TOML 1.1 lets take many lines.
func (r *tomlReader) inline(depth int) (tomlNode, bool) {
	node := tomlNode{kind: tomlInline}
	var defined tomlTable
	var first []string
	open := r.pos
	r.pos++
	for {
		if !r.gap() {
			return tomlNode{}, false
		}
		if r.pos == len(r.src) {
			return tomlNode{}, r.fail(open, "inline table not closed")
		}
		if r.peek() == '}' {
			r.pos++
			return node, true
		}
		at := r.pos
		parts, shown, ok := r.key()
		if !ok {
			return tomlNode{}, false
		}
		if r.peek() != '=' {
			return tomlNode{}, r.fail(r.pos, "expected =")
		}
		r.pos++
		// A key alone clashes with nothing, and most inline tables have only
		// one: what is defined is not kept until there is a second.
		switch len(node.keys) {
		case 0:
			first = parts
		case 1:
			defined.set(first)
			fallthrough
		default:
			if reason := defined.set(parts); reason != "" && r.clash == nil {
				r.clash = &tomlError{at: at, reason: reason}
			}
		}
		r.space()
		item, ok := r.value(depth + 1)
		if !ok {
			return tomlNode{}, false
		}
		node.keys = append(node.keys, shown)
		node.items = append(node.items, item)
		if !r.separator(open, '}', "inline table not closed", "expected , or }") {
			return tomlNode{}, false
		}
	}
}

// separator reads up to the comma after an item, and past it, or up to closer.
// unclosed and unexpected are why it could not; open is where the list starts.
func (r *tomlReader) separator(open int, closer byte, unclosed, unexpected string) bool {
	if !r.gap() {
		return false
	}
	switch {
	case r.pos == len(r.src):
		return r.fail(open, unclosed)
	case r.peek() == ',':
		r.pos++
	case r.peek() != closer:
		return r.fail(r.pos, unexpected)
	}
	return true
}

// tripled reports whether three quotes are at pos.
func (r *tomlReader) tripled(quote byte) bool {
	return r.pos+2 < len(r.src) && r.src[r.pos] == quote && r.src[r.pos+1] == quote && r.src[r.pos+2] == quote
}

// quoted reads a string on one line. Without escapes it is a slice of the file.
func (r *tomlReader) quoted(quote byte) (string, bool) {
	open := r.pos
	r.pos++
	kept := r.pos // where what is not in out yet starts
	var out strings.Builder
	for r.pos < len(r.src) {
		c := r.src[r.pos]
		switch {
		case c == quote:
			tail := r.src[kept:r.pos]
			r.pos++
			if out.Len() == 0 {
				return tail, true
			}
			out.WriteString(tail)
			return out.String(), true
		case c == '\\' && quote == '"':
			out.WriteString(r.src[kept:r.pos])
			if !r.escape(&out) {
				return "", false
			}
			kept = r.pos
		case r.lineBreak() > 0:
			return "", r.fail(open, "string not closed")
		case tomlControl(c):
			return "", r.fail(r.pos, "control character")
		default:
			r.pos++
		}
	}
	return "", r.fail(open, "string not closed")
}

// text reads a string between three quotes. Without escapes or line breaks of
// Windows it is a slice of the file.
func (r *tomlReader) text(quote byte) (string, bool) {
	open := r.pos
	unclosed := &r.openBasic
	if quote == '\'' {
		unclosed = &r.openLiteral
	}
	if *unclosed > 0 && open >= *unclosed {
		return "", r.fail(open, "string not closed")
	}
	r.pos += 3
	r.pos += r.lineBreak() // one right after the quotes is not part of the text
	kept := r.pos          // where what is not in out yet starts
	var out strings.Builder
	for r.pos < len(r.src) {
		c := r.src[r.pos]
		switch {
		case c == quote && r.tripled(quote):
			// One or two quotes may touch the closing ones, and are text.
			for extra := 0; extra < 2 && r.pos+3 < len(r.src) && r.src[r.pos+3] == quote; extra++ {
				r.pos++
			}
			tail := r.src[kept:r.pos]
			r.pos += 3
			if out.Len() == 0 {
				return tail, true
			}
			out.WriteString(tail)
			return out.String(), true
		case c == '\\' && quote == '"':
			out.WriteString(r.src[kept:r.pos])
			if !r.joinLines() && !r.escape(&out) {
				return "", false
			}
			kept = r.pos
		case c == '\n':
			r.pos++
		case r.lineBreak() > 0:
			out.WriteString(r.src[kept:r.pos])
			kept = r.pos + 1 // the line feed is kept, without what is before it
			r.pos += 2
		case tomlControl(c):
			return "", r.fail(r.pos, "control character")
		default:
			r.pos++
		}
	}
	*unclosed = open
	return "", r.fail(open, "string not closed")
}

// joinLines skips the backslash at pos when it ends its line, and every space
// and line break up to the text that follows. Otherwise it moves nothing.
func (r *tomlReader) joinLines() bool {
	from := r.pos
	r.pos++
	r.space()
	if r.lineBreak() == 0 {
		r.pos = from
		return false
	}
	for size := r.lineBreak(); size > 0; size = r.lineBreak() {
		r.pos += size
		r.space()
	}
	return true
}

// escape decodes into out the escape at pos.
func (r *tomlReader) escape(out *strings.Builder) bool {
	at := r.pos
	r.pos++
	if r.pos == len(r.src) {
		return r.fail(at, "invalid escape")
	}
	c := r.src[r.pos]
	r.pos++
	digits := 0
	switch c {
	case '"', '\\':
		out.WriteByte(c)
	case 'b':
		out.WriteByte('\b')
	case 't':
		out.WriteByte('\t')
	case 'n':
		out.WriteByte('\n')
	case 'f':
		out.WriteByte('\f')
	case 'r':
		out.WriteByte('\r')
	case 'e':
		out.WriteByte('\x1b')
	case 'x':
		digits = 2
	case 'u':
		digits = 4
	case 'U':
		digits = 8
	default:
		return r.fail(at, "invalid escape")
	}
	if digits == 0 {
		return true
	}
	if r.pos+digits > len(r.src) {
		return r.fail(at, "invalid escape")
	}
	code := uint32(0)
	for _, c := range []byte(r.src[r.pos : r.pos+digits]) {
		digit := tomlDigit(c)
		if digit >= 16 {
			return r.fail(at, "invalid escape")
		}
		code = code<<4 | uint32(digit)
	}
	// Half of a surrogate pair is not a character.
	if code > utf8.MaxRune || !utf8.ValidRune(rune(code)) {
		return r.fail(at, "invalid escape")
	}
	out.WriteRune(rune(code))
	r.pos += digits
	return true
}

// lineBreak is how many bytes the line break at pos has, or 0. A carriage
// return alone is not one.
func (r *tomlReader) lineBreak() int {
	switch {
	case r.peek() == '\n':
		return 1
	case r.peek() == '\r' && r.pos+1 < len(r.src) && r.src[r.pos+1] == '\n':
		return 2
	}
	return 0
}

// space skips spaces and tabs.
func (r *tomlReader) space() {
	for r.pos < len(r.src) && (r.src[r.pos] == ' ' || r.src[r.pos] == '\t') {
		r.pos++
	}
}

// comment skips a comment, if there is one at pos, up to the end of its line.
func (r *tomlReader) comment() bool {
	if r.peek() != '#' {
		return true
	}
	for ; r.pos < len(r.src); r.pos++ {
		if !tomlControl(r.src[r.pos]) {
			continue
		}
		if r.lineBreak() > 0 {
			return true
		}
		return r.fail(r.pos, "control character")
	}
	return true
}

// gap skips blank lines, spaces and comments. It fails only in a comment, and
// leaves pos in it.
func (r *tomlReader) gap() bool {
	for {
		r.space()
		if !r.comment() {
			return false
		}
		size := r.lineBreak()
		if size == 0 {
			return true
		}
		r.pos += size
	}
}

// end reads what may follow a value or a header on its line, up to the next line.
func (r *tomlReader) end() bool {
	r.space()
	if !r.comment() {
		return false
	}
	size := r.lineBreak()
	if size == 0 && r.pos < len(r.src) {
		return r.fail(r.pos, "expected the end of the line")
	}
	r.pos += size
	return true
}

// word reads what can be a number, a boolean or a date, which may have a space
// before its hour.
func (r *tomlReader) word() string {
	from := r.pos
	r.wordBytes()
	if r.pos > from && logShape(r.src[from:r.pos], 0, "0000-00-00") == r.pos-from && logShape(r.src, r.pos, " 0") > 0 {
		r.pos++
		r.wordBytes()
	}
	return r.src[from:r.pos]
}

// wordBytes skips the bytes that numbers, booleans and dates are made of.
func (r *tomlReader) wordBytes() {
	for r.pos < len(r.src) {
		if c := r.src[r.pos]; !tomlBare(c) && c != '+' && c != '.' && c != ':' {
			return
		}
		r.pos++
	}
}

// tomlBare reports whether c can be in a key without quotes.
func tomlBare(c byte) bool { return logWordByte(c) || c == '-' }

// tomlControl reports whether c is a control that TOML only takes escaped, or
// part of a line break.
func tomlControl(c byte) bool { return c < ' ' && c != '\t' || c == 0x7f }

// tomlClass is the kind of a value without quotes, or why it is none.
func tomlClass(word string) (tomlKind, string) {
	if word == "true" || word == "false" {
		return tomlBool, ""
	}
	if logShape(word, 0, "0000-") > 0 || logShape(word, 0, "00:") > 0 {
		if !tomlMoment(word) {
			return 0, "invalid date or time"
		}
		return tomlDate, ""
	}
	return tomlNumber, tomlNumberFault(word)
}

// tomlNumberFault is why word is not a number, or empty when it is.
func tomlNumberFault(word string) string {
	if len(word) > 1 && word[0] == '0' {
		// Only without a sign, and with the letter in lower case.
		base := 0
		switch word[1] {
		case 'x':
			base = 16
		case 'o':
			base = 8
		case 'b':
			base = 2
		}
		if base > 0 {
			if !tomlDigits(word[2:], base) {
				return "invalid number"
			}
			return ""
		}
	}
	number := tomlUnsigned(word)
	if number == "inf" || number == "nan" {
		return ""
	}
	if number == word && !logDigit(word[0]) && word[0] != '.' {
		return "invalid value"
	}
	mantissa, exponent, hasExponent := number, "", false
	if at := strings.IndexAny(number, "eE"); at >= 0 {
		mantissa, exponent, hasExponent = number[:at], number[at+1:], true
	}
	whole, fraction, hasFraction := strings.Cut(mantissa, ".")
	if !tomlDigits(whole, 10) || hasFraction && !tomlDigits(fraction, 10) ||
		hasExponent && !tomlDigits(tomlUnsigned(exponent), 10) {
		return "invalid number"
	}
	// The exponent may have them.
	if len(whole) > 1 && whole[0] == '0' {
		return "number with a leading zero"
	}
	return ""
}

// tomlUnsigned is s without the sign it may start with.
func tomlUnsigned(s string) string {
	if s != "" && (s[0] == '+' || s[0] == '-') {
		return s[1:]
	}
	return s
}

// tomlDigits reports whether s is digits of base, with underscores only between two.
func tomlDigits(s string, base int) bool {
	digit := false // the byte before is one
	for i := range len(s) {
		if s[i] == '_' && digit {
			digit = false
			continue
		}
		if tomlDigit(s[i]) >= base {
			return false
		}
		digit = true
	}
	return digit
}

// tomlDigit is the value of a hexadecimal digit, or 16 when c is not one.
func tomlDigit(c byte) int {
	switch {
	case logDigit(c):
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return 16
}

// tomlMoment reports whether word is a date, a time, or both, that exists.
func tomlMoment(word string) bool {
	day := logShape(word, 0, "0000-00-00")
	if day == 0 {
		return tomlHour(word) == len(word)
	}
	// It knows how many days each month of each year has.
	if _, err := time.Parse(time.DateOnly, word[:day]); err != nil {
		return false
	}
	if day == len(word) {
		return true
	}
	if c := word[day]; c != 'T' && c != 't' && c != ' ' {
		return false
	}
	clock := word[day+1:]
	end := tomlHour(clock)
	if end == 0 {
		return false
	}
	zone := clock[end:]
	if zone == "" || zone == "Z" || zone == "z" {
		return true
	}
	return logShape(zone, 0, "+00:00") == len(zone) && zone[1:3] < "24" && zone[4:6] < "60"
}

// tomlHour is the end of the time that s starts with, or 0. The seconds are
// optional since TOML 1.1, and 60 is a leap second.
func tomlHour(s string) int {
	end := logShape(s, 0, "00:00")
	if end == 0 || s[:2] > "23" || s[3:5] > "59" {
		return 0
	}
	seconds := logShape(s, end, ":00")
	if seconds == 0 {
		return end
	}
	if s[end+1:seconds] > "60" {
		return 0
	}
	return logFraction(s, seconds, ".")
}
