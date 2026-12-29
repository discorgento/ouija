// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// An emoji takes two cells: a row that counts it as one is cut off on the screen.
func TestRowsFitWithEmoji(t *testing.T) {
	const width = 40
	value := strings.Repeat("✅❌⭐⚡", 15) + "END"
	for _, kind := range []previewKind{jsonFormat, yamlFormat, jsonlFormat} {
		src := `{"a":"` + value + `"}`
		if kind == yamlFormat {
			src = `a: "` + value + `"`
		}
		doc := kind.render(src, width, false, newBlockCache(maxCachedBlocks), newBlockCache(maxCachedRecords))
		marks := 0
		for _, row := range doc.lines {
			if n := ansi.StringWidth(row); n > width {
				t.Errorf("kind %d: a row of %d cells in %d", kind, n, width)
			}
			marks += strings.Count(ansi.Truncate(row, width, ""), "✅")
		}
		if marks != 15 {
			t.Errorf("kind %d: %d of 15 check marks are on the screen", kind, marks)
		}
	}
}
