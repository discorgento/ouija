// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"path/filepath"
	"strings"
	"testing"
)

// The lines selected in the editor go to the agent, and the button says so; a
// selection that ends where a line starts does not take that line.
func TestEditorSendsTheLinesSelected(t *testing.T) {
	c, _ := editingFile(t, "one\ntwo\nthree\nfour\n")
	if first, last := c.sendLines(); first != 1 || last != 1 {
		t.Fatalf("with nothing selected: %d-%d, want the line of the cursor", first, last)
	}
	c.doc.anchor, c.doc.cur = pos{1, 1}, pos{2, 3}
	if first, last := c.sendLines(); first != 2 || last != 3 {
		t.Fatalf("selected %d-%d, want 2-3", first, last)
	}
	if got := sendLabel(c.sendLines()); got != " ↵ send lines 2-3 " {
		t.Fatalf("button %q", got)
	}
	c.doc.anchor, c.doc.cur = pos{3, 0}, pos{1, 0} // from the start of line 2 to that of line 4, upwards
	if first, last := c.sendLines(); first != 2 || last != 3 {
		t.Fatalf("selected %d-%d, want 2-3", first, last)
	}
}

// A file seen as text sends the lines selected of it.
func TestTextSendsTheLinesSelected(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.txt": "one\ntwo\nthree\n"})
	mark(t, c, filepath.Join(dir, "a.txt"))
	c.pick = selection{from: spot{2, 1}, to: spot{0, 0}, moved: true}
	if first, last := c.sendLines(); first != 1 || last != 3 {
		t.Fatalf("selected %d-%d, want 1-3", first, last)
	}
	c.pick = selection{}
	c.mark = 2
	if got := sendLabel(c.sendLines()); got != " ↵ send line 2 " {
		t.Fatalf("button %q", got)
	}
}

// A drag over the rendered file sends the lines of the blocks it is over.
func TestPreviewSendsTheLinesOfTheBlocksSelected(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": manyBlocks(5)})
	takeIn(t, c, filepath.Join(dir, "a.md"))
	rendered(c)
	d := c.pv.doc
	second, fourth := d.spans[3], d.spans[7] // Paragraph 2 and Paragraph 4
	c.pv.pick = selection{from: spot{second.rowFrom, 0}, to: spot{fourth.rowFrom, 3}, moved: true}
	if first, last := c.sendLines(); first != second.srcFrom+1 || last != fourth.srcTo+1 {
		t.Fatalf("selected %d-%d, want %d-%d", first, last, second.srcFrom+1, fourth.srcTo+1)
	}
	if first, last := d.linesOf(len(d.lines)+5, len(d.lines)+9); first != 0 || last != 0 {
		t.Fatalf("rows past the end gave %d-%d", first, last)
	}
}

// With no agent in the tab the send button is dimmed and says why, and a click
// tells it again.
func TestSendIsDimmedWithNoAgent(t *testing.T) {
	c, _ := editingFile(t, "one\ntwo\n")
	for _, b := range c.offered() {
		if strings.Contains(b.label, "send") {
			if b.off == "" {
				t.Fatalf("%q is not dimmed with no agent", b.label)
			}
			c.said = ""
			b.do()
			if c.said == "" {
				t.Fatal("a click on it says nothing")
			}
			return
		}
	}
	t.Fatal("no send button")
}
