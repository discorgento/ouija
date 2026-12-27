// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

// tomlTree puts the statements of src together as the document they define,
// and returns it with the errors met. What clashes is left out.
func tomlTree(src string) (map[string]any, []string) {
	root := map[string]any{}
	table, errs := root, []string(nil)
	d := newTOMLDocument(src)
	for {
		item, ok := d.next()
		if !ok {
			return root, errs
		}
		if item.err != "" {
			errs = append(errs, item.err)
		}
		if item.kind == tomlHeader || item.kind == tomlEntry {
			table = map[string]any{}
		}
		if item.err != "" || item.kind == tomlBroken {
			continue
		}
		parts := tomlKeyParts(item.key)
		last := parts[len(parts)-1]
		switch item.kind {
		case tomlHeader:
			parent := tomlDescend(root, parts[:len(parts)-1])
			if made, ok := parent[last].(map[string]any); ok {
				table = made
			}
			parent[last] = table
		case tomlEntry:
			parent := tomlDescend(root, parts[:len(parts)-1])
			entries, _ := parent[last].([]any)
			parent[last] = append(entries, table)
			if item.number != len(entries)+1 {
				errs = append(errs, fmt.Sprintf("entry %d of %s has the number %d", len(entries)+1, item.key, item.number))
			}
		default:
			tomlDescend(table, parts[:len(parts)-1])[last] = tomlPlain(item.value)
		}
	}
}

// tomlKeyParts is a key as written, decoded.
func tomlKeyParts(shown string) []string {
	r := tomlReader{src: shown}
	parts, _, ok := r.key()
	if !ok || len(parts) == 0 {
		return []string{"unreadable key " + shown}
	}
	return parts
}

// tomlDescend is the table at path under t, made where there is none. An array
// of tables stands for its last entry.
func tomlDescend(t map[string]any, path []string) map[string]any {
	for _, name := range path {
		switch next := t[name].(type) {
		case map[string]any:
			t = next
		case []any:
			t, _ = next[len(next)-1].(map[string]any)
		default:
			made := map[string]any{}
			t[name], t = made, made
		}
	}
	return t
}

// tomlPlain is a value as maps, slices and text: a string is quoted, the rest
// is as written.
func tomlPlain(n tomlNode) any {
	switch n.kind {
	case tomlString, tomlLiteral, tomlText:
		return strconv.Quote(n.text)
	case tomlArray:
		list := []any{}
		for _, item := range n.items {
			list = append(list, tomlPlain(item))
		}
		return list
	case tomlInline:
		table := map[string]any{}
		for i, item := range n.items {
			parts := tomlKeyParts(n.keys[i])
			tomlDescend(table, parts[:len(parts)-1])[parts[len(parts)-1]] = tomlPlain(item)
		}
		return table
	}
	return n.text
}

// tomlShow writes what tomlPlain and tomlTree make on one line, keys sorted.
func tomlShow(v any) string {
	switch v := v.(type) {
	case map[string]any:
		var out []string
		for _, key := range slices.Sorted(maps.Keys(v)) {
			name := key
			if key == "" || strings.ContainsFunc(key, func(r rune) bool { return r >= utf8.RuneSelf || !tomlBareRune(r) }) {
				name = strconv.Quote(key)
			}
			out = append(out, name+":"+tomlShow(v[key]))
		}
		return "{" + strings.Join(out, " ") + "}"
	case []any:
		var out []string
		for _, item := range v {
			out = append(out, tomlShow(item))
		}
		return "[" + strings.Join(out, " ") + "]"
	}
	return fmt.Sprint(v)
}

// tomlBareRune reports whether a key of r needs no quotes.
func tomlBareRune(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-'
}

