// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestCompareSharedLines(t *testing.T) {
	t.Parallel()
	line := []rune("abc")
	for _, tc := range []struct {
		name string
		now  []rune
		want change
	}{
		{"same slice", line, same},
		{"same start, shorter", line[:2], edited},
		{"equal copy", slices.Clone(line), same},
		{"different copy", []rune("abd"), edited},
	} {
		t.Run(tc.name, func(t *testing.T) {
			was := [][]rune{nil, line, line, {}}
			now := [][]rune{{}, tc.now, line, nil}
			if got := compare(was, now); !slices.Equal(got, []change{same, tc.want, same, same}) {
				t.Fatal(got)
			}
		})
	}
}

func TestCompareMarksTheLines(t *testing.T) {
	split := func(s string) [][]rune { return newBuffer(strings.ReplaceAll(s, " ", "\n")).lines }
	for _, tc := range []struct {
		was, now string
		want     []change
	}{
		{"a b c", "a b c", []change{same, same, same}},
		{"a b c", "a B c", []change{same, edited, same}},
		{"a b c", "a x b c", []change{same, added, same, same}},
		{"a b c", "a c", []change{same, removed}},
		{"a b c d", "A b c d e", []change{edited, same, same, same, added}},
	} {
		if got := compare(split(tc.was), split(tc.now)); !slices.Equal(got, tc.want) {
			t.Errorf("%q to %q: %v, want %v", tc.was, tc.now, got, tc.want)
		}
	}
}

// Back on a file with changes not saved, the line changed is in sight and
// marked, and discard takes two clicks.
func TestComesBackToTheChange(t *testing.T) {
	c, path := editingFile(t, strings.Repeat("line\n", 200))
	for range 150 {
		c.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	}
	keys(c, letter('!'), tea.KeyPressMsg{Code: tea.KeyEscape})
	again, _ := c.plugin.Open(c.host)
	d := again.(*Card)
	d.listFolder(filepath.Dir(path))
	d.markRow(slices.IndexFunc(d.items, func(r peekRow) bool { return r.path == path }), 1)
	screen := strings.Join(d.Draw(), "\n")
	if !strings.Contains(screen, "!line") || !strings.Contains(screen, "1 line changed") {
		t.Fatalf("the change is not shown:\n%s", screen)
	}
	d.discard()
	if d.draft() == nil {
		t.Fatal("discarded at once")
	}
	d.discard()
	if d.draft() != nil || read(t, path) != strings.Repeat("line\n", 200) {
		t.Fatal("not discarded")
	}
}

// Changes far apart in a big file are told apart, and nothing between them.
func TestCompareFarApart(t *testing.T) {
	was := make([]string, 20000)
	for i := range was {
		was[i] = strconv.Itoa(i % 7)
	}
	now := slices.Clone(was)
	now[10], now[9000], now[19990] = "x", "y", "z"
	now = slices.Insert(now, 5000, "new")
	got := map[int]change{}
	for i, c := range compare(newBuffer(strings.Join(was, "\n")).lines, newBuffer(strings.Join(now, "\n")).lines) {
		if c != same {
			got[i] = c
		}
	}
	want := map[int]change{10: edited, 5000: added, 9001: edited, 19991: edited}
	if !maps.Equal(got, want) {
		t.Fatalf("%v, want %v", got, want)
	}
}

// next change brings each one in sight, reading and editing.
func TestNextChangeScrolls(t *testing.T) {
	c, _ := editingFile(t, strings.Repeat("line\n", 300))
	for _, at := range []int{20, 250} {
		c.doc.move(pos{at, 0}, false)
		c.follow = true
		keys(c, letter('!'))
	}
	for _, mode := range []string{"editing", "reading"} {
		if mode == "reading" {
			keys(c, tea.KeyPressMsg{Code: tea.KeyEscape})
		}
		for _, want := range []string{" 21 ", "251 ", " 21 "} {
			c.draft().move(c.draft().cur, false)
			c.nextChange()
			screen := ansi.Strip(strings.Join(c.Draw(), "\n"))
			if !strings.Contains(screen, want+"│ !line") {
				t.Fatalf("%s: line %s is not in sight:\n%s", mode, want, screen)
			}
		}
		c.draft().move(pos{}, false)
	}
}
