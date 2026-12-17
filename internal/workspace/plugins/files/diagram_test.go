// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/mermaid"
)

const wideFlow = `flowchart LR
  Client[Web Client] -->|HTTPS| GW[API Gateway]
  GW -->|gRPC| Auth[Auth Service]
  GW -->|gRPC| Orders[Order Service]
  Orders -->|event| Bus((Kafka))
  Bus --> Stock[Inventory Service]
  Bus --> Pay[Payment Service]
  Pay -->|REST| Bank[Bank Gateway]
  Orders --> DB[(Orders DB)]`

const smallFlow = "flowchart LR\n  A[One] --> B[Two]"

const sequence = `sequenceDiagram
  participant C as Client
  participant G as Gateway
  C->>G: POST /orders
  G-->>C: 201`

func TestMermaidSource(t *testing.T) {
	for _, tc := range []struct {
		name, text, want string
		ok               bool
	}{
		{"backticks", "```mermaid\nA-->B\n```", "A-->B", true},
		{"tildes", "~~~mermaid\nA-->B\n~~~", "A-->B", true},
		{"any case", "```Mermaid\nA-->B\n```", "A-->B", true},
		{"info after the language", "```mermaid title\nA-->B\n```", "A-->B", true},
		{"never closed", "```mermaid\nA-->B", "A-->B", true},
		{"several lines", "```mermaid\nflowchart LR\nA-->B\n```", "flowchart LR\nA-->B", true},
		{"other language", "```go\nA-->B\n```", "", false},
		{"no language", "```\nA-->B\n```", "", false},
		{"not a fence", "mermaid\nA-->B", "", false},
		{"language is not the first word", "```text mermaid\nA\n```", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := mermaidSource(tc.text)
			if ok != tc.ok || got != tc.want {
				t.Fatalf("mermaidSource(%q) = %q, %v; want %q, %v", tc.text, got, ok, tc.want, tc.ok)
			}
		})
	}
}

// chainOf is a flowchart of n links in a single line, each between two nodes of their own.
func chainOf(n int) string {
	var source strings.Builder
	source.WriteString("flowchart TD\n  N0")
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&source, " --> N%d", i)
	}
	return source.String()
}

func TestRenderDiagram(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		width        int
		wantErr      bool
		wantTurned   bool
	}{
		{"flowchart that fits", smallFlow, 80, false, false},
		{"flowchart that does not fit is turned", wideFlow, 80, false, true},
		{"flowchart that fits is left as written", wideFlow, 200, false, false},
		{"sequence", sequence, 80, false, false},
		{"unsupported type", "gantt\n  title x", 80, true, false},
		{"empty", "", 80, true, false},
		{"link with no target", "flowchart LR\n  A -->", 80, true, false},
		{"link with no source", "flowchart LR\n  --> B", 80, true, false},
		{"link with a label and no target", "flowchart LR\n  A -->|x|", 80, true, false},
		{"shape not closed", "flowchart LR\n  A[unterminated --> B", 80, true, false},
		{"brackets in a quoted label", "flowchart LR\n  A[\"a (b\"] --> B", 80, false, false},
		{"semicolons that end the lines", "flowchart LR;\n  A --> B;\n  B --> C;;", 80, false, false},
		{"two statements on a line", "flowchart LR\n  A --> B; B --> C", 80, true, false},
		{"asymmetric shape", "flowchart TD\n  A>flag] --> B", 80, false, false},
		{"bracket in a link label", "flowchart LR\n  A -->|a (b| C", 80, false, false},
		{"source too long", "flowchart TD\n" + strings.Repeat("  A --> B\n", maxDiagramLines), 80, true, false},
		{"source with too many bytes", "flowchart LR\n  A[" + strings.Repeat("x", maxDiagramBytes) + "] --> B", 80, true, false},
		{"too many links in one line", chainOf(maxFlowLinks + 1), 80, true, false},
		{"links at the limit", chainOf(maxFlowLinks), 80, false, false},
		{"escape sequences in a label", "flowchart LR\n  A[\"\x1b]0;title\x07 \x1b[2J x\"] --> B[\"\x1b]8;;http://x\x1b\\link\"]", 80, false, false},
		{"top-down is not turned", "flowchart TD\n  A --> B", 4, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows, err := renderDiagram(tc.source, tc.width)
			if (err != nil) != tc.wantErr {
				t.Fatalf("renderDiagram error = %v, want error %v", err, tc.wantErr)
			}
			if tc.wantErr {
				return
			}
			if len(rows) == 0 {
				t.Fatal("renderDiagram drew nothing")
			}
			turned := rows[len(rows)-1] == turnedNote
			if turned != tc.wantTurned {
				t.Fatalf("turned = %v, want %v", turned, tc.wantTurned)
			}
			if turned {
				for _, row := range rows[:len(rows)-1] {
					if got := ansi.StringWidth(row); got > tc.width {
						t.Fatalf("a turned row is %d columns, the room is %d: %q", got, tc.width, row)
					}
				}
			}
			for _, row := range rows {
				if row != onlySGR(row) {
					t.Fatalf("a row carries more than colors: %q", row)
				}
				if row != strings.TrimRight(row, " ") {
					t.Fatalf("a row ends in blanks: %q", row)
				}
			}
		})
	}
}

