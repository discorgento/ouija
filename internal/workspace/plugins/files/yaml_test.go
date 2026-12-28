// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/discorgento/ouija/internal/theme"
)

func yamlRows(src string, width int) string {
	return strings.Join(strip(renderYAML(src, width).lines), "\n")
}

func TestRenderYAML(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, src, want string }{
		{"map with list", "a: 1\nb:\n  - x\n  - y: 2\n", "a: 1\nb:\n  - x\n  - y: 2"},
		{"list of lists", "- - a\n  - b\n- c\n", "- - a\n  - b\n- c"},
		{"compact list under a key", "key:\n- a\n- b\nother: 1\n", "key:\n  - a\n  - b\nother: 1"},
		{"empty collections", "a: {}\nb: []\n", "a: {}\nb: []"},
		{"flow", "c: {x: [1, 2], y: {z: ~}}\n", "c: {x: [1, 2], y: {z: ~}}"},
		{"quoted key with colon", "\"a: b\": 1\n'it''s': 'x # y' # real\nk: v # c\n", "\"a: b\": 1\n'it''s': 'x # y'\nk: v"},
		{"blocks", "a: |-\n  one\n  # not a comment\n\n   more\nb: |+\n  keep\n\n\nc: >2\n    folded\n  x\nd: 1\n",
			"a: |-\n  one\n  # not a comment\n\n   more\nb: |+\n  keep\n\n\nc: >2\n    folded\n  x\nd: 1"},
		{"block clip drops trailing blanks", "a: |\n  one\n\n\nb: 1\n", "a: |\n  one\nb: 1"},
		{"crlf", "a: 1\r\nb:\r\n  - x\r\n", "a: 1\nb:\n  - x"},
		{"bom", "\ufeffa: 1\n", "a: 1"},
		{"comment only", "# c\n", "No YAML content."},
		{"empty", "", "No YAML content."},
		{"only a marker", "---\n", "null"},
		{"two documents", "---\na: 1\n---\nb: 2\n", "── document 1 ──\na: 1\n── document 2 ──\nb: 2"},
		{"end marker", "---\na: 1\n...\n---\nb: 2\n...\n", "── document 1 ──\na: 1\n── document 2 ──\nb: 2"},
		{"empty document between", "---\n---\na: 1\n", "── document 1 ──\nnull\n── document 2 ──\na: 1"},
		{"root block scalar", "--- |\n  lit\n  eral\n", "|\n  lit\n  eral"},
		{"root scalar", "--- text\n", "text"},
		{"inconsistent indent", "a: 1\n b: 2\n", "Invalid YAML at 2:2: inconsistent indentation"},
		{"dedent to nowhere", "a:\n  b: 1\n c: 2\n", "Invalid YAML at 3:2: inconsistent indentation"},
		{"duplicate key", "a: 1\na: 2\n", "Invalid YAML at 2:1: duplicate key"},
		{"duplicate key by quoting", "a: 1\n\"a\": 2\n", "Invalid YAML at 2:1: duplicate key"},
		{"tab in indentation", "a:\n\tb: 1\n", "Invalid YAML at 2:1: tab in indentation"},
		{"missing colon", "a: 1\nb\n", "Invalid YAML at 2:2: missing \":\""},
		{"value with colon", "a: b: c\n", "Invalid YAML at 1:5: unexpected colon"},
		{"unclosed quote", "a: \"unclosed\n", "Invalid YAML at 1:4: unclosed quote"},
		{"unclosed mapping key", "a: 1\n'unclosed", "Invalid YAML at 2:1: unclosed quote"},
		{"unclosed flow quote", "a: ['unclosed", "Invalid YAML at 1:5: unclosed quote"},
		{"text after quote", "a: 'x'y\n", "Invalid YAML at 1:7: unexpected trailing text"},
		{"bad escape", "a: \"\\q\"\n", "Invalid YAML at 1:5: invalid escape"},
		{"bad block header", "a: |x\n  t\n", "Invalid YAML at 1:4: invalid block header"},
		{"unclosed flow", "a: [\n", "Invalid YAML at 1:4: unclosed flow collection"},
		{"mapping under a scalar", "- a\n  b: 1\n", "Invalid YAML at 2:3: inconsistent indentation"},
		{"first document broken", "---\na: [\n---\nb: 2\n", "── document 1 ──\nInvalid YAML at 2:4: unclosed flow collection\n── document 2 ──\nb: 2"},
		{"escapes stay visible", `x: "a\tb\n\x41\u00e9\U0001F600\/"`, `x: "a\tb\nAé😀/"`},
		{"escape controls", `x: "\u001b[2J\u0007"`, `x: "[2J"`},
		{"plain with controls", "x: a\x1b[2Jb\x07\n", "x: a[2Jb"},
		{"empty key", "a: 1\n: x\n: y\nb: 2\n", "a: 1\n! empty key not supported (line 2)\n! empty key not supported (line 3)\nb: 2"},
		{"duplicate key in flow", "a: {k: 1, \"k\": 2}\n", "Invalid YAML at 1:11: duplicate key"},
		{"same key in two flow maps", "a: [{k: 1}, {k: 2}]\n", "a: [{k: 1}, {k: 2}]"},
		{"apostrophe in multi-line flow", "a: [don't,\n  stop]\nb: 1\n", "a:\n  ! multi-line flow not supported (line 1)\nb: 1"},
		{"anchor in multi-line flow", "a: [&x 1,\n  2]\nb: 1\n", "a:\n  ! anchor not supported (line 1)\nb: 1"},
		{"column after a wide marker", "---   \"abc\n", "Invalid YAML at 1:7: unclosed quote"},
		{"wide", "k: \"界🙂\"\n", "k: \"界🙂\""},
		{"size", strings.Repeat(" ", maxRead) + "a: 1", yamlSizeNote},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d := renderYAML(tc.src, 80)
			if got := strings.Join(strip(d.lines), "\n"); got != tc.want {
				t.Errorf("unexpected preview %q", got)
			}
			all := strings.Join(d.lines, "")
			if strings.ContainsAny(all, "\a\n\t\r") || strings.Contains(all, "\x1b[2J") {
				t.Fatal("control in preview")
			}
		})
	}
}

