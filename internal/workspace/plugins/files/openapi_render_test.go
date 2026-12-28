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

// apiTags are the colors of a summary as short tags: <t> title, <s> green, <n>
// amber, <c> orange, <r> red, <b> pink, <g> gray, in capitals the bold ones of
// the methods, and </> the end of any.
var apiTags = []string{
	"\x1b[1m" + sgrColor(theme.Lavender), "<t>",
	"\x1b[1m" + sgrColor(theme.Green), "<S>", "\x1b[1m" + sgrColor(theme.Amber), "<N>",
	"\x1b[1m" + sgrColor(theme.Orange), "<C>", "\x1b[1m" + sgrColor(theme.Red), "<R>",
	"\x1b[1m" + sgrColor(theme.Gray), "<G>",
	sgrColor(theme.Green), "<s>", sgrColor(theme.Amber), "<n>", sgrColor(theme.Orange), "<c>",
	sgrColor(theme.Red), "<r>", sgrColor(theme.Pink), "<b>", sgrColor(theme.Gray), "<g>", csvReset, "</>",
}

// apiTagged is the rows of a summary with their colors as tags.
func apiTagged(d previewDoc) string {
	return strings.NewReplacer(apiTags...).Replace(strings.Join(d.lines, "\n"))
}

// apiPlain is the rows of a summary without their colors.
func apiPlain(d previewDoc) string {
	pairs := slices.Clone(apiTags)
	for i := 1; i < len(pairs); i += 2 {
		pairs[i] = ""
	}
	return strings.NewReplacer(pairs...).Replace(strings.Join(d.lines, "\n"))
}

// checkAPIDrawing checks the spans, the notes and the rows of a summary.
func checkAPIDrawing(t *testing.T, name string, d previewDoc) {
	t.Helper()
	if !d.api || !d.discrete || d.warn {
		t.Fatalf("%s: api %v, discrete %v, warn %v", name, d.api, d.discrete, d.warn)
	}
	for _, s := range d.spans {
		if s.srcTo != s.srcFrom {
			t.Fatalf("%s: span %+v of more than a line", name, s)
		}
	}
	plain := d
	plain.lines = strings.Split(apiPlain(d), "\n")
	checkTOMLDoc(t, name, plain)
}

// apiSample is a spec with everything that is drawn, on lines in order.
func apiSample() apiSpec {
	return apiSpec{
		dialect: apiOpenAPI, version: "3.0.4", title: "Pet store", release: "1.0.30",
		servers: []apiServer{
			{url: "https://pets.example/v3", text: "Production", line: 5},
			{url: "/v3", line: 7},
			{line: 8, note: "Unexpected shape in servers (line 9)."},
		},
		sections: []apiSection{
			{line: 10, paths: []apiPath{
				{name: "/pets", line: 11, operations: []apiOperation{
					{
						method: "GET", text: "List the pets", line: 12,
						parameters: []apiParameter{
							{name: "tenant", in: "header", required: true, line: 11},
							{name: "limit", in: "query", line: 14},
							{ref: "#/components/parameters/Page", line: 16},
						},
						responses: []apiResponse{
							{code: "200", text: "The pets", line: 18},
							{code: "4XX", text: "Bad request", line: 20},
							{code: "503", ref: "#/components/responses/Down", line: 22},
							{code: "default", text: "Any other", line: 24},
						},
					},
					{
						method: "POST", text: "Add a pet", line: 26, deprecated: true,
						body:      &apiBody{types: []string{"application/json", "text/xml"}, line: 28},
						responses: []apiResponse{{code: "201", line: 30}, {code: "302", text: "See other", line: 31}},
					},
				}},
				{name: "/pets/{id}", line: 33, notes: []string{"! merge key not supported (line 34)"}, operations: []apiOperation{
					{method: "PUT", line: 35, body: &apiBody{ref: "#/components/requestBodies/Pet", line: 36}},
					{method: "PATCH", line: 38, deprecated: true},
					{method: "DELETE", ref: "./delete.yaml", line: 40},
					{method: "OPTIONS", text: "What it takes", line: 42},
					{method: "HEAD", line: 44, notes: []apiNote{{"Unexpected shape in paths./pets/{id}.head (line 45).", 44}}},
				}},
				{name: "/shared", ref: "./shared.yaml", line: 46},
			}},
			{title: "webhooks", line: 50, paths: []apiPath{
				{name: "petAdded", line: 51, operations: []apiOperation{{method: "POST", text: "A pet was added", line: 52}}},
			}},
			{title: "components", line: 60, counts: []apiCount{
				{name: "schemas", count: 12, line: 61}, {name: "parameters", count: 1, line: 90},
				{name: "examples", ref: "./examples.yaml", line: 95},
				{name: "headers", note: "Unexpected shape in components.headers (line 97).", line: 96},
			}},
		},
	}
}

