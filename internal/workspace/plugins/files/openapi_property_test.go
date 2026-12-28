// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

// checkAPIRow checks that a row is text and colors of the preview only, with the
// last color closed.
func checkAPIRow(row string) error {
	if !utf8.ValidString(row) {
		return fmt.Errorf("not UTF-8: %q", row)
	}
	plain := csvColors.ReplaceAllString(row, "")
	if strings.ContainsFunc(plain, func(r rune) bool {
		return r < 0x20 || r >= 0x7f && r <= 0x9f || r >= 0x202a && r <= 0x202e || r == 0x2028 || r == 0x2029
	}) {
		return fmt.Errorf("control in %q", row)
	}
	last := ""
	for _, code := range csvColors.FindAllString(row, -1) {
		last = code
		if code != "\x1b[0m" && code != "\x1b[m" && code != "\x1b[1m" && !strings.HasPrefix(code, "\x1b[38;2;") && !strings.HasPrefix(code, "\x1b[1;38;2;") {
			return fmt.Errorf("a color of the file in %q", row)
		}
	}
	if last != "" && last != "\x1b[0m" && last != "\x1b[m" {
		return fmt.Errorf("color left open in %q", row)
	}
	return nil
}

// checkAPI checks what is true of the summary of any file of that many lines.
func checkAPI(d previewDoc, width, lines int) error {
	if !d.api || !d.discrete || d.warn || d.width != max(width, 1) || len(d.lines) == 0 {
		return fmt.Errorf("api %v, discrete %v, warn %v, width %d, %d rows", d.api, d.discrete, d.warn, d.width, len(d.lines))
	}
	for i, row := range d.lines {
		if err := checkAPIRow(row); err != nil {
			return fmt.Errorf("row %d: %w", i, err)
		}
		// A narrower screen has no room for the text under a method.
		if cells := csvCells(csvColors.ReplaceAllString(row, "")); width >= 20 && cells > width {
			return fmt.Errorf("row %d has %d cells, over %d: %q", i, cells, width, row)
		}
	}
	for i, n := range d.notes {
		if n < 0 || n >= len(d.lines) || i > 0 && n <= d.notes[i-1] {
			return fmt.Errorf("notes out of order or range: %v of %d rows", d.notes, len(d.lines))
		}
	}
	row, line := 0, -1
	for i, s := range d.spans {
		if s.srcFrom <= line || s.srcTo < s.srcFrom || s.srcTo >= lines || s.rowFrom != row || s.rowTo <= s.rowFrom {
			return fmt.Errorf("bad span %d: %v after line %d, row %d, in %d lines", i, s, line, row, lines)
		}
		row, line = s.rowTo, s.srcTo
	}
	if row != len(d.lines) {
		return fmt.Errorf("the spans end at row %d of %d", row, len(d.lines))
	}
	return nil
}

// checkAPIFile checks the preview of a file of either format, as a summary and
// as a tree. The card replaces what is not UTF-8 when it reads a file.
func checkAPIFile(src string, width int) error {
	src = strings.ToValidUTF8(src, "\ufffd")
	for _, format := range []struct {
		kind  previewKind
		today func(string, int) previewDoc
	}{{jsonFormat, renderJSON}, {yamlFormat, renderYAML}} {
		d, tree, today := format.kind.render(src, width, false, nil, nil), format.kind.render(src, width, true, nil, nil), format.today(src, width)
		if d.api != tree.api {
			return fmt.Errorf("the summary is of an API and the tree is not: %v, %v", d.api, tree.api)
		}
		if err := sameDrawing(tree, today); err != nil {
			return fmt.Errorf("tree: %w", err)
		}
		if !d.api {
			if err := sameDrawing(d, today); err != nil {
				return fmt.Errorf("no API: %w", err)
			}
			continue
		}
		if err := checkAPI(d, width, strings.Count(src, "\n")+1); err != nil {
			return err
		}
	}
	return nil
}

// sameDrawing checks that two previews are the same, byte for byte.
func sameDrawing(a, b previewDoc) error {
	switch {
	case !slices.Equal(a.lines, b.lines):
		return fmt.Errorf("other rows: %.300q, want %.300q", a.lines, b.lines)
	case !slices.Equal(a.spans, b.spans):
		return fmt.Errorf("other spans: %v, want %v", a.spans, b.spans)
	case !slices.Equal(a.notes, b.notes) || a.warn != b.warn || a.discrete != b.discrete || a.width != b.width:
		return fmt.Errorf("other notes, warning or width")
	}
	return nil
}

