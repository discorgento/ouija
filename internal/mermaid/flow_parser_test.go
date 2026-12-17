// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package mermaid

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestFlowSyntax(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		want  error
		lines []string
	}{
		{nil, []string{"A", "A[text]", "A(text)", "A([text])", "A{text}", "A[(text)]", "A((text))", "A[\"one (two)<br/>three\"]", "A_1 --> 2B", "A --> B --> A", "A --> A", "A --> B\nA --> B", "A & B --> C & D", "A --> B\nB[Beta]\nB", "A:::hot --> B\nclassDef hot fill:#fff\nclass A hot\nstyle B fill:red\nlinkStyle 0 stroke:red", "%% comment\n\nA;", "subgraph id [title]\nsubgraph group\nA\nend\nend"}},
		{ErrUnsupported, []string{"A@{ shape: rect }", "A[\"`markdown`\"]", "A --o B", "A --x B", "A <--> B", "A ~~~ B", "A --> |text| B", "A[fa:fa-car]", "A-->B; B-->C", "A>text]", "A[[text]]", "click A url", "subgraph A\ndirection LR\nend"}},
		{ErrSyntax, []string{"A[one]\nA[two]", "A[open", "A(open", "A{open", "A((one)", "A[\"text]", "A -->", "--> A", "A --", "A -> B", "A -->|missing B", "A --- &", "A &", "end", "subgraph title\nA", "subgraph id [open", "A[]", "A:::", "A]", "A --> B -->"}},
	} {
		for _, line := range tc.lines {
			t.Run(line, func(t *testing.T) {
				_, err := parseFlow("flowchart TD\n" + line)
				if !errors.Is(err, tc.want) {
					t.Fatalf("got %v, want %v", err, tc.want)
				}
			})
		}
	}
	for _, head := range []string{"flowchart RL", "graph BT", "---"} {
		if _, err := Render(head+"\nA-->B", 100); !errors.Is(err, ErrUnsupported) {
			t.Errorf("%s: %v", head, err)
		}
	}
}

func TestFlowStructure(t *testing.T) {
	t.Parallel()
	g, err := parseFlow("%% note\ngraph TB\nA --> B & C\nsubgraph id [Backend]\nB[Service] & C --> D\nend\nD --> A")
	if err != nil {
		t.Fatal(err)
	}
	if g.direction != "TD" || len(g.nodes) != 4 || len(g.edges) != 5 || g.nodes[1].label != "Service" || g.nodes[1].group != 0 || g.groups[0].title != "Backend" || g.edges[4].to != 0 {
		t.Fatalf("%+v", g)
	}
	for _, op := range []string{"-->", "---", "-.->", "-.-", "==>", "===", "-- test -->", "-. test .->", "== test ==>", "-->|test|"} {
		g, err := parseFlow("flowchart LR\nA " + op + " B")
		if err != nil {
			t.Fatal(err)
		}
		edge := g.edges[0]
		if edge.arrow != strings.Contains(op, ">") || strings.Contains(op, "test") != (edge.label == "test") || (edge.style == "dotted") != strings.Contains(op, ".") || (edge.style == "thick") != strings.Contains(op, "=") {
			t.Errorf("%s: %+v", op, edge)
		}
	}
}

func TestFlowLimits(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		limit      int
		makeSource func(int) string
	}{
		{50, func(n int) string {
			var b strings.Builder
			for i := range n {
				fmt.Fprintf(&b, "P%d\n", i)
			}
			return b.String()
		}},
		{100, func(n int) string { return strings.Repeat("A --> B\n", n) }},
		{10, func(n int) string {
			var b strings.Builder
			for i := range n {
				fmt.Fprintf(&b, "subgraph G%d\nA%d\nend\n", i, i)
			}
			return b.String()
		}},
		{5, func(n int) string { return strings.Repeat("subgraph group\n", n) + "A\n" + strings.Repeat("end\n", n) }},
	} {
		for _, extra := range []int{0, 1} {
			_, err := parseFlow("graph TD\n" + tc.makeSource(tc.limit+extra))
			if extra == 0 && err != nil || extra == 1 && !errors.Is(err, ErrUnsupported) {
				t.Errorf("limit %d + %d: %v", tc.limit, extra, err)
			}
		}
	}
}

func TestGroupEndpoints(t *testing.T) {
	t.Parallel()
	for _, body := range []string{"subgraph S\nA\nend\nB --> S", "S --> B\nsubgraph S [Services]\nA\nend", "subgraph S\nA\nend\nB --> C & S"} {
		if _, err := parseFlow("flowchart TD\n" + body); !errors.Is(err, ErrUnsupported) {
			t.Errorf("%q: %v", body, err)
		}
	}
}

func TestEmptyGroup(t *testing.T) {
	t.Parallel()
	for _, body := range []string{"subgraph S\nend", "A\nsubgraph S [Services]\n%% comment\nend", "subgraph S\nA\nsubgraph T\nend\nend"} {
		if _, err := parseFlow("graph TD\n" + body); !errors.Is(err, ErrUnsupported) {
			t.Errorf("%q: %v", body, err)
		}
	}
}

func TestFlowPreviewInputs(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, source string
		want         error
	}{
		{"missing source", "flowchart LR\n--> B", ErrSyntax},
		{"missing target", "flowchart LR\nA -->", ErrSyntax},
		{"label without target", "flowchart LR\nA -->|x|", ErrSyntax},
		{"unclosed shape", "flowchart LR\nA[unterminated --> B", ErrSyntax},
		{"quoted brackets", "flowchart LR\nA[\"a (b\"] --> B", nil},
		{"link brackets", "flowchart LR\nA -->|a (b| B", nil},
		{"asymmetric", "flowchart TD\nA>text] --> B", ErrUnsupported},
		{"two statements", "flowchart LR\nA --> B; B --> C", ErrUnsupported},
		{"terminators", "flowchart LR;\nA --> B;\nB --> C;;", nil},
		{"escape sequences", "flowchart LR\nA[\"\x1b]0;title\x07 \x1b[2J x\"] --> B[\"\x1b]8;;http://x\x1b\\link\"]", nil},
		{"single line at edge limit", "flowchart TD\nA" + strings.Repeat(" --> A", maxEdges), nil},
		{"single line over edge limit", "flowchart TD\nA" + strings.Repeat(" --> A", maxEdges+1), ErrUnsupported},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, err := parseFlow(tc.source)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			if tc.want == nil {
				for _, node := range g.nodes {
					if strings.ContainsAny(node.label, "\x1b\x07") {
						t.Errorf("control in %q", node.label)
					}
				}
				checkRows(t, tc.source, 80)
			}
		})
	}
}
