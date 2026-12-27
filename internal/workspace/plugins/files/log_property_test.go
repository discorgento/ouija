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
	"github.com/discorgento/ouija/internal/theme"
)

// uncolored is s without anything that could be the rest of a color: "[", then
// digits and semicolons, then "m", also when taking one away makes another.
func uncolored(s string) string {
	out := make([]byte, 0, len(s))
	for i := range len(s) {
		out = append(out, s[i])
		if s[i] != 'm' {
			continue
		}
		at := len(out) - 2
		for at >= 0 && (out[at] >= '0' && out[at] <= '9' || out[at] == ';') {
			at--
		}
		if at >= 0 && out[at] == '[' {
			out = out[:at]
		}
	}
	return string(out)
}

// logSource is the lines of src that the preview numbers, as text.
func logSource(src string) []string {
	src = strings.ToValidUTF8(strings.TrimPrefix(src, bom), "\ufffd")
	lines := strings.Split(src, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSuffix(line, "\r")
	}
	return lines
}

// checkLog checks what is true of the preview of any log and returns the first
// thing that is not.
func checkLog(d previewDoc, src string, width int, cut bool) error {
	lines := logSource(src)
	blank := !slices.ContainsFunc(lines, func(l string) bool { return strings.Trim(logText(l), " ") != "" })
	if blank != d.warn {
		return fmt.Errorf("only blanks is %v but warn is %v", blank, d.warn)
	}
	for i, row := range d.lines {
		plain := csvColors.ReplaceAllString(row, "")
		if !utf8.ValidString(row) {
			return fmt.Errorf("row %d is not UTF-8: %q", i, row)
		}
		if strings.ContainsFunc(plain, func(r rune) bool { return r < 0x20 || r >= 0x7f && r <= 0x9f }) {
			return fmt.Errorf("control in row %d: %q", i, row)
		}
		if width >= 20 && csvCells(plain) > width {
			return fmt.Errorf("row %d has %d cells, over %d: %q", i, csvCells(plain), width, row)
		}
		// A color left open would paint the margin of the next row.
		if codes := csvColors.FindAllString(row, -1); len(codes) > 0 && codes[len(codes)-1] != "\x1b[0m" && codes[len(codes)-1] != "\x1b[m" {
			return fmt.Errorf("color left open in row %d: %q", i, row)
		}
	}
	for i, n := range d.notes {
		if n < 0 || n >= len(d.lines) || i > 0 && n <= d.notes[i-1] {
			return fmt.Errorf("notes out of order or range: %v of %d rows", d.notes, len(d.lines))
		}
	}
	if blank {
		return nil
	}
	if !d.discrete {
		return fmt.Errorf("the map is not discrete")
	}
	limited := len(d.lines) >= maxLogRows
	if len(d.spans) != len(lines) && !limited {
		return fmt.Errorf("%d spans for %d lines", len(d.spans), len(lines))
	}
	gutter := len(strconv.Itoa(len(lines))) + len("#  ")
	end := 0
	for i, s := range d.spans {
		if s.srcFrom != i || s.srcTo != i || s.rowFrom != end || s.rowTo <= s.rowFrom || s.rowTo > len(d.lines) {
			return fmt.Errorf("bad span %d: %v after row %d of %d", i, s, end, len(d.lines))
		}
		end = s.rowTo
		var rows []string
		for r := s.rowFrom; r < s.rowTo; r++ {
			if !slices.Contains(d.notes, r) {
				rows = append(rows, csvColors.ReplaceAllString(d.lines[r], ""))
			}
		}
		if limited && i == len(d.spans)-1 {
			break // the line where the preview stops may be there in part
		}
		if err := checkLogLine(rows, logText(lines[i]), i+1, gutter); err != nil {
			return err
		}
	}
	if cut != (len(d.notes) > 0 && d.notes[0] == 0) {
		return fmt.Errorf("cut is %v, notes are %v", cut, d.notes)
	}
	return nil
}

