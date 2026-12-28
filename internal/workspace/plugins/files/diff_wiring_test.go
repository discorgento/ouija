// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// changedCells is how many cells of a row drawn have the background of the lines
// added or removed.
func changedCells(row string) int {
	cells, on := 0, false
	for row != "" {
		sequence, width, size, _ := ansi.DecodeSequence(row, ansi.NormalState, nil)
		switch {
		case width > 0:
			if on {
				cells += width
			}
		case strings.HasPrefix(sequence, "\x1b[48;2;"):
			on = true
		case strings.HasPrefix(sequence, "\x1b[") && strings.HasSuffix(sequence, "m") && !strings.HasPrefix(sequence, "\x1b[38;2;"):
			on = false
		}
		row = row[size:]
	}
	return cells
}

// The background of a changed line goes to the edge under the bars of the margin
// and around a selection, and what is copied has no spaces from it.
func TestDiffBackgroundInTheCard(t *testing.T) {
	patch := "--- a/a.go\n+++ b/a.go\n@@ -1,2 +1,2 @@\n one\n-two\n+two words\n"
	c, dir, _ := fileCard(t, 160, map[string]string{"a.diff": patch})
	takeIn(t, c, filepath.Join(dir, "a.diff"))
	c.setMode(modePreview)
	if !rendered(c) {
		t.Fatal("no preview was asked for")
	}
	at := c.areas().code
	full, added := previewWidth(at), -1
	for n := range c.pv.doc.lines {
		if strings.HasSuffix(c.previewPlain(n), "+ two words") {
			added = n
		}
	}
	if added < 1 {
		t.Fatalf("no added line in %q", c.pv.doc.lines)
	}
	check := func(name string, want int) string {
		t.Helper()
		row := c.drawPreview(at)[added]
		if got := ansi.StringWidth(row); got != at.W {
			t.Errorf("%s: the row takes %d cells of %d", name, got, at.W)
		}
		if got := changedCells(row); got != want {
			t.Errorf("%s: %d cells with the background, want %d: %q", name, got, want, row)
		}
		return row
	}
	check("plain", full)

	c.mark = 6
	if row := check("asked for", full); !strings.HasPrefix(row, ui.Paint(theme.Amber).Render("▌")) {
		t.Errorf("no amber bar in %q", row)
	}
	c.mark = 0

	c.pv.fresh = make([]time.Time, len(c.pv.doc.spans))
	for i := range c.pv.fresh {
		c.pv.fresh[i] = time.Now()
	}
	if row := check("fresh", full); !strings.HasPrefix(ansi.Strip(row), "▌") {
		t.Errorf("no bar in %q", row)
	}
	c.pv.fresh = nil

	x := strings.Index(c.previewPlain(added), "words")
	c.pv.pick = selection{from: spot{added, x}, to: spot{added, x + 4}, moved: true}
	check("a word selected", full-len("words"))
	if got := c.previewSelected(); got != "words" {
		t.Errorf("copied %q", got)
	}

	c.previewSelectAll()
	copied := strings.Split(c.previewSelected(), "\n")
	if len(copied) != len(c.pv.doc.lines) {
		t.Errorf("copied %d rows of %d", len(copied), len(c.pv.doc.lines))
	}
	for _, row := range copied {
		if strings.TrimRight(row, " ") != row {
			t.Errorf("copied with spaces at the end: %q", row)
		}
	}
}