func TestTOMLConformanceValid(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, src, want string }{
		{"nothing", "", `{}`},
		{"only comments", "# a\n\t # b = 1\n#\n", `{}`},
		{"no final newline", "a = 1", `{a:1}`},
		{"CRLF", "a = 1\r\n[t] # x\r\nb = [\r\n 1,\r\n 2]\r\n", `{a:1 t:{b:[1 2]}}`},
		{"comment after a value", "a = 1# x\nb = \"# no\" # yes\n", `{a:1 b:"# no"}`},
		{"tab and Unicode in a comment", "#\tol\u00e1 \u6f22 \U0001f600\na = 1\n", `{a:1}`},
		{"no space around =", "a=1\n  b\t=\t2\n", `{a:1 b:2}`},
		{"bare keys", "a-b_C9 = 1\n-- = 2\n_ = 3\n42 = 4\n", `{--:2 42:4 _:3 a-b_C9:1}`},
		{"keys named as values", "true = 1\ninf = 2\n2026-12-27 = 3\n[nan]\nfalse = 4\n", `{2026-12-27:3 inf:2 nan:{false:4} true:1}`},
		{"quoted keys", "\"a b\" = 1\n'c\\d' = 2\n\"\\u0065\" = 3\n\"\u6f22\" = 4\n", `{"a b":1 "c\\d":2 e:3 "漢":4}`},
		{"empty keys", "\"\" = 1\n[a.'']\n\"\".\"\" = 2\n", `{"":1 a:{"":{"":{"":2}}}}`},
		{"dotted keys", "a.b.c = 1\na . \"b\"\t.d = 2\na.e = 3\n", `{a:{b:{c:1 d:2} e:3}}`},
		{"dotted keys that look like floats", "1.2 = 3\n1.3 = 4.5\n", `{1:{2:3 3:4.5}}`},
		{"dotted keys out of order", "a.x = 1\nb.x = 2\na.y = 3\n", `{a:{x:1 y:3} b:{x:2}}`},
		{"a dot in a quoted key", "a.\"b.c\" = 1\na.b.c = 2\n", `{a:{b:{c:2} "b.c":1}}`},
		{"escapes", `a = "\b\t\n\f\r\"\\ \u00e9 \U0001F600"`, `{a:"\b\t\n\f\r\"\\ é 😀"}`},
		{"escapes of 1.1", `a = "\e[0m \x41\xe9"`, `{a:"\x1b[0m Aé"}`},
		{"characters around the surrogates", `a = "\uD7FF\uE000\U0010FFFF"`, `{a:"\ud7ff\ue000\U0010ffff"}`},
		{"a tab in strings", "a = \"x\ty\"\nb = 'x\ty'\n", `{a:"x\ty" b:"x\ty"}`},
		{"empty strings", "a = \"\"\nb = ''\nc = \"\"\"\"\"\"\nd = ''''''\n", `{a:"" b:"" c:"" d:""}`},
		{"literal string", `a = 'C:\new\x41 "q" # x'`, `{a:"C:\\new\\x41 \"q\" # x"}`},
		{"text loses its first line break only", "a = \"\"\"\n\nx\ny\n\"\"\"\nb = '''\n\nx\n'''\n", `{a:"\nx\ny\n" b:"\nx\n"}`},
		{"text of CRLF", "a = \"\"\"\r\nx\r\ny\"\"\"\r\n", `{a:"x\ny"}`},
		{"line ending backslash", "a = \"\"\"\\\n   one \\\n\n \t two\\  \n  \"\"\"\n", `{a:"one two"}`},
		{"escaped backslash at the end of a line", "a = \"\"\"x\\\\\n  y\"\"\"\n", `{a:"x\\\n  y"}`},
		{"quotes inside text", "a = \"\"\"a \"b\" \"\"c\"\" d\"\"\"\nb = '''it''s'''\n", `{a:"a \"b\" \"\"c\"\" d" b:"it''s"}`},
		{"quotes beside the end of text", "a = \"\"\"x\"\"\"\"\nb = \"\"\"x\"\"\"\"\"\nc = ''''x'''''\nd = \"\"\"\"\"x\"\"\"\n", `{a:"x\"" b:"x\"\"" c:"'x''" d:"\"\"x"}`},
		{"three quotes with one escaped", "a = \"\"\"x\"\"\\\"y\"\"\"\n", `{a:"x\"\"\"y"}`},
		{"a comment and a header in text", "a = '''\n# x\n[b]\nc = 1\n'''\nd = 2\n", `{a:"# x\n[b]\nc = 1\n" d:2}`},
		{"integers", "a = 0\nb = +0\nc = -0\nd = -17\ne = 1_000_0\nf = 9223372036854775807\n", `{a:0 b:+0 c:-0 d:-17 e:1_000_0 f:9223372036854775807}`},
		{"other bases", "a = 0xDead_beef\nb = 0o0755\nc = 0b0_1\n", `{a:0xDead_beef b:0o0755 c:0b0_1}`},
		{"floats", "a = 0.0\nb = -0.5\nc = 1e6\nd = 1E+0_6\ne = 6.02_2e-23\nf = 1_0.0_1\ng = 0e0\n", `{a:0.0 b:-0.5 c:1e6 d:1E+0_6 e:6.02_2e-23 f:1_0.0_1 g:0e0}`},
		{"floats with the dashes of a date", "a = 1.5e-3\nb = 123e-5\nc = 1000e-1\nd = -100e-10\n", `{a:1.5e-3 b:123e-5 c:1000e-1 d:-100e-10}`},
		{"special floats", "a = [inf, +inf, -inf, nan, +nan, -nan]\n", `{a:[inf +inf -inf nan +nan -nan]}`},
		{"booleans", "a = true\nb = [false,true]\n", `{a:true b:[false true]}`},
		{"dates with an offset", "a = 2026-12-27T10:00:00Z\nb = 2026-12-27t10:00:00.123456789-03:30\nc = 2026-12-27 10:00:00z\n", `{a:2026-12-27T10:00:00Z b:2026-12-27t10:00:00.123456789-03:30 c:2026-12-27 10:00:00z}`},
		{"local dates and times", "a = 2026-12-27T10:00:00\nb = 2026-12-27\nc = 23:59:59.5\nd = 00:00:00\n", `{a:2026-12-27T10:00:00 b:2026-12-27 c:23:59:59.5 d:00:00:00}`},
		{"times without seconds", "a = 10:00\nb = 2026-12-27 10:00\nc = 2026-12-27T10:00-03:00\nd = 2026-12-27T10:00Z\n", `{a:10:00 b:2026-12-27 10:00 c:2026-12-27T10:00-03:00 d:2026-12-27T10:00Z}`},
		{"leap days", "a = 2024-02-29\nb = 2000-02-29\nc = 2026-12-31\nd = 2026-04-30\n", `{a:2024-02-29 b:2000-02-29 c:2026-12-31 d:2026-04-30}`},
		{"a date before a comment", "a = 2026-12-27 # x\nb = [2026-12-27 , 2026-12-28 ]\n", `{a:2026-12-27 b:[2026-12-27 2026-12-28]}`},
		{"arrays", "a = []\nb = [ 1,2, ]\nc = [[1], [\"x\", ['y']], {}]\n", `{a:[] b:[1 2] c:[[1] ["x" ["y"]] {}]}`},
		{"an array on many lines", "a = [ # x\n\n  1 # y\n  , 2, # ]\n  # z\n] # w\nb = 1\n", `{a:[1 2] b:1}`},
		{"arrays of mixed types", "a = [1, 2.0, \"3\", true, 2026-12-27, { b = 1 }]\n", `{a:[1 2.0 "3" true 2026-12-27 {b:1}]}`},
		{"inline tables", "a = {}\nb = { c = 1, d.e = 2, d.f = 3, \"g h\" = { i = [] } }\n", `{a:{} b:{c:1 d:{e:2 f:3} "g h":{i:[]}}}`},
		{"inline tables of 1.1", "a = { # x\n  b = 1, # y\n\n  c = 2 # z\n  ,\n}\nd = {e = 1,}\n", `{a:{b:1 c:2} d:{e:1}}`},
		{"the same key in different tables", "[a]\nx = 1\n[b]\nx = 2\n[a.b]\nx = 3\n", `{a:{b:{x:3} x:1} b:{x:2}}`},
		{"headers with spaces and quotes", "[ a . \"b.c\"\t. 'd' ]\nx = 1\n  [e]\n", `{a:{"b.c":{d:{x:1}}} e:{}}`},
		{"a table after its child", "[a.b.c]\nx = 1\n[a]\ny = 2\n[a.b]\nz = 3\n", `{a:{b:{c:{x:1} z:3} y:2}}`},
		{"a table under one made by dotted keys", "[a]\nb.c = 1\n[a.b.d]\ne = 2\n", `{a:{b:{c:1 d:{e:2}}}}`},
		{"a dotted key under a header made on the way", "[a.b]\nx = 1\n[a]\nc.d = 2\n", `{a:{b:{x:1} c:{d:2}}}`},
		{"arrays of tables", "[[a]]\nx = 1\n[[a]]\n[[a]]\nx = 3\n", `{a:[{x:1} {} {x:3}]}`},
		{"tables inside entries", "[[a]]\n[a.b]\nx = 1\n[[a.c]]\ny = 1\n[[a.c]]\ny = 2\n[[a]]\n[a.b]\nx = 2\n[[a.c]]\ny = 3\n", `{a:[{b:{x:1} c:[{y:1} {y:2}]} {b:{x:2} c:[{y:3}]}]}`},
		{"32 levels", "a = " + strings.Repeat("[", 32) + strings.Repeat("]", 32) + "\n", "{a:" + strings.Repeat("[", 32) + strings.Repeat("]", 32) + "}"},
	} {
		tree, errs := tomlTree(tc.src)
		if len(errs) > 0 {
			t.Errorf("%s: %q", tc.name, errs)
		}
		if got := tomlShow(tree); got != tc.want {
			t.Errorf("%s:\n got %s\nwant %s", tc.name, got, tc.want)
		}
	}
}