func TestDrawAPI(t *testing.T) {
	t.Parallel()
	want := strings.Join([]string{
		`Only the first document is shown.`,
		`<t>Pet store</>  <n>1.0.30</>  <g>OpenAPI 3.0.4</>`,
		`<s>https://pets.example/v3</>  Production`,
		`<s>/v3</>`,
		`Unexpected shape in servers (line 9).`,
		``,
		`<t>/pets</>`,
		`  <S>GET</>     List the pets`,
		`          <s>tenant</><r>*</>  <g>header</>`,
		`          <s>limit</>  <g>query</>`,
		`          <g>→ #/components/parameters/Page</>`,
		`          <s>200</>  The pets`,
		`          <n>4XX</>  Bad request`,
		`          <r>503</>  <g>→ #/components/responses/Down</>`,
		`          <g>default</>  Any other`,
		`  <N>POST</>    <b>deprecated</>  Add a pet`,
		`          <b>body</>  application/json, text/xml`,
		`          <s>201</>`,
		`          <g>302</>  See other`,
		``,
		`<t>/pets/{id}</>`,
		`  ! merge key not supported (line 34)`,
		`  <C>PUT</>`,
		`          <b>body</>  <g>→ #/components/requestBodies/Pet</>`,
		`  <C>PATCH</>   <b>deprecated</>`,
		`  <R>DELETE</>  <g>→ ./delete.yaml</>`,
		`  <G>OPTIONS</> What it takes`,
		`  <G>HEAD</>`,
		`          Unexpected shape in paths./pets/{id}.head (line 45).`,
		``,
		`<t>/shared</>`,
		`  <g>→ ./shared.yaml</>`,
		``,
		`<t>webhooks</>`,
		``,
		`<t>petAdded</>`,
		`  <N>POST</>    A pet was added`,
		``,
		`<t>components</>`,
		`  schemas  <n>12</>`,
		`  parameters  <n>1</>`,
		`  examples  <g>→ ./examples.yaml</>`,
		`  headers`,
		`  Unexpected shape in components.headers (line 97).`,
		`  <g>Open tree to see them.</>`,
	}, "\n")
	d := drawAPI(apiSample(), apiManyNote, 80, maxLogRows)
	checkAPIDrawing(t, "sample", d)
	if got := apiTagged(d); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if want := []int{0, 4, 21, 28, 43}; !slices.Equal(d.notes, want) {
		t.Errorf("notes at %v, want %v", d.notes, want)
	}
	// Each row to the line that its span starts at. The parameter of the path
	// and the one after it stay in order, and a blank row goes with what is above.
	for row, line := range map[int]int{
		0: 0, 1: 0, 2: 5, 4: 8, 5: 8, 6: 11, 7: 12, 8: 12, 9: 14, 10: 16, 14: 24, 15: 26, 16: 28, 19: 31,
		20: 33, 21: 33, 22: 35, 28: 44, 33: 50, 35: 51, 38: 60, 40: 90, 43: 96, 44: 96,
	} {
		if got := int(d.lineOf(float64(row))); got != line {
			t.Errorf("row %d is at line %d, want %d", row, got, line)
		}
	}
}

func TestDrawAPIHeader(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		spec apiSpec
		want string
	}{
		"nothing":    {apiSpec{dialect: apiOpenAPI, version: "3.1.0"}, `<g>OpenAPI 3.1.0</>`},
		"swagger":    {apiSpec{dialect: apiSwagger, version: "2.0", title: "Pets"}, `<t>Pets</>  <g>Swagger 2.0</>`},
		"no title":   {apiSpec{dialect: apiOpenAPI, version: "3.0.0", release: "v1"}, `<n>v1</>  <g>OpenAPI 3.0.0</>`},
		"bad title":  {apiSpec{dialect: apiOpenAPI, version: "3.0.0", notes: []string{"a", "b"}}, "<g>OpenAPI 3.0.0</>\na\nb"},
		"text alone": {apiSpec{dialect: apiSwagger, version: "2.0", servers: []apiServer{{text: "here"}}}, "<g>Swagger 2.0</>\nhere"},
	} {
		d := drawAPI(tc.spec, "", 60, maxLogRows)
		checkAPIDrawing(t, name, d)
		if got := apiTagged(d); got != tc.want {
			t.Errorf("%s: got %q, want %q", name, got, tc.want)
		}
	}
}

