// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"os"
	"strings"
	"testing"
)

func TestIsMarkdown(t *testing.T) {
	for path, want := range map[string]bool{
		"a.md": true, "A.MD": true, "dir/b.markdown": true,
		"c.mdx": false, "d.txt": false, "md": false, "": false,
	} {
		if got := isMarkdown(path); got != want {
			t.Errorf("isMarkdown(%q) = %v, want %v", path, got, want)
		}
	}
}

type wantBlock struct {
	from, to int
	item     bool
}

// Blocks are the top-level pieces of a document, with the lines they take in
// the source.
func TestMarkdownBlocks(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		want         []wantBlock
	}{
		{"empty", "", nil},
		{"blank", "  \n\n ", nil},
		{"heading and paragraph", "# T\n\nline 1\nline 2\n", []wantBlock{{0, 0, false}, {2, 3, false}}},
		{"setext", "Title\n===\n", []wantBlock{{0, 1, false}}},
		{"task list", "- [ ] a\n- [x] b\n", []wantBlock{{0, 0, true}, {1, 1, true}}},
		{"ordered from 3", "3. a\n4. b\n", []wantBlock{{0, 0, true}, {1, 1, true}}},
		{"nested list", "- a\n  - b\n- c\n", []wantBlock{{0, 1, true}, {2, 2, true}}},
		{"table", "| a | b |\n|---|---|\n| 1 | 2 |\n", []wantBlock{{0, 2, false}}},
		{"fence with a blank line", "```go\nx\n\ny\n```\n", []wantBlock{{0, 4, false}}},
		{"empty fence", "a\n\n```\n```\n\nb\n", []wantBlock{{0, 0, false}, {2, 3, false}, {5, 5, false}}},
		{"quote", "> a\n> b\n\nc\n", []wantBlock{{0, 1, false}, {3, 3, false}}},
		{"rule between", "a\n\n---\n\nb\n", []wantBlock{{0, 0, false}, {2, 2, false}, {4, 4, false}}},
		{"front matter", "---\nt: 1\n---\n# H\n", []wantBlock{{0, 2, false}, {3, 3, false}}},
		{"only front matter", "---\nt: 1\n---\n", []wantBlock{{0, 2, false}}},
		{"rule that is not front matter", "---\n\ntext\n", []wantBlock{{0, 0, false}, {2, 2, false}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []wantBlock
			for _, b := range mdBlocks(tc.source) {
				got = append(got, wantBlock{b.from, b.to, b.item})
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("got %v, want %v", got, tc.want)
				}
			}
		})
	}
}

// The text of a block is its lines, so a list item keeps its number; the front
// matter is shown as YAML.
func TestMarkdownBlockText(t *testing.T) {
	blocks := mdBlocks("3. a\n4. b\n")
	if blocks[0].text != "3. a" || blocks[1].text != "4. b" {
		t.Fatalf("%+v", blocks)
	}
	blocks = mdBlocks("---\nt: 1\n---\n# H\n")
	if !strings.HasPrefix(blocks[0].text, "```yaml\nt: 1") || !strings.HasSuffix(blocks[0].text, "\n```") {
		t.Fatalf("%q", blocks[0].text)
	}
	if blocks[1].text != "# H" {
		t.Fatalf("%q", blocks[1].text)
	}
}

// Every line with something on it belongs to a block, and the blocks neither
// overlap nor run backwards.
func TestMarkdownBlocksCoverEveryLine(t *testing.T) {
	data, err := os.ReadFile("testdata/plan.md")
	if err != nil {
		t.Fatal(err)
	}
	source := string(data)
	lines := strings.Split(source, "\n")
	blocks := mdBlocks(source)
	if len(blocks) < 200 {
		t.Fatalf("only %d blocks", len(blocks))
	}
	covered := make([]bool, len(lines))
	prev := -1
	for _, b := range blocks {
		if b.from > b.to || b.from <= prev || b.to >= len(lines) {
			t.Fatalf("bad block %d..%d after %d", b.from, b.to, prev)
		}
		for i := b.from; i <= b.to; i++ {
			covered[i] = true
		}
		prev = b.to
	}
	for i, line := range lines {
		if strings.TrimSpace(line) != "" && !covered[i] {
			t.Fatalf("line %d is in no block: %q", i+1, line)
		}
	}
}
