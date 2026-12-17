// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package mermaid

import (
	"errors"
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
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
	paths, err := filepath.Glob("testdata/sequence/*/input.mmd")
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
	source := s.String()
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Render(source, 400); err != nil {
			b.Fatal(err)
		}
	}
}
