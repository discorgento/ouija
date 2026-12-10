// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The terminal is the first ancestor that is no shell; under a multiplexer, or where a
// process cannot be read, it cannot be told.
func TestFindTerminal(t *testing.T) {
	at := time.Unix(1000, 0)
	for name, c := range map[string]struct {
		above []string // the names of the ancestors, the nearest first; "+" runs in the terminal
		want  string
	}{
		"Terminal.app":     {[]string{"zsh", "login", "Terminal", "launchd"}, "Terminal"},
		"shell in a shell": {[]string{"bash", "sudo", "zsh", "gnome-terminal-"}, "gnome-terminal-"},
		"a script":         {[]string{"+my-ouija.sh", "zsh", "terminator"}, "terminator"},
		"timeout, node":    {[]string{"+timeout", "+node", "+xonsh", "Terminal"}, "Terminal"},
		"another terminal": {[]string{"zsh", "xterm", "bash", "terminator"}, "xterm"},
		"tmux":             {[]string{"zsh", "tmux", "Terminal"}, ""},
		"unreadable":       {[]string{"zsh"}, ""},
	} {
		started, comm, ok := findTerminal(100, func(pid int) (ancestor, bool) {
			if i := pid - 100; i < len(c.above) {
				name, inside := strings.CutPrefix(c.above[i], "+")
				return ancestor{parent: pid + 1, started: at, name: name, inside: inside}, true
			}
			return ancestor{}, false
		})
		if comm != c.want || ok != (c.want != "") || ok && !started.Equal(at) {
			t.Errorf("%s: got %q %v %v, want %q", name, comm, started, ok, c.want)
		}
	}
}

// Terminal.app and Windows Terminal have a Nerd Font, of ouija or the user's own, only if
// it was there when they started, whatever their profile says.
func TestNerdFontsLoadedIsNoForAFontInstalledAfterTheTerminal(t *testing.T) {
	dir := t.TempDir()
	dirs := []string{filepath.Join(dir, "none"), dir}
	before, after := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
	write := func(name string) {
		f := filepath.Join(dir, name)
		if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		// A copy that keeps an old date is as new as any.
		old := time.Now().Add(-48 * time.Hour)
		if err := os.Chtimes(f, old, old); err != nil {
			t.Fatal(err)
		}
	}
	write("Arial.ttf")
	if !nerdFontsLoaded(dirs, before) {
		t.Error("a new font that has nothing to do with the icons counts against them")
	}
	write("JetBrainsMonoNerdFont-Regular.ttf")
	if nerdFontsLoaded(dirs, before) {
		t.Error("a font made now counts as loaded by a terminal that started an hour ago")
	}
	if !nerdFontsLoaded(dirs, after) {
		t.Error("a font made now does not count for a terminal that starts in an hour")
	}
}

// A Nerd Font the user set in the terminal, whichever it is, is enough: nothing to install
// and nothing to set.
func TestANerdFontOfTheUsersOwnGivesTheIcons(t *testing.T) {
	oldOwn, oldSet := ownFont, fontSet
	t.Cleanup(func() { ownFont, fontSet = oldOwn, oldSet })
	for _, v := range []string{"OUIJA_ICONS", "GHOSTTY_RESOURCES_DIR", "KITTY_WINDOW_ID", "WEZTERM_PANE"} {
		t.Setenv(v, "")
	}
	ownFont = func() bool { return true }
	for _, set := range []bool{true, false} {
		fontSet = func() bool { return set }
		if nerdTerminal() != set {
			t.Errorf("a Nerd Font in the terminal: %v, icons: %v", set, !set)
		}
	}
	t.Setenv("OUIJA_ICONS", "plain")
	fontSet = func() bool { return true }
	if nerdTerminal() {
		t.Error("OUIJA_ICONS=plain draws icons")
	}
}