// A semicolon that ends a line is not part of the name of the node.
func TestRenderDiagramDropsTheSemicolons(t *testing.T) {
	rows, err := renderDiagram("flowchart LR;\n  A[One] --> B[Two];\n  B --> C[Three];;", 120)
	if err != nil {
		t.Fatal(err)
	}
	if text := ansi.Strip(strings.Join(rows, "\n")); strings.Contains(text, ";") || strings.Count(text, "Two") != 1 {
		t.Fatalf("a semicolon got into the drawing, or a node is twice:\n%s", text)
	}
}

func TestPreviewDrawsMermaid(t *testing.T) {
	source := "# Flow\n\n```mermaid\n" + smallFlow + "\n```\n\nafter\n"
	doc := renderPreview(source, 80, newBlockCache(maxCachedBlocks))
	text := ansi.Strip(strings.Join(doc.lines, "\n"))
	if !strings.Contains(text, "┌") || !strings.Contains(text, "One") || strings.Contains(text, "flowchart") {
		t.Fatalf("the block was not drawn as a diagram:\n%s", text)
	}
	if !strings.Contains(text, "after") {
		t.Fatalf("the text after the diagram is gone:\n%s", text)
	}
}

func TestPreviewKeepsABrokenMermaidAsCode(t *testing.T) {
	source := "```mermaid\nflowchart LR\n  A -->\n```\n"
	doc := renderPreview(source, 80, newBlockCache(maxCachedBlocks))
	text := ansi.Strip(strings.Join(doc.lines, "\n"))
	if !strings.Contains(text, "flowchart LR") || strings.Contains(text, "┌") {
		t.Fatalf("a broken diagram must stay as the code it was written as:\n%s", text)
	}
}

func TestPreviewLeavesOtherCodeAlone(t *testing.T) {
	source := "```go\nfunc main() {}\n```\n"
	doc := renderPreview(source, 80, newBlockCache(maxCachedBlocks))
	text := ansi.Strip(strings.Join(doc.lines, "\n"))
	if !strings.Contains(text, "func main()") {
		t.Fatalf("a Go block lost its code:\n%s", text)
	}
}

// bigFlow is a flowchart of n services in a chain, each calling the next and the one two ahead.
func bigFlow(n int) string {
	var source strings.Builder
	source.WriteString("flowchart LR\n")
	for i := range n {
		if i+1 < n {
			fmt.Fprintf(&source, "  S%d[Service %d] --> S%d[Service %d]\n", i, i, i+1, i+1)
		}
		if i+2 < n {
			fmt.Fprintf(&source, "  S%d --> S%d\n", i, i+2)
		}
	}
	return source.String()
}

