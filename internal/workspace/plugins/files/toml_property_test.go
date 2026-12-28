// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/discorgento/ouija/internal/termsafe"
)

// tomlSource is what the preview reads of src.
func tomlSource(src string) string {
	return strings.ToValidUTF8(strings.TrimPrefix(src, bom), "\ufffd")
}

// tomlItems is the statements of src.
func tomlItems(src string) []tomlItem {
	var items []tomlItem
	d := newTOMLDocument(tomlSource(src))
	for item, ok := d.next(); ok; item, ok = d.next() {
		items = append(items, item)
	}
	return items
}

// noSpaces is s without spaces, which a row that wraps may lose.
func noSpaces(s string) string { return strings.ReplaceAll(s, " ", "") }

// tomlTexts takes the texts of a value off the start of rest, in order, and
// returns what is left and the text that is not there, or nothing.
func tomlTexts(rest string, n tomlNode, inside bool) (left, missing string) {
	var want []string
	switch n.kind {
	case tomlArray, tomlInline:
		for i, item := range n.items {
			if n.kind == tomlInline {
				after, found := cutAfter(rest, cleanText(n.keys[i]))
				if !found {
					return rest, n.keys[i]
				}
				rest = after
			}
			if rest, missing = tomlTexts(rest, item, true); missing != "" {
				return rest, missing
			}
		}
		return rest, ""
	case tomlLiteral:
		want = []string{"'" + cleanText(n.text) + "'"}
	case tomlString, tomlText:
		quoted := strconv.Quote(termsafe.Clean(n.text))
		want = []string{quoted}
		// A text with line breaks is drawn line by line, but in a list or a
		// table that fits in the row it is quoted.
		if _, fits := cutAfter(rest, quoted); n.kind == tomlText && strings.Contains(n.text, "\n") && (!inside || !fits) {
			want = nil
			for _, line := range strings.Split(n.text, "\n") {
				want = append(want, cleanText(line))
			}
		}
	default:
		want = []string{n.text}
	}
	for _, text := range want {
		after, found := cutAfter(rest, text)
		if !found {
			return rest, text
		}
		rest = after
	}
	return rest, ""
}

// checkTOMLSpan checks that the rows of a statement are its texts in order,
// with nothing but punctuation between them.
func checkTOMLSpan(rows []string, item tomlItem) error {
	drawn := noSpaces(strings.Join(rows, ""))
	rest, missing := drawn, ""
	if item.kind != tomlBroken {
		after, found := cutAfter(rest, cleanText(item.key))
		if !found {
			missing = item.key
		}
		rest = after
	}
	if item.kind == tomlPair && missing == "" {
		rest, missing = tomlTexts(rest, item.value, false)
	}
	if missing != "" {
		return fmt.Errorf("line %d: %.200q is not in order in %.300q", item.line+1, missing, drawn)
	}
	if item.kind == tomlEntry {
		tail := "]]"
		if item.number > 0 {
			tail += "#" + strconv.Itoa(item.number)
		}
		if rest != tail {
			return fmt.Errorf("line %d: the entry ends in %q, want %q", item.line+1, rest, tail)
		}
		return nil
	}
	if strings.Trim(rest, `[]{},="`) != "" {
		return fmt.Errorf("line %d: %.200q is drawn and not in the file", item.line+1, rest)
	}
	return nil
}

// cutAfter is s after text, both without spaces, when only punctuation is
// before it.
func cutAfter(s, text string) (after string, found bool) {
	text = noSpaces(text)
	for {
		if rest, ok := strings.CutPrefix(s, text); ok {
			return rest, true
		}
		if s == "" || strings.IndexByte(`[]{},="`, s[0]) < 0 {
			return "", false
		}
		s = s[1:]
	}
}

