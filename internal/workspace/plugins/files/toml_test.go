// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// tomlOutline is the statements of src, one on each line: its line from 1, what
// it is, and its error after a bar.
func tomlOutline(src string) string {
	var rows []string
	document := newTOMLDocument(src)
	for {
		item, ok := document.next()
		if !ok {
			return strings.Join(rows, "\n")
		}
		row := fmt.Sprintf("%d ", item.line+1)
		switch item.kind {
		case tomlPair:
			row += item.key
		case tomlHeader:
			row += "[" + item.key + "]"
		case tomlEntry:
			row += fmt.Sprintf("[[%s]]#%d", item.key, item.number)
		case tomlBroken:
			row += "broken"
		}
		if item.err != "" {
			row += " | " + strings.TrimPrefix(item.err, "Invalid TOML at ")
		}
		rows = append(rows, row)
	}
}

// tomlErrors is the errors of src, without where the statements are.
func tomlErrors(src string) []string {
	var found []string
	for _, row := range strings.Split(tomlOutline(src), "\n") {
		if _, note, ok := strings.Cut(row, " | "); ok {
			found = append(found, note)
		}
	}
	return found
}

func TestTOMLStatements(t *testing.T) {
	t.Parallel()
	cases := map[string]struct{ src, want string }{
		"empty":          {"", ""},
		"only comments":  {"# one\n\n  # two", ""},
		"pairs":          {"a = 1\n\n# note\n  b.c = 'x' # end\n\"d e\" = true", "1 a\n4 b.c\n5 \"d e\""},
		"windows breaks": {"a = 1\r\n\r\n[t]\r\nb = 2\r\n", "1 a\n3 [t]\n4 b"},
		"headers":        {"[a]\n[ b . c ]\n[[d]]\n[[ d ]] # two\n[[d.e]]\n", "1 [a]\n2 [b . c]\n3 [[d]]#1\n4 [[d]]#2\n5 [[d.e]]#1"},
		"long values":    {"a = [\n 1,\n 2,\n]\nb = \"\"\"\nx\n\"\"\"\nc = 3", "1 a\n5 b\n8 c"},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := tomlOutline(test.src); got != test.want {
				t.Errorf("got\n%s\nwant\n%s", got, test.want)
			}
		})
	}
}

func TestTOMLTableRulesAccepted(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"parent after child":               "[a.b.c]\nx = 1\n[a]\ny = 1\n[a.b]\nz = 1",
		"keys beside a table":              "[a.b]\n[a]\nc = 1",
		"dotted keys of one section":       "a.b.c = 1\na.b.d = 2\na.e = 3",
		"dotted keys apart":                "a.b = 1\nc = 2\na.d = 3",
		"dotted key in an implied table":   "[a.b.c]\n[a]\nb.x = 1",
		"table inside a dotted one":        "[a]\nb.c = 1\n[a.b.d]\nx = 1",
		"sub-tables of each entry":         "[[a]]\n[a.b]\nx = 1\n[[a]]\n[a.b]\nx = 1",
		"arrays inside each entry":         "[[a]]\n[[a.b]]\n[[a.b]]\n[[a]]\n[[a.b]]",
		"same keys in each entry":          "[[a]]\nx = 1\n[[a]]\nx = 1",
		"same dotted keys in each entry":   "[[a]]\nx.y = 1\n[[a]]\nx.y = 1",
		"table named by an entry's parent": "[[a.b]]\n[a]\nx = 1",
		"same name at two levels":          "[a]\na = 1\n[a.b]\na = 1",
		"empty and quoted names":           "\"\" = 1\n\"a.b\" = 1\na.b = 1",
		"case matters":                     "a = 1\nA = 2",
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := tomlErrors(src); got != nil {
				t.Errorf("errors in a valid file: %q", got)
			}
		})
	}
}

