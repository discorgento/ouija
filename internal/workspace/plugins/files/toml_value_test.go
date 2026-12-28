// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"slices"
	"strings"
	"testing"
)

// tomlShape writes a value with its kinds, to compare it whole.
func tomlShape(node tomlNode) string {
	names := [...]string{"string", "literal", "text", "number", "bool", "date"}
	if int(node.kind) < len(names) {
		return names[node.kind] + "(" + node.text + ")"
	}
	parts := make([]string, len(node.items))
	for i, item := range node.items {
		parts[i] = tomlShape(item)
		if node.kind == tomlInline {
			parts[i] = node.keys[i] + "=" + parts[i]
		}
	}
	if node.kind == tomlInline {
		return "{" + strings.Join(parts, " ") + "}"
	}
	return "[" + strings.Join(parts, " ") + "]"
}

func TestTOMLValue(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ src, want string }{
		{`""`, "string()"},
		{`"a b"`, "string(a b)"},
		{"\"a\tb\"", "string(a\tb)"},
		{`"\b\t\n\f\r\e\"\\"`, "string(\b\t\n\f\r\x1b\"\\)"},
		{`"caf\xE9 \u00e9 \U0001F600!"`, "string(café é 😀!)"},
		{`"\uD7FF\uE000\U0010FFFF"`, "string(\ud7ff\ue000\U0010ffff)"},
		{`"# no comment"`, "string(# no comment)"},
		{`"漢字"`, "string(漢字)"},
		{`''`, "literal()"},
		{`'C:\new "x"'`, `literal(C:\new "x")`},

		{`""""""`, "text()"},
		{`"""a"""`, "text(a)"},
		{`"""a""b"""`, `text(a""b)`},
		{`"""a""""`, `text(a")`},
		{`"""a"""""`, `text(a"")`},
		{`""""a"""`, `text("a)`},
		{`"""""a"""`, `text(""a)`},
		{`"""\""""`, `text(")`},
		{`"""a\"""b"""`, `text(a"""b)`},
		{"\"\"\"\na\nb\n\"\"\"", "text(a\nb\n)"},
		{"\"\"\"\n\na\"\"\"", "text(\na)"},
		{"\"\"\"\r\na\r\nb\\t\r\n\"\"\"", "text(a\nb\t\n)"},
		{"\"\"\"a \\\n\n  \t b\"\"\"", "text(a b)"},
		{"\"\"\"a\\  \t\r\n\r\n b\"\"\"", "text(ab)"},
		{"\"\"\"\\\n  a\"\"\"", "text(a)"},
		{"\"\"\"a\\\n\"\"\"", "text(a)"},
		{`'''a\'''`, `text(a\)`},
		{`'''a'''''`, `text(a'')`},
		{"'''\r\na\\\r\nb'''", "text(a\\\nb)"},

		{"0", "number(0)"},
		{"+0", "number(+0)"},
		{"-17", "number(-17)"},
		{"8_080", "number(8_080)"},
		{"0xDEAD_beef", "number(0xDEAD_beef)"},
		{"0o755", "number(0o755)"},
		{"0b1101_0110", "number(0b1101_0110)"},
		{"0x0e", "number(0x0e)"},
		{"3.14", "number(3.14)"},
		{"-0.0", "number(-0.0)"},
		{"1.5e-3", "number(1.5e-3)"},
		{"123e-5", "number(123e-5)"},
		{"5e+22", "number(5e+22)"},
		{"1E06", "number(1E06)"},
		{"6.0_1e0_1", "number(6.0_1e0_1)"},
		{"inf", "number(inf)"},
		{"-inf", "number(-inf)"},
		{"+nan", "number(+nan)"},
		{"true", "bool(true)"},
		{"false", "bool(false)"},

		{"1979-05-27", "date(1979-05-27)"},
		{"1979-05-27T07:32:00Z", "date(1979-05-27T07:32:00Z)"},
		{"1979-05-27t07:32:00z", "date(1979-05-27t07:32:00z)"},
		{"1979-05-27 07:32:00.999999-07:00", "date(1979-05-27 07:32:00.999999-07:00)"},
		{"1979-05-27 07:32+23:59", "date(1979-05-27 07:32+23:59)"},
		{"1979-05-27 # day", "date(1979-05-27)"},
		{"07:32", "date(07:32)"},
		{"23:59:60.5", "date(23:59:60.5)"},
		{"2024-02-29", "date(2024-02-29)"},
		{"2000-02-29", "date(2000-02-29)"},

		{"[]", "[]"},
		{"[ 1, 'a' , [true], ]", "[number(1) literal(a) [bool(true)]]"},
		{"[ # one\r\n 1 # two\n\n , # three\n 2\n]", "[number(1) number(2)]"},
		{"[1979-05-27,07:32]", "[date(1979-05-27) date(07:32)]"},
		{"{}", "{}"},
		{"{ a = 1, b.c = 'x', b.d = [], }", "{a=number(1) b.c=literal(x) b.d=[]}"},
		{"{\n a = 1, # one\n \"b c\" = {}\n}", `{a=number(1) "b c"={}}`},
	} {
		r := tomlReader{src: tc.src}
		node, ok := r.value(0)
		if !ok {
			t.Errorf("%q: failed at %d: %s", tc.src, r.err.at, r.err.reason)
			continue
		}
		if got := tomlShape(node); got != tc.want {
			t.Errorf("%q: got %q, want %q", tc.src, got, tc.want)
		}
		if !r.end() || r.pos != len(tc.src) {
			t.Errorf("%q: stopped at %d of %d", tc.src, r.pos, len(tc.src))
		}
	}
}

