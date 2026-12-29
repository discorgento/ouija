// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"path/filepath"
	"strings"
	"testing"
)

// A reader that panics costs its preview, and not the workspace and its agents.
func TestPreviewSurvivesAPanic(t *testing.T) {
	old := renderKind
	t.Cleanup(func() { renderKind = old })
	renderKind = func(previewKind, string, int, bool, *blockCache, *blockCache) previewDoc { panic("reader") }
	c, dir, _ := fileCard(t, 140, map[string]string{"a.csv": "a,b\n1,2\n"})
	takeIn(t, c, filepath.Join(dir, "a.csv"))
	c.setMode(modePreview)
	if !rendered(c) || !c.pv.doc.warn || !strings.HasPrefix(c.previewPlain(0), "The preview failed") {
		t.Fatalf("unexpected preview %q", c.previewPlain(0))
	}
}

// A render of the file left behind does not hold back that of the one opened,
// nor count as it when it arrives.
func TestOtherFileDoesNotWaitForARender(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.csv": "a\n1\n", "b.csv": "b\n2\n"})
	takeIn(t, c, filepath.Join(dir, "a.csv"))
	c.setMode(modePreview)
	left := c.previewAsk()
	takeIn(t, c, filepath.Join(dir, "b.csv"))
	c.setMode(modePreview)
	opened := c.previewAsk()
	if left == nil || opened == nil {
		t.Fatal("the file opened waits for the one left")
	}
	deliver(c, left())
	if c.pv.doc != nil || c.previewAsk() != nil {
		t.Fatal("the answer of the file left was counted")
	}
	deliver(c, opened())
	if c.pv.doc == nil {
		t.Fatal("the file opened was not drawn")
	}
}