// apiPair is a key of a map and its value, in the order of the source.
type apiPair struct {
	key   string
	value any // []apiPair, []any, string, bool or nil
}

// apiGen makes a description of an API from random choices.
type apiGen struct{ *rand.Rand }

// apiWords are texts with what each format writes in its own way.
var apiWords = []string{
	"List pets", "a", "true", "null", "~", "3", "1.0", "it's: \"x\" # no", "- dash", "* star", "tab\there", "\u6f22\u5b57 \U0001f600", "\\back\\", "  ends  ",
	"\n\nsecond line\nthird", "one\n\ntwo\n", "", " ", "\u001b[2J\u0007x", "{a}", "[b]", "#c", "don't", "\u00e9\u0301", "a\u200bb", "x\r\ny", "\n", "yes", "0x1f", "-", "?", "a: b", "...", "---",
	"long words that wrap" + strings.Repeat(", more of them", 12), strings.Repeat("\u6f22", 70), strings.Repeat("x", 150),
}

// word is one of the texts.
func (g apiGen) word() string { return apiWords[g.IntN(len(apiWords))] }

// some reports true once in n.
func (g apiGen) some(n int) bool { return g.IntN(n) == 0 }

// odd is v, or now and then a value of a shape that is not expected there.
func (g apiGen) odd(v any) any {
	if !g.some(25) {
		return v
	}
	return []any{"text", true, nil, []any{}, []any{"x"}, []apiPair{}, []apiPair{{"y", "z"}}, "3"}[g.IntN(8)]
}

// ref is a map with only a reference.
func (g apiGen) ref() any { return []apiPair{{"$ref", "#/components/x/" + g.word()}} }

// parameters is a list of them, some repeated.
func (g apiGen) parameters() any {
	var all []any
	for range g.IntN(5) {
		if g.some(5) {
			all = append(all, g.ref())
			continue
		}
		p := []apiPair{{"name", g.odd([]string{"id", "q", "page", g.word()}[g.IntN(4)])}, {"in", g.odd([]string{"path", "query", "header", "body", "formData"}[g.IntN(5)])}}
		if g.some(2) {
			p = append(p, apiPair{"required", g.odd(g.some(2))})
		}
		all = append(all, g.odd(p))
	}
	return g.odd(all)
}

// operation is a method of a path.
func (g apiGen) operation() any {
	var op []apiPair
	for _, key := range []string{"summary", "description", "operationId"} {
		if g.some(2) {
			op = append(op, apiPair{key, g.odd(g.word())})
		}
	}
	if g.some(4) {
		op = append(op, apiPair{"deprecated", g.odd(g.some(2))})
	}
	if g.some(2) {
		op = append(op, apiPair{"parameters", g.parameters()})
	}
	if g.some(4) {
		op = append(op, apiPair{"consumes", g.odd([]any{"application/json", g.word()})})
	}
	if g.some(3) {
		body := g.ref()
		if !g.some(3) {
			body = []apiPair{{"content", g.odd([]apiPair{{"application/json", []apiPair{}}, {"text/" + g.word(), nil}})}}
		}
		op = append(op, apiPair{"requestBody", g.odd(body)})
	}
	if !g.some(5) {
		var responses []apiPair
		for _, code := range []string{"200", "404", "5XX", "default", "x-note"} {
			switch g.IntN(4) {
			case 0:
				responses = append(responses, apiPair{code, g.ref()})
			case 1, 2:
				responses = append(responses, apiPair{code, g.odd([]apiPair{{"description", g.odd(g.word())}})})
			}
		}
		op = append(op, apiPair{"responses", g.odd(responses)})
	}
	g.Shuffle(len(op), func(i, j int) { op[i], op[j] = op[j], op[i] })
	return g.odd(op)
}

