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

// logTagged is the rows of a preview with their colors as short tags: <g> gray,
// <i> info, <w> warning, <e> error, <f> fatal and </> the end of any.
func logTagged(d previewDoc) string {
	red := sgrColor(theme.Red)
	return strings.NewReplacer(
		"\x1b[1m"+red, "<f>", red, "<e>", sgrColor(theme.Gray), "<g>",
		sgrColor(theme.Lavender), "<i>", sgrColor(theme.Amber), "<w>", csvReset, "</>",
	).Replace(strings.Join(d.lines, "\n"))
}

// logPlain is the rows of a preview without their colors.
func logPlain(d previewDoc) string {
	return strings.NewReplacer("<g>", "", "<i>", "", "<w>", "", "<e>", "", "<f>", "", "</>", "").Replace(logTagged(d))
}

// logBody is the rows of a preview with their colors and without the gutter,
// for a file of less than ten lines.
func logBody(d previewDoc) string {
	rows := strings.Split(logTagged(d), "\n")
	for i, row := range rows {
		if _, after, numbered := strings.Cut(row, "</>"); numbered && strings.HasPrefix(row, "<g>#") {
			row = after
		} else {
			row = strings.TrimPrefix(row, "  ")
		}
		rows[i] = strings.TrimPrefix(row, "  ")
	}
	return strings.Join(rows, "\n")
}

func TestRenderLogExample(t *testing.T) {
	t.Parallel()
	src := strings.Join([]string{
		"2026-12-27T10:00:00Z INFO service started on port 8080",
		"2026-12-27T10:00:04Z DEBUG cache warm, 1204 keys",
		"2026-12-27T10:01:12Z WARN slow query: select * from orders where status = 'open' took 2310 ms",
		"2026-12-27T10:02:30Z ERROR payment refused for order 1043",
		"java.lang.IllegalStateException: no gateway",
		"\tat com.shop.pay.Gateway.charge(Gateway.java:88)",
		"\tat com.shop.pay.Checkout.run(Checkout.java:41)",
		"Caused by: java.net.ConnectException: refused",
		"\t... 12 more",
		`time=2026-12-27T10:03:00Z level=WARN msg="retrying"`,
		`[2026-12-27T10:03:05.120-03:00] main.CRITICAL: disk full on /var {"free":0} []`,
		"INFO: the last error 500 was handled",
		"",
		"plain line with no error level at all",
	}, "\n")
	want := strings.Join([]string{
		"<g> #1</>  <g>2026-12-27T10:00:00Z</> <i>INFO</> service started on",
		"     port 8080",
		"<g> #2</>  <g>2026-12-27T10:00:04Z</> <g>DEBUG</> cache warm, 1204",
		"     keys",
		"<g> #3</>  <g>2026-12-27T10:01:12Z</> <w>WARN</> slow query: select *",
		"     from orders where status = 'open' took 2310 ms",
		"<g> #4</>  <g>2026-12-27T10:02:30Z</> <e>ERROR</> payment refused for",
		"     order 1043",
		"<g> #5</>  <e>│</> java.lang.IllegalStateException: no gateway",
		"<g> #6</>  <e>│</>   <g>at com.shop.pay.Gateway.charge(Gateway.java</>",
		"     <e>│</>   <g>:88)</>",
		"<g> #7</>  <e>│</>   <g>at</>",
		"     <e>│</>   <g>com.shop.pay.Checkout.run(Checkout.java:41)</>",
		"<g> #8</>  <e>│</> <g>Caused by: java.net.ConnectException: refused</>",
		"<g> #9</>  <e>│</>   <g>... 12 more</>",
		"<g>#10</>  <g>time=2026-12-27T10:03:00Z</> level=<w>WARN</>",
		`     msg="retrying"`,
		"<g>#11</>  <g>[2026-12-27T10:03:05.120-03:00]</> main.<f>CRITICAL</>:",
		`     disk full on /var {"free":0} []`,
		"<g>#12</>  <i>INFO</>: the last error 500 was handled",
		"<g>#13</>",
		"<g>#14</>  plain line with no error level at all",
	}, "\n")
	// The number of a line is padded before its color.
	want = strings.ReplaceAll(want, "<g> #", " <g>#")
	if got := logTagged(renderLog(src, 52, false)); got != want {
		t.Errorf("unexpected preview:\n%s\nwant:\n%s", got, want)
	}
}