func TestTOMLValueFaults(t *testing.T) {
	t.Parallel()
	const (
		unclosed = "string not closed"
		control  = "control character"
		escape   = "invalid escape"
		number   = "invalid number"
		date     = "invalid date or time"
		end      = "expected the end of the line"
	)
	deep := strings.Repeat("[", maxTOMLDepth)
	for _, tc := range []struct {
		src    string
		at     int
		reason string
	}{
		{"", 0, "expected a value"},
		{"# a", 0, "expected a value"},
		{"é", 0, "expected a value"},
		{"yes", 0, "invalid value"},
		{"True", 0, "invalid value"},
		{"infinity", 0, "invalid value"},

		{`"a`, 0, unclosed},
		{"\"a\nb\"", 0, unclosed},
		{"\"a\r\nb\"", 0, unclosed},
		{`"a\`, 2, escape},
		{"\"a\rb\"", 2, control},
		{"\"a\x00\"", 2, control},
		{"'a\x7f'", 2, control},
		{`"\a"`, 1, escape},
		{`"\'"`, 1, escape},
		{`"\xg0"`, 1, escape},
		{`"\x1"`, 1, escape},
		{`"\u12"`, 1, escape},
		{`"\u+123"`, 1, escape},
		{`"\uD800"`, 1, escape},
		{`"\uDFFF"`, 1, escape},
		{`"\U00110000"`, 1, escape},
		{`"\UFFFFFFFF"`, 1, escape},
		{`'it's'`, 4, end},

		{`"""a""`, 0, unclosed},
		{`"""a\"""`, 0, unclosed},
		{`'''a''`, 0, unclosed},
		{`"""a""""""`, 9, end},
		{`"""a\ b"""`, 4, escape},
		{"\"\"\"a\rb\"\"\"", 4, control},
		{"'''a\x01'''", 4, control},

		{"01", 0, "number with a leading zero"},
		{"-01.5", 0, "number with a leading zero"},
		{"0_1", 0, "number with a leading zero"},
		{"1__0", 0, number},
		{"_1", 0, "invalid value"},
		{"1_", 0, number},
		{"1_.5", 0, number},
		{"1._5", 0, number},
		{"1.", 0, number},
		{".5", 0, number},
		{"1.e5", 0, number},
		{"1e", 0, number},
		{"1e+", 0, number},
		{"1e+-5", 0, number},
		{"1.2.3", 0, number},
		{"+", 0, number},
		{"++1", 0, number},
		{"+0x1", 0, number},
		{"-0b1", 0, number},
		{"0X1", 0, number},
		{"0x", 0, number},
		{"0x_1", 0, number},
		{"0xg", 0, number},
		{"0o8", 0, number},
		{"0b2", 0, number},
		{"1 2", 2, end},

		{"2023-02-29", 0, date},
		{"1900-02-29", 0, date},
		{"2026-04-31", 0, date},
		{"2026-13-01", 0, date},
		{"2026-00-01", 0, date},
		{"2026-01-00", 0, date},
		{"2026-1-1", 0, date},
		{"2026-01-01T", 0, date},
		{"2026-01-01x10:00", 0, date},
		{"2026-01-01 7:32", 0, date},
		{"2026-01-01  07:32", 12, end},
		{"24:00", 0, date},
		{"12:60", 0, date},
		{"12:30:61", 0, date},
		{"12:30:00.", 0, date},
		{"12:3", 0, date},
		{"12:30Z", 0, date},
		{"2026-01-01T10:00+24:00", 0, date},
		{"2026-01-01T10:00+10:60", 0, date},
		{"2026-01-01T10:00+1000", 0, date},
		{"2026-01-01Z", 0, date},

		{"[1", 0, "array not closed"},
		{"[1,", 0, "array not closed"},
		{"[1, [2", 4, "array not closed"},
		{"[1 2]", 3, "expected , or ]"},
		{"[,]", 1, "expected a value"},
		{"[1,,2]", 3, "expected a value"},
		{"[ # \x01\n]", 4, control},
		{"[1 # \r]", 5, control},
		{"{a=1", 0, "inline table not closed"},
		{"{a=1 b=2}", 5, "expected , or }"},
		{"{,}", 1, "expected a key"},
		{"{a}", 2, "expected ="},
		{"{a=\n1}", 3, "expected a value"},
		{"{a\n=1}", 2, "expected ="},

		{deep + "[", maxTOMLDepth, "nested deeper than 32 levels"},
		{deep[1:] + "{a={", 34, "nested deeper than 32 levels"},
	} {
		r := tomlReader{src: tc.src}
		if _, ok := r.value(0); ok && r.end() {
			t.Errorf("%q: read, want %q", tc.src, tc.reason)
			continue
		}
		if r.err.at != tc.at || r.err.reason != tc.reason {
			t.Errorf("%q: got %d %q, want %d %q", tc.src, r.err.at, r.err.reason, tc.at, tc.reason)
		}
	}
}

// A key that is there twice leaves the value whole, with the first clash noted.
func TestTOMLClashInsideAValue(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		src    string
		at     int
		reason string
	}{
		{"{a=1, \"a\"=2}", 6, "duplicate key"},
		{"{a=1, b=2, b=3}", 11, "duplicate key"},
		{"{a={}, a.b=2}", 7, "the key already has a value"},
		{"[{a=1, a=2}, {b=1, b=2}]", 7, "duplicate key"},
	} {
		r := tomlReader{src: tc.src}
		if n, ok := r.value(0); !ok || len(n.items) < 2 {
			t.Errorf("%q: read %+v, %v", tc.src, n, r.err)
			continue
		}
		if r.clash == nil || r.clash.at != tc.at || r.clash.reason != tc.reason {
			t.Errorf("%q: got %+v, want %d %q", tc.src, r.clash, tc.at, tc.reason)
		}
	}
}

