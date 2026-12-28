// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// panePatch is a patch of git, paneRows what is drawn of it and paneFold the
// list of its files.
const panePatch = `From 46806e4248133e75dae8b4c23f7b5f3964b3a274 Mon Sep 17 00:00:00 2001
From: Ana Lima <ana@example.com>
Date: Sun, 27 Dec 2026 23:44:53 -0300
Subject: [PATCH] fix(cart): count the quantity

It took one unit.
---
 src/cart.go | 5 +++--
 1 file changed

diff --git a/docs/guide.md b/docs/cart-guide.md
similarity index 100%
rename from docs/guide.md
rename to docs/cart-guide.md
diff --git a/src/cart.go b/src/cart.go
index e137522..939db17 100644
--- a/src/cart.go
+++ b/src/cart.go
@@ -12,4 +12,5 @@ func Total(items []Item) int {
 	for _, item := range items {
-		total += item.Price
+		// the price is of one unit
+		total += item.Price * item.Quantity
 	}
 	return total
diff --git a/src/item.go b/src/item.go
new file mode 100644
--- /dev/null
+++ b/src/item.go
@@ -0,0 +1 @@
+package cart
\ No newline at end of file
-- 
2.98.0

`

var (
	paneRows = []string{
		"3 files changed  +3 −1",
		"",
		"From: Ana Lima <ana@example.com>",
		"Date: Sun, 27 Dec 2026 23:44:53 -0300",
		"[PATCH] fix(cart): count the quantity",
		"",
		"It took one unit.",
		"",
		"docs/guide.md → docs/cart-guide.md  renamed",
		"",
		"src/cart.go  +2  −1",
		"  ⋯   func Total(items []Item) int {",
		" 12       for _, item := range items {",
		" 13 −         total += item.Price",
		" 13 +         // the price is of one unit",
		" 14 +         total += item.Price * item.Quantity",
		" 15       }",
		" 16       return total",
		"",
		"src/item.go  new  +1",
		"  ⋯",
		"  1 + package cart",
		"      No newline at end of file",
	}
	paneFold = []string{
		"3 files changed  +3 −1",
		"docs/guide.md → docs/cart-guide.md  renamed",
		"src/cart.go  +2  −1",
		"src/item.go  new  +1",
	}
)

// paneLine is the line of panePatch, from 0, that has text.
func paneLine(text string) int {
	return strings.Count(panePatch[:strings.Index(panePatch, text)], "\n")
}

// patchFoldButton is the button that leaves only the list of files, if there is one.
func patchFoldButton(c *Card) *action {
	for _, a := range c.modeButtons() {
		if a.label == " fold " {
			return &a
		}
	}
	return nil
}

// isDrawn checks the rows of the preview of the card.
func isDrawn(t *testing.T, c *Card, when string, want []string) {
	t.Helper()
	if got := summaryRows(*c.pv.doc); !slices.Equal(got, want) {
		t.Fatalf("%s:\n got %q\nwant %q", when, got, want)
	}
}

func TestDiffPaneModes(t *testing.T) {
	files := map[string]string{"a.diff": panePatch, "b.patch": panePatch, "c.PATCH": panePatch, "d.patch": strings.ReplaceAll(panePatch, "\n", "\r\n"), "e.diff": bom + panePatch}
	c, dir, _ := fileCard(t, 160, files)
	for name := range files {
		path := filepath.Join(dir, name)
		takeIn(t, c, path)
		if c.view() != modeSource || c.showsPreview() || len(c.modeButtons()) != 3 || patchFoldButton(c) != nil {
			t.Fatalf("%s did not open in source with three buttons", name)
		}
		answered(c, c.Update(alt('z')))
		if c.plugin.folds[path] {
			t.Errorf("%s: alt+z folded the preview in source", name)
		}
		for _, mode := range []viewMode{modeSplit, modePreview} {
			c.setMode(mode)
			rendered(c)
			isDrawn(t, c, name, paneRows)
			if d := c.pv.doc; d.warn || !d.discrete || d.api || len(d.notes) > 0 {
				t.Errorf("%s: warn %v, discrete %v, api %v, notes %v", name, d.warn, d.discrete, d.api, d.notes)
			}
			if b := patchFoldButton(c); b == nil || b.main || b.key != "alt+z" || !strings.Contains(screenText(c), " fold ") {
				t.Errorf("%s in mode %d: fold button %+v", name, mode, b)
			}
		}
	}
}