// checkTOMLRows checks what is true of the rows, notes and spans of any preview.
func checkTOMLRows(d previewDoc, width int) error {
	rows := plainTOMLRows(d)
	if len(rows) != len(d.lines) {
		return fmt.Errorf("%d rows with a line break in one: %d", len(d.lines), len(rows))
	}
	for i, row := range d.lines {
		plain := rows[i]
		if !utf8.ValidString(row) {
			return fmt.Errorf("row %d is not UTF-8: %q", i, row)
		}
		if strings.ContainsFunc(plain, func(r rune) bool { return r < 0x20 || r >= 0x7f && r <= 0x9f }) {
			return fmt.Errorf("control in row %d: %q", i, row)
		}
		if width >= 20 && csvCells(plain) > width {
			return fmt.Errorf("row %d has %d cells, over %d: %q", i, csvCells(plain), width, row)
		}
		if at := strings.LastIndex(row, "\x1b"); at >= 0 && !strings.HasPrefix(row[at:], "\x1b[0m") {
			return fmt.Errorf("color left open in row %d: %q", i, row)
		}
	}
	for i, n := range d.notes {
		if n < 0 || n >= len(d.lines) || i > 0 && n <= d.notes[i-1] {
			return fmt.Errorf("notes out of order or range: %v of %d rows", d.notes, len(d.lines))
		}
	}
	if d.warn {
		if len(d.spans) > 0 || noSpaces(strings.Join(plainTOMLRows(d), "")) != noSpaces(tomlEmptyNote) {
			return fmt.Errorf("warning with rows %.300q", d.lines)
		}
		return nil
	}
	if !d.discrete {
		return fmt.Errorf("the map is not discrete")
	}
	row, line := 0, -1
	for i, s := range d.spans {
		if s.srcFrom <= line || s.srcTo < s.srcFrom || s.rowFrom != row || s.rowTo <= s.rowFrom {
			return fmt.Errorf("bad span %d: %v after line %d, row %d", i, s, line, row)
		}
		row, line = s.rowTo, s.srcTo
	}
	if row != len(d.lines) {
		return fmt.Errorf("the spans end at row %d of %d", row, len(d.lines))
	}
	return nil
}

// checkTOML checks what is true of the preview of any file.
func checkTOML(d previewDoc, src string, width int) error {
	if err := checkTOMLRows(d, width); err != nil {
		return err
	}
	items := tomlItems(src)
	if d.warn != (len(items) == 0) {
		return fmt.Errorf("%d statements but warn is %v", len(items), d.warn)
	}
	if len(items) != len(d.spans) && !d.warn {
		return fmt.Errorf("%d spans for %d statements", len(d.spans), len(items))
	}
	lines := strings.Split(tomlSource(src), "\n")
	plain := plainTOMLRows(d)
	for i, s := range d.spans {
		item := items[i]
		if s.srcFrom != item.line || s.srcTo != item.last {
			return fmt.Errorf("span %d is of line %d, the statement of %d", i, s.srcFrom, item.line)
		}
		var rows, notes []string
		for r := s.rowFrom; r < s.rowTo; r++ {
			if _, noted := slices.BinarySearch(d.notes, r); noted {
				notes = append(notes, plain[r])
			} else {
				rows = append(rows, plain[r])
			}
		}
		if noSpaces(strings.Join(notes, "")) != noSpaces(item.err) {
			return fmt.Errorf("line %d: notes %q for the error %q", item.line+1, notes, item.err)
		}
		if err := checkTOMLSpan(rows, item); err != nil {
			return err
		}
		if err := checkTOMLError(item, lines); err != nil {
			return err
		}
	}
	return nil
}

// checkTOMLError checks the shape of an error and that it points into the file,
// at the statement or after it.
func checkTOMLError(item tomlItem, lines []string) error {
	if item.err == "" {
		if item.kind == tomlBroken {
			return fmt.Errorf("line %d is broken and says nothing", item.line+1)
		}
		return nil
	}
	var line, column int
	if _, err := fmt.Sscanf(item.err, "Invalid TOML at %d:%d: ", &line, &column); err != nil {
		return fmt.Errorf("unexpected error %q", item.err)
	}
	if line <= item.line || line > len(lines) || column < 1 || column > utf8.RuneCountInString(lines[line-1])+1 {
		return fmt.Errorf("the error %q of line %d is out of the file", item.err, item.line+1)
	}
	return nil
}

