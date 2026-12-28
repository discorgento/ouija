// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// apiYAML and apiJSON describe one API, and sampleRows is the summary of both.
const (
	apiYAML = `# shop
openapi: 3.0.4
info:
  title: Pets
  version: "1.2"
servers:
  - url: https://pets.example/v1
    description: Live
paths:
  /pets:
    parameters:
      - name: tenant
        in: header
        required: true
    get:
      summary: List pets
      parameters:
        - $ref: '#/components/parameters/Page'
        - name: q
          in: query
      responses:
        "200":
          description: Found
        404:
          $ref: "#/components/responses/Missing"
        default:
          description: Oops
    post:
      deprecated: true
      description: |

        Add a pet.
        At once.
      requestBody:
        content:
          application/json: {}
          text/plain: {}
      responses:
        "500":
          description: Broken
  /pets/{id}:
    delete:
      operationId: dropPet
      responses:
        "204":
          description: Gone
components:
  schemas:
    Pet: {}
    Owner: {}
  parameters:
    Page: {}
`
	apiJSON = `{
  "openapi": "3.0.4",
  "info": { "title": "Pets", "version": "1.2" },
  "servers": [ { "url": "https://pets.example/v1", "description": "Live" } ],
  "paths": {
    "/pets": {
      "parameters": [ { "name": "tenant", "in": "header", "required": true } ],
      "get": {
        "summary": "List pets",
        "parameters": [
          { "$ref": "#/components/parameters/Page" },
          { "name": "q", "in": "query" }
        ],
        "responses": {
          "200": { "description": "Found" },
          "404": { "$ref": "#/components/responses/Missing" },
          "default": { "description": "Oops" }
        }
      },
      "post": {
        "deprecated": true,
        "description": "\nAdd a pet.\nAt once.\n",
        "requestBody": {
          "content": { "application/json": {}, "text/plain": {} }
        },
        "responses": { "500": { "description": "Broken" } }
      }
    },
    "/pets/{id}": {
      "delete": {
        "operationId": "dropPet",
        "responses": { "204": { "description": "Gone" } }
      }
    }
  },
  "components": {
    "schemas": { "Pet": {}, "Owner": {} },
    "parameters": { "Page": {} }
  }
}
`
)

var sampleRows = []string{
	"Pets  1.2  OpenAPI 3.0.4",
	"https://pets.example/v1  Live",
	"",
	"/pets",
	"  GET     List pets",
	"          tenant*  header",
	"          → #/components/parameters/Page",
	"          q  query",
	"          200  Found",
	"          404  → #/components/responses/Missing",
	"          default  Oops",
	"  POST    deprecated  Add a pet.",
	"          tenant*  header",
	"          body  application/json, text/plain",
	"          500  Broken",
	"",
	"/pets/{id}",
	"  DELETE  dropPet",
	"          204  Gone",
	"",
	"components",
	"  schemas  2",
	"  parameters  1",
	"  Open tree to see them.",
}

// apiCard is a card with src in the two columns, rendered.
func apiCard(t *testing.T, name, src string) (*Card, string) {
	t.Helper()
	c, dir, _ := fileCard(t, 160, map[string]string{name: src})
	path := filepath.Join(dir, name)
	takeIn(t, c, path)
	c.setMode(modeSplit)
	if !rendered(c) {
		t.Fatal("no preview asked for")
	}
	return c, path
}

// treeButton is the button that changes the summary for the tree, if there is one.
func treeButton(c *Card) *action {
	for _, a := range c.modeButtons() {
		if a.label == " tree " {
			return &a
		}
	}
	return nil
}

// summaryRows is the rows of the preview without colors nor spaces at their end.
func summaryRows(d previewDoc) []string {
	rows := plainTOMLRows(d)
	for i, row := range rows {
		rows[i] = strings.TrimRight(row, " ")
	}
	return rows
}

// answered hands to the card the render that a key or a button asked for.
func answered(c *Card, cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	deliver(c, cmd())
	return true
}

// typeOver types r over the cells of a line from one column to another.
func typeOver(c *Card, line, from, to int, r rune) {
	c.doc.move(pos{line, from}, false)
	c.doc.move(pos{line, to}, true)
	c.Update(letter(r))
}