// checkLogLine checks that the rows of line n, without margin, bar and the
// spaces where they wrap, are its text.
func checkLogLine(rows []string, want string, n, gutter int) error {
	if len(rows) == 0 {
		return fmt.Errorf("line %d has no row", n)
	}
	number := fmt.Sprintf("%*s  ", gutter-2, "#"+strconv.Itoa(n))
	bar := true
	for i, row := range rows {
		margin := strings.Repeat(" ", gutter)
		if i == 0 {
			margin = number
		}
		if len(row) < gutter {
			row += strings.Repeat(" ", gutter-len(row))
		}
		if !strings.HasPrefix(row, margin) {
			return fmt.Errorf("line %d, row %d: margin of %q is not %q", n, i, row, margin)
		}
		rows[i] = row[gutter:]
		bar = bar && (strings.HasPrefix(rows[i], "│ ") || rows[i] == "│")
	}
	if joinsTo(rows, want) {
		return nil
	}
	if bar {
		for i, row := range rows {
			rows[i] = strings.TrimPrefix(row, "│")
		}
		if joinsTo(rows, want) {
			return nil
		}
	}
	return fmt.Errorf("line %d: rows %.300q are not %.300q", n, rows, want)
}

// joinsTo reports whether rows are want in pieces, without the spaces between.
func joinsTo(rows []string, want string) bool {
	for _, row := range rows {
		rest, ok := strings.CutPrefix(strings.TrimLeft(want, " "), strings.Trim(row, " "))
		if !ok {
			return false
		}
		want = rest
	}
	return strings.Trim(want, " ") == ""
}

// checkLogLineRead checks what logText and readLogLine say of a line of the
// file. Only colors may be lost: which of them are left, as "[m", is up to
// logText, so both sides are compared without any.
func checkLogLineRead(line string) error {
	text := logText(line)
	want := strings.ReplaceAll(termsafe.Clean(line), "\t", "    ")
	if uncolored(text) != uncolored(want) {
		return fmt.Errorf("logText(%.200q) = %.200q", line, text)
	}
	l := readLogLine(text)
	switch {
	case l.stamp < 0 || l.stamp > len(text):
		return fmt.Errorf("time of %.200q ends at %d", text, l.stamp)
	case l.rank < logNone || l.rank > logFatal:
		return fmt.Errorf("rank of %.200q is %d", text, l.rank)
	case l.rank == logNone && (l.from != 0 || l.to != 0):
		return fmt.Errorf("%.200q has no level but %d:%d", text, l.from, l.to)
	case l.rank != logNone && (l.from < 0 || l.to <= l.from || l.to > len(text) || utf8.RuneCountInString(text[:l.from]) >= 80):
		return fmt.Errorf("level of %.200q is at %d:%d", text, l.from, l.to)
	case l.marked && (l.stamp != 0 || l.rank != logNone || l.trace):
		return fmt.Errorf("%.200q goes on from another line but is read as %+v", text, l)
	case strings.Trim(text, " ") == "" && l != logLine{}:
		return fmt.Errorf("blank %q is read as %+v", text, l)
	case strings.HasPrefix(text, " ") && strings.Trim(text, " ") != "" && !l.marked:
		return fmt.Errorf("indented %.200q is not marked", text)
	}
	return nil
}

// logMixed has the formats in one file, with groups, blank lines, tabs, wide
// characters and text that a terminal would act on.
const logMixed = "\ufeff2026-12-27T10:00:00Z INFO started\r\n" +
	"time=2026-12-27T10:00:01Z level=WARN msg=\"slow query\" took=2310ms\n" +
	"[2026-12-27T10:00:02.120-03:00] main.CRITICAL: disk full on /var {\"free\":0} []\n" +
	"#0 /app/src/Store.php(12): write()\n#1 {main}\n\n" +
	"2026-12-27 10:00:03,001 ERROR request failed\n" +
	"java.lang.IllegalStateException: no gateway\n\tat com.shop.Pay.run(Pay.java:88)\nCaused by: java.io.IOException\n\t... 12 more\n" +
	"Traceback (most recent call last):\n  File \"a.py\", line 3, in <module>\n    main()\nValueError: 漢字 is not a number\n\n" +
	"Dec 27 10:00:04 host app[12]: connection reset\n" +
	"\x1b[1;31mERROR\x1b[0m in color 😀 👩🏽‍💻 🇧🇷\n" +
	"2026-12-27T10:00:05Z INFO about to fail\npanic: runtime error\n\ngoroutine 1 [running]:\nmain.main()\n\t/app/main.go:12 +0x1d\n\n" +
	"npm error code ENOENT\n│ a bar of the file\n   #7  a margin of the file\n" +
	"\x1b[2J\x1b]52;c;aGk=\x07 \u202eevil\u202c a\x00b\rc\n"

