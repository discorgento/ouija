// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func bigCard(tb testing.TB) *Card {
	tb.Helper()
	return bigCardOf(tb, "big.go", "\tvalue := compute(a, b)\n")
}

// bigCardOf is a card with a file of 30,000 lines of that text, read.
func bigCardOf(tb testing.TB, name, line string) *Card {
	tb.Helper()
	dir := tb.TempDir()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(strings.Repeat(line, 30000)), 0o600); err != nil {
		tb.Fatal(err)
	}
	card, _ := New().Open(room{dir})
	c := card.(*Card)
	c.listFolder(dir)
	for i, r := range c.items {
		if r.path == path {
			c.markRow(i, 1)
		}
	}
	c.Draw()
	return c
}

// What each letter typed in a big file costs, the screen drawn.
func BenchmarkTypingInABigFile(b *testing.B) {
	c := bigCard(b)
	c.startEdit()
	b.ReportAllocs()
	for b.Loop() {
		c.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
		c.Settle()
		c.Draw()
	}
}

// What each move of the mouse costs while selecting in a big file.
func BenchmarkSelectingInABigFile(b *testing.B) {
	c := bigCard(b)
	a := c.areas()
	c.Update(tea.MouseClickMsg{X: a.code.X + 8, Y: a.code.Y, Button: tea.MouseLeft})
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		i++
		c.Update(tea.MouseMotionMsg{X: a.code.X + 10 + i%5, Y: a.code.Y + 3, Button: tea.MouseLeft})
		c.Draw()
	}
}

// What each letter typed costs in a big Markdown file, whose lines break.
func BenchmarkTypingInABigMarkdownFile(b *testing.B) {
	c := bigCardOf(b, "big.md", strings.Repeat("word ", 30)+"\n")
	c.startEdit()
	b.ReportAllocs()
	for b.Loop() {
		c.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
		c.Settle()
		c.Draw()
	}
}

// What each letter typed costs in the two columns, with the preview rendered
// again: a plan of 50 KB, the size of the ones agents write.
func BenchmarkTypingInTheSplit(b *testing.B) {
	data, err := os.ReadFile("testdata/plan.md")
	if err != nil {
		b.Fatal(err)
	}
	dir := b.TempDir()
	path := filepath.Join(dir, "plan.md")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		b.Fatal(err)
	}
	card, _ := New().Open(sized{room{dir}, 160, nil})
	c := card.(*Card)
	c.listFolder(dir)
	for i, r := range c.items {
		if r.path == path {
			c.markRow(i, 1)
		}
	}
	c.enter()
	c.Update(tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl})
	b.ReportAllocs()
	for b.Loop() {
		c.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
		if cmd := c.previewAsk(); cmd != nil {
			deliver(c, cmd())
		}
		c.Draw()
	}
}

func BenchmarkTypingJSON(b *testing.B) { benchmarkJSON(b, false) }

func BenchmarkSelectingJSON(b *testing.B) { benchmarkJSON(b, true) }

func BenchmarkTypingYAML(b *testing.B) { benchmarkData(b, "bench.yaml", yamlCases, false) }

func BenchmarkSelectingYAML(b *testing.B) { benchmarkData(b, "bench.yaml", yamlCases, true) }

func BenchmarkTypingJSONL(b *testing.B) { benchmarkData(b, "bench.jsonl", jsonlCases, false) }

func BenchmarkSelectingJSONL(b *testing.B) { benchmarkData(b, "bench.jsonl", jsonlCases, true) }

func BenchmarkTypingCSV(b *testing.B) { benchmarkData(b, "bench.csv", csvCases, false) }

func BenchmarkSelectingCSV(b *testing.B) { benchmarkData(b, "bench.csv", csvCases, true) }

func BenchmarkTypingLog(b *testing.B) { benchmarkData(b, "bench.log", logCases, false) }

func BenchmarkSelectingLog(b *testing.B) { benchmarkData(b, "bench.log", logCases, true) }

func BenchmarkTypingTOML(b *testing.B) { benchmarkData(b, "bench.toml", tomlCases, false) }

func BenchmarkSelectingTOML(b *testing.B) { benchmarkData(b, "bench.toml", tomlCases, true) }

