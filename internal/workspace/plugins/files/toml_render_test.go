// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/discorgento/ouija/internal/theme"
)

// tomlTagged is the rows of a preview with their colors as short tags: <t>
// title, <k> key, <s> string, <n> number, <b> boolean, <d> date, <g> gray and
// </> the end of any.
func tomlTagged(d previewDoc) string {
	return strings.NewReplacer(
		"\x1b[1m"+sgrColor(theme.Lavender), "<t>", sgrColor(theme.Lavender), "<k>", sgrColor(theme.Green), "<s>",
		sgrColor(theme.Amber), "<n>", sgrColor(theme.Pink), "<b>", sgrColor(theme.Orange), "<d>",
		sgrColor(theme.Gray), "<g>", csvReset, "</>",
	).Replace(strings.Join(d.lines, "\n"))
}

// tomlUncolored is the rows of a preview without their colors.
func tomlUncolored(d previewDoc) string {
	return strings.NewReplacer("<t>", "", "<k>", "", "<s>", "", "<n>", "", "<b>", "", "<d>", "", "<g>", "", "</>", "").
		Replace(tomlTagged(d))
}

// tomlDrawn draws statements made by hand.
func tomlDrawn(width, limit int, items ...tomlItem) previewDoc {
	d := newTOMLDrawing(width, limit, 0, len(items))
	for _, item := range items {
		if !d.statement(item) {
			break
		}
	}
	return d.finish()
}

// tomlOf is a value of one kind with text.
func tomlOf(kind tomlKind, text string) tomlNode { return tomlNode{kind: kind, text: text} }

// tomlListOf is a list of values.
func tomlListOf(items ...tomlNode) tomlNode { return tomlNode{kind: tomlArray, items: items} }

// checkTOMLDoc checks what the card relies on: spans that follow one another
// from the first row to the last, notes in order, and rows within the width
// with nothing but colors in them.
func checkTOMLDoc(t *testing.T, name string, d previewDoc) {
	t.Helper()
	if d.warn {
		return
	}
	row, line := 0, -1
	for _, s := range d.spans {
		if s.rowFrom != row || s.rowTo <= s.rowFrom || s.srcFrom <= line || s.srcTo < s.srcFrom {
			t.Fatalf("%s: span %+v after row %d and line %d", name, s, row, line)
		}
		row, line = s.rowTo, s.srcTo
	}
	if row != len(d.lines) {
		t.Fatalf("%s: the spans end at row %d of %d", name, row, len(d.lines))
	}
	for i, n := range d.notes {
		if n >= len(d.lines) || i > 0 && n <= d.notes[i-1] {
			t.Fatalf("%s: notes out of order: %v", name, d.notes)
		}
	}
	for i, text := range strings.Split(tomlUncolored(d), "\n") {
		// A wide character cannot fit after the indentation of a row of two cells.
		if cells := csvCells(text); cells > max(d.width, 3) {
			t.Fatalf("%s: row %d takes %d cells of %d: %q", name, i, cells, d.width, text)
		}
		if strings.ContainsAny(text, "\x1b\x07\t\r") {
			t.Fatalf("%s: a control in row %d: %q", name, i, text)
		}
	}
}

const tomlSample = `name = "checkout"
started = 2026-12-27T10:00:00Z # when
[server]
port = 8_080
tls = { cert = "a.pem", on = true }
origins = ["https://shop.example", "https://admin.example"]
[database]
size = 010
host = "a"
host = "b"
[[worker]]
queue = 'C:\jobs\mail'
[[worker]]
motd = """
Hello

  team"""
`