func TestLogGroups(t *testing.T) {
	t.Parallel()
	const trace = "Traceback (most recent call last):"
	for _, tc := range []struct{ name, src, want string }{
		{"bare lines until a blank one", "INFO a\nb\nc\n\nd\n  e", "<i>INFO</> a\n<i>│</> b\n<i>│</> c\n\nd\n  e"},
		{"marked line after a blank one", "ERROR a\n\n  b\nc\n\nd", "<e>ERROR</> a\n\n<e>│</> <g>b</>\n<e>│</> c\n\nd"},
		{"time without a level", "10:00:00 a\n b", "<g>10:00:00</> a\n<g>│</> <g>b</>"},
		{"low level", "DEBUG a\nb", "<g>DEBUG</> a\n<g>│</> b"},
		{"a level closes the group", "ERROR a\n b\nWARN c\n d", "<e>ERROR</> a\n<e>│</> <g>b</>\n<w>WARN</> c\n<w>│</> <g>d</>"},
		{"no level in a marked line", "INFO a\n  ERROR b", "<i>INFO</> a\n<i>│</> <g>ERROR b</>"},
		{"panic after info", "INFO a\npanic: b\n\ngoroutine 1 [running]:\nmain.main()\n\t/app/main.go:12", "<i>INFO</> a\n<f>panic</>: b\n\n<f>│</> <g>goroutine 1 [running]:</>\n<f>│</> main.main()\n<f>│</>   <g>/app/main.go:12</>"},
		{"traceback under an error", "ERROR a\n" + trace + "\n  File \"x\"\nKeyError: 1", "<e>ERROR</> a\n<e>│</> <g>" + trace + "</>\n<e>│</> <g>File \"x\"</>\n<e>│</> KeyError: 1"},
		{"traceback under a warning", "WARN a\n" + trace, "<w>WARN</> a\n<w>│</> <g>" + trace + "</>"},
		{"traceback under an info", "INFO a\n" + trace + "\n  File \"x\"", "<i>INFO</> a\n" + trace + "\n<e>│</> <g>File \"x\"</>"},
		{"traceback alone", trace + "\n  File \"x\"", trace + "\n<e>│</> <g>File \"x\"</>"},
		{"marked line with no head", "a\n    at b\nc", "a\n    at b\nc"},
		{"indentation up to a third", "INFO a\n" + strings.Repeat(" ", 60) + "b", "<i>INFO</> a\n<i>│</> " + strings.Repeat(" ", 13) + "<g>b</>"},
	} {
		if got := logBody(renderLog(tc.src, 44, false)); got != tc.want {
			t.Errorf("%s: unexpected preview:\n%s\nwant:\n%s", tc.name, got, tc.want)
		}
	}
}

func TestRenderLogText(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, src, want string }{
		{"crlf", "a\r\n\r\nb\r", "#1  a\n#2\n#3  b"},
		{"byte order mark", bom + "INFO a", "#1  INFO a"},
		{"blank lines at the end", "a\n\n", "#1  a\n#2\n#3"},
		{"blank lines at the start", "\n  \na", "#1\n#2\n#3  a"},
		{"controls", "a\x1b[2J\x07b\x1b]0;t\x07", "#1  a[2Jb]0;t"},
		{"not UTF-8", "a\x9b2Jb", "#1  a\ufffd2Jb"},
	} {
		d := renderLog(tc.src, 40, false)
		if got := logPlain(d); got != tc.want || d.warn || len(d.notes) > 0 {
			t.Errorf("%s: %q, warn %v, notes %v, want %q", tc.name, got, d.warn, d.notes, tc.want)
		}
	}
}

func TestLogEmpty(t *testing.T) {
	t.Parallel()
	for _, src := range []string{"", "\n", "\r\n \r\n", " \t \n\n", bom, bom + "\n", "\x07\n"} {
		d := renderLog(src, 40, false)
		if !d.warn || !slices.Equal(d.lines, []string{logEmptyNote}) || len(d.spans) > 0 {
			t.Errorf("%q: warn %v, lines %q, spans %v", src, d.warn, d.lines, d.spans)
		}
	}
	if d := renderLog("\n\n", 40, true); !d.warn || !slices.Equal(d.lines, []string{logSizeNote, logEmptyNote}) {
		t.Errorf("start of a file: warn %v, lines %q", d.warn, d.lines)
	}
}

