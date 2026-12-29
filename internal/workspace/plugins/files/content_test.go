// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/engine"
	"github.com/discorgento/ouija/internal/workspace/plugins"
)

// run gives the card what its commands bring, until there is nothing more.
func run(p *Card, cmd tea.Cmd) {
	queue := []tea.Cmd{cmd}
	for len(queue) > 0 {
		cmd, queue = queue[0], queue[1:]
		if cmd == nil {
			continue
		}
		switch msg := cmd().(type) {
		case tea.BatchMsg:
			queue = append(queue, msg...)
		case plugins.Msg:
			switch msg.Body.(type) {
			case contentDueMsg, contentFoundMsg:
				queue = append(queue, p.Update(msg.Body))
			}
		}
	}
}

func key(code rune, mod tea.KeyMod) tea.KeyPressMsg { return tea.KeyPressMsg{Code: code, Mod: mod} }

// searching opens a card on files and searches them for term.
func searching(t *testing.T, term string, files map[string]string) (*Card, string) {
	t.Helper()
	p, dir := open(t)
	for name, text := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(path), 0o700)
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	p.lastTerm = term
	run(p, p.Update(key('t', tea.ModCtrl)))
	return p, dir
}

func screen(p *Card) string { return ansi.Strip(strings.Join(p.draw(), "\n")) }

func TestSearchesTheTextOfTheFiles(t *testing.T) {
	p, dir := searching(t, "needle", map[string]string{
		"a.md":       "# x\n\na NEEDLE, a needle\n",
		"src/b.go":   "needle\n",
		"nothing.go": "hay",
	})
	shown := screen(p)
	for _, want := range []string{"3 matches in 2 files", "a.md", "b.go", "a NEEDLE, a needle", "in files"} {
		if !strings.Contains(shown, want) {
			t.Errorf("the card misses %q:\n%s", want, shown)
		}
	}
	// The first line found is marked, and the file shows as text at it.
	if r, ok := p.current(); !ok || r.path != filepath.Join(dir, "a.md") || p.mark != 3 || p.view() != modeSource {
		t.Errorf("marked %+v, line %d, view %d", r, p.mark, p.view())
	}
	if first, last := p.sendLines(); first != 3 || last != 3 {
		t.Errorf("Enter would send %d-%d", first, last)
	}
	// The arrows go through the names of the files and their lines.
	p.Update(key(tea.KeyDown, 0))
	if r, _ := p.current(); r.head == nil || r.path != filepath.Join(dir, "src", "b.go") {
		t.Errorf("after ↓ the mark is on %+v", r)
	}
	p.Update(key(tea.KeyDown, 0))
	if r, _ := p.current(); r.path != filepath.Join(dir, "src", "b.go") || r.line != 1 {
		t.Errorf("after ↓ the mark is on %+v", r)
	}
}

func TestContentSearchGoesBackToTheName(t *testing.T) {
	p, _ := open(t)
	p.Update(indexFiles(p.root)())
	p.Update(tea.PasteMsg{Content: "main"})
	was := p.Marked()
	if was == "" {
		t.Fatal("the name found nothing")
	}
	run(p, p.Update(key('t', tea.ModCtrl)))
	if p.content == nil || p.Query() != "" {
		t.Fatalf("content %v, query %q", p.content, p.Query())
	}
	run(p, p.Update(tea.PasteMsg{Content: "package"}))
	if r, ok := p.current(); !ok || r.hit == nil {
		t.Fatalf("nothing found:\n%s", screen(p))
	}
	p.Update(key(tea.KeyEscape, 0))
	if p.content != nil || p.Query() != "main" || p.Marked() != was {
		t.Errorf("back with %q on %q, want main on %q", p.Query(), p.Marked(), was)
	}
}

// The button does what the key does.
func TestContentSearchByTheMouse(t *testing.T) {
	p, _ := open(t)
	click := func() {
		for _, b := range p.areas().actions {
			if strings.TrimSpace(b.label) == "in files" {
				if !p.Hand(b.at.X, b.at.Y) {
					t.Error("no hand on the button")
				}
				run(p, p.Update(tea.MouseClickMsg{X: b.at.X, Y: b.at.Y, Button: tea.MouseLeft}))
				return
			}
		}
		t.Fatal("no button")
	}
	click()
	run(p, p.Update(tea.PasteMsg{Content: "package"}))
	a := p.areas()
	p.Update(tea.MouseClickMsg{X: a.list.X + 2, Y: a.list.Y + 1, Button: tea.MouseLeft})
	if r, ok := p.current(); !ok || r.hit == nil {
		t.Errorf("a click on a line found marked %+v", r)
	}
	click()
	if p.content != nil {
		t.Error("the button did not go back")
	}
}

func TestSelectionIsSearchedFor(t *testing.T) {
	p, _ := open(t)
	p.Update(indexFiles(p.root)())
	p.Update(tea.PasteMsg{Content: "main"})
	p.pick = selection{to: spot{0, 6}, moved: true} // "package"
	run(p, p.Update(key('t', tea.ModCtrl)))
	if p.Query() != "package" || p.content.lines != 1 {
		t.Errorf("searched %q, %d lines", p.Query(), p.content.lines)
	}
}