func BenchmarkTypingDiff(b *testing.B) { benchmarkData(b, "bench.diff", diffCases, false) }

func BenchmarkSelectingDiff(b *testing.B) { benchmarkData(b, "bench.diff", diffCases, true) }

func BenchmarkTypingOpenAPIInYAML(b *testing.B) { benchmarkData(b, "bench.yaml", apiYAMLCases, false) }

func BenchmarkSelectingOpenAPIInYAML(b *testing.B) {
	benchmarkData(b, "bench.yaml", apiYAMLCases, true)
}

func BenchmarkTypingOpenAPIInJSON(b *testing.B) { benchmarkData(b, "bench.json", apiJSONCases, false) }

func BenchmarkSelectingOpenAPIInJSON(b *testing.B) {
	benchmarkData(b, "bench.json", apiJSONCases, true)
}

// apiHead starts the YAML cases of an API: its first line is "n1", whose digit
// typing toggles.
const apiHead = "n1: 1\nopenapi: 3.0.0\n"

// The hostile cases give one part of the summary as many entries as fit in 1 MiB,
// where a search through the entries before each would cost the square of them.
var apiYAMLCases = []dataCase{
	{"30000_lines", apiHead + "paths:\n" + apiOperations(29997), true},
	{"paths_1MiB", apiRepeat(apiHead+"paths:\n", "  /a%d:\n    get:\n"), true},
	{"one_path_with_everything", apiOnePath(), true},
	{"shared_parameters_in_8_methods", apiEveryMethod(), true},
	{"parameters_of_one_method_1MiB", apiRepeat(apiHead+"paths:\n  /a:\n    get:\n      parameters:\n", "        - {name: p%d, in: query}\n"), true},
	{"responses_1MiB", apiRepeat(apiHead+"paths:\n  /a:\n    get:\n      responses:\n", "        c%d: {description: x}\n"), true},
	{"content_types_1MiB", apiRepeat(apiHead+"paths:\n  /a:\n    post:\n      requestBody:\n        content:\n", "          a/b%d: {}\n"), true},
	{"servers_1MiB", apiRepeat(apiHead+"servers:\n", "  - url: a%d\n"), true},
	{"schemas_1MiB", apiRepeat(apiHead+"components:\n  schemas:\n", "    s%d: {}\n"), true},
	{"kinds_of_components_1MiB", apiRepeat(apiHead+"components:\n", "  k%d: {}\n"), true},
	{"unexpected_shapes_1MiB", apiRepeat(apiHead+"paths:\n", "  /a%d: 1\n"), true},
	{"long_summary_1MiB", apiHead + "paths:\n  /a:\n    get:\n      summary: " + strings.Repeat("word ", maxRead/5-20) + "\n", true},
	{"long_name_1MiB", apiHead + "paths:\n  /" + strings.Repeat("a", maxRead-200) + ":\n    get:\n", true},
	{"long_name_of_notes", apiRepeat(apiHead+"paths:\n  /"+strings.Repeat("a", maxRead/2)+":\n    get:\n      parameters:\n", "        - 1\n"), true},
	{"consumes_in_every_method", apiConsumes(), true},
}

// Each of these has the digit that typing toggles in its first key.
var apiJSONCases = []dataCase{
	{"30000_lines", apiInJSON(`"paths":{`+"\n", 29999, func(i int) string {
		if i%6 != 0 {
			return fmt.Sprintf(`"x-%d":%d`, i, i)
		}
		return fmt.Sprintf(`"/a%d":{"get":{"summary":"Read %d","responses":{"200":{"description":"OK"}}}}`, i, i)
	}, "}"), true},
	{"paths_1MiB", apiInJSON(`"paths":{`, 0, func(i int) string { return fmt.Sprintf(`"/a%d":{"get":{}}`, i) }, "}"), true},
	{"parameters_1MiB", apiInJSON(`"paths":{"/a":{"get":{"parameters":[`, 0, func(i int) string { return fmt.Sprintf(`{"name":"p%d","in":"query"}`, i) }, "]}}}"), true},
	{"responses_1MiB", apiInJSON(`"paths":{"/a":{"get":{"responses":{`, 0, func(i int) string { return fmt.Sprintf(`"c%d":{}`, i) }, "}}}}"), true},
	{"unexpected_shapes_1MiB", apiInJSON(`"paths":{`, 0, func(i int) string { return fmt.Sprintf(`"/a%d":1`, i) }, "}"), true},
	{"numbers_1MiB", apiInJSON(`"x":[`, 0, func(int) string { return "1" }, "]"), true},
	{"nested_1MiB", apiInJSON(`"x":[`, 0, func(int) string { return strings.Repeat("[", 50) + strings.Repeat("]", 50) }, "]"), true},
	{"no_API_1MiB", "[1,\"openapi\"" + strings.Repeat(",1", maxRead/2-10) + "]", true},
}

