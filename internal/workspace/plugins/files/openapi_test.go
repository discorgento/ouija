// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// readSpec reads the first document of a YAML file, or a JSON one, as an API.
func readSpec(t *testing.T, src string) apiSpec {
	t.Helper()
	var root yamlNode
	if strings.HasPrefix(src, "{") {
		var ok bool
		if root, ok = apiTree(src); !ok {
			t.Fatalf("not valid JSON: %.200q", src)
		}
	} else {
		parser := yamlParser{lines: splitYAML(src)[0].lines}
		if root = parser.document(); parser.err != nil {
			t.Fatalf("not valid YAML: %s", parser.err.message())
		}
	}
	dialect, version := apiVersion(root)
	if dialect == apiNone {
		t.Fatalf("not an API: %.200q", src)
	}
	return readAPI(root, dialect, version)
}

// readOperation is the first operation of a file.
func readOperation(t *testing.T, src string) apiOperation {
	t.Helper()
	spec := readSpec(t, src)
	if len(spec.sections) == 0 || len(spec.sections[0].paths) == 0 || len(spec.sections[0].paths[0].operations) == 0 {
		t.Fatalf("no operation in %+v", spec)
	}
	return spec.sections[0].paths[0].operations[0]
}

// checkSame fails when two values are not the same.
func checkSame(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %+v\nwant %+v", got, want)
	}
}

const (
	openAPIHead = "openapi: 3.0.4\ninfo: {title: T, version: '1'}\n"
	swaggerHead = "swagger: '2.0'\ninfo: {title: T, version: '1'}\n"
	openAPIGet  = openAPIHead + "paths:\n  /p:\n    get:\n" // its operation starts at line 5
	swaggerPost = swaggerHead + "paths:\n  /p:\n    post:\n"
)

func TestReadOpenAPI(t *testing.T) {
	t.Parallel()
	got := readSpec(t, `openapi: 3.0.4
info:
  title: Pets
  version: 1.0
servers:
- url: https://a.example/v1
  description: |

    Production
    of all
- url: /v2
tags: [{name: a}]
paths:
  x-note: {a: b}
  /pets/{id}:
    summary: not shown
    parameters:
    - {name: id, in: path, required: true}
    get:
      summary: One pet
      deprecated: true
      parameters:
      - name: full
        in: query
      - $ref: '#/components/parameters/Page'
        description: ignored
      responses:
        200: {description: The pet}
        '404':
          $ref: '#/components/responses/Missing'
        default:
          description: |
            Other
            error
        x-more: a
    put:
      description: |

        Change it.
        All of it.
      requestBody:
        content:
          application/json: {schema: {type: object}}
          text/plain: {}
    delete:
      operationId: dropPet
      requestBody: {$ref: '#/components/requestBodies/Why'}
    x-internal: true
components:
  schemas:
    Pet: {type: object}
    Pets: {type: array}
  x-other: {a: b}
  securitySchemes: {}
webhooks:
  newPet:
    post: {summary: Tell}
`)
	id := apiParameter{name: "id", in: "path", required: true, line: 14}
	checkSame(t, got, apiSpec{
		dialect: apiOpenAPI, version: "3.0.4", title: "Pets", release: "1.0",
		servers: []apiServer{{url: "https://a.example/v1", text: "Production", line: 5}, {url: "/v2", line: 10}},
		sections: []apiSection{
			{line: 12, paths: []apiPath{{name: "/pets/{id}", line: 14, operations: []apiOperation{
				{
					method: "GET", text: "One pet", line: 18, deprecated: true,
					parameters: []apiParameter{
						id, {name: "full", in: "query", line: 22}, {ref: "#/components/parameters/Page", line: 24},
					},
					responses: []apiResponse{
						{code: "200", text: "The pet", line: 27},
						{code: "404", ref: "#/components/responses/Missing", line: 28},
						{code: "default", text: "Other", line: 30},
					},
				},
				{
					method: "PUT", text: "Change it.", line: 35, parameters: []apiParameter{id},
					body: &apiBody{types: []string{"application/json", "text/plain"}, line: 40},
				},
				{
					method: "DELETE", text: "dropPet", line: 44, parameters: []apiParameter{id},
					body: &apiBody{ref: "#/components/requestBodies/Why", line: 46},
				},
			}}}},
			{title: "components", line: 48, counts: []apiCount{
				{name: "schemas", count: 2, line: 49}, {name: "securitySchemes", line: 53},
			}},
			{title: "webhooks", line: 54, paths: []apiPath{{name: "newPet", line: 55, operations: []apiOperation{
				{method: "POST", text: "Tell", line: 56},
			}}}},
		},
	})
}