func TestOpenAPISummaryIsTheDefault(t *testing.T) {
	files := map[string]string{"a.yaml": apiYAML, "b.yml": apiYAML, "c.YAML": apiYAML, "d.json": apiJSON, "e.JSON": apiJSON}
	c, dir, _ := fileCard(t, 160, files)
	for name := range files {
		takeIn(t, c, filepath.Join(dir, name))
		if c.view() != modeSource || c.showsPreview() || len(c.modeButtons()) != 3 {
			t.Fatalf("%s did not open in source with three buttons", name)
		}
		for _, mode := range []viewMode{modeSplit, modePreview} {
			c.setMode(mode)
			rendered(c)
			if got := summaryRows(*c.pv.doc); !slices.Equal(got, sampleRows) {
				t.Fatalf("%s in mode %d:\n got %q\nwant %q", name, mode, got, sampleRows)
			}
			if !c.pv.doc.api || !c.pv.doc.discrete || c.pv.doc.warn || len(c.pv.doc.notes) > 0 {
				t.Errorf("%s: api %v, discrete %v, warn %v, notes %v", name, c.pv.doc.api, c.pv.doc.discrete, c.pv.doc.warn, c.pv.doc.notes)
			}
			if b := treeButton(c); b == nil || b.main || b.key != "alt+z" || !strings.Contains(screenText(c), " tree ") {
				t.Errorf("%s in mode %d: tree button %+v", name, mode, b)
			}
		}
		c.setMode(modeSource)
		if treeButton(c) != nil {
			t.Errorf("%s: tree button in source", name)
		}
		answered(c, c.Update(alt('z')))
		if c.plugin.folds[filepath.Join(dir, name)] {
			t.Errorf("%s: alt+z changed the preview in source", name)
		}
	}
}

func TestOpenAPIColors(t *testing.T) {
	t.Parallel()
	src := apiYAML + "    X: {}\nwebhooks:\n  ping:\n    put:\n      summary: P\n    patch:\n      summary: H\n    options:\n      summary: O\n"
	d := yamlFormat.render(src, 100, false, nil, nil)
	bold := func(ink string) []string {
		return []string{"\x1b[1m" + ink, ink + "\x1b[1m", "\x1b[1;" + strings.TrimPrefix(ink, "\x1b[")}
	}
	green, amber, red := sgrColor(theme.Green), sgrColor(theme.Amber), sgrColor(theme.Red)
	lavender, orange, gray, pink := sgrColor(theme.Lavender), sgrColor(theme.Orange), sgrColor(theme.Gray), sgrColor(theme.Pink)
	for _, tc := range []struct {
		row, text string
		inks      []string
	}{
		{"/pets", "/pets", bold(lavender)},
		{"  GET", "GET", bold(green)},
		{"  POST", "POST", bold(amber)},
		{"  DELETE", "DELETE", bold(red)},
		{"  PUT", "PUT", bold(orange)},
		{"  PATCH", "PATCH", bold(orange)},
		{"  OPTIONS", "OPTIONS", bold(gray)},
		{"  POST", "deprecated", []string{pink}},
		{"          tenant", "tenant", []string{green}},
		{"          tenant", "*", []string{red}},
		{"          tenant", "header", []string{gray}},
		{"          →", "→", []string{gray}},
		{"          body", "body", []string{pink}},
		{"          200", "200", []string{green}},
		{"          404", "404", []string{amber}},
		{"          404", "→", []string{gray}},
		{"          500", "500", []string{red}},
		{"          default", "default", []string{gray}},
		{"  Open tree", "Open tree", []string{gray}},
	} {
		at := slices.IndexFunc(summaryRows(d), func(row string) bool { return strings.HasPrefix(row, tc.row) })
		if at < 0 {
			t.Errorf("no row starts with %q: %q", tc.row, summaryRows(d))
			continue
		}
		before, _, _ := strings.Cut(d.lines[at], tc.text)
		// The color may start with spaces of the same text.
		before = strings.TrimRight(before, " ")
		if !slices.ContainsFunc(tc.inks, func(ink string) bool { return strings.HasSuffix(before, ink) }) {
			t.Errorf("%q is not in its color: %q", tc.text, d.lines[at])
		}
	}
	at := slices.IndexFunc(summaryRows(d), func(row string) bool { return strings.HasPrefix(row, "  OPTIONS") })
	if at >= 0 && summaryRows(d)[at] != "  OPTIONS O" {
		t.Errorf("OPTIONS is not apart from its text: %q", summaryRows(d)[at])
	}
}

