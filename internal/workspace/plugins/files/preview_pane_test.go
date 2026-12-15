// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// manyBlocks is a file of numbered paragraphs, each of them a block.
func manyBlocks(n int) string {
	var s strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&s, "## Section %d\n\nParagraph %d of the file.\n\n", i, i)
	}
	return s.String()
}

// screenText is what the card draws, without colors.
func screenText(c *Card) string { return strings.Join(strip(c.Draw()), "\n") }

// The rendered file shows after what was asked for arrives, not before.
func TestPreviewShowsWhenItArrives(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": sample})
	takeIn(t, c, filepath.Join(dir, "a.md"))
	if !strings.Contains(screenText(c), "Rendering…") {
		t.Fatal("it does not say it is rendering")
	}
	cmd := c.previewAsk()
	if cmd == nil {
		t.Fatal("nothing asked for")
	}
	if c.previewAsk() != nil {
		t.Fatal("asked twice while one is being made")
	}
	deliver(c, cmd())
	if s := screenText(c); strings.Contains(s, "Rendering…") || !strings.Contains(s, "Some words here.") {
		t.Fatalf("not rendered:\n%s", s)
	}
	if c.previewAsk() != nil {
		t.Fatal("asked again for the same text")
	}
}

// What arrives for a text that is not the one of now is dropped.
func TestPreviewDropsAnOldAnswer(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": sample})
	takeIn(t, c, filepath.Join(dir, "a.md"))
	c.Update(ctrlKey('e'))
	old := c.previewAsk()
	c.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	deliver(c, old())
	if c.pv.doc != nil {
		t.Fatal("an old text was taken")
	}
	if !rendered(c) || c.pv.doc == nil {
		t.Fatal("the new text was not asked for")
	}
}

// Letters typed while a render is being made ask for one more, not one each.
func TestTypingAsksForOneRenderMore(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": "\n"})
	takeIn(t, c, filepath.Join(dir, "a.md"))
	c.Update(ctrlKey('e'))
	first := c.previewAsk()
	asked := 1
	for _, r := range "# Novo" {
		c.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
		if c.previewAsk() != nil {
			asked++
		}
	}
	deliver(c, first())
	for rendered(c) {
		asked++
	}
	if asked != 2 {
		t.Fatalf("%d renders for six letters", asked)
	}
}