// TestDrawAPINotes checks that a note goes where the part that cannot be read
// would be, and alone when nothing else of it can.
func TestDrawAPINotes(t *testing.T) {
	t.Parallel()
	spec := apiSpec{dialect: apiOpenAPI, version: "3.0.0", sections: []apiSection{
		{line: 3, note: "! merge key not supported (line 4)"},
		{line: 5, paths: []apiPath{{line: 6, notes: []string{"one", "two"}}, {ref: "x.yaml", line: 7}, {name: "/a", line: 9, operations: []apiOperation{{
			method: "GET", line: 10,
			notes:      []apiNote{{"bad parameters", 11}, {"bad body", 14}, {"bad end", 30}},
			parameters: []apiParameter{{name: "p", line: 9}, {line: 12, note: "bad parameter"}},
			body:       &apiBody{line: 16, note: "bad types"},
			responses:  []apiResponse{{ref: "all.yaml", line: 18}, {code: "200", note: "bad text", line: 20}},
		}}}}},
		{title: "components", line: 40, note: "bad components"},
	}}
	want := strings.Join([]string{
		"OpenAPI 3.0.0", "", "! merge key not supported (line 4)", "",
		"  one", "  two", "", "  → x.yaml", "", "/a", "  GET", "          p",
		"          bad parameters", "          bad parameter", "          bad body", "          body", "          bad types",
		"          → all.yaml", "          200", "          bad text", "          bad end", "", "components", "  bad components",
	}, "\n")
	d := drawAPI(spec, "", 60, maxLogRows)
	checkAPIDrawing(t, "notes", d)
	if got := apiPlain(d); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if want := []int{2, 4, 5, 12, 13, 14, 16, 19, 20, 23}; !slices.Equal(d.notes, want) {
		t.Errorf("notes at %v, want %v", d.notes, want)
	}
}

