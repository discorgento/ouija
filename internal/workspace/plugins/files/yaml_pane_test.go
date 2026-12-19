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

func TestYAMLOpensInSource(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.yaml": "a: 1\n", "b.yml": "b: 2\n", "c.YAML": "c: 3\n"})
	for name, want := range map[string]string{"a.yaml": "a: 1", "b.yml": "b: 2", "c.YAML": "c: 3"} {
		takeIn(t, c, filepath.Join(dir, name))
		if !hasPreview(name) || c.view() != modeSource || c.showsPreview() {
			t.Fatalf("%s did not open in source", name)
		}
		c.setMode(modeSplit)
		if !rendered(c) || c.previewPlain(0) != want || !c.pv.doc.discrete {
			t.Fatalf("%s: unexpected preview %q", name, c.previewPlain(0))
		}
	}
}

func TestYAMLEmptyFile(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.yaml": ""})
	takeIn(t, c, filepath.Join(dir, "a.yaml"))
	if !strings.Contains(screenText(c), emptyFileNote) {
		t.Fatal("missing empty file note in source")
	}
	check := func(want string) {
		t.Helper()
		if !rendered(c) || len(c.pv.doc.lines) != 1 || c.previewPlain(0) != want {
			t.Fatalf("unexpected preview in mode %d", c.view())
		}
	}
	c.setMode(modePreview)
	check(emptyFileNote)
	c.setMode(modeSplit)
	check(emptyFileNote)
	c.Update(letter('x'))
	check("x")
	c.Update(ctrlKey('z'))
	check("No YAML content.")
}

func TestYAMLTruncatedReader(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.yaml": "a: 1\n" + strings.Repeat(" ", maxRead)})
	takeIn(t, c, filepath.Join(dir, "a.yaml"))
	c.setMode(modePreview)
	if !rendered(c) || !c.pv.doc.warn || c.previewPlain(0) != yamlSizeNote || len(c.raw) == 0 {
		t.Fatal("rendered partial document")
	}
}

func TestYAMLEditSaveKeepsTheRest(t *testing.T) {
	const src = "# top\na: 1 # keep\nb:\n  - x # also\n\n---\nc: |\n  text\n"
	c, dir, _ := fileCard(t, 160, map[string]string{"a.yaml": src})
	path := filepath.Join(dir, "a.yaml")
	takeIn(t, c, path)
	c.setMode(modeSplit)
	if !rendered(c) || c.previewPlain(0) != "── document 1 ──" {
		t.Fatalf("unexpected preview %q", c.previewPlain(0))
	}
	c.doc.move(pos{1, 3}, false)
	c.doc.move(pos{1, 4}, true)
	c.Update(letter('2'))
	if !rendered(c) || c.previewPlain(1) != "a: 2" {
		t.Fatal("preview did not follow edit")
	}
	c.Update(ctrlKey('s'))
	got, err := os.ReadFile(path)
	if err != nil || string(got) != strings.Replace(src, "a: 1", "a: 2", 1) {
		t.Fatalf("save changed unrelated bytes %q %v", got, err)
	}
}

func TestYAMLSelectionDoesNotRender(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.yaml": strings.Repeat("a: [1, 2]\n", 1)})
	takeIn(t, c, filepath.Join(dir, "a.yaml"))
	c.setMode(modeSplit)
	rendered(c)
	c.Draw()
	at := c.areas().code
	x, y := at.X+c.gutter(), at.Y
	c.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	c.Update(tea.MouseMotionMsg{X: x + 1, Y: y, Button: tea.MouseLeft})
	if c.previewAsk() != nil {
		t.Fatal("selection requested another render")
	}
}

func TestDrawPreviewNoteColor(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.yaml": "a: 1\n"})
	takeIn(t, c, filepath.Join(dir, "a.yaml"))
	c.setMode(modePreview)
	const message = "! alias not supported (line 2)"
	c.pv.doc = &previewDoc{lines: []string{"a:", message, "b: 1"}, notes: []int{1}}
	rows := c.drawPreview(c.areas().code)
	amber := ui.Paint(theme.Amber).Render(message)
	for i, want := range []bool{false, true, false} {
		if strings.Contains(rows[i], amber) != want {
			t.Errorf("row %d amber %v, want %v", i, !want, want)
		}
	}
	if strings.Contains(rows[0], ui.Paint(theme.Amber).Render("a:")) {
		t.Error("a row that is no note is amber")
	}
}

func TestYAMLLineMap(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, src string
		line      []float64 // lines of the file ...
		row       []float64 // ... and the rows they are at, from the first
	}{
		{"literal block", "a: |\n  x\n  y\nb: 1\n", []float64{0, 1, 2, 2.5, 3}, []float64{0, 1, 2, 2, 3}},
		{"documents", "---\na: 1\n---\nb: 2\n", []float64{0, 1, 2, 3}, []float64{0, 1, 2, 3}},
		{"sequences", "k:\n  - a: 1\n    b: 2\n  - c\n", []float64{0, 1, 2, 3}, []float64{0, 1, 2, 3}},
	} {
		d := renderYAML(tc.src, 80)
		if d.warn {
			t.Fatalf("%s: warning %q", tc.name, d.lines)
		}
		for i, line := range tc.line {
			if got := d.rowOf(line); !near(got, tc.row[i]) {
				t.Errorf("%s: rowOf(%v) = %v, want %v", tc.name, line, got, tc.row[i])
			}
		}
		for i, row := range tc.row {
			if got := d.lineOf(row); !near(got, float64(int(tc.line[i]))) {
				t.Errorf("%s: lineOf(%v) = %v, want %v", tc.name, row, got, float64(int(tc.line[i])))
			}
		}
	}
	long := renderYAML("a: "+strings.Repeat("x", 100)+"\nb: 1\n", 20)
	if len(long.lines) < 6 || long.rowOf(0) != 0 || long.rowOf(1) != float64(len(long.lines)-1) || long.lineOf(3) != 0 || long.lineOf(float64(len(long.lines)-1)) != 1 {
		t.Fatalf("wrapped value: %d rows, row of line 1 %v", len(long.lines), long.rowOf(1))
	}
	if from, to := long.linesOf(2, 3); from != 1 || to != 1 {
		t.Fatalf("linesOf = %d, %d", from, to)
	}
	if span, ok := long.blockAt(0); !ok || span.rowFrom != 0 {
		t.Fatal("no block at the first line")
	}
}
