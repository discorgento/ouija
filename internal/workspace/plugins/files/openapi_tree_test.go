// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// yamlRoot is the tree of a YAML file of one document.
func yamlRoot(t *testing.T, src string) yamlNode {
	t.Helper()
	docs := splitYAML(src)
	if len(docs) == 0 {
		return yamlNode{class: yamlNull}
	}
	p := yamlParser{lines: docs[0].lines}
	root := p.document()
	if p.err != nil {
		t.Fatalf("%q: %s", src, p.err.message())
	}
	return root
}

func TestAPIVersion(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		src     string
		dialect apiDialect
		version string
	}{
		{"openapi: 3.0.4\n", apiOpenAPI, "3.0.4"},
		{"openapi: 3.0\n", apiOpenAPI, "3.0"},
		{"openapi: '3.1.0'\n", apiOpenAPI, "3.1.0"},
		{"\"openapi\": \"3.1.0\"\n", apiOpenAPI, "3.1.0"},
		{"info: {}\nopenapi: &v 3.0.0\n", apiOpenAPI, "3.0.0"},
		{"{openapi: 3.0.0, info: {title: a}}\n", apiOpenAPI, "3.0.0"},
		{"swagger: 2.0\n", apiSwagger, "2.0"},
		{"swagger: \"2.0\"\n", apiSwagger, "2.0"},
		{"swagger: 2.0\nopenapi: 3.0.0\n", apiOpenAPI, "3.0.0"},
		{`{"openapi": "3.0.0"}`, apiOpenAPI, "3.0.0"},
		{`{"swagger": "2.0"}`, apiSwagger, "2.0"},
		{`{"swagger": 2.0}`, apiSwagger, "2.0"},
		{`{"openapi": "\u0033.0.0"}`, apiOpenAPI, "3.0.0"},

		{"openapi: 3\n", apiNone, ""},
		{"openapi: 30.1\n", apiNone, ""},
		{"openapi: 2.0\n", apiNone, ""},
		{"openapi: 4.0.0\n", apiNone, ""},
		{"openapi:\n", apiNone, ""},
		{"openapi: [3.0]\n", apiNone, ""},
		{"openapi:\n  version: 3.0.0\n", apiNone, ""},
		{"openapi: true\n", apiNone, ""},
		{"openapi: !!str 3.0.0\n", apiNone, ""},
		{"swagger: 1.2\n", apiNone, ""},
		{"swagger: 2\n", apiNone, ""},
		{"swagger: 2.0.1\n", apiNone, ""},
		{"OpenAPI: 3.0.0\n", apiNone, ""},
		{"api:\n  openapi: 3.0.0\n", apiNone, ""},
		{"- openapi: 3.0.0\n", apiNone, ""},
		{"openapi\n", apiNone, ""},
		{"", apiNone, ""},
		{`{"dependencies": {"swagger": "2.0"}}`, apiNone, ""},
		{`["openapi", "3.0.0"]`, apiNone, ""},
	} {
		var root yamlNode
		if strings.HasPrefix(tc.src, `{"`) || strings.HasPrefix(tc.src, "[") {
			var ok bool
			if root, ok = apiTree(tc.src); !ok {
				t.Fatalf("%q is not read as JSON", tc.src)
			}
		} else {
			root = yamlRoot(t, tc.src)
		}
		if dialect, version := apiVersion(root); dialect != tc.dialect || version != tc.version {
			t.Errorf("%q: dialect %d %q, want %d %q", tc.src, dialect, version, tc.dialect, tc.version)
		}
	}
}

// outline writes a tree with the line of each key and value.
func outline(n yamlNode) string {
	switch {
	case apiIsMap(n), apiIsList(n):
		open, closing := "{", "}"
		if apiIsList(n) {
			open, closing = "[", "]"
		}
		var parts []string
		for i := range n.items {
			value, line := apiItem(n, i)
			label := strconv.Itoa(line)
			if apiIsMap(n) {
				label = apiName(n, i) + "@" + label
			}
			parts = append(parts, label+" "+outline(value))
		}
		return open + strings.Join(parts, ", ") + closing + strconv.Itoa(n.line)
	}
	return fmt.Sprintf("%s/%d@%d", apiText(n), n.class, n.line)
}