func TestTOMLDepth(t *testing.T) {
	t.Parallel()
	r := tomlReader{src: strings.Repeat("[", maxTOMLDepth) + "1" + strings.Repeat("]", maxTOMLDepth)}
	if _, ok := r.value(0); !ok || r.pos != len(r.src) {
		t.Errorf("32 levels were not read: %+v", r.err)
	}
}

func TestTOMLKey(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		src, shown string
		parts      []string
	}{
		{"a=1", "a", []string{"a"}},
		{"-_9 = 1", "-_9", []string{"-_9"}},
		{"1.2\t= 1", "1.2", []string{"1", "2"}},
		{" a . \"b.c\" . 'd\\e' = 1", "a . \"b.c\" . 'd\\e'", []string{"a", "b.c", `d\e`}},
		{`"" = 1`, `""`, []string{""}},
		{`"\u0061"=1`, `"\u0061"`, []string{"a"}},
	} {
		r := tomlReader{src: tc.src}
		parts, shown, ok := r.key()
		if !ok || shown != tc.shown || !slices.Equal(parts, tc.parts) || r.peek() != '=' {
			t.Errorf("%q: got %q %q %v at %d", tc.src, parts, shown, ok, r.pos)
		}
	}
	for _, tc := range []struct {
		src    string
		at     int
		reason string
	}{
		{"", 0, "expected a key"},
		{"= 1", 0, "expected a key"},
		{"é = 1", 0, "expected a key"},
		{"a. = 1", 3, "expected a key"},
		{"a..b", 2, "expected a key"},
		{".a", 0, "expected a key"},
		{`"""a""" = 1`, 0, "multi-line key"},
		{"a.'''b'''", 2, "multi-line key"},
		{"\"a\nb\"", 0, "string not closed"},
	} {
		r := tomlReader{src: tc.src}
		if _, _, ok := r.key(); ok || r.err.at != tc.at || r.err.reason != tc.reason {
			t.Errorf("%q: got ok %v, %+v", tc.src, ok, r.err)
		}
	}
}

