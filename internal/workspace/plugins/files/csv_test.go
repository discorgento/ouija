// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/discorgento/ouija/internal/theme"
)

var csvColors = regexp.MustCompile("\x1b\\[[0-9;]*m")

// csvPlain is the rows of a preview without their colors.
func csvPlain(d previewDoc) string {
	return csvColors.ReplaceAllString(strings.Join(d.lines, "\n"), "")
}

func TestRenderCSV(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, src, want string }{
		{"header", "nome,idade\nAna,30\nBia,25\n", "#1  nome │ idade\n    ─────┼──────\n#2  Ana  │ 30\n#3  Bia  │ 25"},
		{"numbers are no header", "1,2\n3,4\n", "    1 │ 2\n    ──┼──\n#1  1 │ 2\n#2  3 │ 4"},
		{"delimiter in quotes", "a,\"b,c\"\n", "    1 │ 2\n    ──┼────\n#1  a │ b,c"},
		{"line break in a cell", "a,\"l1\nl2\"\n", "    1 │ 2\n    ──┼──────\n#1  a │ l1⏎l2"},
		{"other field counts", "a,b\n1\n1,2,3\n", "#1  a │ b │ 3\n    ──┼───┼──\n≠2  1 │   │\n    1 field, expected 2\n≠3  1 │ 2 │ 3\n    3 fields, expected 2"},
		{"quote not closed", "a,\"b\n", "#1  Invalid CSV at 1:5: quote not closed"},
		{"wide characters", "\"漢字\",\"😀\"\nab,c\n", "#1  漢字 │ 😀\n    ─────┼───\n#2  ab   │ c"},
		{"emoji that take two cells", "ok,who\n✅,a\n❤️,b\n👍🏽,c\n🇧🇷,d\n", "#1  ok │ who\n    ───┼────\n#2  ✅ │ a\n#3  ❤️ │ b\n#4  👍🏽 │ c\n#5  🇧🇷 │ d"},
		{"empty", "", csvEmptyNote},
		{"only line breaks", "\n\r\n\n", csvEmptyNote},
		{"over the size", strings.Repeat("a", maxRead+1), csvSizeNote},
		{"header alone", "a,b\n", "    1 │ 2\n    ──┼──\n#1  a │ b"},
		{"blank line in the middle", "a,b\n\nc,d\n", "#1  a │ b\n    ──┼──\n#3  c │ d"},
		{"doubled quotes", "a\n\"x \"\"y,z\"\"\"\n", "#1  a\n    ───────\n#2  x \"y,z\""},
		{"empty last field", "a,b\nc,\n", "#1  a │ b\n    ──┼──\n#2  c │"},
		{"empty name", "a,,c\nd,e,f\n", "    1 │ 2 │ 3\n    ──┼───┼──\n#1  a │   │ c\n#2  d │ e │ f"},
		{"index column without a name", ",n\n0,Ana\n", "#1  1 │ n\n    ──┼────\n#2  0 │ Ana"},
		{"words that read as numbers", "nan,inf\nx,y\n", "#1  nan │ inf\n    ────┼────\n#2  x   │ y"},
		{"years are no header", "city,2019\nx,1\n", "    1    │ 2\n    ─────┼─────\n#1  city │ 2019\n#2  x    │ 1"},
		{"title before the header", "Report\na,b\nc,d\n", "    1      │ 2\n    ───────┼──\n≠1  Report │\n    1 field, expected 2\n#2  a      │ b\n#3  c      │ d"},
		{"byte order mark", "\ufeffa,b\nc,d\n", "#1  a │ b\n    ──┼──\n#2  c │ d"},
		{"crlf", "a,b\r\n\"c\r\nd\",e\r\n", "#1  a   │ b\n    ────┼──\n#2  c⏎d │ e"},
		{"lone carriage return is data", "a\rb,c\nd,e\n", "#1  ab │ c\n    ───┼──\n#2  d  │ e"},
		{"tab in a cell", "a\nx\ty\n", "#1  a\n    ───\n#2  x⇥y"},
		{"controls", "a,b\n\x1b[2J,\x1b]0;t\x07\n", "#1  a   │ b\n    ────┼─────\n#2  [2J │ ]0;t"},
		{"byte order mark before a quote", "\ufeff\"a\",b\nc,d\n", "#1  a │ b\n    ──┼──\n#2  c │ d"},
		{"one empty name", "\"\"\nx\ny\n", "    1\n    ─\n#1\n#2  x\n#3  y"},
		{"name of spaces", "a, \nx,y\n", "    1 │ 2\n    ──┼──\n#1  a │\n#2  x │ y"},
		{"index name of spaces", " ,n\n0,Ana\n", "#1  1 │ n\n    ──┼────\n#2  0 │ Ana"},
		{"number with spaces", "a, 1 \nx,y\n", "    1 │ 2\n    ──┼────\n#1  a │  1\n#2  x │ y"},
		{"name of hidden characters", "a,\u200b\nx,y\n", "    1 │ 2\n    ──┼──\n#1  a │\n#2  x │ y"},
		{"not UTF-8", "a\nx\x9b2J\n", "#1  a\n    ────\n#2  x\ufffd2J"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d := renderCSV(tc.src, 80, csvFormat)
			if got := csvPlain(d); got != tc.want {
				t.Errorf("unexpected preview:\n%s\nwant:\n%s", got, tc.want)
			}
			if d.warn != (tc.want == csvEmptyNote || tc.want == csvSizeNote) {
				t.Errorf("warn %v", d.warn)
			}
		})
	}
}