// Every row of a line goes to it, and the line to its first row.
func TestLogLineMap(t *testing.T) {
	t.Parallel()
	d := renderLog("INFO "+strings.Repeat("word ", 10)+"\n\n"+strings.Repeat("x", 40)+"\nend", 24, false)
	want := []span{{0, 0, 0, 3}, {1, 1, 3, 4}, {2, 2, 4, 6}, {3, 3, 6, 7}}
	if !d.discrete || !slices.Equal(d.spans, want) || len(d.lines) != 7 {
		t.Fatalf("discrete %v, spans %v, rows:\n%s", d.discrete, d.spans, logPlain(d))
	}
	for _, s := range want {
		if got := d.rowOf(float64(s.srcFrom)); got != float64(s.rowFrom) {
			t.Errorf("line %d at row %v, want %d", s.srcFrom, got, s.rowFrom)
		}
		for row := s.rowFrom; row < s.rowTo; row++ {
			if got := d.lineOf(float64(row)); got != float64(s.srcFrom) {
				t.Errorf("row %d of line %v, want %d", row, got, s.srcFrom)
			}
		}
	}
}

func TestLogStartOfAFile(t *testing.T) {
	t.Parallel()
	d := renderLog("INFO a\nINFO b", 40, true)
	if got, want := logPlain(d), logSizeNote+"\n#1  INFO a\n#2  INFO b"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if !slices.Equal(d.notes, []int{0}) || !slices.Equal(d.spans, []span{{0, 0, 0, 2}, {1, 1, 2, 3}}) || d.warn {
		t.Errorf("notes %v, spans %v, warn %v", d.notes, d.spans, d.warn)
	}
	if d := renderLog("a", 20, true); !slices.Equal(d.notes, []int{0, 1}) || d.spans[0].rowTo != 3 {
		t.Errorf("wrapped note: notes %v, spans %v", d.notes, d.spans)
	}
}

// Text longer than what is read is drawn whole, as the source shows it: only
// the reader knows that the file goes on.
func TestLogOverTheSizeRead(t *testing.T) {
	t.Parallel()
	src := strings.Repeat(strings.Repeat("x", maxRead/4)+"\n", 5) + "ERROR last"
	for _, cut := range []bool{false, true} {
		d := renderLog(src, 2000, cut)
		if last := logTagged(previewDoc{lines: d.lines[len(d.lines)-1:]}); last != "<g>#6</>  <e>ERROR</> last" {
			t.Errorf("cut %v: last row %q", cut, last)
		}
		if noted := d.lines[0] == logSizeNote; noted != cut || d.isNote(0) != cut || len(d.spans) != 6 {
			t.Errorf("cut %v: note %v, notes %v, %d spans", cut, noted, d.notes, len(d.spans))
		}
	}
}

func TestLogRowLimit(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, src string
		rows      int // before the note
		line      int // to read on from, or 0 for no note
		spans     int
	}{
		{"between lines", "a\nb\nc\nd\ne", 3, 4, 3},
		{"blank lines", "a\n\n\n\n", 3, 4, 3},
		{"all of the rows", "a\nb\nc", 3, 0, 3},
		{"inside a long line", "a\n" + strings.Repeat("x", 1000) + "\nb", 3, 2, 2},
		{"inside a grouped line", "INFO\n " + strings.Repeat("x", 1000), 3, 2, 2},
		{"at the end of a long line", "a\n" + strings.Repeat("x", 100) + "\nb", 3, 3, 2},
	} {
		d := drawLog(tc.src, 80, false, 3)
		want := tc.rows
		if tc.line > 0 {
			want++
			note := "    " + csvLimitNote("Log", tc.line)
			if last := d.lines[len(d.lines)-1]; last != note || !slices.Equal(d.notes, []int{tc.rows}) {
				t.Errorf("%s: last row %q, notes %v", tc.name, last, d.notes)
			}
		}
		if len(d.lines) != want || len(d.spans) != tc.spans || d.spans[tc.spans-1].rowTo != tc.rows {
			t.Errorf("%s: %d rows, spans %v", tc.name, len(d.lines), d.spans)
		}
	}
}

// A long line is drawn whole, and the wrap leaves out nothing but spaces.
func TestLogLongLines(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, text string }{
		{"no spaces", strings.Repeat("0123456789", 1000)},
		{"words", strings.Repeat("one three a", 1000)},
		{"wide", strings.Repeat("漢字", 2000)},
		{"wide words", strings.Repeat("漢 abc 字字字 ", 800)},
		{"emoji", strings.Repeat("👍🏽 ok🇧🇷 e\u0301", 500)},
	} {
		for _, head := range []string{"", "ERROR ", "ERROR\n      "} {
			d := renderLog(head+tc.text, 40, false)
			got := strings.ReplaceAll(strings.ReplaceAll(logBody(d), "<e>│</>", ""), "\n", "")
			got = strings.NewReplacer(" ", "", "<e>", "", "<g>", "", "</>", "").Replace(got)
			want := strings.NewReplacer(" ", "", "\n", "").Replace(head + tc.text)
			if got != want {
				t.Errorf("%s after %q: %d bytes drawn of %d", tc.name, head, len(got), len(want))
			}
		}
	}
}

