// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestOuijaIconsChooses(t *testing.T) {
	old := fontGone
	t.Cleanup(func() { fontGone = old })
	fontGone = func() bool { return false }
	for value, want := range map[string]bool{"nerd": true, "plain": false} {
		t.Setenv("OUIJA_ICONS", value)
		if got := nerdTerminal(); got != want {
			t.Errorf("OUIJA_ICONS=%s: Nerd Font icons %v", value, got)
		}
	}
	// Unset, a terminal that brings them gets them, and the Linux console not.
	t.Setenv("OUIJA_ICONS", "")
	t.Setenv("KITTY_WINDOW_ID", "1")
	if !nerdTerminal() {
		t.Error("kitty brings the icons")
	}
	t.Setenv("KITTY_WINDOW_ID", "")
	t.Setenv("GHOSTTY_RESOURCES_DIR", "")
	t.Setenv("WEZTERM_PANE", "")
	t.Setenv("TERM", "linux")
	if nerdTerminal() {
		t.Error("the Linux console has no Nerd Font")
	}
}

// With the Nerd Font icons, no screen keeps one of the plain ones.
func TestNerdIconsEverywhere(t *testing.T) {
	plain := []string{plainIcons.inbox, plainIcons.pin, plainIcons.limbo, plainIcons.find,
		plainIcons.branch, plainIcons.sound, plainIcons.split, plainIcons.reopen,
		plainIcons.close, plainIcons.hide, plainIcons.folder}
	seen := ""
	look := func(w *workspace, screen string) {
		t.Helper()
		shown := text(w)
		seen += shown
		for _, icon := range plain {
			if strings.Contains(shown, icon) {
				t.Errorf("%s keeps %q:\n%s", screen, icon, shown)
			}
		}
	}
	s := busy(t)
	w := s.w
	w.icons = nerdIcons
	look(w, "the agents side by side")
	press(w, keyCtrlQ, keyP)
	look(w, "a pinned tab")
	w.openInbox()
	look(w, "the inbox")
	press(w, keyEsc)
	w.askSwitch()
	look(w, "the search")
	press(w, keyEsc, keyCtrlQ, keyP)
	press(w, keyO)
	look(w, "a tab at rest")
	w.openLimbo()
	look(w, "Limbo")
	closed, _, _ := withClosed(t)
	closed.icons = nerdIcons
	look(closed, "a closed tab to bring back")
	for _, icon := range []string{nerdIcons.inbox, nerdIcons.pin, nerdIcons.limbo, nerdIcons.find,
		nerdIcons.branch, nerdIcons.sound, nerdIcons.split, nerdIcons.reopen,
		nerdIcons.close, nerdIcons.add, nerdIcons.hide, nerdIcons.folder} {
		if !strings.Contains(seen, icon) {
			t.Errorf("no screen shows %q", icon)
		}
	}
}

// A font that only happens to use the same codes does not count.
func TestOnlyFontsMadeForTheSymbolsCount(t *testing.T) {
	for families, want := range map[string]bool{
		"":                                    false,
		"Some Math Font\nDejaVu Sans\n":       false,
		"Some Math Font\nSymbols Nerd Font\n": true,
		"JetBrainsMono Nerd Font,JetBrainsMono NF": true,
		"PowerlineSymbols":                         true,
	} {
		if got := drawsThem(families); got != want {
			t.Errorf("%q: %v", families, got)
		}
	}
}

// Every icon has its Nerd Font one and its plain one, as wide as each other, so
// that nothing moves between the two. The gaps differ on purpose.
func TestIconSetsMatch(t *testing.T) {
	plain, nerd := reflect.ValueOf(plainIcons), reflect.ValueOf(nerdIcons)
	for i := range plain.NumField() {
		name := plain.Type().Field(i).Name
		if strings.HasSuffix(name, "Gap") {
			continue
		}
		p, n := plain.Field(i).String(), nerd.Field(i).String()
		if p == "" || n == "" || ansi.StringWidth(p) != ansi.StringWidth(n) {
			t.Errorf("%s: plain %q, Nerd Font %q", name, p, n)
		}
	}
}

// How an agent ended, and a copy, are said with the icons of the set.
func TestNerdIconsOfWhatEnded(t *testing.T) {
	w, _ := testWorkspace()
	w.icons = nerdIcons
	for s, want := range map[state]string{stateDone: nerdIcons.done, stateFailed: nerdIcons.failed} {
		if got, _ := w.marker("claude", s); got != want {
			t.Errorf("marker %q, not %q", got, want)
		}
	}
	press(w, keyEnter)
	w.note = "copied 1 line"
	if got := ansi.Strip(w.status()); !strings.Contains(got, nerdIcons.done+" copied") {
		t.Errorf("status %q", got)
	}
}