func TestRenderTSV(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, src, want string }{
		{"tabs part and commas do not", "a\tb\n1,5\tx\n", "#1  a   │ b\n    ────┼──\n#2  1,5 │ x"},
		{"quotes", "a\tb\n\"x\ty\"\t\"z\nw\"\n", "#1  a   │ b\n    ────┼────\n#2  x⇥y │ z⏎w"},
		{"error", "a\tb\nc\"\td\n", "    1 │ 2\n    ──┼──\n#1  a │ b\n#2  Invalid TSV at 2:2: quote in an unquoted field"},
		{"empty", "", tsvEmptyNote},
		{"over the size", strings.Repeat("a", maxRead+1), tsvSizeNote},
	} {
		got := csvPlain(renderCSV(tc.src, 80, tsvFormat))
		if got != tc.want {
			t.Errorf("%s: unexpected preview:\n%s\nwant:\n%s", tc.name, got, tc.want)
		}
	}
}

// A record that cannot be read does not take the ones after it away, wherever
// the reader found out.
func TestCSVGoesOnAfterAnError(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, src, want string }{
		{"left open to the end", "a,b\nc,\"d\ne,f\ng,h\n", "#1  a │ b\n    ──┼──\n#2  Invalid CSV at 4:4: quote not closed\n#3  e │ f\n#4  g │ h"},
		{"closed by a later quote", "a,b\nc,\"d\ne,\"f\"\ng,h\n", "#1  a │ b\n    ──┼──\n#2  Invalid CSV at 3:3: text after a closing quote\n#3  e │ f\n#4  g │ h"},
		{"after a lone carriage return", "a,b\nx\r\"y\n", "    1 │ 2\n    ──┼──\n#1  a │ b\n#2  Invalid CSV at 2:3: quote in an unquoted field"},
		{"on one line", "a,b\n\"c\"x,d\ne,f\n", "#1  a │ b\n    ──┼──\n#2  Invalid CSV at 2:3: text after a closing quote\n#3  e │ f"},
		{"bare quote", "a,b\nc\"d,e\nf,g\n", "#1  a │ b\n    ──┼──\n#2  Invalid CSV at 2:2: quote in an unquoted field\n#3  f │ g"},
		{"column in runes", "a,b\n漢字\"d,e\nf,g\n", "#1  a │ b\n    ──┼──\n#2  Invalid CSV at 2:3: quote in an unquoted field\n#3  f │ g"},
		{"after blank lines and crlf", "a,b\r\n\r\nc,\"d\r\n\r\ne,f\r\n", "#1  a │ b\n    ──┼──\n#3  Invalid CSV at 5:4: quote not closed\n#5  e │ f"},
		{"after a second reader began", "\"a\nb,c\nd,\"e\nf,g\n", "    1 │ 2\n    ──┼──\n#1  Invalid CSV at 3:3: text after a closing quote\n#2  b │ c\n#3  Invalid CSV at 4:4: quote not closed\n#4  f │ g"},
		{"nothing read", "\"a\n\"b", "#1  Invalid CSV at 2:1: text after a closing quote\n#2  Invalid CSV at 2:3: quote not closed"},
	} {
		d := renderCSV(tc.src, 80, csvFormat)
		if got := csvPlain(d); got != tc.want {
			t.Errorf("%s: unexpected preview:\n%s\nwant:\n%s", tc.name, got, tc.want)
		}
		for i, row := range strings.Split(csvPlain(d), "\n") {
			if note := strings.Contains(row, "Invalid"); note != d.isNote(i) {
				t.Errorf("%s: row %d is a note: %v", tc.name, i, d.isNote(i))
			}
		}
	}
}