func TestTOMLGapAndEnd(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		src      string
		gap, end int // where they stop, or -1 when they fail
	}{
		{"", 0, 0},
		{" \t# a é\r\n\n  b", 13, 10},
		{"\n\nb", 2, 1},
		{"# a", 3, 3},
		{" b", 1, -1},
		{"\rb", 0, -1},
		{"# \x00\n", -1, -1},
		{"# \r", -1, -1},
	} {
		for _, read := range []struct {
			name string
			call func(*tomlReader) bool
			want int
		}{{"gap", (*tomlReader).gap, tc.gap}, {"end", (*tomlReader).end, tc.end}} {
			r := tomlReader{src: tc.src}
			ok := read.call(&r)
			if ok != (read.want >= 0) || ok != (r.err == nil) || ok && r.pos != read.want {
				t.Errorf("%s of %q: got %v at %d (%+v), want %d", read.name, tc.src, ok, r.pos, r.err, read.want)
			}
		}
	}
}

// What has no escapes is a slice of the file, so a large one costs no copy.
func TestTOMLStringsAreSlices(t *testing.T) {
	for _, src := range []string{`"plain"`, `'plain'`, "\"\"\"\nmany\nlines\"\"\"", "'''\r\nmany\nlines'''", "8_080", "1979-05-27 07:32:00"} {
		allocs := testing.AllocsPerRun(10, func() {
			r := tomlReader{src: src}
			r.value(0)
		})
		if allocs != 0 {
			t.Errorf("%q: %v allocations", src, allocs)
		}
	}
}

// Text never closed is read to the end of the file once, and what is above it
// may still be read.
func TestTOMLUnclosedTextIsReadOnce(t *testing.T) {
	t.Parallel()
	for _, quotes := range []string{`"""`, "'''"} {
		src := "a = " + quotes + "x" + quotes + "\nb = " + quotes + "y"
		open := strings.LastIndex(src, quotes)
		r := tomlReader{src: src, pos: open}
		if _, ok := r.value(0); ok || r.pos != len(src) {
			t.Fatalf("%s: got %v at %d", quotes, ok, r.pos)
		}
		r.pos = open
		if _, ok := r.value(0); ok || r.pos != open || r.err.at != open {
			t.Errorf("%s: it was read again, up to %d", quotes, r.pos)
		}
		r.pos = 4
		if node, ok := r.value(0); !ok || node.text != "x" {
			t.Errorf("%s: the text above was not read: %+v", quotes, node)
		}
	}
}

// Whatever a file is cut at while it is typed, the reader stops inside it and
// says why.
func TestTOMLCutAnywhere(t *testing.T) {
	t.Parallel()
	const src = "{ a.\"b\\u00e9\" = [1979-05-27 07:32:00.5+01:00, 'x', # c\r\n -0x1, 1.5e-3], c = \"\"\"\r\nq\\\r\n \\U0001F600\"\"\"\"\", d = '''\n'z''' }"
	for from := range len(src) {
		for to := from; to <= len(src); to++ {
			r := tomlReader{src: src[from:to]}
			_, ok := r.value(0)
			if r.pos > len(r.src) || !ok && (r.err == nil || r.err.at > len(r.src)) {
				t.Fatalf("%q: %v at %d, %+v", r.src, ok, r.pos, r.err)
			}
		}
	}
}