func TestTOMLConformanceInvalid(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, src, at string }{
		{"no key", "= 1\n", "1:1"},
		{"no value", "x = 0\na =\n", "2:4"},
		{"a comment for a value", "a = # x\n", "1:5"},
		{"no =", "a\n", "1:2"},
		{"= on the next line", "a\n= 1\n", "1:2"},
		{"a value on the next line", "a =\n1\n", "1:4"},
		{"two pairs on a line", "a = 1 b = 2\n", "1:7"},
		{"a space in a bare key", "a b = 1\n", "1:3"},
		{"a bare key past ASCII", "\u00e9 = 1\n", "1:1"},
		{"a text as key", "\"\"\"a\"\"\" = 1\n", "1:1"},
		{"a dot at the end of a key", "a. = 1\n", "1:4"},
		{"two dots in a key", "a..b = 1\n", "1:3"},
		{"the same key twice", "a = 1\nb = 2\n  a = 3\n", "3:3"},
		{"the same key, quoted", "ab = 1\n\"a\\u0062\" = 2\n", "2:1"},
		{"a key under a value", "a = 1\na.b = 2\n", "2:1"},
		{"a value over a table", "a.b = 1\na = 2\n", "2:1"},
		{"a string not closed", "a = \"x\nb = 1\n", "1:5"},
		{"a literal string not closed", "a = 'x\nb = 1\n", "1:5"},
		{"a text not closed", "a = \"\"\"x\n", "1:5"},
		{"a literal text not closed", "a = '''x\n''\n", "1:5"},
		{"an unknown escape", `a = "x\q"`, "1:7"},
		{"an unknown escape in text", "a = \"\"\"\nx \\y\n\"\"\"\n", "2:3"},
		{"a short escape", `a = "\u12"`, "1:6"},
		{"a surrogate", `a = "\uD800"`, "1:6"},
		{"an escape past Unicode", `a = "\U00110000"`, "1:6"},
		{"a backslash before a word", "a = \"\"\"x \\ y\"\"\"\n", "1:10"},
		{"six quotes at the end", "a = \"\"\"x\"\"\"\"\"\"\n", "1:14"},
		{"a control character in a string", "a = \"x\x01\"\n", "1:7"},
		{"a control character in a comment", "a = 1 # x\x01\n", "1:10"},
		{"a carriage return alone", "a = 1\rb = 2\n", "1:6"},
		{"a leading zero", "a = 010\n", "1:5"},
		{"a leading zero after a sign", "a = -01\n", "1:5"},
		{"a leading zero in a float", "a = 03.14\n", "1:5"},
		{"underscores together", "a = 1__0\n", "1:5"},
		{"an underscore at the end", "a = 1_\n", "1:5"},
		{"an underscore after a prefix", "a = 0x_1\n", "1:5"},
		{"a sign before a prefix", "a = +0x1\n", "1:5"},
		{"a capital prefix", "a = 0X1\n", "1:5"},
		{"a digit of another base", "a = 0b12\n", "1:5"},
		{"no digit before the point", "a = .5\n", "1:5"},
		{"no digit after the point", "a = 5.\n", "1:5"},
		{"no digit before the exponent", "a = 5.e2\n", "1:5"},
		{"an exponent of nothing", "a = 1e\n", "1:5"},
		{"a capital boolean", "a = True\n", "1:5"},
		{"a capital infinity", "a = Inf\n", "1:5"},
		{"a word", "a = hello\n", "1:5"},
		{"February 29 of a common year", "a = 2026-02-29\n", "1:5"},
		{"February 29 of a century", "a = 1900-02-29\n", "1:5"},
		{"day 31 of a month of 30", "a = 2026-11-31T00:00:00Z\n", "1:5"},
		{"month 13", "a = 2026-13-01\n", "1:5"},
		{"hour 24", "a = 24:00:00\n", "1:5"},
		{"a date with T and no time", "a = 2026-12-27T\n", "1:5"},
		{"a time with an offset and no date", "a = 10:00:00Z\n", "1:5"},
		{"a point with no fraction", "a = 10:00:00.\n", "1:5"},
		{"an offset without minutes", "a = 2026-12-27T10:00:00+03\n", "1:5"},
		{"a day of one digit", "a = 2026-12-7\n", "1:5"},
		{"an array not closed", "a = [1, 2\n", "1:5"},
		{"no comma in an array", "a = [1 2]\n", "1:8"},
		{"two commas in an array", "a = [1,, 2]\n", "1:8"},
		{"a comma alone in an array", "a = [,]\n", "1:6"},
		{"an inline table not closed", "a = { b = 1\n", "1:5"},
		{"no comma in an inline table", "a = { b = 1 c = 2 }\n", "1:13"},
		{"a comma alone in an inline table", "a = {,}\n", "1:6"},
		{"the same key in an inline table", "a = { b = 1, b = 2 }\n", "1:14"},
		{"a key under a table in an inline table", "a = { b = {}, b.c = 2 }\n", "1:15"},
		{"adding to an inline table", "a = {}\na.b = 1\n", "2:1"},
		{"a header over an inline table", "a = {}\n[a.b]\n", "2:2"},
		{"an empty header", "[]\n", "1:2"},
		{"a header not closed", "[a\n", "1:3"},
		{"a header closed once", "[[a]\n", "1:4"},
		{"spaces between brackets", "[[a] ]\n", "1:4"},
		{"a pair beside a header", "[a] b = 1\n", "1:5"},
		{"the same table twice", "[a]\n[b]\n[ a ]\n", "3:3"},
		{"a table over a value", "[a]\nb = 1\n[a.b]\n", "3:2"},
		{"a table made by dotted keys", "[a]\nb.c = 1\n[a.b]\n", "3:2"},
		{"a dotted key over a table with a header", "[a.b]\nx = 1\n[a]\nb.y = 2\n", "4:1"},
		{"a table over an array of tables", "[[a]]\n[a]\n", "2:2"},
		{"an array of tables over a table", "[a]\n[[a]]\n", "2:3"},
		{"an array of tables over its child", "[a.b]\n[[a]]\n", "2:3"},
		{"an array of tables over a list", "a = []\n[[a]]\n", "2:3"},
		{"33 levels", "a = " + strings.Repeat("[", 33) + strings.Repeat("]", 33) + "\n", "1:37"},
	} {
		_, errs := tomlTree(tc.src)
		if len(errs) == 0 {
			t.Errorf("%s: no error", tc.name)
			continue
		}
		reason, found := strings.CutPrefix(errs[0], "Invalid TOML at "+tc.at+": ")
		if !found {
			t.Errorf("%s: %q, want it at %s", tc.name, errs[0], tc.at)
			continue
		}
		if reason == "" || len(reason) > 60 || strings.ToLower(reason[:1]) != reason[:1] || strings.HasSuffix(reason, ".") {
			t.Errorf("%s: unexpected reason %q", tc.name, reason)
		}
	}
}

