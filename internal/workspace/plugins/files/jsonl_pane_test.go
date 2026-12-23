// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

func TestJSONLOpensInSource(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.jsonl": "{\"a\":1}\n", "b.ndjson": "[2]\n", "c.JSONL": "3\n"})
	for name, want := range map[string]string{"a.jsonl": `#1  {"a": 1}`, "b.ndjson": "#1  [2]", "c.JSONL": "#1  3"} {
		takeIn(t, c, filepath.Join(dir, name))
		if !hasPreview(name) || c.view() != modeSource || c.showsPreview() {
			t.Fatalf("%s did not open in source", name)
		}
		c.setMode(modeSplit)
		if !rendered(c) || c.previewPlain(0) != want || !c.pv.doc.discrete {
			t.Fatalf("%s: unexpected preview %q", name, c.previewPlain(0))
		}
		c.setMode(modePreview)
		if c.previewPlain(0) != want {
			t.Fatalf("%s: preview mode lost the records", name)
		}
		c.setMode(modeSource)
		if c.showsPreview() {
			t.Fatalf("%s: source mode shows the preview", name)
		}
	}
}

func TestJSONLEmptyFile(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.jsonl": ""})
	takeIn(t, c, filepath.Join(dir, "a.jsonl"))
	check := func(want string) {
		t.Helper()
		if !rendered(c) || len(c.pv.doc.lines) != 1 || c.previewPlain(0) != want {
			t.Fatalf("unexpected preview %q in mode %d", c.previewPlain(0), c.view())
		}
	}
	c.setMode(modeSplit)
	check(emptyFileNote)
	c.Update(letter('x'))
	check("#1  Invalid JSON at column 1")
	c.Update(ctrlKey('z'))
	check(jsonlEmptyNote)
}

func TestJSONLTruncatedReader(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.jsonl": "1\n" + strings.Repeat(" ", maxRead)})
	takeIn(t, c, filepath.Join(dir, "a.jsonl"))
	c.setMode(modePreview)
	if !rendered(c) || !c.pv.doc.warn || c.previewPlain(0) != jsonlSizeNote || len(c.raw) == 0 {
		t.Fatal("rendered partial document")
	}
}

func TestJSONLEditSaveKeepsTheRest(t *testing.T) {
	const src = "{\"a\":1}\r\n{\"b\":2}\r\n\r\n{\"c\": [1, {\"d\":3}]}\r\n"
	c, dir, _ := fileCard(t, 160, map[string]string{"a.jsonl": src})
	path := filepath.Join(dir, "a.jsonl")
	takeIn(t, c, path)
	c.setMode(modeSplit)
	if !rendered(c) || c.previewPlain(1) != `#2  {"b": 2}` || c.previewPlain(2) != `#4  {"c": […2 items]}` {
		t.Fatalf("unexpected preview %q %q", c.previewPlain(1), c.previewPlain(2))
	}
	c.doc.move(pos{1, 5}, false)
	c.doc.move(pos{1, 6}, true)
	c.Update(letter('5'))
	if !rendered(c) || c.previewPlain(1) != `#2  {"b": 5}` {
		t.Fatalf("preview did not follow edit: %q", c.previewPlain(1))
	}
	c.Update(ctrlKey('s'))
	got, err := os.ReadFile(path)
	if err != nil || string(got) != strings.Replace(src, `"b":2`, `"b":5`, 1) {
		t.Fatalf("save changed unrelated bytes %q %v", got, err)
	}
}

func TestJSONLSelectionDoesNotRender(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.jsonl": "{\"a\":[1,2]}\n{\n"})
	takeIn(t, c, filepath.Join(dir, "a.jsonl"))
	c.setMode(modeSplit)
	if !rendered(c) {
		t.Fatal("no preview asked for")
	}
	c.Draw()
	at := c.areas().code
	x, y := at.X+c.gutter(), at.Y
	c.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	c.Update(tea.MouseMotionMsg{X: x + 1, Y: y, Button: tea.MouseLeft})
	if c.previewAsk() != nil {
		t.Fatal("selection requested another render")
	}
}

func TestJSONLNoteIsAmberWhole(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.jsonl": "1\n{\n3\n"})
	takeIn(t, c, filepath.Join(dir, "a.jsonl"))
	c.setMode(modePreview)
	if !rendered(c) {
		t.Fatal("no preview asked for")
	}
	rows := c.drawPreview(c.areas().code)
	if !strings.Contains(rows[1], ui.Paint(theme.Amber).Render("#2  Invalid JSON at column 1")) {
		t.Fatalf("the note is not amber from its number to its end: %q", rows[1])
	}
	if strings.Contains(rows[0], ui.Paint(theme.Amber).Render("#1")) {
		t.Fatal("a record is amber")
	}
}