func TestOpenAPITreeButton(t *testing.T) {
	for _, tc := range []struct {
		ext, src string
		today    func(string, int) previewDoc
	}{{".yaml", apiYAML, renderYAML}, {".json", apiJSON, renderJSON}} {
		c, dir, _ := fileCard(t, 160, map[string]string{"a" + tc.ext: tc.src, "b" + tc.ext: tc.src})
		a, b := filepath.Join(dir, "a"+tc.ext), filepath.Join(dir, "b"+tc.ext)
		is := func(when string, tree bool) {
			t.Helper()
			want := sampleRows
			if tree {
				want = summaryRows(tc.today(tc.src, c.pv.doc.width))
			}
			if got := summaryRows(*c.pv.doc); !slices.Equal(got, want) {
				t.Fatalf("%s, %s:\n got %q\nwant %q", tc.ext, when, got, want)
			}
			if button := treeButton(c); button == nil || button.main != tree || !c.pv.doc.api {
				t.Fatalf("%s, %s: button %+v, api %v", tc.ext, when, button, c.pv.doc.api)
			}
		}
		takeIn(t, c, a)
		c.setMode(modeSplit)
		rendered(c)
		is("at first", false)
		if !answered(c, c.Update(alt('z'))) {
			t.Fatalf("%s: alt+z asked for nothing", tc.ext)
		}
		is("after alt+z", true)
		c.setMode(modePreview)
		rendered(c)
		is("alone", true)
		takeIn(t, c, b)
		c.setMode(modeSplit)
		rendered(c)
		is("the other file", false)
		takeIn(t, c, a)
		rendered(c)
		is("back", true)
		if !answered(c, treeButton(c).do()) {
			t.Fatalf("%s: the button asked for nothing", tc.ext)
		}
		is("after the button", false)
	}
}

// The tree has more rows than the summary, so the line at the top stays there
// when one takes the place of the other.
func TestOpenAPITreeKeepsTheLineInView(t *testing.T) {
	var b strings.Builder
	b.WriteString("openapi: 3.1.0\npaths:\n")
	for i := range 200 {
		fmt.Fprintf(&b, "  /p%d:\n    get:\n      summary: S\n      tags:\n        - a\n        - b\n", i)
	}
	c, _ := apiCard(t, "a.yaml", b.String())
	c.setMode(modePreview)
	rendered(c)
	const line = 2 + 6*100 // of the path 100
	c.pv.top = int(c.pv.doc.rowOf(line))
	if got := c.previewPlain(c.pv.top); got != "/p100" {
		t.Fatalf("the row of line %d is %q", line+1, got)
	}
	for _, want := range []string{"  /p100:", "/p100"} {
		if !answered(c, c.Update(alt('z'))) {
			t.Fatal("alt+z asked for nothing")
		}
		c.pv.top = c.previewClamped(c.previewArea(c.areas()).H)
		if got := c.previewPlain(c.pv.top); got != want {
			t.Fatalf("the top is %q, want %q", got, want)
		}
	}
}