// apiInJSON is an API in JSON with n items inside open and end, or as many as fit
// in what is read of a file. Its first key has the digit that typing toggles.
func apiInJSON(open string, n int, item func(int) string, end string) string {
	var b strings.Builder
	b.WriteString("\"1\":0,\"openapi\":\"3.0.0\"," + open)
	for i := 0; n == 0 && b.Len() < maxRead-256 || i < n; i++ {
		if i > 0 {
			b.WriteString(",")
			if n > 0 {
				b.WriteString("\n")
			}
		}
		b.WriteString(item(i))
	}
	return "{" + b.String() + end + "}"
}

// apiOperations is about n lines of paths that differ, twelve lines each.
func apiOperations(n int) string {
	var b strings.Builder
	for i := range n / 12 {
		fmt.Fprintf(&b, "  /items%d/{id}:\n    get:\n      summary: Read item %d\n      parameters:\n        - name: id\n          in: path\n          required: true\n      responses:\n        \"200\":\n          description: OK\n        \"404\":\n          $ref: '#/components/responses/Missing'\n", i, i)
	}
	return b.String()
}

// apiRepeat is head and then unit, with a number for its %d, as many times as fit
// in what is read of a file.
func apiRepeat(head, unit string) string {
	var b strings.Builder
	b.WriteString(head)
	for i := 0; b.Len() < maxRead-len(unit)-16; i++ {
		b.WriteString(strings.Replace(unit, "%d", strconv.Itoa(i), 1))
	}
	return b.String()
}

// apiOnePath is a path with every method, each with parameters of its own that
// replace some of those of the path, a body and responses.
func apiOnePath() string {
	var b strings.Builder
	b.WriteString(apiHead + "paths:\n  /a:\n    parameters:\n")
	for i := range 2500 {
		fmt.Fprintf(&b, "      - {name: p%d, in: query}\n", i)
	}
	for _, method := range []string{"get", "put", "post", "delete", "options", "head", "patch", "trace"} {
		fmt.Fprintf(&b, "    %s:\n      requestBody:\n        content: {a/b: x}\n      parameters:\n", method)
		for i := range 1250 {
			fmt.Fprintf(&b, "        - {name: p%d, in: query}\n", 2*i)
		}
		b.WriteString("      responses:\n")
		for i := range 1900 {
			fmt.Fprintf(&b, "        c%d: {description: text}\n", i)
		}
	}
	return b.String()
}

// apiEveryMethod is a path whose parameters take most of 1 MiB, with every method.
func apiEveryMethod() string {
	const methods = "    get: {}\n    put: {}\n    post: {}\n    delete: {}\n    options: {}\n    head: {}\n    patch: {}\n    trace: {}\n"
	return apiRepeat(apiHead+"paths:\n  /a:\n"+methods+"    parameters:\n", "      - {name: p%d, in: query}\n")
}

// apiConsumes is a Swagger 2.0 file whose root has long consumes, which every
// method with a body takes.
func apiConsumes() string {
	types := strings.Repeat("a/b, ", 50_000)
	return apiRepeat("n1: 1\nswagger: '2.0'\nconsumes: ["+types+"c/d]\npaths:\n", "  /a%d:\n    post:\n      parameters: [{in: body}]\n")
}