// What is typed shows in the rendered file as it would in the file.
func TestSplitShowsWhatIsTyped(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": "\n"})
	takeIn(t, c, filepath.Join(dir, "a.md"))
	c.Update(ctrlKey('e'))
	for _, r := range "# Novo" {
		c.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	for rendered(c) {
	}
	var line string
	for _, row := range c.pv.doc.lines {
		if strings.Contains(ansi.Strip(row), "Novo") {
			line = row
		}
	}
	if line == "" || !strings.Contains(line, "\x1b[") {
		t.Fatalf("no title in style: %q", c.pv.doc.lines)
	}
	if s := screenText(c); !strings.Contains(s, "│") || strings.Count(s, "Novo") < 2 {
		t.Fatalf("not in both columns:\n%s", s)
	}
}

// The rendered file stops where its rows end.
func TestPreviewScrollStaysInTheText(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": manyBlocks(40)})
	takeIn(t, c, filepath.Join(dir, "a.md"))
	rendered(c)
	c.Draw()
	h := c.areas().code.H
	c.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
	c.Draw()
	if want := len(c.pv.doc.lines) - h; c.pv.top != want {
		t.Fatalf("end: top %d, want %d", c.pv.top, want)
	}
	c.Update(tea.KeyPressMsg{Code: tea.KeyHome})
	c.Update(tea.KeyPressMsg{Code: tea.KeyPgDown})
	if c.pv.top != h-1 {
		t.Fatalf("page down: top %d", c.pv.top)
	}
	c.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	c.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	c.Update(tea.KeyPressMsg{Code: tea.KeyHome})
	c.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	if c.pv.top != 0 {
		t.Fatalf("up from the start: top %d", c.pv.top)
	}
	a := c.areas().code
	c.Update(tea.MouseWheelMsg{X: a.X + 4, Y: a.Y + 3, Button: tea.MouseWheelDown})
	if c.pv.top != 3 {
		t.Fatalf("wheel: top %d", c.pv.top)
	}
	c.Update(tea.MouseWheelMsg{X: a.X + 4, Y: a.Y + 3, Button: tea.MouseWheelUp})
	c.Update(tea.MouseWheelMsg{X: a.X + 4, Y: a.Y + 3, Button: tea.MouseWheelUp})
	if c.pv.top != 0 {
		t.Fatalf("wheel up: top %d", c.pv.top)
	}
	if s := c.bars(c.areas())[2]; s.top == nil || s.rows != len(c.pv.doc.lines) {
		t.Fatalf("the bar: %+v", s)
	}
}

// A file asked for at a line shows that line in the top third, and marks its block.
func TestPreviewShowsTheLineAskedFor(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": manyBlocks(40)})
	path := filepath.Join(dir, "a.md")
	c.show(path, 99) // "## Section 25" is at line 97 and its paragraph at 99
	c.read = true
	rendered(c)
	rows := strip(c.Draw())
	at := c.areas().code
	block, ok := c.pv.doc.blockAt(98)
	if !ok {
		t.Fatal("no block holds the line")
	}
	var marked []string
	for i := range at.H {
		if row := rows[at.Y-c.areas().card.Y+i]; strings.Contains(row, "▌") {
			marked = append(marked, row)
		}
	}
	if len(marked) != block.rowTo-block.rowFrom || !strings.Contains(strings.Join(marked, "\n"), "Paragraph 25") {
		t.Fatalf("marked %d rows, the block has %d: %q", len(marked), block.rowTo-block.rowFrom, marked)
	}
	if first := c.pv.top; first == 0 || block.rowFrom-first != at.H/3 && block.rowFrom-first != at.H/3+1 {
		t.Fatalf("top %d, the block at %d, room %d", first, block.rowFrom, at.H)
	}
}

// A drag over the rendered file and ctrl+c copy the text as it is read, with no
// color, and with nothing selected the file is copied as it is written.
func TestCopyFromThePreviewHasNoColor(t *testing.T) {
	c, dir, got := fileCard(t, 140, map[string]string{"a.md": sample})
	takeIn(t, c, filepath.Join(dir, "a.md"))
	rendered(c)
	c.Draw()
	a := c.areas().code
	c.Update(tea.MouseClickMsg{X: a.X + 1, Y: a.Y, Button: tea.MouseLeft})
	c.Update(tea.MouseMotionMsg{X: a.X + 20, Y: a.Y + 2, Button: tea.MouseLeft})
	c.Update(tea.MouseReleaseMsg{X: a.X + 20, Y: a.Y + 2, Button: tea.MouseLeft})
	c.Update(ctrlKey('c'))
	if strings.Contains(*got, "\x1b") || !strings.Contains(*got, "Title") || !strings.Contains(*got, "Some words here.") {
		t.Fatalf("copied %q", *got)
	}
	c.pv.pick = selection{}
	c.Update(ctrlKey('c'))
	if *got != strings.TrimSuffix(sample, "\n") {
		t.Fatalf("copied %q", *got)
	}
	c.Update(ctrlKey('a'))
	c.Update(ctrlKey('c'))
	if want := "Title\nSome words here.\n\n• one\n• two"; *got != want {
		t.Fatalf("select all copied %q, want %q", *got, want)
	}
}

// A file written on disk while it is rendered, with no changes of the user,
// shows again with the same block at the top.
func TestPreviewFollowsTheDiskKeepingItsPlace(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": manyBlocks(40)})
	path := filepath.Join(dir, "a.md")
	takeIn(t, c, path)
	rendered(c)
	c.Draw()
	c.pv.top = 90 // in Section 31
	c.Draw()
	before := c.previewPlain(c.pv.top)
	line := int(c.pv.doc.lineOf(float64(c.pv.top)))
	// Over the top: the same number of lines, in many more rows.
	changed := strings.Replace(manyBlocks(40), "Paragraph 2 of the file.", strings.Repeat("a long paragraph ", 60), 1) + "## Section 41\n\nAt the end.\n"
	if err := os.WriteFile(path, []byte(changed), 0o600); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
	c.followDisk()
	if !rendered(c) {
		t.Fatal("not rendered again")
	}
	c.Draw()
	after := c.previewPlain(c.pv.top)
	if c.pv.top <= 90 {
		t.Fatalf("the rows over the top did not grow: top %d", c.pv.top)
	}
	if before != after {
		t.Fatalf("the top was %q and is %q (line %d of the old file)", before, after, line)
	}
	if !strings.Contains(strings.Join(c.pv.doc.lines, "\n"), "a long paragraph") {
		t.Fatal("the new text is not there")
	}
}

// With changes not saved, the disk does not change what is rendered: it is the
// draft.
func TestPreviewShowsTheDraftNotTheDisk(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": sample})
	path := filepath.Join(dir, "a.md")
	takeIn(t, c, path)
	c.Update(ctrlKey('e'))
	c.Update(tea.KeyPressMsg{Code: 'Z', Text: "Z"})
	for rendered(c) {
	}
	if err := os.WriteFile(path, []byte("# Other\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
	c.followDisk()
	rendered(c)
	if text := strings.Join(c.pv.doc.lines, "\n"); strings.Contains(text, "Other") || !strings.Contains(text, "Z") {
		t.Fatalf("rendered %q", text)
	}
}

// An empty file renders to nothing, and is not left saying it is rendering.
func TestPreviewOfAnEmptyFile(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": ""})
	takeIn(t, c, filepath.Join(dir, "a.md"))
	rendered(c)
	if s := screenText(c); strings.Contains(s, "Rendering…") {
		t.Fatalf("still rendering:\n%s", s)
	}
}

// The line asked for is brought in sight when the card showed the file beside
// the list before it took the card, which is how a click or Tab gets there.
func TestPreviewShowsTheLineAskedForAfterTheList(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": manyBlocks(40)})
	path := filepath.Join(dir, "a.md")
	c.show(path, 99)
	c.Draw() // the file beside the list takes the line asked for
	c.read = true
	rendered(c)
	c.Draw()
	if c.pv.top == 0 || !strings.Contains(screenText(c), "Paragraph 25") {
		t.Fatalf("top %d:\n%s", c.pv.top, screenText(c))
	}
}

// A file that cannot be read, or is empty, says why where its rendering would be.
func TestPreviewSaysWhyThereIsNothing(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"bin.md": "a\x00b\x00c", "empty.md": ""})
	for name, want := range map[string]string{"bin.md": "A binary file", "empty.md": "An empty file"} {
		takeIn(t, c, filepath.Join(dir, name))
		rendered(c)
		if s := screenText(c); !strings.Contains(s, want) {
			t.Errorf("%s: no %q in\n%s", name, want, s)
		}
		c.read = false
	}
}

// A file over the megabyte read says that only the start is shown, and refuses to be edited
// without leaving the preview.
func TestBigMarkdownSaysItIsCutAndKeepsItsView(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"big.md": strings.Repeat("A line of text in a big file.\n\n", 40000)})
	path := filepath.Join(dir, "big.md")
	takeIn(t, c, path)
	rendered(c)
	c.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
	if s := screenText(c); !strings.Contains(s, "Only the first 1 MB is shown.") {
		t.Fatalf("no note:\n%s", s)
	}
	c.Update(ctrlKey('e'))
	if c.editing || c.view() != modePreview || c.plugin.modes[path] != modePreview && c.plugin.modes[path] != 0 {
		t.Fatalf("editing %v, view %d, stored %v: %q", c.editing, c.view(), c.plugin.modes[path], c.said)
	}
}

