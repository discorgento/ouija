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
		{"error column in runes", "{\"界\" x}\n", "#1  Invalid JSON at column 6"},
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
			d := renderJSONL(tc.src, 400, true, newBlockCache(maxCachedRecords))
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
		d := renderJSONL(tc.src, 80, true, newBlockCache(maxCachedRecords))
		if d.warn != tc.warn || !slices.Equal(d.notes, tc.notes) {
			t.Errorf("%s: warn %v notes %v", tc.name, d.warn, d.notes)
		}
	}
}

func TestJSONLWrap(t *testing.T) {
	t.Parallel()
	for _, s := range []string{strings.Repeat("x", 100000), strings.Repeat("界🙂", 50)} {
		const width = 13
		d := renderJSONL("1\n\""+s+"\"\n3\n", width, true, newBlockCache(maxCachedRecords))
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

func TestJSONLRowsHaveNoTrailingSpace(t *testing.T) {
	t.Parallel()
	src := `{"ts":"2026-12-23T10:00:01Z","level":"info","msg":"deploy started","svc":{"name":"api"}}`
	for _, folded := range []bool{false, true} {
		for width := 8; width <= 100; width++ {
			// Raw rows: a space inside a string is kept, and its color reset follows it.
			for _, row := range renderJSONL(src, width, folded, newBlockCache(maxCachedRecords)).lines {
				if strings.HasSuffix(row, " ") {
					t.Fatalf("folded %v, width %d: row ends with a space: %q", folded, width, row)
				}
			}
		}
	}
}

func TestJSONLWrapsWholeTokens(t *testing.T) {
	t.Parallel()
	keys := make([]string, 25)
	for i := range keys {
		keys[i] = `"k` + strconv.Itoa(i) + `":{"x":[1,{"y":"z"}],"w":[]}`
	}
	for _, src := range []string{"{" + strings.Join(keys, ",") + "}", `[[],1,{},2,[],"x",{}]`, `{"a":[[1,2],[3,[4,[5]]]],"b":{"c":{"d":{}}}}`} {
		for _, folded := range []bool{false, true} {
			for width := 12; width <= 60; width++ {
				rows := strip(renderJSONL(src, width, folded, newBlockCache(maxCachedRecords)).lines)
				var flat strings.Builder
				for i, row := range rows {
					if jsonlCells(row) > width {
						t.Fatalf("folded %v, width %d: row %d too wide: %q", folded, width, i, row)
					}
					body := strings.TrimLeft(row[len("#1  "):], " ")
					// Punctuation starts a row only when the row above is full: a
					// token wider than a row is cut by width, and what follows it too.
					full := i > 0 && jsonlCells(rows[i-1]) == width
					if strings.Count(body, `"`)%2 != 0 && !full || !full && (strings.HasPrefix(body, ",") || strings.HasPrefix(body, ":")) {
						t.Fatalf("folded %v, width %d: row %d cuts a token: %q", folded, width, i, rows)
					}
					flat.WriteString(body)
				}
				got := strings.ReplaceAll(flat.String(), " ", "")
				// Open, nothing of the record is left out: the rows are its text.
				if !folded && got != src {
					t.Fatalf("width %d: open record lost text %q", width, got)
				}
				if folded && strings.HasPrefix(src, `{"k0"`) && (!strings.HasPrefix(got, `{"k0":{…2keys},"k1":{…2keys}`) || !strings.HasSuffix(got, "…5more}")) {
					t.Fatalf("width %d: folded record %q", width, got)
				}
			}
		}
	}
}

func TestJSONLOpenAndFolded(t *testing.T) {
	t.Parallel()
	const record = `{"user":{"id":7,"roles":["admin","dev"]},"tags":[],"n":1}`
	for _, tc := range []struct {
		name   string
		src    string
		width  int
		folded bool
		want   string
	}{
		{"fits open", record, 160, false, `#1  {"user": {"id": 7, "roles": ["admin", "dev"]}, "tags": [], "n": 1}`},
		{"fits folded", record, 160, true, `#1  {"user": {…2 keys}, "tags": [], "n": 1}`},
		{"opens what does not fit", record, 54, false, "#1  {\n      \"user\": {\"id\": 7, \"roles\": [\"admin\", \"dev\"]},\n      \"tags\": [],\n      \"n\": 1\n    }"},
		{"opens each level", record, 40, false, "#1  {\n      \"user\": {\n        \"id\": 7,\n        \"roles\": [\"admin\", \"dev\"]\n      },\n      \"tags\": [],\n      \"n\": 1\n    }"},
		{"folded opens the top only", record, 30, true, "#1  {\n      \"user\": {…2 keys},\n      \"tags\": [],\n      \"n\": 1\n    }"},
		{"open shows every member", "[" + strings.Repeat("1,", 24) + "1]", 400, false, "#1  [" + strings.Repeat("1, ", 24) + "1]"},
		{"folded counts past 20", "[" + strings.Repeat("1,", 24) + "1]", 400, true, "#1  [" + strings.Repeat("1, ", 20) + "…5 more]"},
		{"deeper than JSON draws", strings.Repeat("[", 66) + strings.Repeat("]", 66), 400, false, "#1  " + strings.Repeat("[", 64) + "[…1 item]" + strings.Repeat("]", 64)},
		{"long scalar wraps", `"` + strings.Repeat("x", 30) + `"`, 20, false, "#1  \"xxxxxxxxxxxxxxx\n    xxxxxxxxxxxxxxx\""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d := renderJSONL(tc.src, tc.width, tc.folded, newBlockCache(maxCachedRecords))
			if got := strings.Join(strip(d.lines), "\n"); got != tc.want {
				t.Errorf("unexpected preview\n%s", got)
			}
			if len(d.spans) != 1 || d.spans[0].rowTo != len(d.lines) {
				t.Errorf("one record is not one span: %v", d.spans)
			}
		})
	}
}

// Folded, a record keeps only the tokens it draws, so a long one costs a count
// past its first members; open, it keeps them all.
func TestJSONLFoldedKeepsWhatIsDrawn(t *testing.T) {
	t.Parallel()
	members := make([]string, 500)
	for i := range members {
		members[i] = `"k` + strconv.Itoa(i) + `":{"a":[1,2,{"b":"c"}]}`
	}
	line := "{" + strings.Join(members, ",") + "}"
	folded, err := jsonlTokens(line, newJSONInks(), nil, true)
	if err != nil {
		t.Fatal(err)
	}
	// The record, then a key and a folded value for each member shown.
	if want := 1 + 2*maxJSONLMembers; len(folded) != want || folded[0].count != 500 || folded[2].count != 1 {
		t.Fatalf("folded kept %d tokens, want %d; counts %d, %d", len(folded), want, folded[0].count, folded[2].count)
	}
	open, err := jsonlTokens(line, newJSONInks(), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if want := 1 + 500*9; len(open) != want || open[0].end != len(open) {
		t.Fatalf("open kept %d tokens, want %d", len(open), want)
	}
}

func TestJSONLManyLines(t *testing.T) {
	t.Parallel()
	var src strings.Builder
	for i := range 100000 {
		if i == 49999 {
			src.WriteString("{\n")
			continue
		}
		src.WriteString(strconv.Itoa(i) + "\n")
	}
	d := renderJSONL(src.String(), 80, true, newBlockCache(maxCachedRecords))
	if len(d.spans) != 100000 || len(d.lines) != 100000 || d.warn || !slices.Equal(d.notes, []int{49999}) {
		t.Fatalf("%d spans, %d rows, notes %v", len(d.spans), len(d.lines), d.notes)
	}
	rows := strip(d.lines)
	for i, want := range map[int]string{0: "     #1  0", 49998: " #49999  49998", 49999: " #50000  Invalid JSON at column 1", 50000: " #50001  50000", 99999: "#100000  99999"} {
		if rows[i] != want {
			t.Errorf("row %d = %q, want %q", i, rows[i], want)
		}
	}
}

func TestJSONLLineMap(t *testing.T) {
	t.Parallel()
	src := "1\n\"" + strings.Repeat("x", 100) + "\"\n\n{\n3\n"
	d := renderJSONL(src, 24, true, newBlockCache(maxCachedRecords))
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

func TestJSONLCache(t *testing.T) {
	t.Parallel()
	const prefix = "76f\x00" // 80 columns less "#1  ", folded
	cache := newBlockCache(maxCachedRecords)
	renderJSONL("{\"a\":1}\n{\n[2]\n\""+strings.Repeat("x", 300<<10)+"\"\n", 80, true, cache)
	if len(cache.rows) != 3 {
		t.Fatalf("%d entries kept, want 2 records and 1 note", len(cache.rows))
	}
	if _, ok := cache.get("!" + prefix + "{"); !ok {
		t.Fatal("the note is not kept under its own key")
	}
	// A record read again is taken from the cache: rows put in place of the
	// first record and of the note show that neither was read a second time.
	cache.put(prefix+"{\"a\":1}", []string{"from cache"})
	cache.put("!"+prefix+"{", []string{"note from cache"})
	d := renderJSONL("{\"a\":1}\n{\n{\"b\":2}\n[2]\n", 80, true, cache)
	if got := strip(d.lines); got[0] != "#1  from cache" || got[1] != "#2  note from cache" || got[2] != `#3  {"b": 2}` || !slices.Equal(d.notes, []int{1}) {
		t.Fatalf("unexpected preview %q, notes %v", got, d.notes)
	}
	// A line put in the middle is the only one read: the record after it keeps
	// its entry under its new number.
	cache.put(prefix+"[2]", []string{"kept"})
	d = renderJSONL("{\"a\":1}\n{\n{\"b\":2}\n\"new\"\n[2]\n", 80, true, cache)
	if got := strip(d.lines); got[3] != `#4  "new"` || got[4] != "#5  kept" {
		t.Fatalf("unexpected preview after an insert %q", got)
	}
	// More lines than fit the number column make a new width, and the records
	// are drawn again for it.
	d = renderJSONL("{\"a\":1}"+strings.Repeat("\n", 9)+"[2]\n", 80, true, cache)
	if got := strip(d.lines); got[0] != ` #1  {"a": 1}` || got[1] != "#10  [2]" {
		t.Fatalf("unexpected preview with a wider number %q", got)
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
		for i, width := range []int{1, 7, 80, 7, 30} {
			start := time.Now()
			d := renderJSONL(src, width, i%2 == 0, cache)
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