// apiOthers are files that describe no API, with their preview of today.
var apiOthers = map[string]struct {
	src  string
	want []string
}{
	"plain.json":     {`{"a":1}`, []string{"{", `  "a": 1`, "}"}},
	"nested.json":    {`{"a":{"openapi":"3.0.0"}}`, []string{"{", `  "a": {`, `    "openapi": "3.0.0"`, "  }", "}"}},
	"list.json":      {`["openapi","swagger"]`, []string{"[", `  "openapi",`, `  "swagger"`, "]"}},
	"word.json":      {`"openapi"`, []string{`"openapi"`}},
	"version2.json":  {`{"openapi":"2.0"}`, []string{"{", `  "openapi": "2.0"`, "}"}},
	"version4.json":  {`{"openapi":"4.0.0"}`, []string{"{", `  "openapi": "4.0.0"`, "}"}},
	"version30.json": {`{"openapi":"30.0"}`, []string{"{", `  "openapi": "30.0"`, "}"}},
	"number.json":    {`{"openapi":3.1}`, []string{"{", `  "openapi": 3.1`, "}"}},
	"swagger1.json":  {`{"swagger":"1.2"}`, []string{"{", `  "swagger": "1.2"`, "}"}},
	"swagger3.json":  {`{"swagger":"3.0"}`, []string{"{", `  "swagger": "3.0"`, "}"}},
	"map.json":       {`{"openapi":{"x":"3.0"}}`, []string{"{", `  "openapi": {`, `    "x": "3.0"`, "  }", "}"}},
	"null.json":      {`{"swagger":null}`, []string{"{", `  "swagger": null`, "}"}},
	"broken.json":    {"{\"openapi\":\"3.0.0\",\n}", []string{"Invalid JSON at 2:1"}},
	"two.json":       {"{\"openapi\":\"3.0.0\"}\n{}", []string{"Invalid JSON at 2:1"}},
	"plain.yaml":     {"a: 1\n", []string{"a: 1"}},
	"nested.yaml":    {"a:\n  openapi: 3.0.0\n", []string{"a:", "  openapi: 3.0.0"}},
	"list.yaml":      {"- openapi: 3.0.0\n", []string{"- openapi: 3.0.0"}},
	"word.yaml":      {"openapi\n", []string{"openapi"}},
	"version2.yaml":  {"openapi: 2.0\n", []string{"openapi: 2.0"}},
	"version30.yaml": {"openapi: 30.0\n", []string{"openapi: 30.0"}},
	"swagger1.yaml":  {"swagger: \"1.2\"\n", []string{`swagger: "1.2"`}},
	"swagger3.yaml":  {"swagger: 3.0\n", []string{"swagger: 3.0"}},
	"empty.yaml":     {"openapi:\nswagger:\n", []string{"openapi:", "swagger:"}},
	"broken.yaml":    {"openapi: 3.0.0\na: [\n", []string{"Invalid YAML at 2:4: unclosed flow collection"}},
	"second.yaml":    {"a: 1\n---\nopenapi: 3.0.0\n", []string{"── document 1 ──", "a: 1", "── document 2 ──", "openapi: 3.0.0"}},
	"lines.jsonl":    {`{"openapi":"3.0.0"}`, []string{`#1  {"openapi": "3.0.0"}`}},
	"config.toml":    {`openapi = "3.0.0"`, []string{`openapi = "3.0.0"`}},
}

func TestOpenAPIOtherFilesAreAsBefore(t *testing.T) {
	files := map[string]string{"api.yaml": apiYAML}
	for name, tc := range apiOthers {
		files[name] = tc.src
	}
	c, dir, _ := fileCard(t, 160, files)
	for name, tc := range apiOthers {
		takeIn(t, c, filepath.Join(dir, "api.yaml"))
		c.setMode(modeSplit)
		rendered(c)
		path := filepath.Join(dir, name)
		takeIn(t, c, path)
		c.setMode(modeSplit)
		if treeButton(c) != nil {
			t.Errorf("%s has the tree button of the file before it", name)
		}
		rendered(c)
		if got := summaryRows(*c.pv.doc); !slices.Equal(got, tc.want) {
			t.Errorf("%s:\n got %q\nwant %q", name, got, tc.want)
		}
		if treeButton(c) != nil || c.pv.doc.api {
			t.Errorf("%s has a tree button", name)
		}
		answered(c, c.Update(alt('z')))
		if folds := c.plugin.folds[path]; folds != (filepath.Ext(name) == ".jsonl") {
			t.Errorf("%s: after alt+z folds is %v", name, folds)
		}
	}
}