// tomlMixed has every kind of statement and value, wide characters and errors.
const tomlMixed = "\ufeff# top\r\n\"a \u6f22\" . b = 'x\ty' # c\r\n" +
	"n = [1, +0x_1]\nn = [1, 0xF, 1e+3, inf, true, 10:00, 2026-12-27 10:00:00Z]\n" +
	"text = \"\"\"\\\n  one \\\n  two\"\"\"\nlines = '''\n  \U0001f600 \U0001f469\U0001f3fd\u200d\U0001f4bb \u2764\ufe0f \U0001f1e7\U0001f1f7\n\n\tend\n'''\n" +
	"[t . \"u.v\"]\nlist = [\n  { name = \"abc\", tags = [\"one\", \"two\", \"three\"], at = 2026-12-27 }, # x\n  { name = \"\u6f22\u5b57\u6f22\u5b57\u6f22\u5b57\u6f22\u5b57\", deep = [[[[\"\"\"\na\nb\"\"\"]]]] },\n]\n" +
	"[[e]]\n[[e]]\nk = { a.b = 1, a.c = \"\\e[2J\\u0007\",\n}\n[e]\nx = 1\nx = 2\n[[]]\n"

// tomlHostile is text meant to break the reader or the drawing.
func tomlHostile() map[string]string {
	return map[string]string{
		"escaped controls":     `a = "\u001b[2J\u009b2J\u202e\u0000\r"` + "\nb = \"\"\"\n\\u001b]52;c;aGk=\\u0007\n\\r\n\"\"\"\n\"\\e[31m\" = 1\n[\"\\n\\t\"]\n",
		"raw controls":         "a = \"\x1b[2J\"\n# \x07\nb\x00 = 1\nc = 1\r\r\nd = '''\x9b\rx'''\n",
		"not UTF-8":            "a = \"\xff\xfe\"\n\xc3 = 1\nb = '''\xe6\xbc\n'''\n# \xff\n",
		"marks alone":          "a = \"\u0301" + strings.Repeat("e\u0301", 300) + "\"\nb = [\"\u200d\u200d\", \"\ufe0f\"]\n",
		"long string":          "a = \"" + strings.Repeat("x", 100_000) + "\"\nb = '" + strings.Repeat("\u6f22", 30_000) + "'\n",
		"long key":             strings.Repeat("k", 50_000) + " = 1\n[" + strings.Repeat("a.", 20_000) + "b]\nc = 1\n",
		"long number":          "a = " + strings.Repeat("9", 50_000) + "\n",
		"long line of text":    "a = \"\"\"\n" + strings.Repeat("\U0001f600", 25_000) + "\n" + strings.Repeat(" ", 50_000) + "\nend\"\"\"\n",
		"long flat list":       "a = [" + strings.Repeat("1,", 8_000) + "]\nb = 1\n",
		"long dotted inline":   "a = {" + strings.Repeat("a.", 20_000) + "b = 1}\n",
		"deep lists":           "a = " + strings.Repeat("[", 32) + "1, \"" + strings.Repeat("x", 60) + "\"" + strings.Repeat("]", 32) + "\n",
		"deep tables":          "a = " + strings.Repeat("{ k = ", 32) + "\"" + strings.Repeat("x", 60) + "\"" + strings.Repeat(" }", 32) + "\n",
		"too deep":             "a = " + strings.Repeat("[", 50_000) + "\nb = " + strings.Repeat("{a=", 50_000) + "\nc = 1\n",
		"open inline tables":   strings.Repeat("a={b={\n", 8_000),
		"open lists":           strings.Repeat("a=[\n", 15_000),
		"open texts":           strings.Repeat("a=\"\"\"\nb='''\n", 1_000),
		"open strings":         strings.Repeat("a=\"\nb='\n", 8_000),
		"errors":               strings.Repeat("=\n", 8_000) + "ok = 1\n" + strings.Repeat("x\nk = 1\n", 1_000),
		"quotes in a row":      "a = " + strings.Repeat("\"", 60_000) + "\nb = " + strings.Repeat("'", 60_001) + "\n",
		"backslashes in a row": "a = \"\"\"" + strings.Repeat("\\\n", 30_000) + "\"\"\"\nb = \"" + strings.Repeat("\\", 60_000) + "\"\n",
		"blank lines":          strings.Repeat("\n", 60_000) + "a = 1\n" + strings.Repeat("#\n", 30_000),
	}
}

