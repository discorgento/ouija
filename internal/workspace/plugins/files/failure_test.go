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