// What is typed and not saved is what the preview shows when the file is opened again.
func TestPreviewShowsTheDraftOnReopening(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": "text\n"})
	path := filepath.Join(dir, "a.md")
	takeIn(t, c, path)
	c.Update(ctrlKey('e'))
	for _, r := range "NEWWORD " {
		c.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	c.Update(alt('m')) // the text
	c.Update(alt('m')) // the preview
	next, _ := c.plugin.Open(sized{room{dir}, 140, nil})
	again := next.(*Card)
	again.listFolder(dir)
	takeIn(t, again, path)
	rendered(again)
	if s := screenText(again); !strings.Contains(s, "NEWWORD text") {
		t.Fatalf("the draft is not shown:\n%s", s)
	}
}

// Leaving for the preview closes a search that could not be seen.
func TestPreviewClosesTheSearch(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": sample})
	takeIn(t, c, filepath.Join(dir, "a.md"))
	c.Update(ctrlKey('f'))
	if !c.find.open {
		t.Fatal("the search did not open")
	}
	c.Update(alt('m')) // source
	c.Update(alt('m')) // preview
	if c.find.open || !c.previewing() {
		t.Fatalf("search open %v, view %d", c.find.open, c.view())
	}
}

// A new width does not take the text from where it was.
func TestPreviewKeepsItsPlaceOnANewWidth(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": strings.Repeat("A paragraph of the file that has a few words in it to be broken at times.\n\nSecond one.\n\n", 40)})
	takeIn(t, c, filepath.Join(dir, "a.md"))
	rendered(c)
	c.Draw()
	c.pv.top = 40
	c.Draw()
	line := c.pv.doc.lineOf(float64(c.pv.top))
	c.host = sized{room{dir}, 100, nil}
	rendered(c)
	c.Draw()
	if got := c.pv.doc.lineOf(float64(c.pv.top)); got < line-1 || got > line+1 {
		t.Fatalf("the top was at line %.0f and is at %.0f", line, got)
	}
}