// The column counts characters and not bytes, and the line is that of the error.
func TestTOMLErrorPosition(t *testing.T) {
	t.Parallel()
	_, errs := tomlTree("\"\u6f22\u00e9\U0001f600\" = 010\n")
	if want := []string{"Invalid TOML at 1:9: number with a leading zero"}; !slices.Equal(errs, want) {
		t.Errorf("errors %q, want %q", errs, want)
	}
	if _, errs = tomlTree("ok = [\n  1,\n  \"\u00e9\", x\n]\n"); len(errs) == 0 || !strings.HasPrefix(errs[0], "Invalid TOML at 3:8: ") {
		t.Errorf("errors %q, want the first at 3:8", errs)
	}
	if _, errs = tomlTree("a = " + strings.Repeat("[", 40) + "\n"); len(errs) == 0 || !strings.HasSuffix(errs[0], ": nested deeper than 32 levels") {
		t.Errorf("errors %q", errs)
	}
}

// What cannot be read is one item for each run of lines, and what clashes is
// an item with its value.
func TestTOMLRecovery(t *testing.T) {
	t.Parallel()
	const src = "a = 1\nb = \nc = [\n  1,\n  oops,\n\n  # x\n]\nd = 4\ne = 05\n[d]\nf = 6\nf = 7\n[ok]\ng = 8\n"
	want := []string{
		"pair a 1:", "broken 2:Invalid TOML at 2:5", "pair d 9:", "broken 10:Invalid TOML at 10:5",
		"header d 11:Invalid TOML at 11:2", "pair f 12:", "pair f 13:Invalid TOML at 13:1", "header ok 14:", "pair g 15:",
	}
	var got []string
	d := newTOMLDocument(src)
	for item, ok := d.next(); ok; item, ok = d.next() {
		at := item.err
		if i := strings.LastIndex(at, ": "); i >= 0 {
			at = at[:i]
		}
		name := map[tomlItemKind]string{tomlPair: "pair " + item.key, tomlHeader: "header " + item.key, tomlEntry: "entry " + item.key, tomlBroken: "broken"}[item.kind]
		got = append(got, fmt.Sprintf("%s %d:%s", name, item.line+1, at))
		if item.kind == tomlPair && item.value.text == "" {
			t.Errorf("%s has no value", name)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
}