// Lines added and removed have each its background and sign on the screen, in
// the split too.
func TestDiffPaneBackgrounds(t *testing.T) {
	c, _ := apiCard(t, "a.diff", panePatch)
	c.pv.top = slices.Index(paneRows, "src/cart.go  +2  −1")
	added, removed := diffPaper(theme.DiffAddBg), diffPaper(theme.DiffDelBg)
	for i, row := range c.drawPreview(c.previewArea(c.areas()))[:len(paneRows)-c.pv.top] {
		plain := paneRows[c.pv.top+i]
		if strings.Contains(row, added) != strings.HasPrefix(plain[min(3, len(plain)):], " + ") ||
			strings.Contains(row, removed) != strings.HasPrefix(plain[min(3, len(plain)):], " − ") {
			t.Errorf("%q is drawn as %q", plain, row)
		}
	}
}

// The choice to fold is of each file, by the key or by the button.
func TestDiffPaneFold(t *testing.T) {
	c, dir, _ := fileCard(t, 160, map[string]string{"a.diff": panePatch, "b.patch": panePatch})
	a, b := filepath.Join(dir, "a.diff"), filepath.Join(dir, "b.patch")
	takeIn(t, c, a)
	c.setMode(modeSplit)
	rendered(c)
	if !answered(c, c.Update(alt('z'))) {
		t.Fatal("alt+z asked for nothing")
	}
	isDrawn(t, c, "after alt+z", paneFold)
	if button := patchFoldButton(c); button == nil || !button.main {
		t.Errorf("the button is not filled: %+v", button)
	}
	c.setMode(modePreview)
	rendered(c)
	isDrawn(t, c, "alone", paneFold)
	takeIn(t, c, b)
	c.setMode(modeSplit)
	rendered(c)
	isDrawn(t, c, "the other file", paneRows)
	takeIn(t, c, a)
	rendered(c)
	isDrawn(t, c, "back", paneFold)
	if !answered(c, patchFoldButton(c).do()) {
		t.Fatal("the button asked for nothing")
	}
	isDrawn(t, c, "after the button", paneRows)
}

// The file at the top stays there when the others fold.
func TestDiffPaneFoldKeepsTheFileInView(t *testing.T) {
	var b strings.Builder
	for i := range 200 {
		fmt.Fprintf(&b, "diff --git a/f%d b/f%d\n--- a/f%d\n+++ b/f%d\n@@ -1 +1 @@\n-a\n+b\n", i, i, i, i)
	}
	c, dir, _ := fileCard(t, 160, map[string]string{"a.diff": b.String()})
	takeIn(t, c, filepath.Join(dir, "a.diff"))
	c.setMode(modePreview)
	rendered(c)
	c.pv.top = int(c.pv.doc.rowOf(6 * 100))
	for _, when := range []string{"open", "folded", "open again"} {
		if got := c.previewPlain(c.pv.top); got != "f100  +1  −1" {
			t.Fatalf("%s: the top is %q", when, got)
		}
		if !answered(c, c.Update(alt('z'))) {
			t.Fatal("alt+z asked for nothing")
		}
		c.pv.top = c.previewClamped(c.previewArea(c.areas()).H)
	}
}

func TestDiffPaneEditAndSave(t *testing.T) {
	for name, src := range map[string]string{"a.diff": panePatch, "crlf.patch": strings.ReplaceAll(panePatch, "\n", "\r\n"), "bom.diff": bom + panePatch} {
		c, path := apiCard(t, name, src)
		line, column := paneLine("+package cart"), len("+package ")
		typeOver(c, line, column, column+1, 'k')
		rendered(c)
		want := slices.Clone(paneRows)
		want[21] = "  1 + package kart"
		isDrawn(t, c, name+" edited", want)
		c.Update(ctrlKey('s'))
		if got := read(t, path); got != strings.Replace(src, "+package cart", "+package kart", 1) {
			t.Errorf("%s: save changed other bytes: %q", name, got)
		}
	}
}

