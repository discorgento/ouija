// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

func TestJSONEmptyFile(t *testing.T) {
	const name = "13-empty.json"
	c, dir, _ := fileCard(t, 160, map[string]string{name: ""})
	takeIn(t, c, filepath.Join(dir, name))
	if !strings.Contains(screenText(c), emptyFileNote) {
		t.Fatal("missing empty file note in source")
	}
	check := func(want string) {
		t.Helper()
		if !rendered(c) || len(c.pv.doc.lines) != 1 || c.previewPlain(0) != want {
			t.Fatalf("unexpected preview in mode %d", c.view())
		}
		rows := c.drawPreview(c.previewArea(c.areas()))
		if strings.Count(strings.Join(strip(rows), "\n"), want) != 1 {
			t.Fatalf("expected one %q in mode %d", want, c.view())
		}
	}
	c.setMode(modePreview)
	check(emptyFileNote)
	c.setMode(modeSplit)
	check(emptyFileNote)
	c.setMode(modePreview)
	check(emptyFileNote)
	c.setMode(modeSplit)
	c.Update(letter('x'))
	check("Invalid JSON at 1:1")
	c.Update(ctrlKey('z'))
	check("Invalid JSON at 1:1")
	c.Update(letter('1'))
	check("1")
}

func TestJSONEmptyFileReload(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.json": "1"})
	path := filepath.Join(dir, "a.json")
	takeIn(t, c, path)
	c.setMode(modeSplit)
	rendered(c)
	for _, tc := range []struct{ src, want string }{{"", emptyFileNote}, {"2", "2"}} {
		if err := os.WriteFile(path, []byte(tc.src), 0600); err != nil {
			t.Fatal(err)
		}
		c.followDisk()
		if !rendered(c) || c.previewPlain(0) != tc.want {
			t.Fatal("preview did not follow the file on disk")
		}
	}
}

func TestJSONDraftOverEmptyFile(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.json": ""})
	path := filepath.Join(dir, "a.json")
	kept := t.TempDir()
	c.plugin.KeepIn(kept)
	takeIn(t, c, path)
	c.setMode(modeSplit)
	c.Update(letter('1'))
	c.Closed()

	plugin := New()
	plugin.KeepIn(kept)
	card, _ := plugin.Open(sized{room{dir}, 160, nil})
	again := card.(*Card)
	again.listFolder(dir)
	takeIn(t, again, path)
	again.setMode(modeSplit)
	if !rendered(again) || again.pv.doc.warn || again.previewPlain(0) != "1" {
		t.Fatal("empty file note hid the restored draft")
	}
}

func TestDrawPreviewWarningColor(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.json": "1"})
	takeIn(t, c, filepath.Join(dir, "a.json"))
	c.setMode(modePreview)
	const message = "Invalid JSON at 1:4"
	amber := ui.Paint(theme.Amber).Render(message)
	for _, warn := range []bool{true, false} {
		c.pv.doc = &previewDoc{warn: warn, lines: []string{message}}
		row := c.drawPreview(c.areas().code)[0]
		if !strings.Contains(row, message) || strings.Contains(row, amber) != warn {
			t.Errorf("unexpected warning color for warn=%v", warn)
		}
	}
}