// The table takes the first shape that fits: whole, shrunk, with its separators
// tight, and one field per row.
func TestCSVFitsTheWidth(t *testing.T) {
	t.Parallel()
	const src = "id,name,email,city,total,created_at\n1,Ana Souza,ana.souza@example.com,Recife,199.90,2026-01-10\n"
	for _, tc := range []struct {
		width int
		want  string
	}{
		{80, "#1  id │ name      │ email                 │ city   │ total  │ created_at\n" +
			"    ───┼───────────┼───────────────────────┼────────┼────────┼───────────\n" +
			"#2  1  │ Ana Souza │ ana.souza@example.com │ Recife │ 199.90 │ 2026-01-10"},
		{58, "#1  id │ name     │ email    │ city   │ total  │ created_\n" +
			"       │          │          │        │        │ at\n" +
			"    ───┼──────────┼──────────┼────────┼────────┼─────────\n" +
			"#2  1  │ Ana      │ ana.souz │ Recife │ 199.90 │ 2026-01-\n" +
			"       │ Souza    │ a@exampl │        │        │ 10\n" +
			"       │          │ e.com    │        │        │"},
		{52, "#1  id│name     │email     │city  │total │created_at\n" +
			"    ──┼─────────┼──────────┼──────┼──────┼──────────\n" +
			"#2  1 │Ana Souza│ana.souza@│Recife│199.90│2026-01-10\n" +
			"      │         │example.co│      │      │\n" +
			"      │         │m         │      │      │"},
		{36, "#1  6 columns\n" +
			"#2  id         │ 1\n" +
			"    name       │ Ana Souza\n" +
			"    email      │ ana.souza@example.c\n" +
			"               │ om\n" +
			"    city       │ Recife\n" +
			"    total      │ 199.90\n" +
			"    created_at │ 2026-01-10"},
	} {
		if got := csvPlain(renderCSV(src, tc.width, csvFormat)); got != tc.want {
			t.Errorf("width %d:\n%s\nwant:\n%s", tc.width, got, tc.want)
		}
	}
}

// Nothing of a value is lost and no row is wider than the preview, whatever
// shape the width gives; only the space a row is cut at is left out.
func TestCSVLosesNothing(t *testing.T) {
	t.Parallel()
	const src = "key,note,emoji,long name of a column\nk1,\"two  spaces and a\nbreak\",👨‍👩‍👧👍🏽🇧🇷✅❤️漢字漢字漢字,abcdefghijklmnopqrstuvwxyz0123456789\nk2,x\nk3,a,b,c,extra one\n"
	bare := strings.NewReplacer(" ", "", "\n", "⏎")
	for width := 20; width <= 140; width++ {
		d := renderCSV(src, width, csvFormat)
		plain := csvPlain(d)
		columns := map[int]string{}
		for i, row := range strings.Split(plain, "\n") {
			if n := csvCells(row); n > width {
				t.Fatalf("width %d: row of %d cells %q", width, n, row)
			}
			if strings.HasSuffix(row, " ") {
				t.Fatalf("width %d: row ends with a space %q", width, row)
			}
			if d.isNote(i) {
				continue
			}
			for j, cell := range strings.Split(row, "│") {
				columns[j] += strings.ReplaceAll(cell, " ", "")
			}
		}
		all := ""
		for j := range len(columns) {
			all += columns[j]
		}
		for _, field := range []string{"two  spaces and a\nbreak", "👨‍👩‍👧👍🏽🇧🇷✅❤️漢字漢字漢字", "abcdefghijklmnopqrstuvwxyz0123456789", "extra one", "long name of a column"} {
			if !strings.Contains(all, bare.Replace(field)) {
				t.Fatalf("width %d: %q is not whole in\n%s", width, field, plain)
			}
		}
	}
}