func TestReadSwagger(t *testing.T) {
	t.Parallel()
	got := readSpec(t, `{
  "swagger": "2.0",
  "info": {"title": "Pets", "version": "1"},
  "host": "a.example:80",
  "basePath": "/v1",
  "schemes": ["https", "http", "https"],
  "consumes": ["application/json"],
  "securityDefinitions": {"key": {}},
  "paths": {
    "/pets": {
      "post": {
        "parameters": [
          {"name": "pet", "in": "body", "required": true},
          {"$ref": "#/parameters/Body"},
          {"name": "a", "in": "query"}
        ],
        "responses": {"201": {"description": "Made\nnow"}}
      },
      "put": {
        "consumes": ["text/xml", "text/plain"],
        "parameters": [{"name": "file", "in": "formData"}, {"name": "pet", "in": "body"}]
      },
      "patch": {"consumes": [], "parameters": [{"name": "pet", "in": "body"}]}
    }
  },
  "definitions": {"Pet": {}, "Pets": {}},
  "responses": {"Missing": {}},
  "components": {"schemas": {}},
  "webhooks": {"a": {}}
}`)
	checkSame(t, got, apiSpec{
		dialect: apiSwagger, version: "2.0", title: "Pets", release: "1",
		servers: []apiServer{
			{url: "https://a.example:80/v1", line: 3}, {url: "http://a.example:80/v1", line: 3},
		},
		sections: []apiSection{
			{line: 8, paths: []apiPath{{name: "/pets", line: 9, operations: []apiOperation{
				{
					method: "POST", line: 10,
					parameters: []apiParameter{{ref: "#/parameters/Body", line: 13}, {name: "a", in: "query", line: 14}},
					body:       &apiBody{types: []string{"application/json"}, line: 12},
					responses:  []apiResponse{{code: "201", text: "Made", line: 16}},
				},
				{
					method: "PUT", line: 18,
					parameters: []apiParameter{{name: "file", in: "formData", line: 20}},
					body:       &apiBody{types: []string{"text/xml", "text/plain"}, line: 20},
				},
				{method: "PATCH", line: 22, body: &apiBody{types: []string{}, line: 22}},
			}}}},
			{title: "components", line: 25, counts: []apiCount{
				{name: "securityDefinitions", count: 1, line: 7},
				{name: "definitions", count: 2, line: 25}, {name: "responses", count: 1, line: 26},
			}},
		},
	})
}

// The addresses of Swagger come from three keys, any of which may be missing.
func TestSwaggerServers(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		src  string
		want []apiServer
	}{
		"nothing":    {"", nil},
		"no schemes": {"host: a.example\nbasePath: /v1\n", []apiServer{{url: "a.example/v1", line: 2}}},
		"no host":    {"basePath: /v1\nschemes: [http, https]\n", []apiServer{{url: "/v1", line: 2}}},
		"no base":    {"host: a.example\nschemes: [wss]\n", []apiServer{{url: "wss://a.example", line: 2}}},
		"only schemes": {
			"schemes: [http]\n", nil,
		},
		"unknown scheme": {"host: a.example\nschemes:\n- http\n- gopher\n", []apiServer{
			{url: "http://a.example", line: 2}, {line: 2, note: "Unexpected shape in schemes (line 6)."},
		}},
		"schemes is text": {"host: a.example\nschemes: http\n", []apiServer{
			{url: "a.example", line: 2}, {line: 2, note: "Unexpected shape in schemes (line 4)."},
		}},
		"host is a list": {"host: [a]\nbasePath: /v1\n", []apiServer{
			{url: "/v1", line: 2}, {line: 2, note: "Unexpected shape in host (line 3)."},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkSame(t, readSpec(t, swaggerHead+c.src).servers, c.want)
		})
	}
}

