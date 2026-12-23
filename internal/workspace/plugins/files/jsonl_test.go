// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// jsonlRowsOf is the preview of src at width, as it reads.
func jsonlRowsOf(src string, width int) string {
	return strings.Join(strip(renderJSONL(src, width, newBlockCache(maxCachedRecords)).lines), "\n")
}

func TestRenderJSONL(t *testing.T) {
	t.Parallel()
	keys := make([]string, 25)
	for i := range keys {
		keys[i] = `"k` + strconv.Itoa(i) + `":` + strconv.Itoa(i)
	}
	shown := make([]string, 20)
	for i := range shown {
		shown[i] = `"k` + strconv.Itoa(i) + `": ` + strconv.Itoa(i)
	}
	long := strings.Repeat("x", 300<<10)
	for _, tc := range []struct{ name, src, want string }{
		{"three records", "{\"a\":1}\n[true,null]\n\"x\"\n", "#1  {\"a\": 1}\n#2  [true, null]\n#3  \"x\""},
		{"invalid in the middle", "{\"a\":1}\n{\"a\":\n[]\n", "#1  {\"a\": 1}\n#2  Invalid JSON at column 5\n#3  []"},
		{"blank line keeps the numbers", "{}\n\n[]\n", "#1  {}\n#3  []"},
		{"line of spaces", "  \t \n{}\n", "#2  {}"},
		{"no final newline", `{"a":1}`, `#1  {"a": 1}`},
		{"byte order mark", "\ufeff{\"a\":1}\n", `#1  {"a": 1}`},
		{"error column after the mark", "\ufeff{\"a\" 1}\n", "#1  Invalid JSON at column 6"},
		{"crlf", "{}\r\n[]\r\n", "#1  {}\n#2  []"},
		{"two values", "{} {}\n", "#1  Invalid JSON at column 4"},
		{"text after the value", "1 x\n", "#1  Invalid JSON at column 3"},
		{"null", "null\n", "#1  null"},
		{"big number", "12345678901234567890\n", "#1  12345678901234567890"},
		{"repeated keys as they are", `{"z":1,"a":2,"z":false}`, `#1  {"z": 1, "a": 2, "z": false}`},
		{"folded below the top", `{"a":{"b":1,"c":{"d":2}},"e":[1],"f":{"g":[]},"h":{},"i":[]}`, `#1  {"a": {…2 keys}, "e": […1 item], "f": {…1 key}, "h": {}, "i": []}`},
		{"array of containers", `[[1,2],{"a":[3]}]`, `#1  [[…2 items], {…1 key}]`},
		{"25 keys", "{" + strings.Join(keys, ",") + "}", "#1  {" + strings.Join(shown, ", ") + ", …5 more}"},
		{"21 items", "[" + strings.Repeat("{},", 20) + "[[1]]]", "#1  [" + strings.Repeat("{}, ", 20) + "…1 more]"},
		{"line over the limit", "1\n\"" + long + "\"\n3\n", "#1  1\n#2  line over 256 KiB not shown\n#3  3"},
		{"wider number column", strings.Repeat("\n", 9) + "1\n", "#10  1"},
		{"right aligned numbers", "1\n" + strings.Repeat("\n", 8) + "2\n", " #1  1\n#10  2"},
		{"empty file", "", jsonlEmptyNote},
		{"only blank lines", "\n  \n\t\n", jsonlEmptyNote},
		{"over the size", strings.Repeat(" ", maxRead) + "1", jsonlSizeNote},
		{"controls", `{"\u001b[2J":"\u0007x\u001b]0;t\u0007"}`, `#1  {"[2J": "x]0;t"}`},
		{"wide", `"界🙂"`, `#1  "界🙂"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d := renderJSONL(tc.src, 400, newBlockCache(maxCachedRecords))
			if got := strings.Join(strip(d.lines), "\n"); got != tc.want {
				t.Errorf("unexpected preview %q", got)
			}
			joined := strings.Join(d.lines, "")
			if strings.ContainsAny(joined, "\a\n\t\r") || strings.Contains(joined, "\x1b[2J") || strings.Contains(joined, "\x1b]") {
				t.Fatal("control in preview")
			}
		})
	}
}

func TestJSONLWarnings(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, src string
		warn      bool
		notes     []int
	}{
		{"valid", "1\n2\n", false, nil},
		{"invalid line", "1\n{\n3\n", false, []int{1}},
		{"long line", "\"" + strings.Repeat("x", 300<<10) + "\"\n2\n", false, []int{0}},
		{"message as content", `"Invalid JSON at column 4"`, false, nil},
		{"empty", "", true, nil},
		{"size", strings.Repeat(" ", maxRead) + "1", true, nil},
	} {
		d := renderJSONL(tc.src, 80, newBlockCache(maxCachedRecords))
		if d.warn != tc.warn || !slices.Equal(d.notes, tc.notes) {
			t.Errorf("%s: warn %v notes %v", tc.name, d.warn, d.notes)
		}
	}
}

func TestJSONLWrap(t *testing.T) {
	t.Parallel()
	for _, s := range []string{strings.Repeat("x", 100000), strings.Repeat("界🙂", 50)} {
		const width = 13
		d := renderJSONL("1\n\""+s+"\"\n3\n", width, newBlockCache(maxCachedRecords))
		rows := strip(d.lines)
		var value strings.Builder
		for i, row := range rows[1 : len(rows)-1] {
			if i == 0 && !strings.HasPrefix(row, "#2  ") || i > 0 && !strings.HasPrefix(row, "    ") {
				t.Fatalf("row %d not under the value: %q", i, row)
			}
			value.WriteString(row[4:])
		}
		if value.String() != `"`+s+`"` {
			t.Fatal("string lost on wrap")
		}
		for _, row := range rows {
			cells := 0
			for _, r := range row {
				cells += runeCells(r)
			}
			if cells > width {
				t.Fatalf("row too wide: %q", row)
			}
		}
		if rows[0] != "#1  1" || rows[len(rows)-1] != "#3  3" {
			t.Fatal("neighbors changed")
		}
	}
}

func TestJSONLWrapsWholeTokens(t *testing.T) {
	t.Parallel()
	keys := make([]string, 25)
	for i := range keys {
		keys[i] = `"k` + strconv.Itoa(i) + `":{"x":1}`
	}
	src := "{" + strings.Join(keys, ",") + "}"
	for width := 12; width <= 40; width++ {
		rows := strip(renderJSONL(src, width, newBlockCache(maxCachedRecords)).lines)
		var flat []string
		for i, row := range rows {
			body := row[len("#1  "):]
			// Punctuation starts a row only when the row above is full.
			full := i > 0 && jsonlCells(flat[i-1]) == width-len("#1  ")
			if i > 0 && (strings.HasPrefix(body, " ") || !full && (strings.HasPrefix(body, ",") || strings.HasPrefix(body, ":"))) || strings.Count(body, `"`)%2 != 0 || strings.Count(body, "{")-strings.Count(body, "}") > 1 {
				t.Fatalf("width %d: row %d cuts a token: %q", width, i, row)
			}
			flat = append(flat, body)
		}
		got := strings.NewReplacer("  ", " ", " ,", ",", " :", ":").Replace(strings.Join(flat, " "))
		if !strings.HasPrefix(got, `{"k0": {…1 key}, "k1": {…1 key}`) || !strings.HasSuffix(got, "…5 more}") {
			t.Fatalf("width %d: lost text %q", width, got)
		}
	}
}