func TestTOMLTableRulesRefused(t *testing.T) {
	t.Parallel()
	const (
		duplicate = "duplicate key"
		valued    = "the key already has a value"
		defined   = "the table is already defined"
		array     = "already defined as an array of tables"
		notArray  = "already defined, and not as an array of tables"
	)
	cases := map[string]struct{ src, want string }{
		"key twice":                          {"a = 1\n  a = 2", "2:3: " + duplicate},
		"key twice, quoted":                  {"a = 1\n'a' = 2", "2:1: " + duplicate},
		"key twice, escaped":                 {"a = 1\n\"\\u0061\" = 2", "2:1: " + duplicate},
		"dotted key twice, spaced":           {"a.b = 1\na . \"b\" = 2", "2:1: " + duplicate},
		"key over a dotted table":            {"a.b = 1\na = 2", "2:1: " + duplicate},
		"key over a sub-table":               {"[a.b]\n[a]\nb = 1", "3:1: " + duplicate},
		"dotted key into a value":            {"a = 1\na.b = 2", "2:1: " + valued},
		"dotted key into an inline table":    {"a = {}\na.b = 2", "2:1: " + valued},
		"dotted key into a static array":     {"a = []\na.b = 2", "2:1: " + valued},
		"dotted key into a defined table":    {"[a.b]\n[a]\nb.c = 1", "3:1: " + defined},
		"dotted key into a deep table":       {"[a.b.c]\nz = 9\n[a]\nb.c.t = 9", "4:1: " + defined},
		"dotted key into an array of tables": {"[[a.b]]\n[a]\nb.c = 1", "3:1: " + defined},
		"dotted key from another section":    {"[x.a.b.c]\n[x.a]\nb.q = 1\n[x]\na.r = 1", "5:1: " + defined},
		"table twice":                        {"[a]\n[b]\n[ a ]", "3:3: " + defined},
		"table twice, quoted":                {"[a.b]\n[a.'b']", "2:2: " + defined},
		"implied table defined twice":        {"[a.b]\n[a]\n[a]", "3:2: " + defined},
		"table over a dotted one":            {"[a]\nb.c = 1\n[a.b]", "3:2: " + defined},
		"table over a dotted one, deep":      {"[a]\nb.c.d = 1\n[a.b.c]", "3:2: " + defined},
		"table over a dotted one in root":    {"a.b = 1\n[a]", "2:2: " + defined},
		"table over an implied one with key": {"[a.b.c]\n[a]\nb.x = 1\n[a.b]", "4:2: " + defined},
		"table over a value":                 {"[a]\nb = 1\n[a.b]", "3:2: " + valued},
		"table below a value":                {"[a]\nb = 1\n[a.b.c]", "3:2: " + valued},
		"table below an inline table":        {"a = {b = 1}\n[a.c]", "2:2: " + valued},
		"table over an array":                {"[[a]]\n[a]", "2:2: " + array},
		"array over a table":                 {"[a]\n[[a]]", "2:3: " + notArray},
		"array over an implied table":        {"[a.b]\n[[a]]", "2:3: " + notArray},
		"array over a static array":          {"a = []\n[[a]]", "2:3: " + valued},
		"array below a static array":         {"a = [{}]\n[[a.b]]", "2:3: " + valued},
		"sub-table twice in one entry":       {"[[a]]\n[a.b]\n[a.b]", "3:2: " + defined},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := tomlErrors(test.src); !slices.Equal(got, []string{test.want}) {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

// Past maxTOMLScan names a table looks them up in a map.
func TestTOMLTableOfManyNames(t *testing.T) {
	t.Parallel()
	var src strings.Builder
	for i := range 3 * maxTOMLScan {
		fmt.Fprintf(&src, "k%d.a = 1\nk%d.b = 1\n", i, i)
	}
	if found := tomlErrors(src.String()); len(found) > 0 {
		t.Errorf("false errors %q", found)
	}
	src.WriteString("k20.b = 2")
	if found := tomlErrors(src.String()); len(found) != 1 {
		t.Errorf("a repeated key gave %q", found)
	}
}

func TestTOMLClashKeepsReading(t *testing.T) {
	t.Parallel()
	cases := map[string]struct{ src, want string }{
		"keys under a repeated table are not reported": {
			"[a]\nx = 1\n[a]\nx = 1\ny = 1\ny = 2\n[b]\nx = 1",
			"1 [a]\n2 x\n3 [a] | 3:2: the table is already defined\n4 x\n5 y\n6 y | 6:1: duplicate key\n7 [b]\n8 x",
		},
		"an entry that clashes has no number": {
			"[a]\n[[a]]\nx = 1", "1 [a]\n2 [[a]]#0 | 2:3: already defined, and not as an array of tables\n3 x",
		},
		"a clash defines nothing": {
			"[p.q.r]\n[p]\nq.r.s = 1\n[p.q]\nx = 1",
			"1 [p.q.r]\n2 [p]\n3 q.r.s | 3:1: the table is already defined\n4 [p.q]\n5 x",
		},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := tomlOutline(test.src); got != test.want {
				t.Errorf("got\n%s\nwant\n%s", got, test.want)
			}
		})
	}
	document := newTOMLDocument("a = 1\na = 'two'")
	document.next()
	if item, _ := document.next(); item.err == "" || item.value.text != "two" {
		t.Errorf("a repeated key lost its value or its error: %+v", item)
	}
}

func TestTOMLResumesAfterErrors(t *testing.T) {
	t.Parallel()
	cases := map[string]struct{ src, want string }{
		"goes on after an error": {"a = \nb = 1", "1 broken | 1:5: expected a value\n2 b"},
		"one note for lines in a row": {
			"a = 1\n?\n\n# note\n!\n%\nb = 1\n?", "1 a\n2 broken | 2:1: expected a key\n7 b\n8 broken | 8:1: expected a key",
		},
		"keys under a broken header are not of the table above": {
			"[a]\nx = 1\n[b\nx = 1\nx = 2", "1 [a]\n2 x\n3 broken | 3:3: expected ]\n4 x\n5 x | 5:1: duplicate key",
		},
		"clash inside an inline table": {
			"t = {\n a = 1,\n a = 2,\n b = 3,\n b = 4\n}\nb = 1", "1 t | 3:2: duplicate key\n7 b",
		},
		"clash of the key before the one inside": {"t = 1\nt = {a = 1, a = 2}\nu = 1", "1 t\n2 t | 2:1: duplicate key\n3 u"},
		"syntax wins over a clash inside":        {"t = {a = 1, a = 2, ?}\nu = {b = 1}", "1 broken | 1:20: expected a key\n2 u"},
		"each kind of open text apart":           {"a = \"\"\"\nb = '''x'''\nc = 1", "1 broken | 1:5: string not closed\n2 b\n3 c"},
		"spaces between brackets":                {"[ [a]]", "1 broken | 1:3: expected a key"},
		"half an entry":                          {"[[a]\nb = 1", "1 broken | 1:4: expected ]]\n2 b"},
		"text after a header":                    {"[a] b", "1 broken | 1:5: expected the end of the line"},
		"no equals sign":                         {"a 1\nb = 1", "1 broken | 1:3: expected =\n2 b"},
		"columns are characters":                 {"\"çã日\" 1", "1 broken | 1:7: expected ="},
		"error lines below its start": {
			"x = 1\na = [\n  1,\n  \"é\" ?\n]\nb = 1", "1 x\n2 broken | 4:7: expected , or ]\n6 b",
		},
		"keys inside a broken list are read": {"a = [\nb = 1\nc = 2", "1 broken | 2:1: invalid value\n2 b\n3 c"},
		"control character in a comment":     {"a = 1\n# x\n # \x01\nb = 1", "1 a\n3 broken | 3:4: control character\n4 b"},
		"lone carriage return":               {"a = 1\n\rb = 1\nc = 1", "1 a\n2 broken | 2:1: expected a key\n3 c"},
		"text never closed":                  {"a = 1\nb = '''\nc = 1\n", "1 a\n2 broken | 2:5: string not closed\n3 c"},
		"ends in the middle":                 {"a", "1 broken | 1:2: expected ="},
		"invalid UTF-8":                      {"\xff = 1\na = 1", "1 broken | 1:1: expected a key\n2 a"},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := tomlOutline(test.src); got != test.want {
				t.Errorf("got\n%s\nwant\n%s", got, test.want)
			}
		})
	}
}