// A parameter of an operation takes the place of one of its path with the same
// name in the same place, and no other.
func TestParametersOfPath(t *testing.T) {
	t.Parallel()
	spec := readSpec(t, openAPIHead+`paths:
  /p:
    get:
      parameters:
      - {name: a, in: query, required: true}
      - {name: b, in: header}
    head: {summary: none of its own}
    trace: {parameters: []}
    parameters:
    - {name: a, in: query}
    - {name: b, in: query}
    - $ref: '#/x'
`)
	path := spec.sections[0].paths[0]
	b, ref := apiParameter{name: "b", in: "query", line: path.line}, apiParameter{ref: "#/x", line: path.line}
	checkSame(t, path.operations[0].parameters, []apiParameter{
		b, ref, {name: "a", in: "query", required: true, line: 6}, {name: "b", in: "header", line: 7},
	})
	all := []apiParameter{{name: "a", in: "query", line: path.line}, b, ref}
	checkSame(t, path.operations[1].parameters, all)
	checkSame(t, path.operations[2].parameters, all)
	if &path.operations[1].parameters[0] != &path.operations[2].parameters[0] {
		t.Error("the parameters of the path are copied for each operation")
	}
}

// The body of a path of Swagger is of the operations that have none.
func TestSwaggerBodyOfPath(t *testing.T) {
	t.Parallel()
	path := readSpec(t, swaggerHead+`consumes: [text/root]
paths:
  /p:
    post: {consumes: [text/own]}
    put:
      parameters:
      - {name: own, in: body}
      - {name: more, in: body}
    parameters:
    - {name: "", in: body}
`).sections[0].paths[0]
	checkSame(t, path.operations[0].body, &apiBody{types: []string{"text/own"}, line: path.line})
	checkSame(t, path.operations[1].body, &apiBody{types: []string{"text/root"}, line: 8})
	checkSame(t, path.operations[1].notes, []apiNote{{"Unexpected shape in paths./p.put.parameters (line 10).", 9}})
}

// What is not as the format says is noted in its place, and the rest is read.
func TestUnexpectedShapes(t *testing.T) {
	t.Parallel()
	const at = "Unexpected shape in paths./p.get"
	for name, c := range map[string]struct {
		src  string
		want apiOperation
	}{
		"operation is text": {"      hello\n", apiOperation{notes: []apiNote{{at + " (line 5).", 4}}}},
		"operation is null": {"", apiOperation{}},
		"summary is a map": {"      summary: {a: b}\n      operationId: id\n", apiOperation{
			text: "id", notes: []apiNote{{at + ".summary (line 6).", 5}},
		}},
		"parameters is a map": {"      parameters: {name: a}\n      responses: {200: {description: ok}}\n", apiOperation{
			notes:     []apiNote{{at + ".parameters (line 6).", 5}},
			responses: []apiResponse{{code: "200", text: "ok", line: 6}},
		}},
		"parameters is a ref": {"      parameters: {$ref: a.yaml}\n", apiOperation{
			parameters: []apiParameter{{ref: "a.yaml", line: 5}},
		}},
		"items of parameters": {"      parameters:\n      - text\n      -\n      - in: query\n      - name: [a]\n      - name: b\n", apiOperation{
			parameters: []apiParameter{
				{line: 6, note: at + ".parameters (line 7)."},
				{line: 7, note: at + ".parameters (line 8)."},
				{line: 8, in: "query", note: at + ".parameters (line 9)."},
				{line: 9, note: at + ".parameters.name (line 10)."},
				{line: 10, name: "b"},
			},
		}},
		"body is a list": {"      requestBody: [a]\n", apiOperation{
			body: &apiBody{line: 5, note: at + ".requestBody (line 6)."},
		}},
		"body is null":    {"      requestBody:\n", apiOperation{}},
		"body is empty":   {"      requestBody: {}\n", apiOperation{body: &apiBody{line: 5}}},
		"content is text": {"      requestBody: {content: a}\n", apiOperation{body: &apiBody{line: 5, note: at + ".requestBody.content (line 6)."}}},
		"responses is a list": {"      responses: [a]\n", apiOperation{
			notes: []apiNote{{at + ".responses (line 6).", 5}},
		}},
		"a response": {"      responses:\n        200: ok\n        201:\n        202: {description: [a]}\n        203: {$ref: [a]}\n        $ref: b.yaml\n", apiOperation{
			responses: []apiResponse{
				{code: "200", line: 6, note: at + ".responses.200 (line 7)."},
				{code: "201", line: 7},
				{code: "202", line: 8, note: at + ".responses.202.description (line 9)."},
				{code: "203", line: 9, note: at + ".responses.203.$ref (line 10)."},
				{ref: "b.yaml", line: 10},
			},
		}},
		"operation is a ref": {"      $ref: a.yaml\n      summary: no\n", apiOperation{ref: "a.yaml"}},
		"notes by line": {"      responses: a\n      parameters: a\n      summary: [a]\n", apiOperation{notes: []apiNote{
			{at + ".responses (line 6).", 5}, {at + ".parameters (line 7).", 6}, {at + ".summary (line 8).", 7},
		}}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c.want.method, c.want.line = "GET", 4
			checkSame(t, readOperation(t, openAPIGet+c.src), c.want)
		})
	}
}