func TestAPITree(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, src, want string }{
		{"lines", "\n{\n  \"a\": 1,\r\n  \"b\"\n  :\n  [true,\n   null, {}],\n  \"c\": \"x\"\n}\n",
			"{a@2 1/1@2, b@3 [5 true/2@5, 6 /3@6, 6 {}6]5, c@7 x/0@7}1"},
		{"one line", `{"a":{"b":[1,-2.5e3]}}`, "{a@0 {b@0 [0 1/1@0, 0 -2.5e3/1@0]0}0}0"},
		{"empty key", `{"":1}`, "{@0 1/1@0}0"},
		{"marks in strings", "{\"a]},:\\\"\\\\\": \"\\\\\",\n\"b\": \"}\"}", "{a]},:\"\\@0 \\/0@0, b@1 }/0@1}0"},
		{"repeated", "{\"a\": 1,\n\"b\": 2,\n\"\\u0061\": 3}", "{b@1 2/1@1, a@2 3/1@2}0"},
		{"scalar", " 12 ", "12/1@0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, ok := apiTree(tc.src)
			if got := outline(root); !ok || got != tc.want {
				t.Errorf("got %v %s\nwant %s", ok, got, tc.want)
			}
		})
	}
}

// A long object finds its repeated keys with a map and a short one without, and
// both keep the same entries.
func TestAPITreeRepeatedKeys(t *testing.T) {
	t.Parallel()
	for _, n := range []int{1, 2, maxAPIPairs, maxAPIPairs + 1, 500} {
		var src strings.Builder
		src.WriteString("{")
		for i := range n {
			if i > 0 {
				src.WriteString(",")
			}
			fmt.Fprintf(&src, "\n\"k%d\": %d", i/2, i)
		}
		src.WriteString("}")
		root, ok := apiTree(src.String())
		if !ok || len(root.items) != (n+1)/2 || len(root.keys) != len(root.items) {
			t.Fatalf("%d entries: %d kept", n, len(root.items))
		}
		for i := range root.items {
			want := min(2*i+1, n-1)
			if value, line := apiItem(root, i); apiName(root, i) != "k"+strconv.Itoa(i) || apiText(value) != strconv.Itoa(want) || line != want+1 {
				t.Fatalf("%d entries: %s is %s at line %d, want %d", n, apiName(root, i), apiText(value), line, want)
			}
		}
	}
}

// What the tree does not take is what the JSON preview has a message for, so
// falling back to it always says something.
func TestAPITreeRefusesWhatJSONDoes(t *testing.T) {
	t.Parallel()
	nest := func(n int) string { return strings.Repeat("[", n) + strings.Repeat("]", n) }
	cases := []string{"", " ", "{", "[1,]", `{"a" 1}`, `{"a":1} {}`, "\ufeff{}", "tru", `"a`, "01", nest(maxJSONDepth), nest(maxJSONDepth + 1),
		nest(20000), `{"a":` + nest(maxJSONDepth-1) + `}`, `{"a":` + nest(maxJSONDepth) + `}`, "{}", "{} \n", `"\ud800"`, "\"\xff\"", "\"\x01\""}
	const valid = `{"openapi": "3.0.0", "paths": {"/a": {"get": {"deprecated": true, "x": [1, null, "\u00e9"]}}}}`
	random := rand.New(rand.NewSource(1))
	for range 3000 {
		b := []byte(valid)
		for range 1 + random.Intn(3) {
			b[random.Intn(len(b))] = "{}[],:\"\\ \nx1"[random.Intn(12)]
		}
		cases = append(cases, string(b[:random.Intn(len(b)+1)]), string(b))
	}
	for _, src := range cases {
		if _, ok := apiTree(src); ok == renderJSON(src, 80).warn {
			t.Errorf("%.80q: read %v, against the JSON preview", src, ok)
		}
	}
}

func TestAPIText(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ yaml, want string }{
		{"plain text # note", "plain text"},
		{"'it''s'", "it's"},
		{`"a \"b\" \u00e9 \U0001F600"`, `a "b" é 😀`},
		{`"\n  \n\n  second \n third"`, "second"},
		{`"a\tb"`, "a" + strings.Repeat(" ", tabWidth) + "b"},
		{`"\e[2J\ared\x9b"`, "[2Jred"},
		{`"back\\slash"`, `back\slash`},
		{`""`, ""}, {"", ""}, {"~", ""}, {"null", ""}, {`"null"`, "null"},
		{"12.50", "12.50"}, {"false", "false"},
		{"|2\n\n    first\n  second", "first"},
		{">-\n  folded\n  text", "folded text"},
		{">\n\n  a\n  b \n  c\n\n  more", "a b  c"}, {">\n  a\n    b\n  c", "a"}, {">2\n    a\n  b", "a"},
		{">+\n  a\n\n", "a"}, {">", ""}, {"|\n  a\n  b", "a"}, {">\n  \x07\n  a", "a"},
		{"[a, b]", ""}, {"{a: b}", ""}, {"*other", ""}, {"!tag x", ""},
	} {
		value, line, ok := apiValue(yamlRoot(t, "a: 1\nk: "+tc.yaml+"\n"), "k")
		if got := apiText(value); !ok || line != 1 || got != tc.want {
			t.Errorf("%q: %v %d %q, want %q", tc.yaml, ok, line, got, tc.want)
		}
	}
	for _, src := range []string{"c\x9b2Jd", "'c\x9b2Jd'", "\"c\x9b2Jd\"", "|\n  c\x9b2Jd"} {
		root := yamlRoot(t, "k: "+src+"\n\"c\x9b2Jd\": 1\n")
		if got, want := apiText(root.items[0]), "c\ufffd2Jd"; got != want || apiName(root, 1) != want {
			t.Errorf("%q: %q and %q, want %q", src, got, apiName(root, 1), want)
		}
	}
	for src, want := range map[string]string{
		`"a\/b"`: "a/b", `"\ud83d\ude00\/"`: "😀/", `"\ud800"`: "\ufffd", `"\u001b[2J\u0007x\u009b\u202e"`: "[2Jx",
		`"\n\r\n b"`: "b", `"it's"`: "it's", `"'a'"`: "'a'", "\"\xffa\"": "\ufffda", "\"\x7f\u009b1\"": "1",
	} {
		root, ok := apiTree(src)
		if got := apiText(root); !ok || got != want {
			t.Errorf("%q: %v %q, want %q", src, ok, got, want)
		}
	}
}