func TestRenderTOMLExample(t *testing.T) {
	t.Parallel()
	want := strings.Join([]string{
		`<k>name</> = <s>"checkout"</>`,
		`<k>started</> = <d>2026-12-27T10:00:00Z</>`,
		``,
		`<t>[server]</>`,
		`  <k>port</> = <n>8_080</>`,
		`  <k>tls</> = { <k>cert</> = <s>"a.pem"</>, <k>on</> = <b>true</> }`,
		`  <k>origins</> = [`,
		`    <s>"https://shop.example"</>,`,
		`    <s>"https://admin.example"</>,`,
		`  ]`,
		``,
		`<t>[database]</>`,
		`Invalid TOML at 8:8: number with a leading zero`,
		`  <k>host</> = <s>"a"</>`,
		`  <k>host</> = <s>"b"</>`,
		`Invalid TOML at 10:1: duplicate key`,
		``,
		`<t>[[worker]]</><g> #1</>`,
		`  <k>queue</> = <s>'C:\jobs\mail'</>`,
		``,
		`<t>[[worker]]</><g> #2</>`,
		`  <k>motd</> = <g>"""</>`,
		`    <s>Hello</>`,
		``,
		`    <s>  team</>`,
	}, "\n")
	for _, src := range []string{tomlSample, bom + strings.ReplaceAll(tomlSample, "\n", "\r\n")} {
		d := renderTOML(src, 52)
		if got := tomlTagged(d); got != want {
			t.Errorf("unexpected preview:\n%s\nwant:\n%s", got, want)
		}
		if !slices.Equal(d.notes, []int{12, 15}) {
			t.Errorf("notes at %v", d.notes)
		}
		checkTOMLDoc(t, "example", d)
	}
}

func TestTOMLMapsLinesToStatements(t *testing.T) {
	t.Parallel()
	d := renderTOML("a = 1\n\n[t]\nlist = [\n  1111111111,\n  2222222222,\n]\nb = 2\n", 20)
	checkTOMLDoc(t, "map", d)
	rows := strings.Split(tomlUncolored(d), "\n")
	for line, want := range map[int]string{0: "a = 1", 1: "a = 1", 2: "[t]", 3: "  list = [", 5: "  list = [", 6: "  list = [", 7: "  b = 2"} {
		if got := rows[int(d.rowOf(float64(line)))]; got != want {
			t.Errorf("line %d goes to %q, want %q", line, got, want)
		}
	}
	for row, text := range rows {
		if strings.Contains(text, "1111") && d.lineOf(float64(row)) != 3 {
			t.Errorf("row %d goes to line %v, want 3", row, d.lineOf(float64(row)))
		}
	}
	// Marking a line inside the list marks the whole list.
	block, ok := d.blockAt(5)
	if !ok || block.srcFrom != 3 || block.srcTo != 6 {
		t.Errorf("line 6 is in %+v, %v", block, ok)
	}
	if from, to := d.linesOf(block.rowFrom, block.rowTo-1); from != 4 || to != 7 {
		t.Errorf("the rows of the list are lines %d to %d, want 4 to 7", from, to)
	}
}

// A tab parts the rows in the buffer, so none may come from the file.
func TestTOMLTabsInNames(t *testing.T) {
	t.Parallel()
	d := renderTOML("[\"a\tb\"]\n\"c\td\" = \"e\tf\"\ng = 'h\ti'\n", 60)
	checkTOMLDoc(t, "tabs", d)
	if len(d.lines) != 3 {
		t.Errorf("rows %q", d.lines)
	}
}

