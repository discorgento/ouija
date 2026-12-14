// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// splitOf opens source in the split with its preview delivered and drawn.
func splitOf(t *testing.T, source string) *Card {
	t.Helper()
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": source})
	takeIn(t, c, filepath.Join(dir, "a.md"))
	c.Update(ctrlKey('e'))
	for rendered(c) {
	}
	c.Draw()
	if c.view() != modeSplit || !c.editing {
		t.Fatalf("view %d, editing %v", c.view(), c.editing)
	}
	return c
}

// wheel turns the wheel n times over a column.
func wheel(c *Card, over int, down bool, n int) {
	a := c.areas().code
	if over == 2 {
		a = c.areas().view
	}
	button := tea.MouseWheelUp
	if down {
		button = tea.MouseWheelDown
	}
	for range n {
		c.Update(tea.MouseWheelMsg{X: a.X + 4, Y: a.Y + 3, Button: button})
		c.Draw()
	}
}

// The preview goes to the block of what is at the top of the text.
func TestSourceScrollMovesThePreview(t *testing.T) {
	c := splitOf(t, manyBlocks(60))
	wheel(c, 1, true, 8)
	line := c.sourceAnchor()
	if c.at == 0 || c.pv.top == 0 {
		t.Fatalf("nothing moved: text at %d, preview at %d", c.at, c.pv.top)
	}
	if got := c.pv.doc.lineOf(float64(c.pv.top)); math.Abs(got-line) > 1.5 {
		t.Fatalf("the text is at line %.1f and the preview at line %.1f", line, got)
	}
	if want := fmt.Sprintf("Section %d", int(line)/4+1); !strings.Contains(ansi.Strip(strings.Join(c.pv.doc.lines[c.pv.top:c.pv.top+6], "\n")), want) {
		t.Fatalf("no %q at the top of the preview:\n%s", want, ansi.Strip(strings.Join(c.pv.doc.lines[c.pv.top:c.pv.top+6], "\n")))
	}
}

// A tall block, a table, is crossed by the text in the same proportion.
func TestPreviewScrollMovesTheSource(t *testing.T) {
	var table strings.Builder
	table.WriteString("| Name | Value |\n|---|---|\n")
	for i := range 30 {
		fmt.Fprintf(&table, "| row %d | v%d |\n", i, i)
	}
	c := splitOf(t, manyBlocks(10)+"\n"+table.String()+"\n"+manyBlocks(10))
	var tall span
	for _, s := range c.pv.doc.spans {
		if s.rowTo-s.rowFrom > tall.rowTo-tall.rowFrom {
			tall = s
		}
	}
	if tall.rowTo-tall.rowFrom < 10 {
		t.Fatalf("no tall block: %+v", tall)
	}
	middle := (tall.rowFrom + tall.rowTo) / 2
	for range 400 {
		if c.pv.top >= middle {
			break
		}
		wheel(c, 2, true, 1)
	}
	line := c.sourceAnchor()
	if line < float64(tall.srcFrom) || line > float64(tall.srcTo+1) {
		t.Fatalf("the text is at line %.1f, out of the table at %d-%d", line, tall.srcFrom, tall.srcTo)
	}
	got := (line - float64(tall.srcFrom)) / float64(tall.srcTo+1-tall.srcFrom)
	want := float64(c.pv.top-tall.rowFrom) / float64(tall.rowTo-tall.rowFrom)
	if math.Abs(got-want) > 0.1 {
		t.Fatalf("crossed %.2f of the table in the text and %.2f in the preview", got, want)
	}
}

// The cursor leaving the text brings both with it.
func TestCursorDownScrollsBoth(t *testing.T) {
	c := splitOf(t, manyBlocks(60))
	for range 80 {
		c.Update(tea.KeyPressMsg{Code: tea.KeyDown})
		c.Draw()
	}
	if c.at == 0 || c.pv.top == 0 {
		t.Fatalf("text at %d, preview at %d", c.at, c.pv.top)
	}
	if got := c.pv.doc.lineOf(float64(c.pv.top)); math.Abs(got-c.sourceAnchor()) > 1.5 {
		t.Fatalf("the text is at line %.1f and the preview at line %.1f", c.sourceAnchor(), got)
	}
}