func TestDrawAPIWrapsUnderItsStart(t *testing.T) {
	t.Parallel()
	spec := apiSpec{
		dialect: apiOpenAPI, version: "3.0.0", title: "The store of all the pets there are", release: "2",
		servers: []apiServer{{url: "https://a.example", text: "one two three four five six"}, {url: "https://long.pets.example", text: "one two three"}},
		sections: []apiSection{{line: 1, paths: []apiPath{{name: "/pets/{petId}/uploadImage/of/one/more", line: 1, operations: []apiOperation{{
			method: "GET", text: "Find the pets by status of all", line: 2, deprecated: false,
			parameters: []apiParameter{{name: "a_name_of_twenty_two_c", in: "query", required: true, line: 3}},
			body:       &apiBody{types: []string{"application/json", "application/x-www-form-urlencoded"}, line: 4},
			responses: []apiResponse{
				{code: "200", text: "The pets that were found", line: 5},
				{code: "404", ref: "#/components/responses/NotFound", line: 6},
			},
		}}}}}},
	}
	want := strings.Join([]string{
		"The store of all the pets there are",
		"  2  OpenAPI 3.0.0",
		"https://a.example",
		"  one two three four five six",
		"https://long.pets.example",
		"  one two three",
		"",
		"/pets/{petId}/uploadImage/of/one/mor",
		"e",
		"  GET     Find the pets by status of",
		"          all",
		"          a_name_of_twenty_two_c*",
		"            query",
		// A word longer than a row fills the one it starts on.
		"          body  application/json, ap",
		"                plication/x-www-form",
		"                -urlencoded",
		"          200  The pets that were",
		"               found",
		"          404  → #/components/respon",
		"               ses/NotFound",
	}, "\n")
	d := drawAPI(spec, "", 36, maxLogRows)
	checkAPIDrawing(t, "wrap", d)
	if got := apiPlain(d); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestDrawAPINarrow(t *testing.T) {
	t.Parallel()
	spec := apiSample()
	spec.title = "日本 e\u0301 \U0001f469\u200d\U0001f4bb store"
	squeeze := func(s string) string { return strings.NewReplacer(" ", "", "\n", "").Replace(s) }
	want := squeeze(apiPlain(drawAPI(spec, apiManyNote, 200, maxLogRows)))
	for width := -1; width <= 90; width++ {
		d := drawAPI(spec, apiManyNote, width, maxLogRows)
		checkAPIDrawing(t, fmt.Sprint("width ", width), d)
		if got := squeeze(apiPlain(d)); got != want {
			t.Errorf("width %d: got %q, want %q", width, got, want)
		}
	}
}

// TestDrawAPIRowLimit cuts every kind of row.
func TestDrawAPIRowLimit(t *testing.T) {
	t.Parallel()
	const width = 30
	whole := drawAPI(apiSample(), apiManyNote, width, maxLogRows)
	for limit := 1; limit <= len(whole.lines)+1; limit++ {
		d := drawAPI(apiSample(), apiManyNote, width, limit)
		name := fmt.Sprint("limit ", limit)
		checkAPIDrawing(t, name, d)
		if limit >= len(whole.lines) {
			if !slices.Equal(d.lines, whole.lines) || !slices.Equal(d.notes, whole.notes) {
				t.Errorf("%s: cut a summary of %d rows", name, len(whole.lines))
			}
			continue
		}
		if !slices.Equal(d.lines[:limit], whole.lines[:limit]) {
			t.Errorf("%s: other rows than those of the whole", name)
		}
		last := d.spans[len(d.spans)-1]
		if want := csvWrap(nil, csvLimitNote("OpenAPI", last.srcFrom+1), width); !slices.Equal(d.lines[limit:], want) {
			t.Errorf("%s: ends in %q, want %q", name, d.lines[limit:], want)
		}
		for row := limit; row < len(d.lines); row++ {
			if !d.isNote(row) {
				t.Errorf("%s: row %d of the note is not amber", name, row)
			}
		}
	}
}

// TestDrawAPIRowLimitOutOfOrder checks that the note of the limit sends to the first
// line left out, also when the parts drawn before it come later in the file.
func TestDrawAPIRowLimitOutOfOrder(t *testing.T) {
	t.Parallel()
	spec := apiSpec{dialect: apiOpenAPI, sections: []apiSection{{line: 3, paths: []apiPath{{name: "/a", line: 3, operations: []apiOperation{{
		method: "GET", line: 4,
		parameters: []apiParameter{{name: "p", line: 8}, {name: "q", line: 9}},
		responses:  []apiResponse{{code: "200", line: 5}, {code: "201", line: 6}},
		notes:      []apiNote{{"wrong", 7}},
	}}}}}}}
	// The rows are the header, a blank one, the path, GET, the note, p, q, 200 and 201.
	for limit, line := range map[int]int{4: 5, 5: 5, 6: 5, 7: 5, 8: 6} {
		d := drawAPI(spec, "", 80, limit)
		want := csvWrap(nil, csvLimitNote("OpenAPI", line+1), 80)
		if !slices.Equal(d.lines[limit:], want) {
			t.Errorf("limit %d ends in %q, want %q", limit, d.lines[limit:], want)
		}
	}
}

// TestDrawAPIRowLimitInsideOnePart checks that one long part, or many of a kind,
// stop at the limit as the rest does.
func TestDrawAPIRowLimitInsideOnePart(t *testing.T) {
	t.Parallel()
	const limit, width = 1000, 20
	long := strings.Repeat("a", 1_000_000)
	parameters := make([]apiParameter, 100_000)
	for i := range parameters {
		parameters[i] = apiParameter{name: "p", line: 2 + i}
	}
	operation := func(o apiOperation) apiSpec {
		return apiSpec{sections: []apiSection{{paths: []apiPath{{name: "/", operations: []apiOperation{o}}}}}}
	}
	for name, spec := range map[string]apiSpec{
		"title":      {title: long},
		"server":     {servers: []apiServer{{url: long, text: long}}},
		"text":       operation(apiOperation{text: strings.Repeat("a ", 500_000)}),
		"parameters": operation(apiOperation{parameters: parameters}),
		"types":      operation(apiOperation{body: &apiBody{types: slices.Repeat([]string{"a/b"}, 100_000)}}),
		"reference":  operation(apiOperation{responses: []apiResponse{{ref: long}}}),
		"counts":     {sections: []apiSection{{title: "components", counts: make([]apiCount, 100_000)}}},
	} {
		d := drawAPI(spec, "", width, limit)
		checkAPIDrawing(t, name, d)
		note := csvWrap(nil, csvLimitNote("OpenAPI", d.spans[len(d.spans)-1].srcFrom+1), width)
		if !slices.Equal(d.lines[limit:], note) {
			t.Errorf("%s: ends in %q, want %q", name, d.lines[limit:], note)
		}
	}
}