func TestAPINames(t *testing.T) {
	t.Parallel()
	const src = "/a: 1\n\"2\\u00300\": 1\n'it''s': 1\n\"a\\nb\\e[2J\": 1\n<<: *x\n404: 1\n"
	root := yamlRoot(t, src)
	for i, want := range []string{"/a", "200", "it's", "a b[2J", "", "404"} {
		if got := apiName(root, i); got != want {
			t.Errorf("name %d is %q, want %q", i, got, want)
		}
	}
	if root.items[4].kind != yamlSkipped || len(root.items[4].notes) != 1 {
		t.Error("the entry with no name is not a note")
	}
	for _, key := range []string{"200", "it's", "404"} {
		if _, _, ok := apiValue(root, key); !ok {
			t.Errorf("%q not found", key)
		}
	}
	for _, key := range []string{"", "<<", "2", `"200"`} {
		if _, _, ok := apiValue(root, key); ok {
			t.Errorf("%q found", key)
		}
	}
}

// Nothing inside a collection on one line knows its line, so it is the one of
// the collection all the way down.
func TestAPIFlowLines(t *testing.T) {
	t.Parallel()
	root := yamlRoot(t, "a: 1\nb:\n  - {c: {d: 2}}\n  - [3]\n")
	list, _, _ := apiValue(root, "b")
	if got, want := outline(list), "[2 {c@2 {d@2 2/1@2}2}2, 3 [3 3/1@3]3]2"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	for _, n := range []yamlNode{{}, list, {kind: yamlBlock}, {kind: yamlSkipped}} {
		if _, _, ok := apiValue(n, "c"); ok {
			t.Errorf("a node of kind %d has a value by key", n.kind)
		}
	}
}

func TestAPITrue(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]bool{"true": true, "True": true, "TRUE": true, "false": false, "'true'": false, "yes": false, "": false, "[true]": false} {
		if value, _, _ := apiValue(yamlRoot(t, "k: "+text+"\n"), "k"); apiTrue(value) != want {
			t.Errorf("%q: %v", text, !want)
		}
	}
}

// Files of no API draw as the plain readers do, whether the button of another
// file left the choice on or not.
func TestNoAPIDrawsAsBefore(t *testing.T) {
	t.Parallel()
	for _, src := range []string{
		"", "{}", `{"a": 1}`, `{"openapi": 3}`, `{"openapi": 3.1}`, `{"openapi": 3.0, "swagger": "2.0"}`, `{"openapi": "2.0"}`, `{"a": {"openapi": "3.0.0"}}`, `{"swagger": "2.0"`,
		`{"swagger": "^2.0", "a": [1, {"b": null}], "a": 2}`, `{"openapi": "3.0.0",}`, `["swagger"]`,
		`{"openapi": "3.0.0", "a": ` + strings.Repeat("[", maxJSONDepth) + strings.Repeat("]", maxJSONDepth) + `}`,
		`{"openapi": "3.0.0"}` + strings.Repeat(" ", maxRead),
	} {
		for _, tree := range []bool{false, true} {
			got, want := jsonFormat.render(src, 40, tree, nil, nil), renderJSON(src, 40)
			if !reflect.DeepEqual(got, want) || got.api {
				t.Errorf("JSON %.60q, tree %v: %q, want %q", src, tree, got.lines, want.lines)
			}
		}
	}
	for _, src := range []string{
		"", "a: 1\n", "openapi: 3\n", "a:\n  openapi: 3.0.0\n", "a: 1\n---\nopenapi: 3.0.0\n", "openapi: 3.0.0\na: \"b\n",
		"---\n---\nswagger: 2.0\n", "openapi: 3.0.0\nopenapi: 3.0.0\n", "swagger: 2.0\n" + strings.Repeat(" ", maxRead),
	} {
		for _, tree := range []bool{false, true} {
			got, want := yamlFormat.render(src, 40, tree, nil, nil), renderYAML(src, 40)
			if !reflect.DeepEqual(got, want) || got.api {
				t.Errorf("YAML %.60q, tree %v: %q, want %q", src, tree, got.lines, want.lines)
			}
		}
	}
}

