// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package mermaid

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

var update = flag.Bool("update", false, "regenerate Mermaid golden files")

func TestGolden(t *testing.T) {
	inputs, err := filepath.Glob("testdata/*/*/input.mmd")
	if err != nil || len(inputs) == 0 {
		t.Fatalf("fixtures: %v", err)
	}
	for _, input := range inputs {
		dir := filepath.Dir(input)
		t.Run(filepath.Base(filepath.Dir(dir))+"/"+filepath.Base(dir), func(t *testing.T) {
			t.Parallel()
			source, err := os.ReadFile(input)
			if err != nil {
				t.Fatal(err)
			}
			width := 100
			if data, err := os.ReadFile(filepath.Join(dir, "width")); err == nil {
				width, err = strconv.Atoi(strings.TrimSpace(string(data)))
				if err != nil {
					t.Fatal(err)
				}
			} else if !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if strings.Contains(dir, "flowchart/") {
				g, err := parseFlow(string(source))
				if filepath.Base(dir) == "bt_rl" {
					_, err = Render(string(source), width)
					if !errors.Is(err, ErrUnsupported) {
						t.Fatal(err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				// Keep the original fixture and review its top-down projection before LR layout.
				if g.direction == "LR" {
					if _, err := Render(string(source), width); !errors.Is(err, ErrUnsupported) {
						t.Fatal(err)
					}
					source = []byte(strings.Replace(string(source), " LR", " TD", 1))
				}
			}
			rows := checkRows(t, string(source), width)
			got := strings.Join(rows, "\n") + "\n"
			path := filepath.Join(dir, "want.txt")
			if *update {
				if err := os.WriteFile(path, []byte(got), 0644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Fatalf("got:\n%swant:\n%s", got, want)
			}
		})
	}
}

func checkRows(t *testing.T, s string, width int) []string {
	t.Helper()
	rows, err := Render(s, width)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Render(s, width)
	if err != nil || !slices.Equal(rows, again) {
		t.Fatalf("second render: %q, %v", again, err)
	}
	for _, r := range rows {
		if strings.HasSuffix(r, " ") || strings.IndexFunc(r, unicode.IsControl) >= 0 {
			t.Fatalf("invalid row %q", r)
		}
	}
	return rows
}

func TestExtraRows(t *testing.T) {
	t.Parallel()
	for _, s := range []string{"A->>B: before\x1b[31mafter", "participant A", "A->>A:", "A->>C: long label\nB->>C:"} {
		checkRows(t, "sequenceDiagram\n"+s, 1)
	}
}