func TestOpenAPIVersions(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		kind      previewKind
		src, want string
	}{
		{yamlFormat, "openapi: 3.1\n", "OpenAPI 3.1"},
		{yamlFormat, "openapi: 3.0.0\n", "OpenAPI 3.0.0"},
		{yamlFormat, "openapi: '3.2.0'\n", "OpenAPI 3.2.0"},
		{yamlFormat, "\"openapi\": \"3.1.1\" # x\n", "OpenAPI 3.1.1"},
		{yamlFormat, "x: 1\nopenapi: 3.0.0\n", "OpenAPI 3.0.0"},
		{yamlFormat, "%YAML 1.2\n---\nopenapi: 3.0.0\n", "OpenAPI 3.0.0"},
		{yamlFormat, "swagger: 2.0\n", "Swagger 2.0"},
		{yamlFormat, "swagger: '2.0'\n", "Swagger 2.0"},
		{jsonFormat, `{"openapi":"3.0.0"}`, "OpenAPI 3.0.0"},
		{jsonFormat, `{"x":[],"openapi" : "3.1.0"}`, "OpenAPI 3.1.0"},
		{jsonFormat, `{"swagger":"2.0"}`, "Swagger 2.0"},
		{jsonFormat, `{"swagger":2.0}`, "Swagger 2.0"},
	} {
		d := tc.kind.render(tc.src, 60, false, nil, nil)
		if got := summaryRows(d); !d.api || !slices.Contains(got, tc.want) {
			t.Errorf("%q: api %v, rows %q", tc.src, d.api, got)
		}
		if d = tc.kind.render(tc.src, 60, true, nil, nil); !d.api || slices.Contains(summaryRows(d), tc.want) {
			t.Errorf("%q as a tree: api %v, rows %q", tc.src, d.api, summaryRows(d))
		}
	}
}

// What an operation has of its own takes the place of what its path has, and the
// method query is one only since 3.2.
func TestOpenAPIParametersAndQuery(t *testing.T) {
	const paths = `
paths:
  /a:
    parameters:
      - {name: id, in: query}
      - {name: id, in: header}
      - {name: all, in: query}
    get:
      summary: Read
      parameters:
        - {name: id, in: query, required: true}
    query:
      summary: Search
`
	read := []string{"", "/a", "  GET     Read", "          id  header", "          all  query", "          id*  query"}
	search := []string{"  QUERY   Search", "          id  query", "          id  header", "          all  query"}
	for version, want := range map[string][]string{
		"openapi: 3.1.0": slices.Concat([]string{"OpenAPI 3.1.0"}, read),
		"openapi: 3.2.0": slices.Concat([]string{"OpenAPI 3.2.0"}, read, search),
		"swagger: '2.0'": slices.Concat([]string{"Swagger 2.0"}, read),
	} {
		c, _ := apiCard(t, "a.yaml", version+paths)
		if got := summaryRows(*c.pv.doc); !slices.Equal(got, want) {
			t.Errorf("%s:\n got %q\nwant %q", version, got, want)
		}
		if at := len(want) - 4; at > 6 && !strings.Contains(c.pv.doc.lines[at], sgrColor(theme.Gray)+"QUERY") {
			t.Errorf("QUERY is not gray: %q", c.pv.doc.lines[at])
		}
	}
}

// A file starts and stops being an API while its version is typed.
func TestOpenAPIWhileTyping(t *testing.T) {
	for _, tc := range []struct {
		name, src    string
		line, column int
		tree         func(string, int) previewDoc
	}{
		{"a.yaml", strings.Replace(apiYAML, "3.0.4", "2.0.4", 1), 1, len("openapi: "), renderYAML},
		{"a.json", strings.Replace(apiJSON, "3.0.4", "2.0.4", 1), 1, len(`  "openapi": "`), renderJSON},
	} {
		c, path := apiCard(t, tc.name, tc.src)
		is := func(when string, api, tree bool) {
			t.Helper()
			want := sampleRows
			if !api || tree {
				want = summaryRows(tc.tree(c.doc.String(), c.pv.doc.width))
			}
			if got := summaryRows(*c.pv.doc); !slices.Equal(got, want) {
				t.Fatalf("%s, %s:\n got %q\nwant %q", tc.name, when, got, want)
			}
			if b := treeButton(c); (b != nil) != api || c.pv.doc.api != api || b != nil && b.main != tree {
				t.Fatalf("%s, %s: button %+v, api %v", tc.name, when, b, c.pv.doc.api)
			}
		}
		is("version 2", false, false)
		typeOver(c, tc.line, tc.column, tc.column+1, '3')
		rendered(c)
		is("version 3", true, false)
		answered(c, c.Update(alt('z')))
		is("its tree", true, true)
		typeOver(c, tc.line, tc.column, tc.column+1, '4')
		rendered(c)
		is("version 4", false, false)
		answered(c, c.Update(alt('z')))
		if !c.plugin.folds[path] {
			t.Fatalf("%s: alt+z changed a file that is no API", tc.name)
		}
		typeOver(c, tc.line, tc.column, tc.column+1, '3')
		rendered(c)
		is("version 3 again", true, true)
	}
}