// JSON that does not name an API costs one search more, with no allocation.
func TestNoAPICostsNoTree(t *testing.T) {
	src := `{"a": [` + strings.Repeat(`{"b": 1}, `, 2000) + `0]}`
	// The race detector empties sync.Pool at random, and encoding/json uses one:
	// the count only goes up with that, so the lowest of several runs is compared.
	lowest := func(draw func()) float64 {
		low := testing.AllocsPerRun(1, draw)
		for range 50 {
			low = min(low, testing.AllocsPerRun(1, draw))
		}
		return low
	}
	plain := lowest(func() { renderJSON(src, 80) })
	if got := lowest(func() { renderJSONFile(src, 80, false) }); got > plain+1 {
		t.Errorf("%v allocations, the plain preview makes %v", got, plain)
	}
}

// The tree of an API is the preview of before, and says it is of an API so that
// the way back to the summary stays.
func TestAPITreeOfAFile(t *testing.T) {
	t.Parallel()
	const spec = `{"openapi": "3.0.0", "info": {"title": "a", "title": "b"}, "paths": {}}`
	got, want := jsonFormat.render(spec, 40, true, nil, nil), renderJSON(spec, 40)
	if !got.api || want.api {
		t.Errorf("JSON: api %v, plain %v", got.api, want.api)
	}
	if want.api = true; !reflect.DeepEqual(got, want) || !strings.Contains(strings.Join(strip(got.lines), "\n"), `"title": "a"`) {
		t.Errorf("the tree of an API changed: %q", got.lines)
	}
	if d := jsonFormat.render(spec, 40, false, nil, nil); !d.api || reflect.DeepEqual(d.lines, want.lines) {
		t.Errorf("no summary of JSON: %q", d.lines)
	}
	deep := "a: 1\n---\n" + strings.Repeat("- ", maxYAMLDepth+1) + "x\n"
	for _, src := range []string{"openapi: 3.0.0\npaths: {}\n", "swagger: 2.0\n---\na: 1\n", "swagger: 2.0\n---\n" + deep} {
		tree, summary := yamlFormat.render(src, 40, true, nil, nil), yamlFormat.render(src, 40, false, nil, nil)
		if !tree.api || !summary.api || summary.warn || reflect.DeepEqual(tree.lines, summary.lines) {
			t.Errorf("YAML %.40q: tree %v %q, summary %v %q", src, tree.api, tree.lines, summary.api, summary.lines)
		}
	}
}

// The nodes hold what the standard reader reads.
func TestAPITreeAgainstTheStandardReader(t *testing.T) {
	t.Parallel()
	random := rand.New(rand.NewSource(2))
	var build func(depth int) any
	build = func(depth int) any {
		switch k := random.Intn(7); {
		case k == 0 && depth < 5:
			all := map[string]any{}
			for range random.Intn(20) {
				all["k\"\\/\n"+strconv.Itoa(random.Intn(40))] = build(depth + 1)
			}
			return all
		case k <= 2 && depth < 5:
			all := []any{}
			for range random.Intn(6) {
				all = append(all, build(depth+1))
			}
			return all
		case k == 3:
			return random.Intn(2) == 0
		case k == 4:
			return nil
		case k == 5:
			return json.Number(strconv.FormatFloat(random.NormFloat64(), 'g', -1, 64))
		}
		return string([]rune{'a', rune(random.Intn(0x500)), '"', '\\', '😀'}[random.Intn(5):])
	}
	var back func(n yamlNode) any
	back = func(n yamlNode) any {
		switch {
		case n.kind == yamlMap:
			all := map[string]any{}
			for i := range n.items {
				all[apiDecoded(n.keys[i].text)] = back(n.items[i])
			}
			return all
		case n.kind == yamlSeq:
			all := []any{}
			for _, item := range n.items {
				all = append(all, back(item))
			}
			return all
		case n.class == yamlNull:
			return nil
		case n.class == yamlBool:
			return n.text == "true"
		case n.class == yamlNumber:
			return json.Number(n.text)
		}
		return apiDecoded(n.text)
	}
	for range 500 {
		want := build(0)
		src, err := json.MarshalIndent(want, "", " ")
		if err != nil {
			t.Fatal(err)
		}
		if root, ok := apiTree(string(src)); !ok || !reflect.DeepEqual(back(root), want) {
			t.Fatalf("read another value from %s", src)
		}
	}
}