// Quoted text goes on for as many lines as it takes to close, folded as YAML does.
func TestYAMLQuotedOverLines(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, src, want string }{
		{"a break is a space", "a: \"one\n  two\"\nb: 1\n", `a: "one two"` + "\nb: 1"},
		{"single quotes", "a: 'it''s\n  two'\nb: 1\n", "a: 'it''s two'\nb: 1"},
		{"blank lines are breaks", "a: \"one\n\n  \n  two\"\n", `a: "one\n\ntwo"`},
		{"breaks show in single quotes too", "a: 'say \"it''s\"\n\n  two'\n", `a: "say \"it's\"\ntwo"`},
		{"spaces at the ends are left out", "a: \"one \t\n     two\"\n", `a: "one two"`},
		{"escaped spaces stay", "a: \"one\\t \n  \\ two\"\n", `a: "one\t  two"`},
		{"a backslash joins", "a: \"one \\\n  two\\\n  three\"\n", `a: "one twothree"`},
		{"a backslash before blank lines", "a: \"one\\\n\n  two\"\n", `a: "one\ntwo"`},
		{"opens and closes alone", "a: \"\n  one\n  \"\nb: 1\n", `a: " one "` + "\nb: 1"},
		{"closes at the margin", "a:\n  b: \"\n    one\n  \" # note\n  c: 1\n", "a:\n  b: \" one \"\n  c: 1"},
		{"closes at the margin before a comment", "a: \"x\n\"#c\nb: 1\n", "a: \"x \"\nb: 1"},
		{"a quoted key does not close it", "a: \"one\n\"b\": 1\n", "Invalid YAML at 1:4: unclosed quote"},
		{"what looks like YAML is text", "a: \"one\n  # two\n  b: 3\n  - x\" # note\nc: 1\n", `a: "one # two b: 3 - x"` + "\nc: 1"},
		{"items", "- \"one\n  two\"\n- 'three\n  four'\n", `- "one two"` + "\n- 'three four'"},
		{"alone in the file", "\"one\ntwo\"\n", `"one two"`},
		{"windows breaks", "a: \"one\r\n\r\n  two\"\r\nb: 1\r\n", `a: "one\ntwo"` + "\nb: 1"},
		{"tab after the indentation", "a: \"one\n \ttwo\"\n", `a: "one two"`},
		{"controls", "a: \"\\u001b[2J\n  \\u0007x\"\n", `a: "[2J x"`},
		{"never closed", "a: 1\nb: \"one\n  two\n", "Invalid YAML at 2:4: unclosed quote"},
		{"ends with its owner", "a: \"one\n  two\nb: 1\nc: \"x\"\n", "Invalid YAML at 1:4: unclosed quote"},
		{"escape further down", "a: \"one\n  tw\\q\"\n", "Invalid YAML at 2:5: invalid escape"},
		{"text after it", "a: \"one\n  two\" x\n", "Invalid YAML at 2:8: unexpected trailing text"},
		{"a key takes one line", "a: 1\n\"b\n  c\": 2\n", "Invalid YAML at 2:1: unclosed quote"},
		{"the next document", "a: \"one\n---\nb: 2\n", "── document 1 ──\nInvalid YAML at 1:4: unclosed quote\n── document 2 ──\nb: 2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := yamlRows(tc.src, 80); got != tc.want {
				t.Errorf("unexpected preview %q, want %q", got, tc.want)
			}
		})
	}
	// Its lines go to the row it is on, and the lines after it to theirs.
	d := renderYAML("a: \"one\n  two\n  three\"\nb: 1\n", 80)
	for line, row := range []int{0, 0, 0, 1} {
		if got := int(d.rowOf(float64(line))); got != row {
			t.Errorf("line %d is at row %d, want %d", line+1, got, row)
		}
	}
}