func TestJSONLManyLines(t *testing.T) {
	t.Parallel()
	d := renderJSONL(strings.Repeat("1\n", 100000), 80, newBlockCache(maxCachedRecords))
	if len(d.spans) != 100000 || len(d.lines) != 100000 || d.warn {
		t.Fatalf("%d spans, %d rows", len(d.spans), len(d.lines))
	}
	rows := strip(d.lines)
	if rows[0] != "     #1  1" || rows[99999] != "#100000  1" {
		t.Fatalf("unexpected rows %q %q", rows[0], rows[99999])
	}
}

func TestJSONLLineMap(t *testing.T) {
	t.Parallel()
	src := "1\n\"" + strings.Repeat("x", 100) + "\"\n\n{\n3\n"
	d := renderJSONL(src, 24, newBlockCache(maxCachedRecords))
	if !d.discrete || len(d.spans) != 4 {
		t.Fatalf("spans %v", d.spans)
	}
	wrapped := d.spans[1]
	if wrapped.rowTo-wrapped.rowFrom < 5 {
		t.Fatalf("record did not wrap: %v", wrapped)
	}
	for _, s := range d.spans {
		if s.srcFrom != s.srcTo || d.rowOf(float64(s.srcFrom)) != float64(s.rowFrom) {
			t.Errorf("rowOf(%d) = %v, want %d", s.srcFrom, d.rowOf(float64(s.srcFrom)), s.rowFrom)
		}
		for row := s.rowFrom; row < s.rowTo; row++ {
			if d.lineOf(float64(row)) != float64(s.srcFrom) {
				t.Errorf("lineOf(%d) = %v, want %d", row, d.lineOf(float64(row)), s.srcFrom)
			}
		}
	}
	if d.rowOf(2) != float64(wrapped.rowFrom) {
		t.Errorf("blank line maps to row %v", d.rowOf(2))
	}
	var noteRows []int
	for row := d.spans[2].rowFrom; row < d.spans[2].rowTo; row++ {
		noteRows = append(noteRows, row)
	}
	if !slices.Equal(d.notes, noteRows) || d.spans[2].srcFrom != 3 || d.spans[3].srcFrom != 4 || d.spans[3].rowFrom != d.spans[2].rowTo {
		t.Errorf("error line moved its neighbors: %v %v", d.spans, d.notes)
	}
	if from, to := d.linesOf(wrapped.rowFrom+1, wrapped.rowFrom+2); from != 2 || to != 2 {
		t.Errorf("linesOf = %d, %d", from, to)
	}
}