func TestCSVLineMap(t *testing.T) {
	t.Parallel()
	d := renderCSV("a,b\nc,\"l1\nl2\nl3\"\n\ne,f\n", 80, csvFormat)
	want := []span{{0, 0, 0, 2}, {1, 3, 2, 3}, {5, 5, 3, 4}}
	if !d.discrete || !slices.Equal(d.spans, want) {
		t.Fatalf("spans %v, want %v", d.spans, want)
	}
	for line, row := range []float64{0, 2, 2, 2, 2, 3} {
		if got := d.rowOf(float64(line)); got != row {
			t.Errorf("line %d at row %v, want %v", line, got, row)
		}
	}
	for row, line := range []float64{0, 0, 1, 5} {
		if got := d.lineOf(float64(row)); got != line {
			t.Errorf("row %d at line %v, want %v", row, got, line)
		}
	}
	if from, to := d.linesOf(2, 2); from != 2 || to != 4 {
		t.Errorf("row 2 is of lines %d-%d, want 2-4", from, to)
	}
	// The numbers of the columns, when no record names them, belong to the first.
	d = renderCSV("\n1,2\n3,4\n", 80, csvFormat)
	if want := []span{{1, 1, 0, 3}, {2, 2, 3, 4}}; !slices.Equal(d.spans, want) || d.rowOf(1) != 0 {
		t.Errorf("spans %v, want %v", d.spans, want)
	}
	// A record as one field per row keeps all its rows on its lines.
	d = renderCSV("a,b,c,d\n1,\"l1\nl2\",3,4\n5,6,7,8\n", 14, csvFormat)
	if want := []span{{0, 0, 0, 1}, {1, 2, 1, 5}, {3, 3, 5, 9}}; !slices.Equal(d.spans, want) {
		t.Errorf("spans %v, want %v\n%s", d.spans, want, csvPlain(d))
	}
}

func TestCSVManyColumns(t *testing.T) {
	t.Parallel()
	names, values := make([]string, 200), make([]string, 200)
	for i := range names {
		names[i], values[i] = "c"+strconv.Itoa(i), "v"+strconv.Itoa(i)
	}
	d := renderCSV(strings.Join(names, ",")+"\n"+strings.Join(values, ",")+"\n", 52, csvFormat)
	if len(d.lines) != 201 || !strings.HasPrefix(csvPlain(d), "#1  200 columns\n#2  c0   │ v0\n") || !strings.HasSuffix(csvPlain(d), "    c199 │ v199") {
		t.Fatalf("%d rows:\n%s", len(d.lines), csvPlain(d))
	}
}

func TestCSVManyRecords(t *testing.T) {
	t.Parallel()
	d := renderCSV(strings.Repeat("1,2\n", 100000), 52, csvFormat)
	if len(d.spans) != 100000 || len(d.lines) != 100002 || len(d.notes) != 0 {
		t.Fatalf("%d records, %d rows, %d notes", len(d.spans), len(d.lines), len(d.notes))
	}
}

// Past the most rows drawn a note says where to go on in the source.
func TestCSVRowLimit(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, src string
		line      int
	}{
		{"records", strings.Repeat("1\n", maxCSVRows+10), maxCSVRows - 1},
		{"one record", "1\n" + strings.Repeat(",", maxCSVRows+10), 2},
	} {
		d := renderCSV(tc.src, 200, csvFormat)
		last := d.lines[len(d.lines)-1]
		want := csvLimitNote("CSV", tc.line)
		if !strings.HasSuffix(last, want) || !d.isNote(len(d.lines)-1) || len(d.lines) != maxCSVRows+1 {
			t.Errorf("%s: %d rows, last %q, want %q", tc.name, len(d.lines), last, want)
		}
	}
}