// Each case starts with "n1", whose digit typing toggles. What is opened on
// every line and never closed would be read to the end of the file each time.
var tomlCases = []dataCase{
	{"30000_lines", "n1 = 1\n" + tomlTables(29999), true},
	{"error_on_line_1", "n1 = 010\n" + tomlTables(29999), true},
	{"short_pairs_1MiB", "n1 = 1\n" + tomlPairs(), true},
	{"one_list_1MiB", "n1 = [" + strings.Repeat("1,", maxRead/2-8) + "]\n", true},
	{"list_not_closed_1MiB", "n1 = [" + strings.Repeat("1,", maxRead/2-8) + "\n", true},
	{"long_string_1MiB", "n1 = \"" + strings.Repeat("x", maxRead-16) + "\"\n", true},
	{"open_inline_tables", tomlRepeat("n1 = 1\n", "a={b={\n"), true},
	{"open_inline_tables_one_line", tomlRepeat("n1 = 1\na=", "{b="), true},
	{"open_lists", tomlRepeat("n1 = 1\n", "a=[\n"), true},
	{"open_lists_with_items", tomlRepeat("n1 = 1\n", "a=[[1],\n"), true},
	{"open_basic_texts", tomlRepeat("n1 = 1\n", "a=\"\"\"\n"), true},
	{"open_literal_texts", tomlRepeat("n1 = 1\n", "a='''\n"), true},
	{"open_texts_in_lists", tomlRepeat("n1 = 1\n", "a=[\"\"\"\"\"\",'''\n"), true},
	{"errors", tomlRepeat("n1 = 1\n", "=\n"), true},
	{"errors_apart", tomlRepeat("n1 = 1\n", "=\na=1\n"), true},
	{"nested_lists", tomlRepeat("n1 = 1\n", "a="+strings.Repeat("[", 32)+"1"+strings.Repeat("]", 32)+"\n"), true},
}

// tomlTables is n lines of tables that differ, ten lines each.
func tomlTables(n int) string {
	var b strings.Builder
	for i := range n {
		if i%10 == 0 {
			fmt.Fprintf(&b, "[table.t%d]\n", i)
			continue
		}
		fmt.Fprintf(&b, "key%d = [%d, \"abc\"] # x\n", i%10, i)
	}
	return b.String()
}

// tomlPairs is short pairs that differ, up to almost what is read of a file.
func tomlPairs() string {
	var b strings.Builder
	for i := 0; b.Len() < maxRead-64; i++ {
		fmt.Fprintf(&b, "k%d=1\n", i)
	}
	return b.String()
}

// tomlRepeat is head and then unit as many times as fit in what is read of a file.
func tomlRepeat(head, unit string) string {
	return head + strings.Repeat(unit, (maxRead-len(head))/len(unit))
}

// Each case starts with "n1", whose digit typing toggles. The lines of one
// letter are more than the rows a log may take.
var logCases = []dataCase{
	{"30000_lines", "n1\n" + logRecords(29999), true},
	{"stack_traces", "n1\n" + logTraces(500, 40), true},
	{"long_line_1MiB", "n1\nERROR " + strings.Repeat("x", maxRead-10) + "\n", true},
	{"short_lines_1MiB", "n1\n" + strings.Repeat("a\n", maxRead/2-2), true},
}

// logRecords is n lines that differ, each with a time and a level.
func logRecords(n int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, "2026-12-27T10:%02d:%02dZ INFO m%d\n", i/60%60, i%60, i)
	}
	return b.String()
}

// logTraces is n errors, each with a stack of that depth under it.
func logTraces(n, depth int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, "2026-12-27 10:00:00,123 ERROR request %d failed\n", i)
		for j := range depth {
			fmt.Fprintf(&b, "\tat com.shop.pay.Gateway.charge(Gateway.java:%d)\n", j)
		}
	}
	return b.String()
}

// Each case starts with "n1", whose digit typing toggles. An open quote reads
// to the end of the file before its record is given up, and one per line makes
// a new reader for each.
var csvCases = []dataCase{
	{"30000_lines", "n1,name,ok,note\n" + csvRecords(29999), true},
	{"long_line_1MiB", "n1,b\n1," + strings.Repeat("x", maxRead-8) + "\n", true},
	{"malformed", "n1,name,ok,note\n\"" + csvRecords(29999), true},
	{"one_field_per_row", "n1,b,c,d,e,f,g,h,i,j,k,l\n" + strings.Repeat("value,value,value,value,value,value,value,value,value,value,value,value\n", 10000), true},
	{"many_columns_short_records", "n1" + strings.Repeat(",x", 16) + "\n" + strings.Repeat("a\n", 500000), true},
	{"open_quote_per_line", "n1,b\n" + strings.Repeat("a,\"b\n", (maxRead-6)/5), true},
}

