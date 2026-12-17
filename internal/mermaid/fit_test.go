// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package mermaid

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"

	"github.com/charmbracelet/x/ansi"
)

func TestLimits(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		count     int
		statement string
	}{{30, "participant P%d\n"}, {200, "A->>B: %d\n"}} {
		var s strings.Builder
		s.WriteString("sequenceDiagram\n")
		for i := range tc.count {
			fmt.Fprintf(&s, tc.statement, i)
		}
		if _, err := Render(s.String(), 80); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&s, tc.statement, tc.count)
		if _, err := Render(s.String(), 80); !errors.Is(err, ErrUnsupported) {
			t.Fatalf("limit %d: %v", tc.count, err)
		}
	}
}

func TestFit(t *testing.T) {
	t.Parallel()
	for _, s := range []string{"A->>B: words wider than the available space", "Note right of A: 你好你好你好你好你好你好", "Note over A,B: this note wraps onto several lines"} {
		for _, row := range checkRows(t, "sequenceDiagram\n"+s, 20) {
			if ansi.StringWidth(row) > 20 {
				t.Errorf("row too wide: %q", row)
			}
		}
	}
}

func TestThirtyParticipantsAtPreviewWidths(t *testing.T) {
	t.Parallel()
	var source strings.Builder
	source.WriteString("sequenceDiagram\n")
	for i := range 30 {
		fmt.Fprintf(&source, "participant P%02d\n", i)
	}
	// Width is best effort: preserve every participant name even when the headers overflow.
	for _, width := range []int{40, 100} {
		rows := checkRows(t, source.String(), width)
		if len(rows) < 2 || ansi.StringWidth(rows[1]) <= width {
			t.Fatalf("expected overflowing headers at %d columns", width)
		}
		for i := range 30 {
			label := fmt.Sprintf("│ P%02d │", i)
			if !strings.Contains(rows[1], label) {
				t.Errorf("missing %q at width %d", label, width)
			}
		}
	}
}

func FuzzRender(f *testing.F) {
	paths, err := filepath.Glob("testdata/*/*/input.mmd")
	if err != nil {
		f.Fatal(err)
	}
	for _, path := range paths {
		s, err := os.ReadFile(path)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(string(s), 40)
	}
	f.Fuzz(func(t *testing.T, s string, width int) {
		rows, err := Render(s, width)
		if err != nil {
			return
		}
		for _, row := range rows {
			if strings.HasSuffix(row, " ") || strings.IndexFunc(row, unicode.IsControl) >= 0 {
				t.Fatalf("invalid row %q", row)
			}
		}
	})
}

func BenchmarkRender(b *testing.B) {
	var s strings.Builder
	s.WriteString("sequenceDiagram\n")
	for i := range 30 {
		fmt.Fprintf(&s, "participant P%d\n", i)
	}
	for i := range 100 {
		fmt.Fprintf(&s, "P%d->>P%d: message %d\n", i%30, (i+1)%30, i)
	}
	benchmarkDiagram(b, "sequence", s.String(), 400)
	s.Reset()
	s.WriteString("flowchart LR\n")
	for i := range 50 {
		fmt.Fprintf(&s, "N%d --> N%d & N%d\n", i, (i+1)%50, (i+7)%50)
	}
	benchmarkDiagram(b, "limits", s.String(), 120)
	nested := "flowchart TD\n" + strings.Repeat("subgraph Group\n", 5) + "A --> B --> C\n" + strings.Repeat("end\n", 5)
	benchmarkDiagram(b, "nested", nested, 120)
}

func benchmarkDiagram(b *testing.B, name, source string, width int) {
	b.Run(name, func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := Render(source, width); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func TestFlowFit(t *testing.T) {
	t.Parallel()
	for _, direction := range []string{"TD", "LR"} {
		source := "flowchart " + direction + "\nA[abcdefghijklmnopqrst] --> B"
		for _, width := range []int{10, 100} {
			rows := checkRows(t, source, width)
			text := strings.Join(rows, "\n")
			if strings.Contains(text, "abcdefghijklmnopqrst") != (width == 100) || !strings.Contains(text, "abcdefghijkl") {
				t.Fatalf("width %d: %s", width, text)
			}
		}
	}
}

func TestHorizontalLinks(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		source string
		want   string
	}{
		{"A-->B-->C-->A", "◄"},
		{"A-->A", "▲"},
		{"subgraph One\nsubgraph Two\nA --> B\nend\nend", "[Two]"},
		{"A -->|first<br/>second| B", "second"},
	} {
		rows := checkRows(t, "flowchart LR\n"+tc.source, 80)
		if len(rows) == 0 || rows[0] == "" || !strings.Contains(strings.Join(rows, "\n"), tc.want) {
			t.Errorf("%q: %q", tc.source, rows)
		}
	}
}

func TestFlowBudget(t *testing.T) {
	t.Parallel()
	source := "flowchart LR\nA -->|" + strings.Repeat("x", 200000) + "| B"
	if _, err := Render(source, 80); !errors.Is(err, ErrUnsupported) {
		t.Fatal(err)
	}
}