// The root and what is right under it have notes too, never the whole preview.
func TestUnexpectedRoot(t *testing.T) {
	t.Parallel()
	const head = "openapi: 3.1.0\n"
	for name, c := range map[string]struct {
		src  string
		want apiSpec
	}{
		"nothing":        {"", apiSpec{}},
		"nulls":          {"info:\nservers:\npaths:\ncomponents:\nwebhooks:\n", apiSpec{}},
		"empty":          {"info: {}\nservers: []\npaths: {}\ncomponents: {}\n", apiSpec{}},
		"info is a list": {"info: [a]\n", apiSpec{notes: []string{"Unexpected shape in info (line 2)."}}},
		"title is a map": {"info:\n  title: {a: b}\n  version: 2\n", apiSpec{
			release: "2", notes: []string{"Unexpected shape in info.title (line 3)."},
		}},
		"servers": {"servers: a\n", apiSpec{servers: []apiServer{{line: 1, note: "Unexpected shape in servers (line 2)."}}}},
		"a server": {"servers:\n- a\n- {description: b}\n", apiSpec{servers: []apiServer{
			{line: 2, note: "Unexpected shape in servers (line 3)."},
			{line: 3, text: "b", note: "Unexpected shape in servers (line 4)."},
		}}},
		"empty address":   {"servers:\n- url: ''\n- {url: '', description: Here}\n", apiSpec{servers: []apiServer{{line: 3, text: "Here"}}}},
		"paths is a list": {"paths: [a]\n", apiSpec{sections: []apiSection{{line: 1, note: "Unexpected shape in paths (line 2)."}}}},
		"paths is a ref": {"paths: {$ref: a.yaml}\n", apiSpec{sections: []apiSection{
			{line: 1, paths: []apiPath{{ref: "a.yaml", line: 1}}},
		}}},
		"a path": {"paths:\n  /a: b\n  /c:\n  /d:\n    $ref: e.yaml\n    parameters: f\n    get:\n", apiSpec{sections: []apiSection{
			{line: 1, paths: []apiPath{
				{name: "/a", line: 2, notes: []string{"Unexpected shape in paths./a (line 3)."}},
				{name: "/c", line: 3},
				{
					name: "/d", ref: "e.yaml", line: 4, notes: []string{"Unexpected shape in paths./d.parameters (line 7)."},
					operations: []apiOperation{{method: "GET", line: 7}},
				},
			}},
		}}},
		"components": {"components:\n  schemas: {$ref: a.yaml}\n  links: a\n  headers:\n  examples: {b: c}\n", apiSpec{sections: []apiSection{
			{title: "components", line: 1, counts: []apiCount{
				{name: "schemas", ref: "a.yaml", line: 2},
				{name: "links", line: 3, note: "Unexpected shape in components.links (line 4)."},
				{name: "headers", line: 4}, {name: "examples", count: 1, line: 5},
			}},
		}}},
		"servers after paths": {"paths: {/a: {}}\nservers:\n- url: /b\n", apiSpec{
			servers:  []apiServer{{url: "/b"}},
			sections: []apiSection{{line: 1, paths: []apiPath{{name: "/a", line: 1}}}},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c.want.dialect, c.want.version = apiOpenAPI, "3.1.0"
			checkSame(t, readSpec(t, head+c.src), c.want)
		})
	}
}