// csvRecords is n records that differ.
func csvRecords(n int) string {
	var b strings.Builder
	for i := range n {
		id := strconv.Itoa(i)
		b.WriteString(id + ",name " + id + ",true,abc" + strconv.Itoa(i*7) + "\n")
	}
	return b.String()
}

// diffHead starts the diff cases: its first line has a 1, which typing toggles.
const diffHead = "--- a/f1\n+++ b/f\n"

var diffCases = []dataCase{
	{"30000_lines", diffHead + diffBlocks(29998), true},
	// A row for each two bytes, with a background to pad: it ends at the row limit.
	{"short_lines_1MiB", diffHead + "@@ -0,0 +1,524200 @@\n" + strings.Repeat("+\n", 524_200), true},
	{"long_line_1MiB", diffHead + "@@ -0,0 +1 @@\n+" + strings.Repeat("x", maxRead-60) + "\n", true},
	{"tiny_blocks_1MiB", diffHead + strings.Repeat("@@ -1 +1 @@\n-\n+\n", (maxRead-60)/16), true},
	// Each header says more lines than there are, which is a note for each block.
	{"malformed", diffHead + strings.Repeat("@@ -1,9 +1,9 @@\n a\n+b\n", 9999), true},
}

// diffBlocks is n lines of blocks as those of a real patch, ten lines each.
func diffBlocks(n int) string {
	var b strings.Builder
	for i := range n {
		switch i % 10 {
		case 0:
			b.WriteString("@@ -" + strconv.Itoa(i+1) + ",7 +" + strconv.Itoa(i+1) + ",8 @@ func f()\n")
		case 4:
			b.WriteString("-\ttotal += x\n")
		case 5, 6:
			b.WriteString("+\ttotal += x * y\n")
		default:
			b.WriteString(" \tif x > 0 {\n")
		}
	}
	return b.String()
}

// Each case starts with "[1]", whose digit typing toggles. Every case has
// records, so each has spans: an invalid line or one past the limit is a note.
var jsonlCases = []dataCase{
	{"30000_lines", "[1]\n" + jsonlRecords(29999), true},
	{"long_line_200KiB", "[1]\n\"" + strings.Repeat("x", 200<<10) + "\"\n", true},
	{"long_line_1MiB", "[1]\n\"" + strings.Repeat("x", maxRead-8) + "\"\n", true},
	{"malformed", "[1]\n" + jsonlRecords(29998) + "{\n", true},
}

// jsonlRecords is n records that differ, as the lines of a real file do.
func jsonlRecords(n int) string {
	var b strings.Builder
	for i := range n {
		b.WriteString(`{"id":` + strconv.Itoa(i) + `,"ok":true,"n":"abc"}` + "\n")
	}
	return b.String()
}

// What a record put in the middle of a JSON Lines file of 30,000 records costs,
// and taking it out again: four keys, each rendered. The numbers of the records
// after it change, and those records are not read again.
// BenchmarkReadingJSONL reads records with nothing in the cache, as when a
// file is opened, the width changes or it is folded, in both forms.
func BenchmarkReadingJSONL(b *testing.B) {
	var wide strings.Builder
	wide.WriteString("{")
	for i := 0; wide.Len() < 250<<10; i++ {
		if i > 0 {
			wide.WriteString(",")
		}
		wide.WriteString(`"k` + strconv.Itoa(i) + `":{"a":[1,2,{"b":"c"}],"d":null}`)
	}
	wide.WriteString("}\n")
	for _, tc := range []struct{ name, src string }{
		{"30000_lines", jsonlRecords(30000)},
		{"record_250KiB", wide.String()},
	} {
		for _, folded := range []bool{false, true} {
			b.Run(tc.name+"/folded="+strconv.FormatBool(folded), func(b *testing.B) {
				b.ReportAllocs()
				rows := 0
				for b.Loop() {
					rows = len(renderJSONL(tc.src, 48, folded, newBlockCache(maxCachedRecords)).lines)
				}
				b.ReportMetric(float64(rows), "rows")
			})
		}
	}
}