// The size drawn is limited too: every row pays for every column, and a name is
// drawn again for each record. The limit is lowered so that small files reach it.
func TestCSVSizeLimit(t *testing.T) {
	t.Parallel()
	const most = 1 << 20
	wide := strings.Repeat("x,", 59) + "x\n"
	tall := "\"" + strings.Repeat("\n", 40000) + "z\""
	marks := "a" + strings.Repeat("\u0301", 5000)
	for _, tc := range []struct {
		name, src string
		width     int
	}{
		{"many columns and short records", wide + strings.Repeat("a\n", 2000), 187},
		{"one tall record", wide + tall + "\n", 187},
		{"one tall name", tall + "," + strings.Repeat("x,", 58) + "x\n" + wide, 187},
		{"long name for each record", marks + strings.Repeat(",abcdefghijkl", 9) + "\n" + strings.Repeat("1,,,,,,,,,\n", 500), 52},
	} {
		table := newCSVTable(readCSV(tc.src, "CSV", ','), "CSV", tc.width)
		if table.most != maxCSVBytes {
			t.Fatalf("a table draws %d bytes, want %d", table.most, maxCSVBytes)
		}
		table.most = most
		d := table.draw()
		size := 0
		for _, row := range d.lines {
			size += len(row)
		}
		last := csvColors.ReplaceAllString(d.lines[len(d.lines)-1], "")
		if size < most/2 || size > most+64<<10 || !d.isNote(len(d.lines)-1) || !strings.HasSuffix(last, "in the source.") {
			t.Errorf("%s: %d bytes in %d rows, last %q", tc.name, size, len(d.lines), last)
		}
	}
}

func TestCSVSizeRead(t *testing.T) {
	t.Parallel()
	if d := renderCSV("a,"+strings.Repeat("x", maxRead-2), 80, csvFormat); d.warn || len(d.spans) != 1 {
		t.Fatal("a file of the most bytes read was refused")
	}
}

func TestCSVLongValue(t *testing.T) {
	t.Parallel()
	for _, value := range []string{strings.Repeat("x", 100000), strings.Repeat("界🙂", 25000)} {
		d := renderCSV("a,b\n1,"+value+"\n", 52, csvFormat)
		got := ""
		for _, row := range strings.Split(csvPlain(d), "\n")[2:] {
			_, cell, _ := strings.Cut(row, "│ ")
			got += cell
		}
		if got != value {
			t.Errorf("a value of %d bytes came back with %d", len(value), len(got))
		}
	}
}

// The narrowest a wide column gets before the next shape is tried, and a name
// takes a third of the width when each field has its row.
func TestCSVLeastWidths(t *testing.T) {
	t.Parallel()
	value := strings.Repeat("x", 20)
	src := "a,b,c\n" + value + "," + value + "," + value + "\n"
	for width, want := range map[int]string{34: "#1  a        │ b        │ c", 33: "#1  a        │b        │c", 24: "#1  a     │b     │c", 23: "#1  3 columns"} {
		if got, _, _ := strings.Cut(csvPlain(renderCSV(src, width, csvFormat)), "\n"); got != want {
			t.Errorf("width %d: %q, want %q", width, got, want)
		}
	}
	d := renderCSV(strings.Repeat("n", 20)+",b,c,d\n"+value+","+value+","+value+",x\n", 25, csvFormat)
	if got := csvPlain(d); !strings.HasPrefix(got, "#1  4 columns\n#2  nnnnnnn │ xxxxxxxxxxx\n    nnnnnnn │ xxxxxxxxx\n    nnnnnn  │\n    b       │ ") {
		t.Errorf("names:\n%s", got)
	}
}

func TestCSVNoteWraps(t *testing.T) {
	t.Parallel()
	d := renderCSV("a,\"b\"c\nd\n", 30, csvFormat)
	if want := []int{2, 3}; !slices.Equal(d.notes, want) || !strings.Contains(csvPlain(d), "#1  Invalid CSV at 1:5: text\n    after a closing quote") {
		t.Fatalf("notes %v, want %v:\n%s", d.notes, want, csvPlain(d))
	}
}

func TestCSVNameColors(t *testing.T) {
	t.Parallel()
	named, number := "\x1b[1m", sgrColor(theme.Gray)
	for _, width := range []int{80, 9} {
		d := renderCSV(",n\nx,y,z\nx,y\nx,y\n", width, csvFormat)
		all := strings.Join(d.lines, "\n")
		if !strings.Contains(all, named+sgrColor(theme.Lavender)+"n\x1b[0m") || !strings.Contains(all, number+"1\x1b[0m") || !strings.Contains(all, number+"3\x1b[0m") {
			t.Errorf("width %d: names are not told from numbers: %q", width, all)
		}
	}
}