// tomlRunaway is files where each statement can run far before it fails, or
// where the tables or the positions of errors could cost more than their size.
var tomlRunaway = map[string]func(lines int) string{
	"inline tables never closed": func(n int) string { return strings.Repeat("a={b={\n", n) },
	"tables a level deeper each": func(n int) string { return strings.Repeat("a={b=1,\n", n) },
	"lists never closed":         func(n int) string { return strings.Repeat("a=[[\n", n) },
	"lists that go on":           func(n int) string { return "a=[\n" + strings.Repeat("[1],\n", n) },
	"texts never closed":         func(n int) string { return strings.Repeat("a=\"\"\"\nb='''\n", n/2) },
	"texts closed by the next":   func(n int) string { return strings.Repeat("a=\"\"\"\n", n) },
	"texts in a list never closed": func(n int) string {
		return strings.Repeat("a=[\"\"\"\nb=1\n\"\"\",\n", n/3)
	},
	"far errors between good lines": func(n int) string {
		return strings.Repeat("a=['''\nb=1\n''',\n", n/3) + "?"
	},
	"errors and good lines": func(n int) string { return strings.Repeat("?\na=1\n", n/2) },
	"many keys": func(n int) string {
		var b strings.Builder
		for i := range n {
			fmt.Fprintf(&b, "k%d=1\n", i)
		}
		return b.String()
	},
	"many entries": func(n int) string { return strings.Repeat("[[a]]\nb.c=1\n", n/2) },
	"one deep key": func(n int) string { return strings.Repeat("a.", n) + "a=1" },
}