// A line typed in a block is drawn with the others, and a note says that the
// header does not count it. Folding does not hide the note.
func TestDiffPaneCountBrokenWhileTyping(t *testing.T) {
	c, _ := apiCard(t, "a.patch", panePatch)
	line := paneLine("+\t\t// the price")
	c.doc.move(pos{line, len([]rune(c.doc.lines[line]))}, false)
	c.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	for c.doc.cur.col > 0 { // the indentation the editor gave to the line
		c.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
		if c.doc.cur.line == line {
			t.Fatal("the new line was taken out")
		}
	}
	c.Update(letter('+'))
	c.Update(letter('x'))
	rendered(c)
	note := fmt.Sprintf("! block of 4 old and 6 new lines, not the 4 and 5 of its header (line %d)", paneLine("@@ -12")+1)
	has := func(when string, rows int) {
		t.Helper()
		var got []string
		plain := summaryRows(*c.pv.doc)
		for _, n := range c.pv.doc.notes {
			got = append(got, plain[n])
		}
		if noSpaces(strings.Join(got, "")) != noSpaces(note) || len(plain) != rows+len(got) {
			t.Fatalf("%s: notes %q in %q", when, got, plain)
		}
		drawn := c.drawPreview(c.previewArea(c.areas()))
		if row := drawn[c.pv.doc.notes[0]-c.pv.top]; !strings.Contains(row, ui.Paint(theme.Amber).Render(got[0])) {
			t.Errorf("%s: the note is not amber: %q", when, row)
		}
	}
	has("open", len(paneRows)+1)
	rows := summaryRows(*c.pv.doc)
	if at := slices.Index(rows, " 14 + x"); at < 0 || !strings.HasPrefix(rows[at+1], " 15 + ") || c.pv.doc.isNote(at) {
		t.Fatalf("the line typed is not in its place: %q", rows)
	}
	if !strings.HasPrefix(rows[0], "3 files changed  +4 ") {
		t.Errorf("the line typed is not counted: %q", rows[0])
	}
	answered(c, c.Update(alt('z')))
	has("folded", len(paneFold))
	answered(c, c.Update(alt('z')))
	for range 20 {
		if c.doc.String() == panePatch {
			break
		}
		c.Update(ctrlKey('z'))
	}
	rendered(c)
	isDrawn(t, c, "undone", paneRows)
}

// Each row is at its line of the patch, and a line of git, which has no row, is
// at the one above.
func TestDiffPaneLineMap(t *testing.T) {
	t.Parallel()
	d := renderDiff(panePatch, 60, false)
	rows := summaryRows(d)
	at := func(prefix string) int {
		return slices.IndexFunc(rows, func(row string) bool { return strings.HasPrefix(row, prefix) })
	}
	for text, row := range map[string]string{
		"From: Ana": "From: Ana", "Subject:": "[PATCH]", "diff --git a/docs": "docs/guide.md", "similarity": "docs/guide.md", "rename to": "docs/guide.md",
		"diff --git a/src/cart.go": "src/cart.go", "index e137522": "src/cart.go", "+++ b/src/cart.go": "src/cart.go", "@@ -12": "  ⋯   func", "-\t\ttotal": " 13 −", "+\t\ttotal": " 14 +",
		"diff --git a/src/item.go": "src/item.go", "+package": "  1 +", "\\ No newline": "      No", "2.98.0": "      No",
	} {
		if got := int(d.rowOf(float64(paneLine(text)))); got != at(row) {
			t.Errorf("%q is at row %d %q, want %q", text, got, rows[got], row)
		}
	}
	for row, text := range map[string]string{"From: Ana": "From: Ana", "src/cart.go": "diff --git a/src/cart.go", " 13 −": "-\t\ttotal", " 15 ": " \t}\n", "src/item.go": "diff --git a/src/item.go"} {
		if got := int(d.lineOf(float64(at(row)))); got != paneLine(text) {
			t.Errorf("row %q is of line %d, want %q", row, got+1, text)
		}
	}
}

// A patch opened at a line shows the row of that line, marked.
func TestDiffPaneGoesToALine(t *testing.T) {
	var b strings.Builder
	for i := range 200 {
		fmt.Fprintf(&b, "--- a/f%d\n+++ b/f%d\n@@ -1 +1 @@\n-a%d\n+b%d\n", i, i, i, i)
	}
	c, dir, _ := fileCard(t, 160, map[string]string{"a.diff": b.String()})
	path := filepath.Join(dir, "a.diff")
	c.plugin.modes[path] = modePreview
	c.show(path, 5*100+5) // the line added to the file 100
	if !rendered(c) {
		t.Fatal("no preview asked for")
	}
	area := c.previewArea(c.areas())
	marked := slices.IndexFunc(c.drawPreview(area), func(row string) bool {
		return strings.HasPrefix(row, ui.Paint(theme.Amber).Render("▌"))
	})
	if marked < 0 || strings.TrimRight(c.previewPlain(c.pv.top+marked), " ") != "  1 + b100" {
		t.Fatalf("row %d is marked: %q", marked, c.previewPlain(c.pv.top+max(marked, 0)))
	}
}