// A symbol drawn for a line break has a color, and the same one in the file has none.
func TestCSVBreakIsNotTheSymbol(t *testing.T) {
	t.Parallel()
	d := renderCSV("a\n\"x\ny\"\nx⏎y\n", 80, csvFormat)
	if d.lines[2] == d.lines[3] || !strings.HasSuffix(d.lines[3], "  x⏎y") || !strings.Contains(d.lines[2], "m⏎\x1b[") {
		t.Fatalf("%q %q", d.lines[2], d.lines[3])
	}
}

// The widths are the ones the terminal emulators use, written down here since
// nothing in this file may ask the library that draws the screen.
func TestCSVCells(t *testing.T) {
	t.Parallel()
	for s, want := range map[string]int{
		"": 0, "abc": 3, "é": 1, "e\u0301": 1, "漢字": 4, "한글": 4, "😀": 2, "✅": 2, "❌": 2, "⭐": 2, "❤": 1, "❤️": 2,
		"👍🏽": 2, "✌🏽": 1, "❤️‍🔥": 2, "👨‍👩‍👧": 2, "🇧🇷": 2, "🇧🇷🇵🇹": 4, "🌡": 1, "🌡️": 2, "a👍🏽b": 4, "\n\t": 2, "│": 1, "…": 1, "\ufffd": 1,
	} {
		if got := csvCells(s); got != want {
			t.Errorf("%q takes %d cells, want %d", s, got, want)
		}
	}
}

func TestCSVWrap(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		s     string
		width int
		want  []string
	}{
		{"", 5, []string{""}},
		{"abcde", 5, []string{"abcde"}},
		{"abcdefg", 5, []string{"abcde", "fg"}},
		{"ab cdef", 5, []string{"ab", "cdef"}},
		{"abcde fg", 5, []string{"abcde", "fg"}},
		{"abcde ", 5, []string{"abcde"}},
		{"ab\ncdef", 5, []string{"ab\n", "cdef"}},
		{" abcdefgh", 5, []string{" abcd", "efgh"}},
		{"\nabcdefgh", 5, []string{"\n", "abcde", "fgh"}},
		{"漢字漢", 5, []string{"漢字", "漢"}},
		{"漢字", 1, []string{"漢", "字"}},
		{"👍🏽👍🏽", 3, []string{"👍🏽", "👍🏽"}},
	} {
		if got := csvWrap(nil, tc.s, tc.width); !slices.Equal(got, tc.want) {
			t.Errorf("%q at %d: %q, want %q", tc.s, tc.width, got, tc.want)
		}
	}
}

func FuzzRenderCSV(f *testing.F) {
	for _, seed := range []string{
		"a,b\n1,2\n", "a,\"b\nc,d\n", "\"a\"b\n", "a,\"l1\nl2\"\n", "\n\n", "\ufeffa\r\nb\r", "a\rb", ",,,\n,\n", "\"\"\"\n\"\"\n",
		"a\tb\n\"\t\"\n", "漢字,😀\n", "\x9b2J,\x1b[2J\n", "a\u0301\u0301,\u200d", "🇧🇷🇧,👨‍👩‍👧\n", strings.Repeat("a,", 40),
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, src string) {
		if len(src) > 1<<16 {
			return
		}
		lines := strings.Count(src, "\n") + 1
		for i, width := range []int{1, 7, 30, 52, 120} {
			start := time.Now()
			d := renderCSV(src, width, []previewKind{csvFormat, tsvFormat}[i%2])
			if time.Since(start) > 2*time.Second {
				t.Fatalf("took %v", time.Since(start))
			}
			if strings.ContainsFunc(csvColors.ReplaceAllString(strings.Join(d.lines, ""), ""), func(r rune) bool { return r < 0x20 || r >= 0x7f && r <= 0x9f }) {
				t.Fatal("control in preview")
			}
			row, line := -1, -1
			for _, s := range d.spans {
				if s.rowFrom >= s.rowTo || s.rowTo > len(d.lines) || s.srcFrom > s.srcTo || s.srcTo >= lines ||
					s.srcFrom <= line || row >= 0 && s.rowFrom != row {
					t.Fatalf("bad span %v after row %d and line %d", s, row, line)
				}
				row, line = s.rowTo, s.srcTo
			}
			for i, n := range d.notes {
				if n < 0 || n >= len(d.lines) || i > 0 && n <= d.notes[i-1] {
					t.Fatalf("notes out of order: %v", d.notes)
				}
			}
		}
	})
}