func TestYAMLUnsupportedNotes(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, src string
		rows      []string
		notes     []int
	}{
		{"anchor and alias", "base: &b {x: 1}\nuse: *b\n",
			[]string{"base: {x: 1}", "  ! anchor not supported (line 1)", "use:", "  ! alias not supported (line 2)"}, []int{1, 3}},
		{"merge key and tag", "base:\n  t: 1\nprod:\n  <<: *base\n  host: !!str prod\n",
			[]string{"base:", "  t: 1", "prod:", "  ! merge key not supported (line 4)", "  host:", "    ! tag not supported (line 5)"}, []int{3, 5}},
		{"tag keeps the block under it", "a: !!map\n  b: 1\n",
			[]string{"a:", "  ! tag not supported (line 1)", "  b: 1"}, []int{1}},
		{"complex key", "? a\n: b\nz: 1\n", []string{"! complex key not supported (line 1)", "z: 1"}, []int{0}},
		{"directive", "%YAML 1.2\n---\na: 1\n", []string{"! directive not supported (line 1)", "a: 1"}, []int{0}},
		{"flow over lines", "a: [1,\n  2]\nb: 1\n", []string{"a:", "  ! multi-line flow not supported (line 1)", "b: 1"}, []int{1}},
		{"plain over lines", "b: foo\n  bar\nc: 1\n", []string{"b: foo", "  ! multi-line plain scalar not supported (line 2)", "c: 1"}, []int{1}},
		{"deep flow", "a: [[[1]]]\nb: 2\n", []string{"a:", "  ! flow nested deeper than 2 levels not supported (line 1)", "b: 2"}, []int{1}},
		{"sequence items", "- &x [1]\n- !!str 5\n- *x\n",
			[]string{"- [1]", "  ! anchor not supported (line 1)", "-", "  ! tag not supported (line 2)", "-", "  ! alias not supported (line 3)"}, []int{1, 3, 5}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d := renderYAML(tc.src, 80)
			if d.warn {
				t.Fatalf("unsupported syntax made the whole preview a warning: %q", d.lines)
			}
			if got := strip(d.lines); strings.Join(got, "\n") != strings.Join(tc.rows, "\n") {
				t.Errorf("unexpected rows %q", got)
			}
			if len(d.notes) != len(tc.notes) {
				t.Fatalf("notes %v, want %v", d.notes, tc.notes)
			}
			for i, row := range tc.notes {
				if d.notes[i] != row || !d.isNote(row) {
					t.Errorf("notes %v, want %v", d.notes, tc.notes)
				}
			}
			if d.isNote(0) != (len(tc.notes) > 0 && tc.notes[0] == 0) {
				t.Error("a row that is no note is taken for one")
			}
		})
	}
}