func BenchmarkRenderDiagram(b *testing.B) {
	for _, tc := range []struct {
		name, source string
	}{{"8 services", wideFlow}, {"30 services", bigFlow(30)}, {"60 services", bigFlow(60)}, {"80 services", bigFlow(80)}, {"sequence", sequence}} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := renderDiagram(tc.source, 80); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// A Markdown file with diagrams in the card, in split, shows each as it should
// and moving through it keeps the card standing.
func TestCardShowsDiagramsInSplit(t *testing.T) {
	source := "# Flows\n\n```mermaid\n" + wideFlow + "\n```\n\nbetween\n\n```mermaid\n" + sequence +
		"\n```\n\n```mermaid\nflowchart LR\n  A -->\n```\n\nthe end\n"
	c, dir, _ := fileCard(t, 140, map[string]string{"flows.md": source})
	takeIn(t, c, filepath.Join(dir, "flows.md"))
	c.Update(ctrlKey('e'))
	for rendered(c) {
	}
	if screen := screenText(c); !strings.Contains(screen, "Web Client") || !strings.Contains(screen, "┌") {
		t.Fatalf("the first diagram is not on the screen:\n%s", screen)
	}
	whole := ansi.Strip(strings.Join(c.pv.doc.lines, "\n"))
	for _, want := range []string{"Web Client", "turned top-down", "Gateway", "POST /orders", "A -->", "the end"} {
		if !strings.Contains(whole, want) {
			t.Fatalf("%q is not in the rendered file:\n%s", want, whole)
		}
	}
	for _, gone := range []string{"sequenceDiagram", "Client[Web Client]"} {
		if strings.Contains(whole, gone) {
			t.Fatalf("a diagram that can be drawn still shows its code (%q):\n%s", gone, whole)
		}
	}
	for range 40 {
		c.Update(tea.KeyPressMsg{Code: tea.KeyDown})
		for rendered(c) {
		}
		_ = screenText(c)
	}
}

func TestSequenceDispatch(t *testing.T) {
	t.Parallel()
	own, err := mermaid.Render(sequence, 80)
	if err != nil {
		t.Fatal(err)
	}
	fallback := sequence + "\nrect rgb(0,255,0)\nG-->>C: done\nend"
	library, err := drawDiagram(fallback)
	if err != nil {
		t.Fatal(err)
	}
	expected := trimBlank(cleanRows(library))
	for i, row := range expected {
		expected[i] = strings.TrimRight(row, " ")
	}
	for _, tc := range []struct {
		name, source string
		want         []string
		err          error
	}{
		{"native", sequence, own, nil}, {"fallback", fallback, expected, nil}, {"syntax", sequence + "\nend", nil, mermaid.ErrSyntax},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := renderDiagram(tc.source, 80)
			if !errors.Is(err, tc.err) || !slices.Equal(got, tc.want) {
				t.Fatalf("got %q, %v; want %q, %v", got, err, tc.want, tc.err)
			}
		})
	}
}

func TestFlowDispatch(t *testing.T) {
	t.Parallel()
	fallback := "flowchart TD\nA>flag] --> B"
	library, err := drawDiagram(fallback)
	if err != nil {
		t.Fatal(err)
	}
	expected := trimBlank(cleanRows(library))
	for i, row := range expected {
		expected[i] = strings.TrimRight(row, " ")
	}
	for _, tc := range []struct {
		name, source string
		turn         bool
		wantErr      error
	}{
		{"native", smallFlow, false, nil},
		{"graph", "%% header\ngraph LR\nA --> B", false, nil},
		{"fallback", fallback, false, nil},
		{"syntax", "flowchart TD\nA -->", false, mermaid.ErrSyntax},
		{"turn", wideFlow, true, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := renderDiagram(tc.source, 80)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr != nil {
				if len(got) != 0 {
					t.Fatal(got)
				}
				return
			}
			source := tc.source
			if tc.turn {
				source, _ = topDown(source)
			}
			want, err := mermaid.Render(source, 80)
			if tc.source == fallback {
				if !errors.Is(err, mermaid.ErrUnsupported) {
					t.Fatalf("expected fallback, got %v", err)
				}
				want = expected
			} else if err != nil {
				t.Fatal(err)
			}
			if tc.turn {
				want = append(want, turnedNote)
			}
			if !slices.Equal(got, want) {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}