// What the YAML reader leaves out is said where it would be.
func TestNotesOfYAML(t *testing.T) {
	t.Parallel()
	spec := readSpec(t, `openapi: 3.0.0
info: &info
  title: !!str A
  version: one
    two
<<: *all
paths:
  <<: *paths
  /a: *a
  /b:
    <<: *b
    parameters: *shared
    get:
      <<: *get
      summary: &s Get
      parameters:
      - *page
      - name: c
        <<: *c
      requestBody: *body
      responses:
        <<: *answers
        200: *ok
        201: {description: *made}
components:
  schemas: &schemas
    <<: *more
    A: *a
`)
	note := func(feature string, line int) string { return unsupported(feature, line-1) }
	checkSame(t, spec, apiSpec{
		dialect: apiOpenAPI, version: "3.0.0", release: "one",
		notes: []string{note("anchor", 2), note("tag", 3), note("multi-line plain scalar", 5)},
		sections: []apiSection{
			{line: 5, note: note("merge key", 6)},
			{line: 6, paths: []apiPath{
				{line: 7, notes: []string{note("merge key", 8)}},
				{name: "/a", line: 8, notes: []string{note("alias", 9)}},
				{
					name: "/b", line: 9, notes: []string{note("alias", 12), note("merge key", 11)},
					operations: []apiOperation{{
						method: "GET", text: "Get", line: 12,
						notes: []apiNote{{note("merge key", 14), 13}, {note("anchor", 15), 14}},
						parameters: []apiParameter{
							{line: 16, note: note("alias", 17)}, {name: "c", line: 17, note: note("merge key", 19)},
						},
						body: &apiBody{line: 19, note: note("alias", 20)},
						responses: []apiResponse{
							{line: 21, note: note("merge key", 22)},
							{code: "200", line: 22, note: note("alias", 23)},
							{code: "201", line: 23, note: note("alias", 24)},
						},
					}},
				},
			}},
			{title: "components", line: 24, counts: []apiCount{
				{name: "schemas", count: 1, line: 25, note: note("anchor", 26)},
			}},
		},
	})
}

// The same file reads the same from JSON, but for its lines.
func TestDialectsInJSON(t *testing.T) {
	t.Parallel()
	got := readSpec(t, `{"openapi":"3.1.0","info":{"title":"A\u001b[2J\tb","version":"1"},"paths":{"\/a":{"get":{"summary":"\n\nx\ny","responses":{"":{"description":"c"},"200":null}}}}}`)
	if !strings.HasPrefix(got.title, "A") || !strings.HasSuffix(got.title, " b") || strings.ContainsAny(got.title, "\x1b\t") {
		t.Errorf("title %q", got.title)
	}
	path := got.sections[0].paths[0]
	if path.name != "/a" || path.operations[0].text != "x" {
		t.Errorf("path %+v", path)
	}
	checkSame(t, path.operations[0].responses, []apiResponse{
		{text: "c", note: "Unexpected shape in paths./a.get.responses (line 1)."}, {code: "200"},
	})
}