func TestYAMLNeverExpandsAliases(t *testing.T) {
	t.Parallel()
	got := yamlRows("base: &b\n  secret: hunter2\nuse: *b\nmerged:\n  <<: *b\n", 80)
	if strings.Count(got, "hunter2") != 1 {
		t.Fatalf("alias or merge key expanded: %q", got)
	}
}

func TestYAMLInvalidDocumentIsAWarning(t *testing.T) {
	t.Parallel()
	for src, want := range map[string]bool{"a: 1\na: 2\n": true, "---\na: 1\na: 2\n---\nb: 1\n": false, "k: \"Invalid YAML at 1:1\"": false} {
		if d := renderYAML(src, 80); d.warn != want {
			t.Errorf("%q: warn %v, want %v", src, d.warn, want)
		}
	}
}

func TestClassifyYAML(t *testing.T) {
	t.Parallel()
	for want, all := range map[yamlClass][]string{
		yamlNumber: {"0", "-12", "+7", "3.14", ".5", "5.", "1e3", "-2.5E-3", "0o14", "0xFF", ".inf", "-.inf", ".NaN"},
		yamlBool:   {"true", "True", "TRUE", "false", "False", "FALSE"},
		yamlNull:   {"", "~", "null", "Null", "NULL"},
		yamlString: {"yes", "no", "on", "off", "1_000", "2026-12-18", "0b11", "0o8", "1.2.3", "tRuE", "nil", "-", "."},
	} {
		for _, s := range all {
			if got := classify(s); got != want {
				t.Errorf("classify(%q) = %d, want %d", s, got, want)
			}
		}
	}
}

func TestYAMLColors(t *testing.T) {
	t.Parallel()
	d := renderYAML("n: 1\nb: true\nz: ~\ns: text\nq: \"1\"\nk: [2, no]\n", 80)
	r := yamlRender{key: sgrColor(theme.Lavender), str: sgrColor(theme.Green), number: sgrColor(theme.Amber), boolean: sgrColor(theme.Pink), null: sgrColor(theme.Gray)}
	for i, want := range []string{r.number + "1", r.boolean + "true", r.null + "~", r.str + "text", r.str + `"1"`, r.number + "2"} {
		if !strings.Contains(d.lines[i], want) {
			t.Errorf("row %d %q lacks %q", i, d.lines[i], want)
		}
	}
	if !strings.Contains(d.lines[5], r.str+"no") {
		t.Errorf("no is text: %q", d.lines[5])
	}
}

func TestYAMLWrap(t *testing.T) {
	t.Parallel()
	for _, s := range []string{strings.Repeat("x", 100000), strings.Repeat("界🙂", 50)} {
		rows := strip(renderYAML("- "+s+"\n", 9).lines)
		if strings.ReplaceAll(strings.Join(rows, ""), " ", "") != "-"+s {
			t.Fatal("text lost on wrap")
		}
		for _, row := range rows {
			cells := 0
			for _, r := range row {
				cells++
				if r == '界' || r == '🙂' {
					cells++
				}
			}
			if cells > 9 {
				t.Fatal("row too wide")
			}
		}
	}
}

func TestYAMLHugeString(t *testing.T) {
	t.Parallel()
	d := renderYAML("k: "+strings.Repeat("x", 200000)+"\n", 40)
	if len(d.spans) != 1 || len(d.lines) < 5000 || d.spans[0].rowTo != len(d.lines) {
		t.Fatalf("one line of the file should be one span over all its rows: %d spans, %d rows", len(d.spans), len(d.lines))
	}
}