// paths is a map of them.
func (g apiGen) paths() any {
	var all []apiPair
	for i := range g.IntN(5) {
		var path []apiPair
		for _, key := range []string{"get", "put", "post", "delete", "options", "head", "patch", "trace", "query", "additionalOperations", "x-get", "summary", "servers", "$ref", "parameters"} {
			if !g.some(4) {
				continue
			}
			switch key {
			case "x-get", "summary", "servers":
				path = append(path, apiPair{key, g.word()})
			case "$ref":
				path = append(path, apiPair{key, "#/paths/" + g.word()})
			case "parameters":
				path = append(path, apiPair{key, g.parameters()})
			default:
				path = append(path, apiPair{key, g.operation()})
			}
		}
		name := "/" + strconv.Itoa(i) + g.word()
		if g.some(8) {
			name = "x-" + strconv.Itoa(i)
		}
		all = append(all, apiPair{name, g.odd(path)})
	}
	return g.odd(all)
}

// counted is a map of maps, as the components are.
func (g apiGen) counted() any {
	var all []apiPair
	for i := range g.IntN(4) {
		all = append(all, apiPair{"k" + strconv.Itoa(i), []apiPair{{"type", "object"}}})
	}
	return g.odd(all)
}

// spec is a whole description, of any of the dialects.
func (g apiGen) spec() []apiPair {
	info := apiPair{"info", g.odd([]apiPair{{"title", g.odd(g.word())}, {"version", g.odd(g.word())}})}
	all := []apiPair{info, {"paths", g.paths()}, {"tags", []any{g.word()}}, {"x-root", g.word()}}
	if g.some(3) {
		all = append(all, apiPair{"swagger", "2.0"}, apiPair{"host", g.odd(g.word())}, apiPair{"basePath", g.odd("/v" + g.word())},
			apiPair{"schemes", g.odd([]any{"https", "http"})}, apiPair{"consumes", g.odd([]any{"a/b"})}, apiPair{"definitions", g.counted()}, apiPair{"securityDefinitions", g.counted()}, apiPair{"parameters", g.counted()})
	} else {
		all = append(all, apiPair{"openapi", []string{"3.1.0", "3.2.0"}[g.IntN(2)]}, apiPair{"servers", g.odd([]any{g.odd([]apiPair{{"url", g.odd("https://" + g.word())}, {"description", g.odd(g.word())}})})},
			apiPair{"webhooks", g.paths()}, apiPair{"components", g.odd([]apiPair{{"schemas", g.counted()}, {"x-c", g.counted()}, {"responses", g.counted()}})})
	}
	g.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
	return all
}