// A long name or list that many things repeat is cut, so that the summary does
// not grow with the square of the file.
func TestRepeatedTextsAreCut(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("é", 10_000)
	var src strings.Builder
	fmt.Fprintf(&src, `{"swagger":"2.0","consumes":["a/b"%s],"paths":{"/%s":{"post":{"parameters":[{"in":"body"}%s]}}}}`,
		strings.Repeat(`,"text/plain"`, 1000), long, strings.Repeat(`,{"in":"query"}`, 1000)+strings.Repeat(",1", 1000))
	op := readOperation(t, src.String())
	if n := len(op.parameters); n != 1000 { // the numbers add nothing: the note of their line is there
		t.Fatalf("%d parameters", n)
	}
	if want := "Unexpected shape in paths./" + strings.Repeat("é", maxAPIPlace-1) + "….post.parameters (line 1)."; op.parameters[0].note != want {
		t.Errorf("note %q", op.parameters[0].note)
	}
	if n := len(strings.Join(op.body.types, "")); n > maxAPIShared+len("…") || op.body.types[len(op.body.types)-1] != "…" {
		t.Errorf("%d bytes of types, the last %q", n, op.body.types[len(op.body.types)-1])
	}
}

// What YAML has that is not read is said wherever the summary would show it.
func TestNotesOfMergedKeys(t *testing.T) {
	t.Parallel()
	spec := readSpec(t, `openapi: 3.0.0
info:
  <<: *i
servers:
- url: http://x
  <<: *s
paths:
  /a:
    get:
      requestBody:
        <<: *b
      responses:
        '200':
          <<: *ok
        '404':
          $ref: '#/r'
          <<: *ok
`)
	op := spec.sections[0].paths[0].operations[0]
	for _, tc := range []struct {
		name, note string
		line       int
	}{
		{"info", strings.Join(spec.notes, " "), 3}, {"server", spec.servers[0].note, 6},
		{"body", op.body.note, 11}, {"response", op.responses[0].note, 14},
	} {
		if !strings.Contains(tc.note, fmt.Sprintf("not supported (line %d)", tc.line)) {
			t.Errorf("%s: note %q, want one of line %d", tc.name, tc.note, tc.line)
		}
	}
	if note := op.responses[1].note; note != "" {
		t.Errorf("a reference has the note %q of what is beside it", note)
	}
}

func TestDeprecated(t *testing.T) {
	t.Parallel()
	for value, want := range map[string]bool{"true": true, "false": false, "": false, "'true'": false} {
		if got := readOperation(t, openAPIGet+"      deprecated: "+value+"\n").deprecated; got != want {
			t.Errorf("deprecated: %s is read as %v", value, got)
		}
	}
}

// The types of the root are not those of an operation whose own cannot be read,
// and an extension is no type.
func TestBodyTypesThatAreNot(t *testing.T) {
	t.Parallel()
	body := readOperation(t, "consumes: [a/root]\n"+swaggerPost+"      consumes: wrong\n      parameters: [{name: b, in: body}]\n").body
	if len(body.types) != 0 || !strings.HasPrefix(body.note, "Unexpected shape") {
		t.Errorf("types %q and note %q", body.types, body.note)
	}
	body = readOperation(t, openAPIGet+"      requestBody:\n        content: {a/b: {}, x-c: {}}\n").body
	checkSame(t, body.types, []string{"a/b"})
}

// The method query and additionalOperations came with 3.2, and are unknown keys
// before it.
func TestMethodsOf32(t *testing.T) {
	t.Parallel()
	const src = `
info: {title: T, version: '1'}
paths:
  /p:
    parameters: [{name: a, in: query}]
    query: {summary: Search}
    additionalOperations:
      COPY: {summary: Copy}
    get:
  /q:
    additionalOperations: {}
  /r:
    additionalOperations:
`
	shared := []apiParameter{{name: "a", in: "query", line: 3}}
	get := apiOperation{method: "GET", line: 8, parameters: shared}
	for head, want := range map[string]apiPath{
		"openapi: 3.2.0": {
			operations: []apiOperation{{method: "QUERY", text: "Search", line: 5, parameters: shared}, get},
			notes:      []string{"additionalOperations not shown (line 7)."},
		},
		"openapi: 3.1.1": {operations: []apiOperation{get}},
		"openapi: 3.0.4": {operations: []apiOperation{get}},
		"swagger: '2.0'": {operations: []apiOperation{get}},
	} {
		t.Run(head, func(t *testing.T) {
			t.Parallel()
			want.name, want.line = "/p", 3
			checkSame(t, readSpec(t, head+src).sections[0].paths, []apiPath{want, {name: "/q", line: 9}, {name: "/r", line: 11}})
		})
	}
}