// A moment of invalid text shows the error of today and then the summary is back.
func TestOpenAPIInvalidWhileTyping(t *testing.T) {
	for _, tc := range []struct {
		name, src    string
		line, column int
		want         string
	}{
		{"a.yaml", apiYAML, 4, len(`  version: "1.2"`), "Invalid YAML at 5:12: unclosed quote"},
		{"a.json", apiJSON, 1, len(`  "openapi": "3.0.4",`), "Invalid JSON at 3:3"},
	} {
		c, path := apiCard(t, tc.name, tc.src)
		for _, tree := range []bool{false, true} {
			if tree {
				answered(c, c.Update(alt('z')))
			}
			before := summaryRows(*c.pv.doc)
			c.doc.move(pos{tc.line, tc.column}, false)
			c.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
			rendered(c)
			if got := summaryRows(*c.pv.doc); !slices.Equal(got, []string{tc.want}) || !c.pv.doc.warn {
				t.Fatalf("%s: got %q, warn %v, want %q", tc.name, got, c.pv.doc.warn, tc.want)
			}
			if treeButton(c) != nil {
				t.Errorf("%s: tree button over an error", tc.name)
			}
			answered(c, c.Update(alt('z')))
			if c.plugin.folds[path] != tree {
				t.Errorf("%s: alt+z over an error changed the preview", tc.name)
			}
			c.Update(ctrlKey('z'))
			rendered(c)
			if got := summaryRows(*c.pv.doc); !slices.Equal(got, before) || treeButton(c) == nil {
				t.Fatalf("%s: after undo:\n got %q\nwant %q", tc.name, got, before)
			}
		}
	}
}

func TestOpenAPIEditSaveKeepsTheRest(t *testing.T) {
	crlf := func(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") }
	for _, tc := range []struct {
		name, src string
		line      int
	}{
		{"a.yaml", apiYAML, 15},
		{"crlf.yaml", crlf(apiYAML), 15},
		{"bom.yaml", "\ufeff" + apiYAML, 15},
		{"a.json", apiJSON, 8},
		{"crlf.json", crlf(apiJSON), 8},
	} {
		c, path := apiCard(t, tc.name, tc.src)
		if got := summaryRows(*c.pv.doc); !slices.Equal(got, sampleRows) {
			t.Fatalf("%s:\n got %q\nwant %q", tc.name, got, sampleRows)
		}
		at := strings.Index(c.doc.String(), "List pets")
		at -= strings.LastIndex(c.doc.String()[:at], "\n") + 1
		typeOver(c, tc.line, at, at+1, 'M')
		if !rendered(c) || c.previewPlain(4) != "  GET     Mist pets" {
			t.Fatalf("%s: preview did not follow edit: %q", tc.name, c.previewPlain(4))
		}
		c.Update(ctrlKey('s'))
		saved := read(t, path)
		if saved != strings.Replace(tc.src, "List pets", "Mist pets", 1) {
			t.Fatalf("%s: save changed unrelated bytes", tc.name)
		}
		before, after, changed := strings.Split(tc.src, "\n"), strings.Split(saved, "\n"), 0
		for i := range before {
			if before[i] != after[i] {
				changed++
			}
		}
		if changed != 1 {
			t.Errorf("%s: %d lines changed", tc.name, changed)
		}
	}
}

// Each row is at the line its part starts at; one of a line that is not past the
// last, as a parameter of the path, stays with the row before it.
func TestOpenAPILineMap(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		src   string
		kind  previewKind
		lines []int // the line each row is of; -1 for a blank one
	}{
		"yaml": {apiYAML, yamlFormat, []int{1, 6, -1, 9, 14, 14, 17, 18, 21, 23, 25, 27, 27, 33, 38, -1, 40, 41, 44, -1, 46, 47, 50, 50}},
		"json": {apiJSON, jsonFormat, []int{0, 3, -1, 5, 7, 7, 10, 11, 14, 15, 16, 19, 19, 22, 25, -1, 28, 29, 31, -1, 35, 36, 37, 37}},
	} {
		d := tc.kind.render(tc.src, 60, false, nil, nil)
		if len(d.lines) != len(tc.lines) {
			t.Errorf("%s: %d rows, want %d: %q", name, len(d.lines), len(tc.lines), summaryRows(d))
			continue
		}
		first := map[int]int{}
		for row, line := range tc.lines {
			if line < 0 {
				continue
			}
			if got := d.lineOf(float64(row)); !near(got, float64(line)) {
				t.Errorf("%s: lineOf(%d) = %v, want %d: %q", name, row, got, line, summaryRows(d)[row])
			}
			if _, seen := first[line]; !seen {
				first[line] = row
			}
		}
		at := 0
		for line := range strings.Count(tc.src, "\n") {
			if row, starts := first[line]; starts {
				at = row
			}
			if got := d.rowOf(float64(line)); !near(got, float64(at)) {
				t.Errorf("%s: rowOf(%d) = %v, want %d", name, line, got, at)
			}
		}
	}
}