func TestTOMLDrawsValues(t *testing.T) {
	t.Parallel()
	text := func(s string) tomlNode { return tomlOf(tomlText, s) }
	table := func(keys []string, items ...tomlNode) tomlNode {
		return tomlNode{kind: tomlInline, keys: keys, items: items}
	}
	one := tomlOf(tomlNumber, "1")
	for _, tc := range []struct {
		name  string
		width int
		value tomlNode
		want  string
	}{
		{"escapes stay visible", 40, tomlOf(tomlString, "a\"\n\t\x1b[2J\x07"), `k = "a\"\n\t[2J"`},
		{"literal", 40, tomlOf(tomlLiteral, "a\tb\x1b\\"), `k = 'a    b\'`},
		{"text on one line", 40, text(`it's "x"`), `k = "it's \"x\""`},
		{"text", 40, text("a\n\n  b\n"), "k = \"\"\"\n  a\n\n    b"},
		{"text of one break", 40, text("\n"), "k = \"\"\"\n"},
		{"empty", 40, tomlListOf(tomlListOf(), table(nil), text("")), `k = [[], {}, ""]`},
		{"exact fit", 10, tomlListOf(one, one), `k = [1, 1]`},
		{"one short", 9, tomlListOf(one, one), "k = [\n  1,\n  1,\n]"},
		{"table exact fit", 13, table([]string{"a"}, one), `k = { a = 1 }`},
		{"table one short", 12, table([]string{"a"}, one), "k = {\n  a = 1,\n}"},
		{"inner fits with its comma", 9, tomlListOf(tomlListOf(one, one), one), "k = [\n  [1, 1],\n  1,\n]"},
		{"inner does not", 8, tomlListOf(tomlListOf(one, one), one), "k = [\n  [\n    1,\n    1,\n  ],\n  1,\n]"},
		{"text in a table", 12, table([]string{"a", "b"}, text("x\ny"), one), "k = {\n  a = \"\"\"\n    x\n    y\n  b = 1,\n}"},
		{"wide characters", 10, tomlListOf(tomlOf(tomlLiteral, "日本")), "k = [\n  '日本',\n]"},
		{"long string wraps", 10, tomlOf(tomlString, "abcdefghij"), "k = \"abcde\nfghij\""},
	} {
		d := tomlDrawn(tc.width, 100, tomlItem{key: "k", value: tc.value})
		if got := tomlUncolored(d); got != tc.want {
			t.Errorf("%s:\n%s\nwant:\n%s", tc.name, got, tc.want)
		}
		checkTOMLDoc(t, tc.name, d)
	}
}

func TestTOMLIndentStopsAtHalfTheWidth(t *testing.T) {
	t.Parallel()
	n := tomlOf(tomlLiteral, strings.Repeat("x", 30))
	for range 32 {
		n = tomlListOf(n)
	}
	d := tomlDrawn(20, 1000, tomlItem{key: "k", value: n})
	checkTOMLDoc(t, "deep", d)
	deepest := 0
	for _, row := range strings.Split(tomlUncolored(d), "\n") {
		deepest = max(deepest, len(row)-len(strings.TrimLeft(row, " ")))
	}
	if deepest != 10 {
		t.Errorf("indented %d cells of 20, want 10", deepest)
	}
}

func TestTOMLNarrow(t *testing.T) {
	t.Parallel()
	src := tomlSample + "z = \"日本 e\u0301 \U0001f469\u200d\U0001f4bb\"\n\"a\tb\" = [[1, 2], {x = '''\n1\n2'''}]\n"
	squeeze := func(s string) string { return strings.NewReplacer(" ", "", "\n", "").Replace(s) }
	for width := -1; width <= 60; width++ {
		d := renderTOML(src, width)
		checkTOMLDoc(t, fmt.Sprint("width ", width), d)
		if got := squeeze(tomlUncolored(d)); !strings.Contains(got, `queue='C:\jobs\mail'`) || !strings.Contains(got, "team") {
			t.Errorf("width %d: something is missing in %q", width, got)
		}
	}
}

func TestTOMLNotesInsteadOfADrawing(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ src, want string }{
		"nothing":       {"", tomlEmptyNote},
		"only comments": {"# a\n\n  # b\n", tomlEmptyNote},
		"too big":       {"a = 1\n" + strings.Repeat("#", maxRead), tomlSizeNote},
	} {
		if d := renderTOML(tc.src, 80); !d.warn || !slices.Equal(d.lines, []string{tc.want}) || len(d.spans) > 0 {
			t.Errorf("%s: %+v", name, d)
		}
	}
	if d := renderTOML("a = '"+strings.Repeat("x", maxRead-6)+"'", 80); d.warn {
		t.Errorf("a file of the most bytes is refused: %q", d.lines)
	}
}

