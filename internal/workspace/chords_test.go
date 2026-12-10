// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// The chords read as the keyboard of the system names them: Option on a Mac, Alt
// elsewhere.
func TestChordsFollowTheSystem(t *testing.T) {
	for _, c := range []struct{ goos, in, want string }{
		{"darwin", "alt+shift+d", "option+shift+d"},
		{"darwin", "Alt+Shift+I anywhere", "Option+Shift+I anywhere"},
		{"darwin", "alt+shift+arrows", "option+shift+arrows"},
		{"darwin", "alt+shift", "option+shift"},
		{"darwin", "ctrl+q", "ctrl+q"},
		{"darwin", "(ctrl+f, or alt+shift+s anywhere)", "(ctrl+f, or option+shift+s anywhere)"},
		{"darwin", "alt+enter", "alt+enter"},
		{"linux", "alt+shift+d", "alt+shift+d"},
		{"windows", "Alt+Shift+I anywhere", "Alt+Shift+I anywhere"},
	} {
		if got := chordText(c.goos, c.in); got != c.want {
			t.Errorf("%s %q: got %q, want %q", c.goos, c.in, got, c.want)
		}
	}
	if got := chordLabel("darwin", "alt+shift+d"); got != "Option+Shift+D" {
		t.Errorf("mac label %q", got)
	}
	if got := chordLabel("linux", "alt+shift+d"); got != "Alt+Shift+D" {
		t.Errorf("linux label %q", got)
	}
}

// On a Mac the help, the hints and the plugin cards say Option; on Linux they keep Alt.
func TestScreensNameTheKeysOfTheSystem(t *testing.T) {
	for _, c := range []struct {
		goos       string
		has, hasnt string
	}{
		{"darwin", "option+shift", "alt+shift"},
		{"linux", "alt+shift", "option+shift"},
	} {
		w, _ := testWorkspace()
		w.goos = c.goos
		w.Update(tea.WindowSizeMsg{Width: 140, Height: 60})
		press(w, keyEnter)
		w.help = true
		screen := text(w)
		if !strings.Contains(screen, c.has) || strings.Contains(strings.ToLower(screen), c.hasnt) {
			t.Errorf("%s: the help should show %q and not %q\n%s", c.goos, c.has, c.hasnt, screen)
		}
	}
}

// The Option key typing a symbol is not an Alt chord, and a Mac user is told once,
// in the words of their terminal; no one else is told, and letters are not signs.
func TestOptionTypingSymbolsIsSaidOnceOnAMac(t *testing.T) {
	sym := tea.KeyPressMsg{Code: '∑', Text: "∑"}
	w, _ := testWorkspace()
	w.goos, w.program = "darwin", "ghostty"
	w.Update(sym)
	if !strings.Contains(w.note, "macos-option-as-alt") || !strings.Contains(w.note, "ctrl+q") {
		t.Fatalf("no help for the Option key: %q", w.note)
	}
	w.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	w.Update(sym)
	if w.note != "" {
		t.Fatalf("said again: %q", w.note)
	}

	other, _ := testWorkspace()
	other.goos = "linux"
	other.Update(sym)
	if other.note != "" {
		t.Fatalf("a symbol on Linux is only a symbol: %q", other.note)
	}
	letters, _ := testWorkspace()
	letters.goos = "darwin"
	for _, r := range "çåÓô" {
		letters.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	if letters.note != "" {
		t.Fatalf("a letter looked like a failed chord: %q", letters.note)
	}
	if got := optionHelp("iTerm.app"); !strings.Contains(got, "Left Option key") {
		t.Fatalf("iTerm2: %q", got)
	}
	if got := optionHelp("something"); !strings.Contains(got, "Option as Alt") {
		t.Fatalf("unknown terminal: %q", got)
	}
}

// The card of the keys is as wide as its longest line needs, so that a Mac's longer
// "option+shift" does not run over the text beside it, nor cut the lines short.
func TestHelpCardFitsTheMacsKeys(t *testing.T) {
	for _, goos := range []string{"linux", "darwin"} {
		w, _ := testWorkspace()
		w.goos = goos
		w.Update(tea.WindowSizeMsg{Width: 120, Height: 60})
		press(w, keyEnter, keyCtrlQ)
		w.help = true
		screen := text(w)
		mod := w.chords("alt+shift")
		for _, want := range []string{
			mod + "  with arrows: tab or project, anywhere",
			w.chords("bring back the closed tab (also alt+shift+t), or choose one"),
			w.chords("find text in the output (ctrl+f, or alt+shift+s anywhere)"),
		} {
			if !strings.Contains(screen, want) {
				t.Errorf("%s: the help does not show %q\n%s", goos, want, screen)
			}
		}
	}
}