// What an escape stands for is never sent to the terminal.
func TestOpenAPIHostileEscapes(t *testing.T) {
	const bad = `\u001b[2J\u0007\u001b]52;c;aGk=\u0007\u009b2J\u202e\u001b[31m`
	src := strings.ReplaceAll(`{
 "openapi": "3.0.0@", "info": {"title": "T@", "version": "1@"},
 "servers": [{"url": "http://a@", "description": "D@"}],
 "paths": {"/p@": {"get": {"summary": "S@",
  "parameters": [{"name": "n@", "in": "query@"}, {"$ref": "#/r@"}, 3],
  "requestBody": {"content": {"a/b@": {}}},
  "responses": {"200@": {"description": "R@\n"}, "4@": {"$ref": "#/s@"}, "5": 1}}, "put@": {}},
  "/q@": 7, "/r": {"get": [], "post": {"parameters": {}, "responses": [], "requestBody": "@"}}},
 "webhooks": {"w@": {"post": {"operationId": "o@"}}},
 "components": {"schemas@": {"a": {}}, "x": 3}
}`, "@", bad)
	for _, name := range []string{"a.json", "a.yaml"} {
		text := src
		if name == "a.yaml" {
			text = strings.ReplaceAll(`openapi: "3.0.0"
info: {title: "T@", version: "1@"}
servers:
  - {url: "http://a@", description: 'D'}
paths:
  "/p@":
    get:
      summary: "S@"
      parameters:
        - {name: "n@", in: "query@"}
        - $ref: "#/r@"
      responses:
        "200@": {description: "R@\n"}
  "/q@": 7
components:
  "schemas@": {a: 1}
`, "@", bad)
		}
		c, _ := apiCard(t, name, text)
		doc := *c.pv.doc
		if !doc.api || doc.warn || len(doc.lines) < 8 {
			t.Fatalf("%s: unexpected preview %q", name, summaryRows(doc))
		}
		for i, row := range doc.lines {
			if err := checkAPIRow(row); err != nil {
				t.Errorf("%s: row %d: %v", name, i, err)
			}
		}
		for _, row := range c.drawPreview(c.previewArea(c.areas())) {
			if strings.Contains(row, "\x1b[2J") || strings.Contains(row, "\x1b]") || strings.Contains(row, "\x1b[31m") || strings.Contains(row, "\u009b") {
				t.Errorf("%s: the screen has %q", name, row)
			}
		}
	}
}

func TestOpenAPIManyDocuments(t *testing.T) {
	c, _ := apiCard(t, "a.yaml", "---\n"+apiYAML+"---\nopenapi: 3.1.0\ninfo:\n  title: Second\n")
	want := append([]string{apiManyNote}, sampleRows...)
	if got := summaryRows(*c.pv.doc); !slices.Equal(got, want) {
		t.Fatalf("\n got %q\nwant %q", got, want)
	}
	if !slices.Equal(c.pv.doc.notes, []int{0}) || treeButton(c) == nil {
		t.Errorf("notes %v, button %v", c.pv.doc.notes, treeButton(c))
	}
	if rows := c.drawPreview(c.previewArea(c.areas())); !strings.Contains(rows[0], ui.Paint(theme.Amber).Render(apiManyNote)) {
		t.Errorf("the note is not amber: %q", rows[0])
	}
	answered(c, c.Update(alt('z')))
	if got := summaryRows(*c.pv.doc); got[0] != "── document 1 ──" || !slices.Contains(got, "── document 2 ──") {
		t.Errorf("the tree has not both documents: %q", got)
	}
	c, _ = apiCard(t, "b.yaml", "---\n"+apiYAML+"...\n")
	if got := summaryRows(*c.pv.doc); !slices.Equal(got, sampleRows) {
		t.Errorf("one document with its marks: %q", got)
	}
}