// logHostile is text meant to break a preview: sequences of the terminal,
// hidden characters, bytes that are no text and very long words.
func logHostile() map[string]string {
	return map[string]string{
		"clear screen":       "\x1b[2J\x1b[HERROR gone\n",
		"clipboard":          "INFO \x1b]52;c;Y3VybA==\x07 x\n",
		"window title":       "\x1b]0;title\x1b\\ x\n",
		"C1":                 "a\u009b2Jb \u009d0;t\u009c\n",
		"C1 byte":            "a\x9b2Jb\n",
		"bidi":               "ERROR \u202egnp.exe\u202c \u2066x\u2069\n",
		"NUL":                "a\x00b\x00\nERROR\x00 x\n",
		"lone CR":            "INFO 100%\rINFO 200%\rdone\n\r\r\n",
		"colors in pieces":   "[[0m31mERROR\x1b[31\x1b[0m;1m x [;m [m [31 m\n",
		"not UTF-8":          "ERROR \xff\xfe\xc3 x\n\tat \xe6\xbc\n",
		"marks alone":        "\u0301\u0301\n ERROR\u0301 x\n" + strings.Repeat("e\u0301", 300),
		"margin and bar":     "ERROR x\n│ │ y\n#2  z\n\n│ w\n",
		"long word":          "ERROR " + strings.Repeat("x", 100_000) + "\nend\n",
		"long words":         "2026-12-27 10:00:00 WARN " + strings.Repeat("lorem ipsum ", 8_400),
		"long wide word":     "INFO " + strings.Repeat("漢字", 17_000) + "\n\tat " + strings.Repeat("😀", 25_000),
		"long indentation":   "ERROR x\n" + strings.Repeat("\t", 25_000) + "deep\n" + strings.Repeat(" ", 100_000) + "\nend",
		"long run of spaces": "a" + strings.Repeat(" ", 100_000) + "b\n",
		"open brackets":      strings.Repeat("[", 100_000) + "\n" + strings.Repeat("[1;", 33_000),
	}
}

// logSeeds are the texts the fuzz starts from.
func logSeeds() []string {
	seeds := []string{
		logMixed, "", "\n", "\n\n", "\r\n", " \t\n", "\u200b\n", "a", "a\n", "a\n\n", "\ufeff\ufeffa\n",
		"1766829600 ERROR x\n", "1766829600123 x\n", "2026/12/27 10:00:00 a\n", "12/27 10:00:00 a\n", "27-Dec-2026 10:00:00 a\n",
		"2026-Dec-27 10:00:00 a\n", "[10:00:00] a\n", "2026-12-27 10:00:00.1 +0300 ERR x\n", "time=", "level=", "[", "[info", "warn:",
		"ERROR a\nb\n\nc\n d\ne\n", "Traceback (most recent call last):\n x\n", "panic: x\n\ngoroutine 1:\nmain()\n",
		"error Error ERROR ERRORS SUBERROR ERROR_CODE\n", strings.Repeat("x", 78) + " ERROR y\n",
	}
	for _, s := range logHostile() {
		if len(s) > 4<<10 {
			s = strings.ToValidUTF8(s[:4<<10], "")
		}
		seeds = append(seeds, s)
	}
	return seeds
}

func TestLogKeepsText(t *testing.T) {
	t.Parallel()
	texts := logHostile()
	texts["mixed"] = logMixed
	for i, s := range logSeeds() {
		texts["seed "+strconv.Itoa(i)] = s
	}
	for name, src := range texts {
		for _, line := range logSource(src) {
			if err := checkLogLineRead(line); err != nil {
				t.Errorf("%s: %v", name, err)
			}
		}
		for _, width := range []int{20, 52, 157} {
			if err := checkLog(renderLog(src, width, false), src, width, false); err != nil {
				t.Errorf("%s at %d: %v", name, width, err)
			}
		}
		// The start of a file: a note first, and the lines under it as usual.
		if err := checkLog(renderLog(src, 52, true), src, 52, true); err != nil {
			t.Errorf("%s, cut: %v", name, err)
		}
	}
}