func BenchmarkInsertingJSONLLine(b *testing.B) {
	dir := b.TempDir()
	path := filepath.Join(dir, "bench.jsonl")
	if err := os.WriteFile(path, []byte(jsonlRecords(30000)), 0o600); err != nil {
		b.Fatal(err)
	}
	card, _ := New().Open(sized{room{dir}, 160, nil})
	c := card.(*Card)
	c.show(path, 0)
	c.setMode(modeSplit)
	if !c.editing || !rendered(c) || len(c.pv.doc.spans) != 30000 {
		b.Fatal("unexpected initial preview")
	}
	end := len([]rune(c.doc.lines[14999]))
	b.ReportAllocs()
	for b.Loop() {
		c.doc.move(pos{14999, end}, false)
		for _, key := range []tea.KeyPressMsg{{Code: tea.KeyEnter}, letter('7'), {Code: tea.KeyBackspace}, {Code: tea.KeyBackspace}} {
			c.Update(key)
			if !rendered(c) {
				b.Fatal("missing render")
			}
		}
		if len(c.pv.doc.spans) != 30000 {
			b.Fatal("the record was not taken out")
		}
		c.Draw()
	}
}

type dataCase struct {
	name, src string
	valid     bool
}

// Each case has a 1 in its first line, which typing toggles.
var yamlCases = []dataCase{
	{"open_flow_per_line", "n1: 1\nlist:\n" + strings.Repeat("- [*x\n", (maxRead-14)/6), true},
	{"30000_lines", "n1: 1\nlist:\n" + strings.Repeat("  - key: true\n", 29998), true},
	{"long_value_1MiB", "n1: " + strings.Repeat("x", maxRead-8) + "\n", true},
	{"malformed", "n1: 1\nlist:\n" + strings.Repeat("  - key: true\n", 29997) + "bad\n", false},
	{"quoted_over_30000_lines", "n1: 1\ntext: \"" + strings.Repeat("some words of a text\n  ", 29998) + "\"\n", true},
	{"quote_never_closed", "n1: 1\ntext: \"" + strings.Repeat("some words of a text\n  ", 29998), false},
}

func benchmarkJSON(b *testing.B, selecting bool) {
	benchmarkData(b, "bench.json", []dataCase{
		{"30000_lines", "[1,\n" + strings.Repeat("{\"key\":true},\n", 29998) + "0]", true},
		{"compact_1MiB", `[1,"` + strings.Repeat("x", maxRead-6) + `"]`, true},
		{"malformed", "[1,\n" + strings.Repeat("{\"key\":true},\n", 29998) + "]", false},
	}, selecting)
}

func benchmarkData(b *testing.B, name string, cases []dataCase, selecting bool) {
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			dir := b.TempDir()
			path := filepath.Join(dir, name)
			if err := os.WriteFile(path, []byte(tc.src), 0o600); err != nil {
				b.Fatal(err)
			}
			card, _ := New().Open(sized{room{dir}, 160, nil})
			c := card.(*Card)
			c.show(path, 0)
			c.setMode(modeSplit)
			if !c.editing || !rendered(c) || (len(c.pv.doc.spans) > 0) != tc.valid {
				b.Fatal("unexpected initial preview")
			}
			b.ReportAllocs()
			if selecting {
				c.Draw()
				at := c.areas().code
				x, y := at.X+c.gutter(), at.Y
				c.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
				i := 0
				for b.Loop() {
					i++
					c.Update(tea.MouseMotionMsg{X: x + 1 + i%2, Y: y, Button: tea.MouseLeft})
					if c.previewAsk() != nil {
						b.Fatal("selection requested another render")
					}
					c.Draw()
				}
				return
			}
			b.SetBytes(int64(len(tc.src)))
			digit, at := '2', strings.IndexByte(tc.src, '1')
			for b.Loop() {
				c.doc.move(pos{0, at}, false)
				c.doc.move(pos{0, at + 1}, true)
				c.Update(tea.KeyPressMsg{Code: digit, Text: string(digit)})
				digit = '1' + '2' - digit
				if !rendered(c) {
					b.Fatal("missing render")
				}
				c.Draw()
			}
		})
	}
}