func TestOpenAPIUnexpectedShapes(t *testing.T) {
	c, _ := apiCard(t, "a.yaml", `openapi: 3.0.0
info: none
servers: 3
paths:
  /pets:
    get:
      summary: List
      parameters: many
      responses:
        "200": 5
    put: [1]
    post:
      summary: Add
  /ok:
    get:
      summary: Fine
`)
	plain := summaryRows(*c.pv.doc)
	got, joined := strings.Join(plain, "\n"), noSpaces(strings.Join(plain, ""))
	for _, want := range []string{
		"Unexpected shape in info (line 2).",
		"Unexpected shape in servers (line 3).",
		"Unexpected shape in paths./pets.get.parameters (line 8).",
		"Unexpected shape in paths./pets.get.responses.200 (line 10).",
		"Unexpected shape in paths./pets.put (line 11).",
		"POST Add/ok", "GET Fine",
	} {
		if !strings.Contains(joined, noSpaces(want)) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	amber, _, _ := strings.Cut(ui.Paint(theme.Amber).Render("x"), "x")
	rows := c.drawPreview(c.previewArea(c.areas()))
	for i, row := range plain {
		noted := strings.Contains(row, "Unexpected") || strings.Contains(row, "(line") || strings.HasSuffix(row, "11).")
		if c.pv.doc.isNote(i) != noted || strings.HasPrefix(rows[i], " "+amber) != noted {
			t.Errorf("row %d is a note: %v, drawn as %q", i, c.pv.doc.isNote(i), rows[i])
		}
	}
	if c.pv.doc.warn {
		t.Error("the whole preview is a warning")
	}
}

// What YAML leaves out of a part that is shown has a note, never a silent gap.
func TestOpenAPINotesOfYAML(t *testing.T) {
	c, _ := apiCard(t, "a.yaml", `openapi: 3.0.0
info:
  title: &t Pets
  version: "1"
paths:
  /anchor:
    get: &g
      summary: One
      parameters: *p
      responses:
        "200": *r
  /alias: *a
  /merge:
    <<: *g
    post:
      summary: Add
      description: !x y
`)
	got := strings.Join(summaryRows(*c.pv.doc), "\n")
	for _, want := range []string{"alias", "line 9", "line 11", "/alias", "line 12", "/merge", "line 14", "  POST    Add"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
}

func TestOpenAPITruncatedReader(t *testing.T) {
	for name, tc := range map[string]struct{ src, want string }{
		"a.yaml": {apiYAML + "#" + strings.Repeat("x", maxRead), yamlSizeNote},
		"a.json": {strings.TrimSpace(apiJSON) + strings.Repeat(" ", maxRead), jsonSizeNote},
	} {
		c, _ := apiCard(t, name, tc.src)
		if got := summaryRows(*c.pv.doc); !slices.Equal(got, []string{tc.want}) || !c.pv.doc.warn || c.editing || len(c.raw) == 0 {
			t.Errorf("%s: a file cut short is drawn or edited: %.200q", name, got)
		}
		if treeButton(c) != nil {
			t.Errorf("%s: tree button on a file that is not read", name)
		}
	}
	c, _ := apiCard(t, "b.yaml", apiYAML+"#"+strings.Repeat("x", maxRead-len(apiYAML)-1))
	if got := summaryRows(*c.pv.doc); !slices.Equal(got, sampleRows) {
		t.Errorf("a file of 1 MiB is not drawn: %.200q", got)
	}
}

func TestOpenAPISelectionDoesNotRender(t *testing.T) {
	c, _ := apiCard(t, "a.yaml", apiYAML)
	c.Draw()
	at := c.areas().code
	x, y := at.X+c.gutter(), at.Y
	c.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	c.Update(tea.MouseMotionMsg{X: x + 1, Y: y, Button: tea.MouseLeft})
	if c.previewAsk() != nil {
		t.Fatal("selection requested another render")
	}
}