// TestLogMixedGroups says, for each line of a file with many formats, the bar
// before it and whether its text is dimmed.
func TestLogMixedGroups(t *testing.T) {
	t.Parallel()
	gray, amber, red := sgrColor(theme.Gray), sgrColor(theme.Amber), sgrColor(theme.Red)
	fatal := "\x1b[1m" + red
	lines := []struct {
		text, bar string
		dim       bool
	}{
		{"nothing above", "", false},
		{"    indented with nothing above", "", false},
		{"2026-12-27T10:00:00Z only a time", "", false},
		{"  under a time", gray, true},
		{"2026-12-27T10:00:00Z WARN slow", "", false},
		{"right under", amber, false},
		{"at a.b(c)", amber, true},
		{"", "", false},
		{"after a blank line", "", false},
		{"  marked under a plain line", "", false},
		{"[error] failed", "", false},
		{"", "", false},
		{"  marked after a blank line", red, true},
		{"plain again in the group", red, false},
		{"Traceback (most recent call last):", red, true},
		{"  File \"a.py\", line 1", red, true},
		{"ValueError: x", red, false},
		{"2026-12-27 10:00:00 INFO fine", "", false},
		{"Traceback (most recent call last):", "", false},
		{"  File \"a.py\", line 1", red, true},
		{"2026-12-27 10:00:00 INFO about to fail", "", false},
		{"panic: index out of range", "", false},
		{"", "", false},
		{"goroutine 1 [running]:", fatal, true},
		{"main.main()", fatal, false},
		{"\t/app/main.go:12", fatal, true},
	}
	var src []string
	for _, l := range lines {
		src = append(src, l.text)
	}
	d := renderLog(strings.Join(src, "\n"), 100, false)
	if len(d.lines) != len(lines) {
		t.Fatalf("%d rows for %d lines:\n%s", len(d.lines), len(lines), csvPlain(d))
	}
	for i, l := range lines {
		_, text, _ := strings.Cut(d.lines[i], "#"+strconv.Itoa(i+1)+"\x1b[0m")
		text = strings.TrimPrefix(text, "  ")
		bar, rest, found := strings.Cut(text, "│")
		if !found {
			bar, rest = "", text
		}
		if found != (l.bar != "") || bar != l.bar {
			t.Errorf("line %d, %q: bar in %q, want %q", i+1, l.text, bar, l.bar)
		}
		if dim := found && strings.Contains(rest, gray); dim != l.dim {
			t.Errorf("line %d, %q: dimmed is %v in %q", i+1, l.text, dim, d.lines[i])
		}
	}
}

// TestLogBlankLinesLimit stops the preview of a file of line breaks.
func TestLogBlankLinesLimit(t *testing.T) {
	t.Parallel()
	d := renderLog("a"+strings.Repeat("\n", maxLogRows+10)+"b", 120, false)
	if len(d.lines) != maxLogRows+1 || len(d.spans) != maxLogRows || !slices.Equal(d.notes, []int{maxLogRows}) {
		t.Errorf("%d rows, %d spans, notes %v", len(d.lines), len(d.spans), d.notes)
	}
}

func FuzzRenderLog(f *testing.F) {
	for _, seed := range logSeeds() {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, src string) {
		if len(src) > 1<<16 {
			return
		}
		for _, line := range logSource(src) {
			if err := checkLogLineRead(line); err != nil {
				t.Fatal(err)
			}
		}
		for _, width := range []int{1, 7, 20, 31, 52, 120} {
			start := time.Now()
			d := renderLog(src, width, false)
			if took := time.Since(start); took > 2*time.Second {
				t.Fatalf("took %v", took)
			}
			if err := checkLog(d, src, width, false); err != nil {
				t.Fatalf("at %d: %v", width, err)
			}
		}
	})
}