// apiQuoted is s between double quotes, with escapes that JSON and YAML share.
func apiQuoted(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < 0x20 || r >= 0x7f && r < 0xa0:
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// apiJSONText writes v as JSON, a key or an item on each line.
func apiJSONText(b *strings.Builder, v any, indent string) {
	list := func(open, end string, n int, item func(int)) {
		b.WriteString(open)
		for i := range n {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString("\n" + indent + "  ")
			item(i)
		}
		if n > 0 {
			b.WriteString("\n" + indent)
		}
		b.WriteString(end)
	}
	switch v := v.(type) {
	case []apiPair:
		list("{", "}", len(v), func(i int) {
			b.WriteString(apiQuoted(v[i].key) + ": ")
			apiJSONText(b, v[i].value, indent+"  ")
		})
	case []any:
		list("[", "]", len(v), func(i int) { apiJSONText(b, v[i], indent+"  ") })
	case string:
		b.WriteString(apiQuoted(v))
	case nil:
		b.WriteString("null")
	default:
		fmt.Fprint(b, v)
	}
}

// scalar is s in one of the ways YAML writes a text on the line of its key.
func (g apiGen) scalar(s string) string {
	safe := s != "" && classify(s) == yamlString && !strings.ContainsFunc(s, func(r rune) bool {
		return r < 0x20 || strings.ContainsRune(":#\"'{}[],&*!|>%@`\\-?.~", r)
	}) && strings.TrimSpace(s) == s
	switch {
	case safe && !g.some(3):
		return s
	case !strings.ContainsFunc(s, func(r rune) bool { return r < 0x20 && r != '\t' }) && g.some(2):
		return "'" + strings.ReplaceAll(s, "'", "''") + "'"
	}
	return apiQuoted(s)
}

// yaml writes v as YAML, after its key or its dash.
func (g apiGen) yaml(b *strings.Builder, v any, indent string) {
	switch v := v.(type) {
	case []apiPair:
		if len(v) == 0 {
			b.WriteString(" {}\n")
			return
		}
		b.WriteString("\n")
		for _, pair := range v {
			if g.some(10) {
				b.WriteString(indent + "# comment\n\n")
			}
			b.WriteString(indent + g.scalar(pair.key) + ":")
			g.yaml(b, pair.value, indent+"  ")
		}
	case []any:
		if len(v) == 0 {
			b.WriteString(" []\n")
			return
		}
		b.WriteString("\n")
		for _, item := range v {
			b.WriteString(indent + "-")
			g.yaml(b, item, indent+"  ")
		}
	case string:
		if half := len(v)/2 + strings.IndexByte(v[len(v)/2:], ' '); classify(v) == yamlString && strings.HasPrefix(v, "long words") && g.some(2) {
			// A line break in a folded text is a space.
			b.WriteString(" >-\n" + indent + "  " + v[:half] + "\n" + indent + "  " + v[half+1:] + "\n")
			return
		}
		lines := strings.Split(strings.TrimSuffix(v, "\n"), "\n")
		if len(lines) > 1 && strings.TrimSpace(lines[len(lines)-1]) != "" && !strings.ContainsAny(v, "\r\t\x1b\x07") {
			b.WriteString(" |\n")
			for _, line := range lines {
				if line != "" {
					line = indent + "  " + line
				}
				b.WriteString(line + "\n")
			}
			return
		}
		b.WriteString(" " + g.scalar(v) + "\n")
	case nil:
		b.WriteString(" null\n")
	default:
		fmt.Fprintf(b, " %v\n", v)
	}
}

// withoutLines is the rows of a preview with the line of each note left out: a
// spec has other lines in each format.
func withoutLines(d previewDoc) string {
	text := strings.Join(d.lines, "\n")
	for {
		before, after, found := strings.Cut(text, "(line ")
		if !found {
			return text
		}
		_, after, _ = strings.Cut(after, ")")
		text = before + "()" + after
	}
}

// The same API written in JSON and in YAML has the same summary, colors too.
func TestOpenAPISameInJSONAndYAML(t *testing.T) {
	t.Parallel()
	for seed := range uint64(400) {
		g := apiGen{rand.New(rand.NewPCG(seed, 7))}
		spec := g.spec()
		var asJSON, asYAML strings.Builder
		apiJSONText(&asJSON, spec, "")
		g.yaml(&asYAML, spec, "")
		// So wide that no note is broken in the middle of its line number.
		for _, width := range []int{5000, 45} {
			var docs [2]previewDoc
			for i, format := range []struct {
				kind previewKind
				src  string
			}{{jsonFormat, asJSON.String()}, {yamlFormat, asYAML.String()}} {
				docs[i] = format.kind.render(format.src, width, false, nil, nil)
				if err := checkAPI(docs[i], width, strings.Count(format.src, "\n")+1); err != nil {
					t.Fatalf("seed %d, format %d at %d: %v\n%s", seed, format.kind, width, err, format.src)
				}
			}
			if width < 5000 {
				continue
			}
			if a, b := withoutLines(docs[0]), withoutLines(docs[1]); a != b {
				t.Fatalf("seed %d: JSON\n%s\nYAML\n%s\nof\n%s", seed, csvColors.ReplaceAllString(a, ""), csvColors.ReplaceAllString(b, ""), asYAML.String())
			}
		}
	}
}

// apiHostile is text meant to break the reader or the drawing.
func apiHostile() map[string]string {
	const head = "openapi: 3.0.0\n"
	many := func(n int, format string) string {
		var b strings.Builder
		for i := range n {
			b.WriteString(strings.ReplaceAll(format, "%d", strconv.Itoa(i)))
		}
		return b.String()
	}
	return map[string]string{
		"only the version":     head,
		"empty parts":          head + "info:\nservers:\npaths:\ncomponents:\nwebhooks:\n",
		"parts are texts":      head + "info: a\nservers: b\npaths: c\ncomponents: d\nwebhooks: e\n",
		"parts are lists":      head + "info: [a]\nservers: [b]\npaths: [c]\ncomponents: [d]\nwebhooks: [e]\n",
		"parts are maps":       head + "info: {a: b}\nservers: {a: b}\npaths: {a: b}\ncomponents: {a: b}\nwebhooks: {a: b}\n",
		"swagger with nothing": "swagger: '2.0'\nhost:\nbasePath:\nschemes:\nparameters:\ndefinitions:\n",
		"swagger odd":          "swagger: '2.0'\nhost: [a]\nbasePath: {a: b}\nschemes: 3\nconsumes: 4\nparameters: 5\ndefinitions: 6\npaths:\n  /a:\n    post:\n      consumes: 7\n      parameters:\n        - in: body\n        - in: body\n          name: b\n",
		"methods odd":          head + "paths:\n  /a:\n    get:\n    put: 1\n    post: []\n    delete: {}\n    GET: {}\n    foo: {}\n    options:\n      summary: x\n",
		"parts odd":            head + "paths:\n  /a:\n    parameters: 1\n    get:\n      parameters: {a: b}\n      requestBody: 2\n      responses: [3]\n    put:\n      parameters: [1, [2], {name: [3]}]\n      requestBody: {content: 4}\n      responses: {200: 5, 300: [6]}\n",
		"not UTF-8":            head + "info:\n  title: \"\xff\xfe\"\npaths:\n  /\xc3:\n    get:\n      summary: \xe6\xbc\n",
		"raw controls":         head + "info:\n  title: a\x1b[2Jb\x07\npaths:\n  /a\x00b:\n    get:\n      summary: 'c\x9bd'\n",
		"marks alone":          head + "info:\n  title: \"\u0301" + strings.Repeat("e\u0301", 300) + "\"\n",
		"long texts":           head + "info:\n  title: " + strings.Repeat("x", 100_000) + "\n  version: " + strings.Repeat("\u6f22", 30_000) + "\npaths:\n  /" + strings.Repeat("a", 50_000) + ":\n    get:\n      summary: " + strings.Repeat("w ", 50_000) + "\n",
		"long codes":           head + "paths:\n  /a:\n    get:\n      parameters:\n        - name: " + strings.Repeat("n", 5_000) + "\n          in: " + strings.Repeat("i", 5_000) + "\n      responses:\n        " + strings.Repeat("4", 5_000) + ":\n          description: " + strings.Repeat("d", 5_000) + "\n",
		"many parameters":      head + "paths:\n  /a:\n    parameters:\n" + many(3_000, "      - {name: p%d, in: query}\n") + "    get:\n      parameters:\n" + many(3_000, "        - {name: p%d, in: query}\n"),
		"many methods":         head + "paths:\n" + many(3_000, "  /a%d:\n    get: {}\n"),
		"blank lines":          strings.Repeat("\n", 30_000) + head + strings.Repeat("#\n", 30_000) + "paths:\n  /a:\n    get: {}\n",
		"errors in JSON":       `{"openapi":"3.0.0","paths":{"/a":{"get":}}}`,
		"deep JSON":            `{"openapi":"3.0.0","paths":` + strings.Repeat(`{"a":`, 70) + "1" + strings.Repeat("}", 70) + "}",
		"deep in JSON":         `{"openapi":"3.0.0","paths":` + strings.Repeat(`{"a":`, 60) + "1" + strings.Repeat("}", 60) + "}",
		"open JSON":            `{"openapi":"3.0.0","paths":` + strings.Repeat("[", 50_000),
		"repeated keys":        `{"openapi":"3.0.0","openapi":"2","paths":{},"paths":{"/a":{"get":{},"get":{"summary":"x"}}}}`,
		"two JSON":             `{"openapi":"3.0.0"} {"openapi":"3.0.0"}`,
	}
}

// apiSeeds are the texts the fuzz starts from.
func apiSeeds() []string {
	seeds := []string{
		apiYAML, apiJSON, "---\n" + apiYAML + "---\n" + apiYAML, "", "openapi", "openapi:", "openapi: 3.", "{\"openapi\"", "\"openapi\"", "{openapi: 3.0.0, info: {title: A}}",
		"swagger: 2.0\nhost: a\nbasePath: /b\nschemes: [http, https]\npaths:\n  /a:\n    post:\n      consumes: [a/b]\n      parameters:\n        - in: body\n          name: c\n      responses: {default: {$ref: x}}\n",
	}
	for _, s := range apiHostile() {
		if len(s) > 2<<10 {
			s = strings.ToValidUTF8(s[:2<<10], "")
		}
		seeds = append(seeds, s)
	}
	for seed := range uint64(12) {
		g := apiGen{rand.New(rand.NewPCG(seed, 9))}
		var asJSON, asYAML strings.Builder
		apiJSONText(&asJSON, g.spec(), "")
		g.yaml(&asYAML, g.spec(), "")
		seeds = append(seeds, asJSON.String(), asYAML.String())
	}
	return seeds
}

func TestOpenAPIHostileFiles(t *testing.T) {
	t.Parallel()
	texts := apiHostile()
	for i, s := range apiSeeds() {
		texts["seed "+strconv.Itoa(i)] = s
	}
	for name, src := range texts {
		for _, width := range []int{1, 7, 20, 52, 157} {
			if len(src) > 8<<10 && width < 20 {
				continue // a row for each character would take most of the time of the test
			}
			if err := checkAPIFile(src, width); err != nil {
				t.Errorf("%s at %d: %v", name, width, err)
			}
		}
	}
}

// Texts that wrap go on under their own start.
func TestOpenAPIWrapsAligned(t *testing.T) {
	t.Parallel()
	long := strings.TrimSpace(strings.Repeat("words that wrap ", 10))
	src := "openapi: 3.0.0\npaths:\n  /a:\n    get:\n      summary: " + long + "\n      responses:\n        default:\n          description: " + long + "\n"
	d := yamlFormat.render(src, 45, false, nil, nil)
	rows, column := summaryRows(d), 0
	for i, row := range rows {
		if at := strings.Index(row, "words"); at >= 0 && (strings.Contains(row, "GET") || strings.Contains(row, "default")) {
			column = at
			continue
		}
		if column > 0 && strings.TrimSpace(row) != "" && len(row)-len(strings.TrimLeft(row, " ")) != column {
			t.Errorf("row %d does not start at column %d: %q", i, column, rows)
		}
	}
	if column == 0 || len(rows) < 10 {
		t.Errorf("nothing wrapped: %q", rows)
	}
}

// The summary stops at its limit wherever it is, and says from which line of the
// source to read on.
func TestOpenAPIStopsAtTheLimit(t *testing.T) {
	t.Parallel()
	for _, src := range []string{apiYAML, apiYAML + "x-end: 1\n", strings.ReplaceAll(apiYAML, "List pets", strings.Repeat("words that wrap ", 12))} {
		docs := splitYAML(src)
		parser := yamlParser{lines: docs[0].lines}
		root := parser.document()
		dialect, version := apiVersion(root)
		spec := readAPI(root, dialect, version)
		const width = 45
		whole := drawAPI(spec, "", width, maxLogRows)
		full := summaryRows(whole)
		if got := summaryRows(drawAPI(spec, "", width, len(full))); !slices.Equal(got, full) {
			t.Errorf("a summary that fits exactly is cut: %q", got)
		}
		for limit := 1; limit < len(full); limit++ {
			d := drawAPI(spec, "", width, limit)
			if err := checkAPI(d, width, strings.Count(src, "\n")+1); err != nil {
				t.Fatalf("limit %d: %v", limit, err)
			}
			rows := summaryRows(d)
			kept := slices.IndexFunc(rows, func(row string) bool { return strings.HasPrefix(row, "OpenAPI preview") })
			if kept < 0 || kept > limit || !slices.Equal(rows[:kept], full[:kept]) {
				t.Errorf("limit %d: %d rows kept, which are not the first: %q", limit, kept, rows)
				continue
			}
			if kept < limit-1 {
				t.Errorf("limit %d: only %d rows kept", limit, kept)
			}
			for i := kept; i < len(rows); i++ {
				if !d.isNote(i) {
					t.Errorf("limit %d: row %d is no note: %q", limit, i, rows[i])
				}
			}
			line, note := 0, strings.Join(rows[kept:], " ")
			if _, err := fmt.Sscanf(note, strings.ReplaceAll(csvLimitNote("OpenAPI", 0), "0", "%d"), &line); err != nil || noSpaces(note) != noSpaces(csvLimitNote("OpenAPI", line)) {
				t.Errorf("limit %d: unexpected note %q: %v", limit, note, err)
				continue
			}
			next := kept
			for next < len(full)-1 && full[next] == "" {
				next++
			}
			if first := int(whole.lineOf(float64(next))) + 1; line != first {
				t.Errorf("limit %d: %d rows kept and read on from line %d, want %d", limit, kept, line, first)
			}
		}
	}
}

func FuzzRenderOpenAPI(f *testing.F) {
	for _, seed := range apiSeeds() {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, src string) {
		if len(src) > 1<<16 {
			return
		}
		for _, width := range []int{1, 7, 20, 52, 120} {
			if err := checkAPIFile(src, width); err != nil {
				t.Fatalf("at %d: %v", width, err)
			}
		}
	})
}