// What a search before found does not come to the list of the one after.
func TestContentSearchDropsTheTermBefore(t *testing.T) {
	p, _ := searching(t, "package", nil)
	stale := contentFoundMsg{gen: p.content.gen, done: true, files: []engine.TextFile{{Path: "old", Lines: []engine.TextLine{{Line: 1}}}}}
	var stopped context.Context
	real := searchText
	t.Cleanup(func() { searchText = real })
	searchText = func(ctx context.Context, _, _ string, _ engine.TextLimits, _ func(engine.TextFile)) (engine.TextReport, error) {
		stopped = ctx
		<-ctx.Done()
		return engine.TextReport{}, ctx.Err()
	}
	p.typedContent(false)
	batch := p.Update(contentDueMsg{p.content.gen})().(tea.BatchMsg)
	done := make(chan struct{})
	go func() { batch[0](); close(done) }()
	p.Update(tea.PasteMsg{Content: "x"})
	<-done
	if stopped.Err() != context.Canceled {
		t.Errorf("the search before ended with %v", stopped.Err())
	}
	p.Update(stale)
	if strings.Contains(screen(p), "old") || p.content.lines != 0 {
		t.Errorf("what was found before is listed:\n%s", screen(p))
	}
	p.Closed()
}

func TestContentSearchOutlivesAPanic(t *testing.T) {
	real := searchText
	t.Cleanup(func() { searchText = real })
	searchText = func(context.Context, string, string, engine.TextLimits, func(engine.TextFile)) (engine.TextReport, error) {
		panic("boom")
	}
	p, _ := searching(t, "needle", nil)
	if shown := screen(p); !strings.Contains(shown, "The search failed") {
		t.Errorf("nothing says it failed:\n%s", shown)
	}
}

func TestContentSearchSaysWhatItCut(t *testing.T) {
	real := contentLimits
	t.Cleanup(func() { contentLimits = real })
	contentLimits.Lines, contentLimits.Size = 3, 100
	p, _ := searching(t, "needle", map[string]string{
		"a": strings.Repeat("needle\n", 9),
		"0": strings.Repeat("x", 200),
	})
	shown := screen(p)
	for _, want := range []string{"3+ matches in 1 file", "Cut at 3 lines", "skipped: 1"} {
		if !strings.Contains(shown, want) {
			t.Errorf("the card misses %q:\n%s", want, shown)
		}
	}
	if r, ok := p.current(); !ok || r.hit == nil || r.line != 1 {
		t.Errorf("the mark is on %+v", r)
	}
}

// Emoji and wide characters take two cells: no row goes past the card.
func TestContentRowsFit(t *testing.T) {
	p, _ := searching(t, "needle", map[string]string{
		"漢字👩‍💻✅.txt": strings.Repeat("✅漢👩‍💻", 40) + "needle" + strings.Repeat("⭐字", 60) + "\n\tneedle\x1b]0;x\x07\u202e\n",
	})
	width := p.areas().card.W
	for _, row := range p.draw() {
		if n := ansi.StringWidth(row); n != width {
			t.Errorf("a row of %d cells in %d: %q", n, width, ansi.Strip(row))
		}
		if strings.Contains(row, "\x1b]0") || strings.Contains(row, "\u202e") {
			t.Errorf("unsafe row %q", row)
		}
	}
	for width := 1; width < 60; width++ {
		for _, r := range p.items {
			if r.hit != nil {
				if n := ansi.StringWidth(hitRow(r, width, nil)); n > width {
					t.Errorf("a line of %d cells in %d", n, width)
				}
			}
		}
	}
}

// The row of a line found is never wider than asked, whatever is in it.
func FuzzHitRow(f *testing.F) {
	f.Add("say needle now", 4, 6, 30)
	f.Add("👩‍💻👩‍💻漢字\x1b[2J\tneedle", 5, 3, 8)
	f.Add("", -1, 99, 0)
	f.Fuzz(func(t *testing.T, text string, col, size, width int) {
		width = max(width, -width) % 200
		row := hitRow(peekRow{line: 7, hit: &textHit{text, col, size, 4}}, width, nil)
		if n := ansi.StringWidth(row); n > width {
			t.Fatalf("%d cells in %d: %q", n, width, row)
		}
		if strings.ContainsAny(ansi.Strip(row), "\x1b\n\t\r\x07") {
			t.Fatalf("unsafe row %q", row)
		}
	})
}

// A file folds its lines into its row, by the arrows or a click, as in VS Code.
func TestContentFilesFold(t *testing.T) {
	p, dir := searching(t, "needle", map[string]string{"a": "needle one\n", "b": "needle two\n"})
	// The lines listed: the file beside the list has the text too.
	listed := func(text string) bool {
		return slices.ContainsFunc(p.items, func(r peekRow) bool { return r.hit != nil && r.hit.text == text })
	}
	p.Update(key(tea.KeyUp, 0))
	p.Update(key(tea.KeyLeft, 0))
	if listed("needle one") || !listed("needle two") {
		t.Errorf("← did not fold the first file:\n%s", screen(p))
	}
	if r, _ := p.current(); r.head == nil || r.path != filepath.Join(dir, "a") {
		t.Errorf("the mark left the file folded: %+v", r)
	}
	p.Update(key(tea.KeyRight, 0))
	if !listed("needle one") {
		t.Error("→ did not open it")
	}
	a := p.areas()
	click := tea.MouseClickMsg{X: a.list.X + 2, Y: a.list.Y, Button: tea.MouseLeft}
	p.Update(click)
	if listed("needle one") {
		t.Error("a click did not fold it")
	}
	p.Update(click)
	if !listed("needle one") {
		t.Error("a second click did not open it")
	}
	if p.Query() != "needle" {
		t.Errorf("the term became %q", p.Query())
	}
}