func TestYAMLAtLimits(t *testing.T) {
	t.Parallel()
	nest := func(depth int) string {
		var b strings.Builder
		for i := range depth {
			b.WriteString(strings.Repeat("  ", i) + "k:\n")
		}
		return b.String() + strings.Repeat("  ", depth) + "v: 1\n"
	}
	if d := renderYAML(nest(63), 200); d.warn || len(d.spans) != 64 {
		t.Fatalf("64 levels refused: warn %v, spans %d", d.warn, len(d.spans))
	}
	if d := renderYAML(nest(64), 200); !d.warn || len(d.lines) != 1 || d.lines[0] != "YAML preview limited to 64 levels." {
		t.Fatalf("65 levels read: %q", d.lines)
	}
	if d := renderYAML(strings.Repeat("- ", 64)+"x\n", 200); d.warn {
		t.Fatal("64 nested sequences refused")
	}
	if d := renderYAML(strings.Repeat("- ", 65)+"x\n", 200); !d.warn {
		t.Fatal("65 nested sequences read")
	}
	if d := renderYAML("a: 1\n"+strings.Repeat(" ", maxRead-6), 80); d.warn {
		t.Fatal("a file at the size limit refused")
	}
	if d := renderYAML(strings.Repeat("!\n", 100000), 80); !d.warn {
		t.Fatal("properties on lines of their own are not bounded")
	}
}

// Each collection that never closes used to read the rest of the file again,
// which at this size took minutes.
func TestYAMLUnclosedFlowOnEveryLine(t *testing.T) {
	t.Parallel()
	for _, line := range []string{"- [*x\n", "- [[[\n", "- [*x, \"b\n- [*x, 'b\n"} {
		src := strings.Repeat(line, maxRead/len(line))
		start := time.Now()
		d := renderYAML(src, 80)
		if d.warn || len(d.spans) != strings.Count(src, "\n") || time.Since(start) > 30*time.Second {
			t.Errorf("%q: warn %v, %d spans, took %v", line, d.warn, len(d.spans), time.Since(start))
		}
	}
}