// Going to a line shows its block in the preview.
func TestGoToLineScrollsBoth(t *testing.T) {
	c := splitOf(t, manyBlocks(200))
	c.Update(ctrlKey('g'))
	for _, r := range "300" {
		c.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	c.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	c.Draw()
	top := c.pv.top
	if top == 0 || !strings.Contains(ansi.Strip(strings.Join(c.pv.doc.lines[top:top+c.areas().view.H], "\n")), "Section 75") {
		t.Fatalf("the preview is at row %d, with no block of line 300", top)
	}
}

// What the sync moves is not taken for the user moving it, so the columns do not
// push each other back and forth.
func TestSyncDoesNotEcho(t *testing.T) {
	c := splitOf(t, manyBlocks(60))
	wheel(c, 1, true, 8)
	at, skip, top := c.at, c.skip, c.pv.top
	for range 5 {
		c.Draw()
	}
	if c.at != at || c.skip != skip || c.pv.top != top {
		t.Fatalf("drawing moved them: text %d/%d→%d/%d, preview %d→%d", at, skip, c.at, c.skip, top, c.pv.top)
	}
	c.followSource()
	if c.at != at || c.skip != skip {
		t.Fatalf("following the text moved the text: %d/%d", c.at, c.skip)
	}
	c.followPreview()
	if c.pv.top != top {
		t.Fatalf("following the preview moved the preview: %d", c.pv.top)
	}
	wheel(c, 2, true, 6)
	at, top = c.at, c.pv.top
	for range 5 {
		c.Draw()
	}
	if c.at != at || c.pv.top != top {
		t.Fatalf("drawing moved them after the preview was scrolled: text %d→%d, preview %d→%d", at, c.at, top, c.pv.top)
	}
}

// A new render brings the preview to where the text is, as it is what is typed in.
func TestTypingKeepsThePreviewWhereTheTextIs(t *testing.T) {
	c := splitOf(t, manyBlocks(60))
	for range 80 {
		c.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	}
	c.Draw()
	for _, r := range "word " {
		c.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	for rendered(c) {
	}
	c.Draw()
	if c.pv.top == 0 {
		t.Fatal("the preview did not move")
	}
	if got := c.pv.doc.lineOf(float64(c.pv.top)); math.Abs(got-c.sourceAnchor()) > 1.5 {
		t.Fatalf("the text is at line %.1f and the preview at line %.1f", c.sourceAnchor(), got)
	}
}

// The wheel past the end of the rendered file does not take the text anywhere.
func TestPreviewPastItsEndLeavesTheText(t *testing.T) {
	c := splitOf(t, "# Short\n\nA paragraph.\n")
	wheel(c, 2, true, 5)
	if c.at != 0 || c.skip != 0 || c.pv.top != 0 {
		t.Fatalf("text at %d/%d, preview at %d", c.at, c.skip, c.pv.top)
	}
	c = splitOf(t, manyBlocks(60))
	wheel(c, 2, true, 200)
	last := len(c.pv.doc.lines) - c.areas().view.H
	if c.pv.top != last {
		t.Fatalf("the preview is at %d, not at the last page, %d", c.pv.top, last)
	}
	if got := c.pv.doc.lineOf(float64(last)); math.Abs(got-c.sourceAnchor()) > 1.5 {
		t.Fatalf("the preview is at line %.1f and the text at %.1f", got, c.sourceAnchor())
	}
}

// Leaving the editor in the split leaves the two columns on the screen, each on
// its own, and drawing them does not fail.
func TestSplitAfterEscapeDraws(t *testing.T) {
	c := splitOf(t, manyBlocks(40))
	c.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	for rendered(c) {
	}
	for range 3 {
		c.Draw()
	}
	if c.view() != modeSplit || c.editing {
		t.Fatalf("view %d, editing %v", c.view(), c.editing)
	}
	wheel(c, 2, true, 3)
	if c.pv.top == 0 {
		t.Fatal("the preview did not scroll")
	}
}

// What was picked in the rendered file is not copied after a click elsewhere.
func TestPickInThePreviewEndsWithAClickElsewhere(t *testing.T) {
	c := splitOf(t, manyBlocks(40))
	c.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	for rendered(c) {
	}
	c.Draw()
	v, a := c.areas().view, c.areas().code
	c.Update(tea.MouseClickMsg{X: v.X + 1, Y: v.Y, Button: tea.MouseLeft})
	c.Update(tea.MouseMotionMsg{X: v.X + 12, Y: v.Y + 1, Button: tea.MouseLeft})
	c.Update(tea.MouseReleaseMsg{X: v.X + 12, Y: v.Y + 1, Button: tea.MouseLeft})
	if c.previewSelected() == "" {
		t.Fatal("nothing was picked")
	}
	c.Update(tea.MouseClickMsg{X: a.X + 3, Y: a.Y + 2, Button: tea.MouseLeft})
	if got := c.previewSelected(); got != "" {
		t.Fatalf("still picked: %q", got)
	}
}