// tomlSeeds are the texts the fuzz starts from.
func tomlSeeds() []string {
	seeds := []string{
		tomlMixed, "", "\n", "\r", "\ufeff", "\ufeff\ufeffa = 1", "a", "=", "[", "[[", "]", "\"", "'", "a=", "a=[", "a={", "a=\"", "a=\"\"\"", "a='''", "a=\"\\",
		"a=\"\"\"\\", "a.=1", "a={b", "a={b=", "a={b=1", "a={b=1,", "a=[1", "a=[1,", "a=[#", "[a", "[[a]", "[a]]", "a=2026-12-27 ", "a=2026-12-27 1", "a=1 #",
		"a = 1\na.b = 2\n[a]\n[a.c]\n[[a]]\n[[b]]\n[b]\n[b.c]\n[[b.c]]\nc = 1\nc = {}\nc.d = 1\n",
	}
	for _, s := range tomlHostile() {
		if len(s) > 2<<10 {
			s = strings.ToValidUTF8(s[:2<<10], "")
		}
		seeds = append(seeds, s)
	}
	return seeds
}

func TestTOMLKeepsText(t *testing.T) {
	t.Parallel()
	texts := tomlHostile()
	for i, s := range tomlSeeds() {
		texts["seed "+strconv.Itoa(i)] = s
	}
	for name, src := range texts {
		for _, width := range []int{20, 52, 157} {
			if err := checkTOML(renderTOML(src, width), src, width); err != nil {
				t.Errorf("%s at %d: %v", name, width, err)
			}
		}
		if len(src) > 8<<10 {
			continue // a row for each character would take most of the time of the test
		}
		if err := checkTOMLRows(renderTOML(src, 1), 1); err != nil {
			t.Errorf("%s at 1: %v", name, err)
		}
	}
}

// The preview stops at its limit wherever it is, also inside a value, and says
// from which line to read on.
func TestTOMLStopsAtTheLimit(t *testing.T) {
	t.Parallel()
	const src = "a = 1\n[t]\nlist = [\n  \"one one one one\",\n  { b = \"two two two\", c = [\"three three\", \"four four\"] },\n]\ntext = \"\"\"\nx\n\ny\nz\"\"\"\nbad = \na = 1\nlast = 2\n"
	const width = 24
	full := plainTOMLRows(drawTOML(src, width, maxTOMLRows))
	whole := drawTOML(src, width, len(full))
	if got := plainTOMLRows(whole); !slices.Equal(got, full) {
		t.Errorf("a file that fits exactly is cut: %q", got)
	}
	for limit := 1; limit < len(full); limit++ {
		d := drawTOML(src, width, limit)
		if err := checkTOMLRows(d, width); err != nil {
			t.Fatalf("limit %d: %v", limit, err)
		}
		rows := plainTOMLRows(d)
		kept := len(rows)
		for kept > 0 && slices.Contains(d.notes, kept-1) && !strings.HasPrefix(rows[kept-1], "Invalid") {
			if kept--; strings.HasPrefix(rows[kept], "TOML preview") {
				break
			}
		}
		if kept > limit || !slices.Equal(rows[:kept], full[:min(kept, len(full))]) {
			t.Errorf("limit %d: rows %q are not the first of %q", limit, rows[:kept], full)
		}
		note := noSpaces(strings.Join(rows[kept:], ""))
		line := 0
		if _, err := fmt.Sscanf(strings.Join(rows[kept:], " "), strings.ReplaceAll(csvLimitNote("TOML", 0), "0", "%d"), &line); err != nil {
			t.Errorf("limit %d: no note in %q: %v", limit, rows, err)
			continue
		}
		if note != noSpaces(csvLimitNote("TOML", line)) {
			t.Errorf("limit %d: unexpected note %q", limit, note)
		}
		// Of the statement cut, or of the next one when the last is whole.
		next := kept
		if full[next] == "" { // the blank row over a header, or one in a text
			next++
		}
		first := int(whole.lineOf(float64(next))) + 1
		if line != first {
			t.Errorf("limit %d: %d rows kept and read on from line %d, want %d", limit, kept, line, first)
		}
	}
}

func FuzzRenderTOML(f *testing.F) {
	for _, seed := range tomlSeeds() {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, src string) {
		if len(src) > 1<<16 {
			return
		}
		for _, width := range []int{1, 7, 20, 52, 120} {
			start := time.Now()
			d := renderTOML(src, width)
			if took := time.Since(start); took > 2*time.Second {
				t.Fatalf("took %v", took)
			}
			if err := checkTOML(d, src, width); err != nil {
				t.Fatalf("at %d: %v", width, err)
			}
		}
		cut := drawTOML(src, 20, 3)
		if err := checkTOMLRows(cut, 20); err != nil {
			t.Fatalf("cut: %v", err)
		}
	})
}