// What a scan leaves for the next ones must not change what they find.
func TestYAMLFlowEndRemembers(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, src, want string }{
		{"closes on its line", "a: [*x\nb: [*x]\nc: 1\n", "b:\n  ! alias not supported (line 2)\nc: 1"},
		{"closes below", "a: [*x, [[\nb: [*x\n  ]\nc: 1\n", "b:\n  ! alias not supported (line 2)\nc: 1"},
		{"bracket in a comment", "a: [*x\n  y # ]\n  ]\nb: 1\n", "b: 1"},
		{"escaped quote", "a: [*x\n  \"\\\"]\"\n  ]\nb: 1\n", "b: 1"},
		{"the first was in a quote", "a: [*x, \"\nb: [*x\n  ]\nc: \"1\"\n", "b:\n  ! alias not supported (line 2)\nc: \"1\""},
	} {
		if got, want := yamlRows(tc.src, 80), "a:\n  ! alias not supported (line 1)\n"+tc.want; got != want {
			t.Errorf("%s: %q, want %q", tc.name, got, want)
		}
	}
	random := rand.New(rand.NewPCG(1, 2))
	parts := []string{"[", "{", "]", "}", "'", `"`, `\`, "#", " ", ",", "a", "\n", "\n", "- [", "]\n"}
	for range 5000 {
		var src strings.Builder
		for range 5 + random.IntN(80) {
			src.WriteString(parts[random.IntN(len(parts))])
		}
		var lines []yamlLine
		for n, raw := range strings.Split(src.String(), "\n") {
			lines = append(lines, newYAMLLine(raw, n))
		}
		used := yamlParser{lines: lines}
		for i, l := range lines {
			off := strings.IndexAny(l.raw, "[{")
			if off < 0 {
				continue
			}
			used.i = i
			fresh := yamlParser{lines: lines, i: i}
			if got, want := used.flowEnd(off), fresh.flowEnd(off); got != want {
				t.Fatalf("%q from line %d: %d, want %d", src.String(), i, got, want)
			}
		}
	}
}

func TestYAMLManyLines(t *testing.T) {
	t.Parallel()
	var src strings.Builder
	for i := range 10000 {
		fmt.Fprintf(&src, "key%d: [1, 2]\n", i)
	}
	start := time.Now()
	d := renderYAML(src.String(), 120)
	if d.warn || len(d.lines) != 10000 || len(d.spans) != 10000 || time.Since(start) > 5*time.Second {
		t.Fatalf("warn %v, rows %d, took %v", d.warn, len(d.lines), time.Since(start))
	}
}

func TestYAMLDuplicateKeysAcrossMaps(t *testing.T) {
	t.Parallel()
	if d := renderYAML("a:\n  x: 1\nb:\n  x: 2\n- \n", 80); !d.warn {
		t.Fatal("a stray dash passed")
	}
	if d := renderYAML("a:\n  x: 1\nb:\n  x: 2\n", 80); d.warn {
		t.Fatal("the same key in two maps refused")
	}
	if d := renderYAML("- a: 1\n- a: 2\n", 80); d.warn {
		t.Fatal("the same key in two items refused")
	}
}

func TestYAMLMixedIndentation(t *testing.T) {
	t.Parallel()
	for _, src := range []string{"a:\n  b: 1\n    c: 2\n", "a:\n    b: 1\n  c: 2\n"} {
		if d := renderYAML(src, 80); !d.warn || !strings.HasPrefix(d.lines[0], "Invalid YAML at ") {
			t.Errorf("%q: %q", src, d.lines)
		}
	}
	if d := renderYAML("a:\n  b: 1\n  c:\n      d: 2\n      e: 3\n  f: 4\n", 80); d.warn {
		t.Fatal("wider steps are valid")
	}
}

func TestYAMLSamplesOfTheSubset(t *testing.T) {
	t.Parallel()
	got := yamlRows("# store\nname: online-store\nshipping:\n  carriers: [ups, dhl]\ncoupons:\n- code: WELCOME10\n  off: 0.1\n- code: \"VIP\"\n  note: 'it''s for members'\n", 80)
	want := "name: online-store\nshipping:\n  carriers: [ups, dhl]\ncoupons:\n  - code: WELCOME10\n    off: 0.1\n  - code: \"VIP\"\n    note: 'it''s for members'"
	if got != want {
		t.Fatalf("unexpected preview %q", got)
	}
}

func FuzzParseYAML(f *testing.F) {
	for _, seed := range []string{
		"a: 1\nb:\n  - x\n  - y: 2\n", "---\na: 1\n---\nb: 2\n", "base: &b {x: 1}\nuse: *b\n", "a: [\n---\nb: 2\n", "a:\n\tb: 1\n",
		"x: \"\\u001b[2J\"", "a: |+\n  t\n\n", "- - - x", "? a\n: b\n", "a: [[[1]]]", "k: 'it''s'", "%YAML 1.2\n---\n!\n!\n", "a: >2\n    x\n", "--- |\n  x\n...\n", "\xdf", "&0\n0", "!\n!\n!",
		"a: \"b\n\n  c\\\n  d\"\ne: 'f\n  g'\n", "a: \"b\n\" # c\n",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, src string) {
		if len(src) > 1<<16 {
			return
		}
		for _, width := range []int{1, 7, 80} {
			start := time.Now()
			d := renderYAML(src, width)
			if time.Since(start) > 2*time.Second {
				t.Fatalf("took %v", time.Since(start))
			}
			if strings.ContainsAny(strings.Join(d.lines, ""), "\a\n\t\r") {
				t.Fatal("control in preview")
			}
			for _, s := range d.spans {
				if s.rowFrom > s.rowTo || s.rowTo > len(d.lines) || s.srcFrom != s.srcTo {
					t.Fatalf("bad span %v", s)
				}
			}
			for i := 1; i < len(d.spans); i++ {
				if d.spans[i].srcFrom <= d.spans[i-1].srcFrom || d.spans[i].rowFrom < d.spans[i-1].rowTo {
					t.Fatalf("spans out of order: %v", d.spans)
				}
			}
		}
	})
}