func TestJSONLCachesValidRecordsOnly(t *testing.T) {
	t.Parallel()
	cache := newBlockCache(maxCachedRecords)
	renderJSONL("{\"a\":1}\n{\n[2]\n", 80, cache)
	if len(cache.rows) != 2 {
		t.Fatalf("%d records kept, want the 2 valid", len(cache.rows))
	}
	// A record read again is taken from the cache: a row put in place of the
	// first one shows that it was not read a second time.
	const inner = 80 - len("#1  ")
	cache.put(strconv.Itoa(inner)+"\x00{\"a\":1}", []string{"from cache"})
	d := renderJSONL("{\"a\":1}\n{\"b\":2}\n[2]\n", 80, cache)
	if got := strip(d.lines); got[0] != "#1  from cache" || got[1] != `#2  {"b": 2}` {
		t.Fatalf("unexpected preview %q", got)
	}
	if len(cache.rows) != 3 {
		t.Fatalf("%d records kept after one edit, want 3", len(cache.rows))
	}
	// A line put in the middle is the only one read; the numbers after it change
	// and their records do not.
	renderJSONL("{\"a\":1}\n{\"b\":2}\n\"new\"\n[2]\n", 80, cache)
	if len(cache.rows) != 4 {
		t.Fatalf("%d records kept after an insert, want 4", len(cache.rows))
	}
}

func FuzzRenderJSONL(f *testing.F) {
	for _, seed := range []string{
		"{\"a\":1}\n[true,null]\n", "{\"a\":\n1\n", "\n\n", "\ufeff{}\r\n", "{} {}", "\"\\u001b[2J\"", "[[[[1]]]]",
		"{\"a\":{\"b\":[1,2]}}", "\xdf\n{}", "1 x", "[" + strings.Repeat("1,", 30) + "1]", "\"界🙂\"\n", "{\"\":\"\"}",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, src string) {
		if len(src) > 1<<16 {
			return
		}
		cache := newBlockCache(maxCachedRecords)
		for _, width := range []int{1, 7, 80, 7} {
			start := time.Now()
			d := renderJSONL(src, width, cache)
			if time.Since(start) > 2*time.Second {
				t.Fatalf("took %v", time.Since(start))
			}
			if strings.ContainsAny(strings.Join(d.lines, ""), "\a\n\t\r") {
				t.Fatal("control in preview")
			}
			for _, s := range d.spans {
				if s.rowFrom >= s.rowTo || s.rowTo > len(d.lines) || s.srcFrom != s.srcTo {
					t.Fatalf("bad span %v", s)
				}
			}
			for i := 1; i < len(d.spans); i++ {
				if d.spans[i].srcFrom <= d.spans[i-1].srcFrom || d.spans[i].rowFrom != d.spans[i-1].rowTo {
					t.Fatalf("spans out of order: %v", d.spans)
				}
			}
			for i, n := range d.notes {
				if n < 0 || n >= len(d.lines) || i > 0 && n <= d.notes[i-1] {
					t.Fatalf("notes out of order: %v", d.notes)
				}
			}
		}
	})
}
