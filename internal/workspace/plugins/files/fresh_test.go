// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/discorgento/ouija/internal/workspace/plugins"
)

// The blocks two texts share in order are matched, and the rest are new.
func TestMatchBlocks(t *testing.T) {
	for _, tc := range []struct {
		name          string
		before, after []string
		want          []int
	}{
		{"same", []string{"a", "b"}, []string{"a", "b"}, []int{0, 1}},
		{"one changed", []string{"a", "b", "c"}, []string{"a", "B", "c"}, []int{0, -1, 2}},
		{"one put in", []string{"a", "c"}, []string{"a", "b", "c"}, []int{0, -1, 1}},
		{"one taken out", []string{"a", "b", "c"}, []string{"a", "c"}, []int{0, 2}},
		{"moved", []string{"a", "b", "c", "d"}, []string{"a", "c", "b", "d"}, []int{0, 2, -1, 3}},
		{"all new", []string{"a"}, []string{"x", "y"}, []int{-1, -1}},
	} {
		if got := matchBlocks(tc.before, tc.after); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}

// marked is which blocks of after have a mark.
func marked(marks []time.Time, n int) []bool {
	out := make([]bool, n)
	for i := range out {
		out[i] = i < len(marks) && !marks[i].IsZero()
	}
	return out
}

// A write on disk marks the blocks it changed, and where it took some out; what
// the user types carries the marks and takes off that of a block they change.
func TestFreshMarks(t *testing.T) {
	now := time.Now()
	doc := func(texts ...string) *previewDoc { return &previewDoc{texts: texts} }
	got := freshMarks(doc("a", "b", "c", "d"), nil, doc("a", "B", "c", "d"), true, now)
	if want := []bool{false, true, false, false}; !slices.Equal(marked(got, 4), want) {
		t.Fatalf("changed: %v, want %v", marked(got, 4), want)
	}
	got = freshMarks(doc("a", "b", "c", "d"), nil, doc("a", "c", "d"), true, now)
	if want := []bool{false, true, false}; !slices.Equal(marked(got, 3), want) {
		t.Fatalf("taken out: %v, want %v", marked(got, 3), want)
	}
	got = freshMarks(doc("a", "b", "c"), nil, doc("a", "b"), true, now)
	if want := []bool{false, true}; !slices.Equal(marked(got, 2), want) {
		t.Fatalf("taken out at the end: %v, want %v", marked(got, 2), want)
	}
	if got := freshMarks(doc("a", "b"), nil, doc("a", "b"), true, now); got != nil {
		t.Fatalf("a write that changed nothing marked %v", got)
	}
	if got := freshMarks(nil, nil, doc("a"), true, now); got != nil {
		t.Fatalf("the first render marked %v", got)
	}

	marks := []time.Time{{}, now, now, {}}
	got = freshMarks(doc("a", "b", "c", "d"), marks, doc("x", "a", "b", "C", "d"), false, now)
	if want := []bool{false, false, true, false, false}; !slices.Equal(marked(got, 5), want) {
		t.Fatalf("typed: %v, want %v", marked(got, 5), want)
	}
}

// writeDisk writes a file as an agent does, with a time that tells it from the
// one before.
func writeDisk(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
}

// A block an agent changes on disk gets a bar at its left and a mark on the bar
// of the preview; alt+n brings it to the top, and the line under the file says
// which of the changes it is.
func TestPreviewMarksWhatTheAgentChanged(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": manyBlocks(40)})
	path := filepath.Join(dir, "a.md")
	takeIn(t, c, path)
	rendered(c)
	c.Draw()
	if len(c.pv.fresh) != 0 || strings.Contains(screenText(c), "on disk") {
		t.Fatal("marks before any write")
	}
	writeDisk(t, path, strings.Replace(manyBlocks(40), "Paragraph 30 of the file.", "Paragraph 30, as the agent wrote it.", 1))
	c.followDisk()
	if !rendered(c) {
		t.Fatal("not rendered again")
	}
	if starts := c.pv.changes(); len(starts) != 1 || c.pv.doc.texts[starts[0]] != "Paragraph 30, as the agent wrote it." {
		t.Fatalf("changes %v", starts)
	}
	if screen := screenText(c); !strings.Contains(screen, "1 change on disk") {
		t.Fatalf("the line under the file does not tell the change:\n%s", screen)
	}

	c.Update(alt('n'))
	lines := c.Draw()
	screen := strings.Join(strip(lines), "\n")
	if !strings.Contains(screen, "as the agent wrote it") || !strings.Contains(screen, "change 1 of 1") {
		t.Fatalf("alt+n did not bring the change in sight:\n%s", screen)
	}
	barred := 0
	for _, line := range strip(lines) {
		if strings.Contains(line, "▌") && strings.Contains(line, "as the agent wrote it") {
			barred++
		}
		if strings.Contains(line, "▌") && strings.Contains(line, "Paragraph 31") {
			t.Fatalf("a block not changed has the bar: %q", line)
		}
	}
	if barred != 1 {
		t.Fatalf("the block changed has no bar:\n%s", screen)
	}
}

// The bar is lit when the change comes and quiet once fadeFor has gone, asking
// for frames only while it fades.
func TestFreshBarFades(t *testing.T) {
	c, dir, _ := fileCard(t, 140, map[string]string{"a.md": sample})
	path := filepath.Join(dir, "a.md")
	takeIn(t, c, path)
	rendered(c)
	writeDisk(t, path, strings.Replace(sample, "Some *words* here.", "Other words.", 1))
	c.followDisk()
	cmd := c.previewAsk()
	if cmd == nil {
		t.Fatal("not rendered again")
	}
	if c.Update(cmd().(plugins.Msg).Body) == nil {
		t.Fatal("a fresh change asked for no frame to fade")
	}
	if c.fade() != nil {
		t.Fatal("a second frame asked for while one is on its way")
	}
	if c.Update(fadeMsg{}) == nil {
		t.Fatal("no frame asked for while the bar still fades")
	}
	at := time.Now()
	if lit, quiet := freshShade(at, at).Render("▌"), freshShade(at, at.Add(fadeFor)).Render("▌"); lit == quiet {
		t.Fatalf("the bar does not fade: %q", lit)
	}
	for i := range c.pv.fresh {
		if !c.pv.fresh[i].IsZero() {
			c.pv.fresh[i] = at.Add(-2 * fadeFor)
		}
	}
	c.pv.ticking = false
	if c.Update(fadeMsg{}) != nil {
		t.Fatal("frames asked for after the bar is quiet")
	}
}