func TestDiffPaneReadAgain(t *testing.T) {
	c, dir, copied := fileCard(t, 220, map[string]string{"a.diff": panePatch})
	path := filepath.Join(dir, "a.diff")
	takeIn(t, c, path)
	c.setMode(modePreview)
	rendered(c)
	c.host = sized{room{dir}, 60, copied}
	if !rendered(c) || c.pv.doc.width != previewWidth(c.previewArea(c.areas())) {
		t.Fatalf("not drawn again at the new width: %d", c.pv.doc.width)
	}
	c.host = sized{room{dir}, 220, copied}
	rendered(c)
	if err := os.WriteFile(path, []byte(panePatch+"--- a/last\n+++ b/last\n@@ -1 +0,0 @@\n-x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c.followDisk()
	if !rendered(c) {
		t.Fatal("not read again")
	}
	want := slices.Concat([]string{"4 files changed  +3 −2"}, paneRows[1:], []string{"", "last  −1", "  ⋯", "  1 − x"})
	isDrawn(t, c, "after a change on disk", want)
}

func TestDiffPaneSelectionDoesNotRender(t *testing.T) {
	c, _ := apiCard(t, "a.diff", panePatch)
	c.Draw()
	at := c.areas().code
	x, y := at.X+c.gutter(), at.Y
	c.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	c.Update(tea.MouseMotionMsg{X: x + 1, Y: y, Button: tea.MouseLeft})
	if c.previewAsk() != nil {
		t.Fatal("selection requested another render")
	}
}

func TestDiffPaneWithNothingToDraw(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		warn      bool
		want      []string
	}{
		{"empty", "", true, []string{emptyFileNote}},
		{"blank", "\n \n", true, []string{diffEmptyNote}},
		{"text", "no diff\n", false, []string{"! no diff found", "", "no diff"}},
		{"over 1 MiB", panePatch + strings.Repeat("\n", maxRead), true, []string{diffSizeNote}},
	} {
		c, dir, _ := fileCard(t, 160, map[string]string{"a.diff": tc.src})
		takeIn(t, c, filepath.Join(dir, "a.diff"))
		c.setMode(modePreview)
		rendered(c)
		if got := summaryRows(*c.pv.doc); c.pv.doc.warn != tc.warn || !slices.Equal(got, tc.want) {
			t.Errorf("%s: warn %v, rows %q, want %q", tc.name, c.pv.doc.warn, got, tc.want)
		}
	}
}

// Nothing in a patch reaches the screen as a sequence.
func TestDiffPaneHostileText(t *testing.T) {
	const bad = "\x1b[2J\x07\x1b]52;c;aGk=\x07\u009b2J\u202e\x1b[31m"
	src := strings.NewReplacer("Ana", "Ana"+bad, "quantity\n", "quantity"+bad+"\n", "one unit", bad, "[]Item", bad, "src/item.go", "src/"+bad, "package", bad, "No newline", bad).Replace(panePatch)
	c, dir, _ := fileCard(t, 160, map[string]string{"a.diff": src})
	takeIn(t, c, filepath.Join(dir, "a.diff"))
	c.setMode(modePreview)
	rendered(c)
	for _, folded := range []bool{false, true} {
		if err := checkDiffDoc(*c.pv.doc, c.pv.doc.width, strings.Count(src, "\n")+1); err != nil {
			t.Errorf("folded %v: %v", folded, err)
		}
		for _, row := range c.drawPreview(c.previewArea(c.areas())) {
			if strings.Contains(row, "\x1b[2J") || strings.Contains(row, "\x1b]") || strings.Contains(row, "\x1b[31m") || strings.ContainsAny(row, "\u009b\u202e\x07") {
				t.Errorf("folded %v: the screen has %q", folded, row)
			}
		}
		answered(c, c.Update(alt('z')))
	}
}