// A terminal is taken for one that draws the Nerd Font icons only if its font has
// every symbol of the set: so the list it is asked about holds every symbol in
// nerdIcons, and an icon added to one set cannot be left out of the check.
func TestNerdCharsAreEverySymbolOfTheSet(t *testing.T) {
	listed := map[string]bool{}
	for _, c := range strings.Fields(nerdChars) {
		listed[c] = true
	}
	v := reflect.ValueOf(nerdIcons)
	for i := range v.NumField() {
		for _, r := range v.Field(i).String() {
			if r >= 0xe000 && r <= 0xf8ff && !listed[strconv.FormatInt(int64(r), 16)] {
				t.Errorf("%s has %U, which the font is not asked for", v.Type().Field(i).Name, r)
			}
		}
	}
	// And the plain set has no symbol that needs a Nerd Font at all.
	p := reflect.ValueOf(plainIcons)
	for i := range p.NumField() {
		for _, r := range p.Field(i).String() {
			if r >= 0xe000 && r <= 0xf8ff {
				t.Errorf("plain %s has %U, a private-use symbol that only a Nerd Font draws", p.Type().Field(i).Name, r)
			}
		}
	}
}

// The icons are drawn only with a font made for them that the terminal had when it
// started: one installed after is not drawn by it, and shows as boxes. This is what
// keeps the boxes away from the user, whatever the terminal.
func TestIconsNeedAFontTheTerminalHas(t *testing.T) {
	const (
		nerd   = "/f/SymbolsNerdFontMono-Regular.ttf\tSymbols Nerd Font Mono,Symbols Nerd Font Mono Regular"
		other  = "/f/Pretty.ttf\tPretty Icons"
		power  = "/f/PowerlineSymbols.otf\tPowerline Symbols"
		before = "/f/old.ttf"
	)
	was := func(files ...string) func(string) bool {
		return func(f string) bool {
			for _, o := range files {
				if f == o {
					return true
				}
			}
			return false
		}
	}
	for _, tt := range []struct {
		name   string
		list   string
		loaded func(string) bool
		want   bool
	}{
		{"no font at all", "", was(), false},
		{"a Nerd Font the terminal has", nerd, was("/f/SymbolsNerdFontMono-Regular.ttf"), true},
		{"a Nerd Font that came after the terminal", nerd, was(), false},
		{"a Powerline font the terminal has", power, was("/f/PowerlineSymbols.otf"), true},
		{"a Powerline font that came after", power, was(), false},
		{"a font that draws something else on those codes", other, was("/f/Pretty.ttf"), false},
		{"one font new and another old", nerd + "\n" + "/f/old.ttf\tJetBrainsMono Nerd Font", was(before), true},
		{"all of them new", nerd + "\n" + "/f/new.ttf\tJetBrainsMono Nerd Font", was(), false},
	} {
		if got := fontsDrawn(tt.list, tt.loaded); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}

// guessedFonts makes the machine look like one with a Nerd Font that its terminal
// would draw by a guess: no answer yet, and none of the terminals that bring icons.
func guessedFonts(t *testing.T, files ...string) {
	t.Helper()
	for _, v := range []string{"OUIJA_ICONS", "KITTY_WINDOW_ID", "GHOSTTY_RESOURCES_DIR", "GHOSTTY_BIN_DIR", "WEZTERM_PANE", "WEZTERM_EXECUTABLE"} {
		t.Setenv(v, "")
	}
	oldFiles, oldAnswer := fontFiles, savedIconsAnswer
	t.Cleanup(func() { fontFiles, savedIconsAnswer = oldFiles, oldAnswer })
	fontFiles = func(string) []string { return append([]string{}, files...) }
	savedIconsAnswer = func() iconsAnswer { return iconsAnswer{} }
}

// A font that a guess finds is not enough: a wrong guess is a box on the screen, so
// the plain symbols stay until the user says they see the icons, and the answer
// holds for that terminal with those fonts only.
func TestGuessedIconsWaitForTheUsersAnswer(t *testing.T) {
	guessedFonts(t, "/fonts/SymbolsNerdFontMono-Regular.ttf")
	if nerdTerminal() {
		t.Fatal("the icons were drawn on a guess, with no answer")
	}
	fp := iconsFingerprint()
	if fp == "" {
		t.Fatal("a Nerd Font is there, and there is no fingerprint to ask about")
	}

	savedIconsAnswer = func() iconsAnswer { return iconsAnswer{Seen: fp} }
	if !nerdTerminal() {
		t.Error("the user said they see the icons here, and ouija draws plain symbols")
	}

	savedIconsAnswer = func() iconsAnswer { return iconsAnswer{Denied: fp} }
	if nerdTerminal() {
		t.Error("the user said they see boxes here, and ouija draws the icons")
	}

	// Another font, as when a new one is installed: the answer was for the old ones.
	savedIconsAnswer = func() iconsAnswer { return iconsAnswer{Seen: fp} }
	fontFiles = func(string) []string { return []string{"/fonts/Other.ttf"} }
	if nerdTerminal() {
		t.Error("an answer given for other fonts was taken for these")
	}

	// And with no font there is nothing to ask and nothing to draw.
	fontFiles = func(string) []string { return nil }
	if nerdTerminal() || iconsFingerprint() != "" {
		t.Error("icons with no Nerd Font on the machine")
	}
}

// What the user answers is kept, and the answer no keeps the plain symbols.
func TestDoYouSeeIconsKeepsTheAnswer(t *testing.T) {
	guessedFonts(t, "/fonts/HackNerdFontMono-Regular.ttf")
	t.Setenv("OUIJA_ROUND", "")
	fp := iconsFingerprint()

	w := testWS()
	w.statePath = ""
	w.askIconsSeen()
	if w.dialog == nil || w.dialog.title != "Do you see icons?" {
		t.Fatalf("it did not ask: %+v", w.dialog)
	}
	if w.dialog.onAction {
		t.Error("Enter answers yes: the safe answer, no, is the one it must give")
	}
	w.answer(false)
	if w.iconsDenied != fp || w.iconsSeen != "" || w.icons != plainIcons {
		t.Errorf("after no: denied=%q seen=%q", w.iconsDenied, w.iconsSeen)
	}
	w.askIconsSeen()
	if w.dialog != nil {
		t.Error("it asked again with the same terminal and fonts")
	}

	w = testWS()
	w.statePath = ""
	w.askIconsSeen()
	w.answer(true)
	if w.iconsSeen != fp || w.icons != nerdIcons {
		t.Errorf("after yes: seen=%q", w.iconsSeen)
	}
	if !w.rounded {
		t.Error("after yes the icons are drawn but the ends of the buttons stay square")
	}

	// A terminal that brings the icons, or a choice made by OUIJA_ICONS, is not asked.
	t.Setenv("OUIJA_ICONS", "plain")
	w = testWS()
	w.askIconsSeen()
	if w.dialog != nil {
		t.Error("it asked where OUIJA_ICONS already says")
	}
}

// OUIJA_ICONS=nerd is turned on by the installer for good: if the font it installed
// is gone since, a box shows where each icon is, so the plain symbols come back.
func TestNerdIconsGoWhenTheInstalledFontIsGone(t *testing.T) {
	old := fontGone
	t.Cleanup(func() { fontGone = old })
	t.Setenv("OUIJA_ICONS", "nerd")
	fontGone = func() bool { return false }
	if !nerdTerminal() {
		t.Fatal("the font is there and the icons are not drawn")
	}
	fontGone = func() bool { return true }
	if nerdTerminal() {
		t.Error("the icons are drawn with the font gone: boxes for the user")
	}
}

// The installer sets a Nerd Font in the profile of Terminal.app or Windows Terminal and
// turns OUIJA_ICONS=nerd on for good; the user can pick another font later, and the
// icons would be boxes. ouija looks at the profile when it starts: no Nerd Font, or
// no way to tell, and the plain symbols come back, with square ends.
func TestNerdIconsGoWhenTheFontOfTheTerminalIsChanged(t *testing.T) {
	oldGone, oldSet, oldWhole := fontGone, fontSet, wholeFont
	t.Cleanup(func() { fontGone, fontSet, wholeFont = oldGone, oldSet, oldWhole })
	for _, v := range []string{"OUIJA_ROUND", "TERM_PROGRAM", "WT_SESSION", "ITERM_SESSION_ID", "LC_TERMINAL", "GHOSTTY_RESOURCES_DIR", "KITTY_WINDOW_ID", "WEZTERM_PANE"} {
		t.Setenv(v, "")
	}
	t.Setenv("OUIJA_ICONS", "nerd")
	fontGone = func() bool { return false }
	wholeFont = func() bool { return true }
	fontSet = func() bool { return true }
	if !nerdTerminal() || !roundEnds() {
		t.Fatal("the profile has a Nerd Font and the icons or the round ends are not drawn")
	}
	fontSet = func() bool { return false }
	if nerdTerminal() {
		t.Error("the profile has no Nerd Font any more and the icons are drawn: boxes for the user")
	}
	if roundEnds() {
		t.Error("the profile has no Nerd Font any more and the round ends are drawn: boxes for the user")
	}
	// What the user said they see is no answer for a font that is no longer there.
	t.Setenv("OUIJA_ICONS", "plain")
	if nerdTerminal() {
		t.Error("OUIJA_ICONS=plain draws icons")
	}
}

// Windows Terminal draws the round ends itself, with the font of the profile: a font
// without them (Consolas) is a box at each end, so they stay square there.
func TestRoundEndsOfWindowsTerminalNeedAFontWithThem(t *testing.T) {
	old := windowsTerminalRound
	t.Cleanup(func() { windowsTerminalRound = old })
	for _, v := range []string{"OUIJA_ROUND", "TERM_PROGRAM", "ITERM_SESSION_ID", "LC_TERMINAL", "GHOSTTY_RESOURCES_DIR", "KITTY_WINDOW_ID", "WEZTERM_PANE"} {
		t.Setenv(v, "")
	}
	t.Setenv("WT_SESSION", "x")
	windowsTerminalRound = func() bool { return true }
	if !roundEndsFor(false) {
		t.Error("Windows Terminal with a font that has the ends draws them square")
	}
	windowsTerminalRound = func() bool { return false }
	if roundEndsFor(false) {
		t.Error("Windows Terminal with Consolas draws the round ends: boxes for the user")
	}
}

// The round ends of the buttons are Nerd Font symbols as well: until the user says
// they see the icons, a guess from the fonts must not draw them.
func TestRoundEndsWaitForTheUsersAnswerToo(t *testing.T) {
	guessedFonts(t, "/fonts/HackNerdFontMono-Regular.ttf")
	for _, v := range []string{"OUIJA_ROUND", "TERM_PROGRAM", "WT_SESSION", "ITERM_SESSION_ID", "LC_TERMINAL"} {
		t.Setenv(v, "")
	}
	if roundEnds() {
		t.Fatal("round ends drawn on a guess, with no answer")
	}
	savedIconsAnswer = func() iconsAnswer { return iconsAnswer{Seen: iconsFingerprint()} }
	if !roundEnds() {
		t.Error("the user sees the icons here, and the ends are square")
	}
	savedIconsAnswer = func() iconsAnswer { return iconsAnswer{Denied: iconsFingerprint()} }
	if roundEnds() {
		t.Error("the user sees boxes here, and the ends are round")
	}
}

// On macOS and Windows ouija sets the whole Nerd Font in the terminal, which has
// the round ends, but fc-list does not exist there to tell it: the ends must not
// stay square. With the font gone they go back to square, with the icons.
func TestRoundEndsWhereOuijaSetTheWholeFont(t *testing.T) {
	oldWhole, oldGone, oldFiles := wholeFont, fontGone, fontFiles
	t.Cleanup(func() { wholeFont, fontGone, fontFiles = oldWhole, oldGone, oldFiles })
	for _, v := range []string{"OUIJA_ROUND", "GHOSTTY_RESOURCES_DIR", "KITTY_WINDOW_ID", "WEZTERM_PANE", "ITERM_PROFILE",
		"TERM_PROGRAM", "WT_SESSION", "ITERM_SESSION_ID", "LC_TERMINAL"} {
		t.Setenv(v, "")
	}
	t.Setenv("OUIJA_ICONS", "nerd")
	fontFiles = func(string) []string { return nil } // no fc-list
	fontGone = func() bool { return false }
	wholeFont = func() bool { return true }
	if !roundEnds() {
		t.Error("the whole Nerd Font is the profile font and the ends are square")
	}
	fontGone = func() bool { return true }
	if roundEnds() {
		t.Error("the font is gone and the ends are round: boxes for the user")
	}
	fontGone = func() bool { return false }
	wholeFont = func() bool { return false }
	if roundEnds() {
		t.Error("nothing says the font has the ends and they are round")
	}
}

// The small Symbols Only font is only a fallback in the terminal, which does not fit
// its glyphs to the cell: the round ends would come out apart from the button. The
// icons are drawn with it, the ends stay square; a whole Nerd Font gets them round.
func TestRoundEndsNeedAWholeNerdFont(t *testing.T) {
	guessedFonts(t, "/fonts/SymbolsNerdFontMono-Regular.ttf")
	for _, v := range []string{"OUIJA_ROUND", "GHOSTTY_RESOURCES_DIR", "KITTY_WINDOW_ID", "WEZTERM_PANE", "ITERM_PROFILE",
		"TERM_PROGRAM", "WT_SESSION", "ITERM_SESSION_ID", "LC_TERMINAL"} {
		t.Setenv(v, "")
	}
	savedIconsAnswer = func() iconsAnswer { return iconsAnswer{Seen: iconsFingerprint()} }
	if !nerdTerminal() {
		t.Fatal("the user sees the icons and they are not drawn")
	}
	if roundEnds() {
		t.Error("round ends from the fallback font: they come out apart from the button")
	}
	fontFiles = func(string) []string {
		return []string{"/fonts/SymbolsNerdFontMono-Regular.ttf", "/fonts/HackNerdFontMono-Regular.ttf"}
	}
	savedIconsAnswer = func() iconsAnswer { return iconsAnswer{Seen: iconsFingerprint()} }
	if !roundEnds() {
		t.Error("a whole Nerd Font is there and the ends are square")
	}
}