// tomlWork is how many bytes the reader went over in src, the ones it read again
// included, and how many statements it gave.
func tomlWork(src string) (read, items int) {
	document := newTOMLDocument(src)
	for {
		before, again := document.reader.pos, document.reread
		_, ok := document.next()
		read += document.reader.pos - before + document.reread - again
		if !ok {
			return read, items
		}
		items++
	}
}

func TestTOMLRereadsAreBounded(t *testing.T) {
	t.Parallel()
	for name, build := range tomlRunaway {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			src := build(20_000)
			read, items := tomlWork(src)
			if most := len(src) + max(maxTOMLRereads*len(src), minTOMLRereads); read > most {
				t.Errorf("read %d bytes of a file of %d, want at most %d", read, len(src), most)
			}
			if items == 0 {
				t.Error("no statement came out")
			}
		})
	}
}

// Not parallel: AllocsPerRun counts what the whole process allocates.
func TestTOMLCostGrowsWithSize(t *testing.T) {
	const lines, times = 3_000, 4
	for name, build := range tomlRunaway {
		t.Run(name, func(t *testing.T) {
			small, large := build(lines), build(lines*times)
			few := testing.AllocsPerRun(1, func() { tomlWork(small) })
			many := testing.AllocsPerRun(1, func() { tomlWork(large) })
			// A quadratic one would be 16 times; the rest is room for slices
			// and maps that grow in steps.
			if many > 2*times*few+100 {
				t.Errorf("%.0f allocations for %d lines and %.0f for %d", few, lines, many, lines*times)
			}
		})
	}
}

func TestTOMLPastTheBoundResumesAfterTheError(t *testing.T) {
	t.Parallel()
	src := "a = [\n1,\n2,\n?\n3\nb = 1\n"
	document := newTOMLDocument(src)
	document.reread = minTOMLRereads
	item, _ := document.next()
	if item.err != "Invalid TOML at 4:1: expected a value" {
		t.Errorf("error %q", item.err)
	}
	if item, ok := document.next(); !ok || item.key != "b" || item.line != 5 {
		t.Errorf("resumed at %+v", item)
	}
	if document.reread > minTOMLRereads {
		t.Errorf("read %d bytes again, past the bound", document.reread)
	}
}