// Rows never go past the width, and a time or a level cut by the wrap keeps its
// color on both rows.
func TestLogWidths(t *testing.T) {
	t.Parallel()
	src := "2026-12-27T10:00:00.123456Z ERROR 漢字 failed 👍🏽 on /a/very/long/path/without/any/space\n" +
		"            at com.shop.pay.Gateway.charge(漢字.java:88)\nmore of it\n\nplain " + strings.Repeat("漢", 50) + "\n"
	for width := 20; width <= 120; width++ {
		d := renderLog(src, width, false)
		for i, row := range strings.Split(logPlain(d), "\n") {
			if n := csvCells(row); n > width {
				t.Errorf("width %d: row %d takes %d cells: %q", width, i, n, row)
			}
		}
	}
	got := logBody(renderLog("2026-12-27T10:00:00.123456Z ERROR a", 20, false))
	if want := "<g>2026-12-27T10:00</>\n<g>:00.123456Z</>\n<e>ERROR</> a"; got != want {
		t.Errorf("time in two rows:\n%s\nwant:\n%s", got, want)
	}
	got = logBody(renderLog("[2026-12-27 10:00:00] x.EMERGENCY: a", 20, false))
	if want := "<g>[2026-12-27</>\n<g>10:00:00]</>\nx.<f>EMERGENCY</>: a"; got != want {
		t.Errorf("time cut at its space:\n%s\nwant:\n%s", got, want)
	}
	got = logBody(renderLog("service.component.CRITICAL: a", 26, false))
	if want := "service.component.<f>CRIT</>\n<f>ICAL</>: a"; got != want {
		t.Errorf("level in two rows:\n%s\nwant:\n%s", got, want)
	}
}

func TestLogCut(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, text, want string }{
		{"fits", "abcdefgh", "abcdefgh"},
		{"at a space", "abcd efgh ij", "abcd|efgh ij"},
		{"at the edge", "abcdefgh ij", "abcdefgh|ij"},
		{"one space is left out", "abcdefgh   ij", "abcdefgh|  ij"},
		{"word longer than a row", "ab cdefghijklmn", "ab cdefg|hijklmn"},
		{"word of a whole row", "ab cdefghij", "ab|cdefghij"},
		{"indentation is not left alone", "   cdefghij", "   cdefg|hij"},
		{"wide characters", "漢字漢字漢字", "漢字漢字|漢字"},
		{"wide word longer than a row", "ab 漢字漢字漢字", "ab 漢字|漢字漢字"},
		{"wide word that fits", "abcde 漢字字", "abcde|漢字字"},
		{"wide character at the edge", "abcdefg漢", "abcdefg|漢"},
	} {
		var rows []string
		for s := tc.text; len(s) > 0; {
			end, next := logCut(s, 8)
			rows, s = append(rows, s[:end]), s[next:]
		}
		if got := strings.Join(rows, "|"); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
	// A character wider than the row is drawn all the same.
	if end, next := logCut("漢字", 1); end != 3 || next != 3 {
		t.Errorf("row of one cell: %d, %d", end, next)
	}
}

// The numbers take the room of the longest one.
func TestLogNumbers(t *testing.T) {
	t.Parallel()
	var src strings.Builder
	for i := range 100 {
		fmt.Fprintf(&src, "line %d\n", i+1)
	}
	d := renderLog(strings.TrimSuffix(src.String(), "\n"), 40, false)
	rows := strings.Split(logPlain(d), "\n")
	if len(rows) != 100 || rows[0] != "  #1  line 1" || rows[98] != " #99  line 99" || rows[99] != "#100  line 100" {
		t.Errorf("%d rows, first %q, last %q", len(rows), rows[0], rows[len(rows)-1])
	}
}

// Spaces at the end of a line do not make rows of their own.
func TestLogSpacesAtTheEnd(t *testing.T) {
	t.Parallel()
	d := renderLog("ERROR done"+strings.Repeat(" ", 200)+"\n  at x"+strings.Repeat(" ", 200), 40, false)
	if got := logPlain(d); got != "#1  ERROR done\n#2  │ at x" {
		t.Errorf("unexpected preview:\n%s", got)
	}
}

// Under the limit the numbers take the room of the last one drawn.
func TestLogNumbersUnderTheLimit(t *testing.T) {
	t.Parallel()
	d := drawLog(strings.Repeat("a\n", 2000), 60, false, 9)
	if got := csvColors.ReplaceAllString(d.lines[0], ""); got != "#1  a" {
		t.Errorf("first row %q", got)
	}
}