func TestTOMLInvalidBytesAreReplaced(t *testing.T) {
	t.Parallel()
	d := renderTOML("a = 'x\x9b31my'\n", 40)
	if got, want := tomlUncolored(d), "a = 'x\ufffd31my'"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestTOMLRowLimit cuts every kind of statement at every row.
func TestTOMLRowLimit(t *testing.T) {
	t.Parallel()
	src := tomlSample + "z = [[1, 2], [\"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\"], { x = '''\n1\n2''' }]\n"
	const width = 24
	whole := renderTOML(src, width)
	for limit := 1; limit <= len(whole.lines)+1; limit++ {
		d := drawTOML(src, width, limit)
		name := fmt.Sprint("limit ", limit)
		if limit >= len(whole.lines) {
			if !slices.Equal(d.lines, whole.lines) || !slices.Equal(d.notes, whole.notes) {
				t.Errorf("%s: cut a preview of %d rows", name, len(whole.lines))
			}
			continue
		}
		checkTOMLDoc(t, name, d)
		if !slices.Equal(d.lines[:limit], whole.lines[:limit]) {
			t.Errorf("%s: other rows than those of the whole", name)
		}
		last := d.spans[len(d.spans)-1]
		note := csvWrap(nil, csvLimitNote("TOML", last.srcFrom+1), width)
		if !slices.Equal(d.lines[limit:], note) {
			t.Errorf("%s: ends in %q, want %q", name, d.lines[limit:], note)
		}
		for row := limit; row < len(d.lines); row++ {
			if !d.isNote(row) {
				t.Errorf("%s: row %d of the note is not amber", name, row)
			}
		}
	}
}

func TestTOMLRowLimitInsideOneValue(t *testing.T) {
	t.Parallel()
	const limit = 1000
	many := make([]tomlNode, 100_000)
	for i := range many {
		many[i] = tomlOf(tomlNumber, "1")
	}
	for name, value := range map[string]tomlNode{
		"list":   tomlListOf(many...),
		"nested": tomlListOf(tomlListOf(many...), tomlListOf(many...)),
		"text":   tomlOf(tomlText, strings.Repeat("a\n", 100_000)),
		"string": tomlOf(tomlString, strings.Repeat("é", 1_000_000)),
		"key":    {kind: tomlInline, keys: []string{strings.Repeat("k", 1_000_000)}, items: many[:1]},
	} {
		d := newTOMLDrawing(5, limit, 0, 1)
		if d.statement(tomlItem{key: "k", value: value}) {
			t.Errorf("%s: went on past the limit", name)
		}
		if most := 100 * limit; d.out.Len() > most {
			t.Errorf("%s: drew %d bytes for a limit of %d rows", name, d.out.Len(), limit)
		}
		doc := d.finish()
		checkTOMLDoc(t, name, doc)
		if want := csvWrap(nil, csvLimitNote("TOML", 1), 5); !slices.Equal(doc.lines[limit:], want) {
			t.Errorf("%s: ends in %q", name, doc.lines[limit:])
		}
	}
}

// TestTOMLMeasureStops counts what measuring a value allocates, which would
// grow with the value if it were read past the end of the row.
func TestTOMLMeasureStops(t *testing.T) {
	long := tomlOf(tomlString, strings.Repeat("\u0301", 500_000))
	list := make([]tomlNode, 100_000)
	for i := range list {
		list[i] = tomlOf(tomlString, "\n")
	}
	for name, n := range map[string]tomlNode{"string": long, "list": tomlListOf(list...)} {
		if tomlLeft(n, 80) >= 0 {
			t.Errorf("%s: fits in 80 cells", name)
		}
		if allocs := testing.AllocsPerRun(5, func() { tomlLeft(n, 80) }); allocs > 80 {
			t.Errorf("%s: %v allocations to see that it does not fit", name, allocs)
		}
	}
}
