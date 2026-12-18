// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
	"path/filepath"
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
	oldSet := fontSet
	t.Cleanup(func() { fontSet = oldSet })
	fontSet = func() bool { return true }
	for value, want := range map[string]bool{"nerd": true, "plain": false, "always": true} {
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

// machineFonts makes ouija run in a terminal that takes the icons from the fonts of the
// machine, which has these, and that is none of those that bring them.
func machineFonts(t *testing.T, files ...string) {
	t.Helper()
	for _, v := range []string{"OUIJA_ICONS", "KITTY_WINDOW_ID", "GHOSTTY_RESOURCES_DIR", "GHOSTTY_BIN_DIR", "WEZTERM_PANE", "WEZTERM_EXECUTABLE"} {
		t.Setenv(v, "")
	}
	oldFiles, oldFallback, oldWhole, oldFits := fontFiles, fallbackTerminal, wholeFont, terminatorFontFits
	t.Cleanup(func() {
		fontFiles, fallbackTerminal, wholeFont, terminatorFontFits = oldFiles, oldFallback, oldWhole, oldFits
	})
	terminatorFontFits = func() bool { return true } // whichever terminal this runs in
	wholeFont = func() bool { return false }         // a Linux machine, on whichever this runs
	fontFiles = func(string) []string { return append([]string{}, files...) }
	fallbackTerminal = func() bool { return true }
}

// The icons of the Symbols Only font spill over the cell after them, so the words keep one
// more away; those of a whole Nerd Font do not.
func TestIconsThatSpillKeepAwayFromTheirWord(t *testing.T) {
	machineFonts(t, "/fonts/SymbolsNerdFontMono-Regular.ttf")
	if got := iconsFor(); got.newProjectLabel() != "\uf067  New project" || got.searchLabel() != " \uf002  find " {
		t.Errorf("the icons touch their word: %q %q", got.newProjectLabel(), got.searchLabel())
	}
	machineFonts(t, "/fonts/SymbolsNerdFontMono-Regular.ttf", "/fonts/HackNerdFontMono-Regular.ttf")
	if got := iconsFor(); got != nerdIcons {
		t.Error("a whole Nerd Font has its icons set apart")
	}
}

// Nor do they touch each other: the × of a card and of a tab keeps its cell, the pin goes
// one to the left, and each is still clicked where it is drawn.
func TestIconsThatSpillKeepThePinFromTheCross(t *testing.T) {
	machineFonts(t, "/fonts/SymbolsNerdFontMono-Regular.ttf")
	loose := iconsFor()

	w, opened := testWorkspace()
	w.icons = loose
	withProjects(w, opened, "a", "b")
	width, y := w.layout().side.W, listRow+cardRows
	pin, cross := w.cardPin(width, y), deleteButton(width, y)
	row := ansi.Strip(strings.Split(text(w), "\n")[pin.Y])
	if got := ansi.Cut(row, pin.X, cross.X+1); got != loose.pin+"  "+loose.close {
		t.Errorf("the card has %q from the pin to the ×", got)
	}
	click(w, pin.X, pin.Y)
	if !w.projects[0].pinned {
		t.Error("a click on the pin of the card does not pin it")
	}

	w, opened = testWorkspace()
	w.icons = loose
	p := withTabs(w, opened, "x", "y")
	l := labelAt(t, w, 1)
	at := loose.pinAt(l.x + l.width())
	row = ansi.Strip(strings.Split(text(w), "\n")[tabRow])
	if got := ansi.Cut(row, at, l.x+l.width()-1); got != loose.pin+"  "+loose.close {
		t.Errorf("the tab has %q from the pin to the ×", got)
	}
	click(w, at, tabRow)
	if !p.tabs[0].pinned {
		t.Error("a click on the pin of the tab does not pin it")
	}
}

// The icons need both: a font that the terminal had when it started, and a terminal
// known to take them from it. With one missing the plain symbols stay, since a wrong
// guess is a box on the screen.
func TestIconsNeedAKnownTerminalAndAFont(t *testing.T) {
	machineFonts(t, "/fonts/HackNerdFontMono-Regular.ttf")
	if !nerdTerminal() {
		t.Error("the terminal draws the icons of a font it has, and ouija draws plain symbols")
	}
	fallbackTerminal = func() bool { return false }
	if nerdTerminal() {
		t.Error("icons in a terminal ouija knows nothing of")
	}
	fallbackTerminal = func() bool { return true }

	// Another font, as when one is installed or removed, changes nothing while one
	// of them has the icons.
	fontFiles = func(string) []string { return []string{"/fonts/Other.ttf"} }
	if !nerdTerminal() {
		t.Error("another Nerd Font, and the icons went")
	}

	// And with no font there is nothing to draw.
	fontFiles = func(string) []string { return nil }
	if nerdTerminal() {
		t.Error("icons with no Nerd Font on the machine")
	}
}

// Nobody is asked what they see: with the font there or not, the workspace opens with
// no box, and an answer that an older ouija kept decides nothing.
func TestIconsAskNothing(t *testing.T) {
	machineFonts(t, "/fonts/HackNerdFontMono-Regular.ttf")
	t.Setenv("OUIJA_ROUND", "")
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	file := statePath()
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	old := `{"iconsDenied":"terminator|/fonts/HackNerdFontMono-Regular.ttf","projects":[]}`
	if err := os.WriteFile(file, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, known := range []bool{true, false} {
		fallbackTerminal = func() bool { return known }
		w := testWS()
		w.statePath = file
		w.icons, w.rounded = iconsFor(), roundEnds()
		w.restore()
		if w.dialog != nil {
			t.Errorf("known=%v: it asks %q", known, w.dialog.title)
		}
		if got := w.icons == nerdIcons; got != known {
			t.Errorf("known=%v: icons %v", known, got)
		}
		if w.rounded != known {
			t.Errorf("known=%v: round ends %v", known, w.rounded)
		}
	}

	// A choice made by OUIJA_ICONS wins over what ouija sees.
	fallbackTerminal = func() bool { return true }
	t.Setenv("OUIJA_ICONS", "plain")
	if nerdTerminal() {
		t.Error("OUIJA_ICONS=plain draws icons")
	}
	fallbackTerminal = func() bool { return false }
	t.Setenv("OUIJA_ICONS", "always")
	if !nerdTerminal() {
		t.Error("OUIJA_ICONS=always draws plain symbols")
	}
}

// A terminal started from Ghostty or kitty gets their variables, and not their icons.
func TestVariablesOfAnotherTerminalBringNoIcons(t *testing.T) {
	machineFonts(t)
	old := otherTerminal
	t.Cleanup(func() { otherTerminal = old })
	t.Setenv("GHOSTTY_RESOURCES_DIR", "/usr/share/ghostty")
	if !nerdTerminal() {
		t.Error("Ghostty brings the icons")
	}
	otherTerminal = func() bool { return true }
	if nerdTerminal() || roundTerminal() {
		t.Error("the variables of Ghostty are taken for Ghostty in another terminal")
	}
}

// The same where the process cannot be told, as on Windows: the terminal says its name.
func TestTerminalThatSaysItsNameIsNotTheOneItWasStartedFrom(t *testing.T) {
	machineFonts(t)
	for _, v := range []string{"OUIJA_ICONS", "GHOSTTY_RESOURCES_DIR", "KITTY_WINDOW_ID", "WEZTERM_PANE", "WT_SESSION", "ITERM_PROFILE"} {
		t.Setenv(v, "")
	}
	for _, c := range []struct {
		variable, program, term string
		want                    bool
	}{
		{"GHOSTTY_RESOURCES_DIR", "ghostty", "xterm-ghostty", true},
		{"GHOSTTY_RESOURCES_DIR", "ghostty", "xterm-256color", true},
		{"GHOSTTY_RESOURCES_DIR", "vscode", "xterm-256color", false},
		{"GHOSTTY_RESOURCES_DIR", "WarpTerminal", "xterm-256color", false},
		{"KITTY_WINDOW_ID", "", "xterm-kitty", true},
		{"KITTY_WINDOW_ID", "vscode", "xterm-kitty", true}, // kitty, started from VS Code
		{"KITTY_WINDOW_ID", "vscode", "xterm-256color", false},
		{"WEZTERM_PANE", "WezTerm", "xterm-256color", true},
		{"WEZTERM_PANE", "Hyper", "xterm-256color", false},
		{"WT_SESSION", "", "", true},
		{"WT_SESSION", "vscode", "xterm-256color", false},
		{"WT_SESSION", "mintty", "xterm", false},
	} {
		t.Run(c.variable+" "+c.program+" "+c.term, func(t *testing.T) {
			t.Setenv(c.variable, "x")
			t.Setenv("TERM_PROGRAM", c.program)
			t.Setenv("TERM", c.term)
			got := roundTerminal()
			if c.variable == "WT_SESSION" {
				got = terminalEnv("WT_SESSION") != ""
			}
			if got != c.want {
				t.Errorf("taken for the terminal of %s: %v, want %v", c.variable, got, c.want)
			}
		})
	}
}

func TestTerminalsAreKnownByTheirProcess(t *testing.T) {
	for comm, want := range map[string]bool{
		"gnome-terminal-": true, "kgx": true, "ptyxis-agent": true, "terminator": true, "Terminator": true, "tilix": true,
		"konsole": true, "alacritty": true, "foot": false, "yakuake": false, "xterm": false, "python3": false, "tilixer": false, "": false,
	} {
		if got := namedAs(comm, fallbackTerminals); got != want {
			t.Errorf("%q: %v", comm, got)
		}
	}
}

// A symbol that no font of the machine has is a box with its code in it: it alone gets
// one that every font has, as wide, and the others stay.
func TestPlainSymbolsNoFontHasAreReplaced(t *testing.T) {
	all := plainIcons.drawnWith(func(rune) bool { return true })
	if all != plainIcons {
		t.Error("symbols changed on a machine that draws them all")
	}
	got := plainIcons.drawnWith(parseCharsets("20-7e a0-ff 2039 2190-270d\n270f-27bf\n"))
	want := plainIcons
	want.liber = "¶"
	if got != want {
		t.Errorf("without the pencil: %+v", got)
	}
	none := reflect.ValueOf(plainIcons.drawnWith(parseCharsets("20-7e a0-ff 2039")))
	for i := range none.NumField() {
		s := none.Field(i).String()
		for _, r := range s {
			if r > 0xff && r != '\u2039' {
				t.Errorf("%s: %q is in no font here", none.Type().Field(i).Name, s)
			}
		}
		if plain := reflect.ValueOf(plainIcons).Field(i).String(); ansi.StringWidth(s) != ansi.StringWidth(plain) {
			t.Errorf("%s: %q is not as wide as %q", none.Type().Field(i).Name, s, plain)
		}
	}
	if parseCharsets("\n") != nil {
		t.Error("no fonts listed, and every symbol is taken for missing")
	}
}

// OUIJA_ICONS=nerd is turned on by the installer for good: if the font it installed
// is gone since, a box shows where each icon is, so the plain symbols come back.
func TestNerdIconsGoWhenTheInstalledFontIsGone(t *testing.T) {
	machineFonts(t)
	old, oldSet := fontGone, fontSet
	t.Cleanup(func() { fontGone, fontSet = old, oldSet })
	fontSet = func() bool { return true }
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

// The round ends of the buttons are Nerd Font symbols as well: where the icons are not
// drawn, they must not be.
func TestRoundEndsFollowTheIcons(t *testing.T) {
	machineFonts(t, "/fonts/HackNerdFontMono-Regular.ttf")
	for _, v := range []string{"OUIJA_ROUND", "TERM_PROGRAM", "WT_SESSION", "ITERM_SESSION_ID", "LC_TERMINAL"} {
		t.Setenv(v, "")
	}
	if !roundEnds() {
		t.Error("the icons are drawn here, and the ends are square")
	}
	fallbackTerminal = func() bool { return false }
	if roundEnds() {
		t.Error("round ends in a terminal ouija knows nothing of")
	}
}

// On macOS and Windows ouija sets the whole Nerd Font in the terminal, which has
// the round ends, but fc-list does not exist there to tell it: the ends must not
// stay square. With the font gone they go back to square, with the icons.
func TestRoundEndsWhereOuijaSetTheWholeFont(t *testing.T) {
	oldWhole, oldGone, oldFiles, oldSet := wholeFont, fontGone, fontFiles, fontSet
	t.Cleanup(func() { wholeFont, fontGone, fontFiles, fontSet = oldWhole, oldGone, oldFiles, oldSet })
	fontSet = func() bool { return true }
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
	machineFonts(t, "/fonts/SymbolsNerdFontMono-Regular.ttf")
	for _, v := range []string{"OUIJA_ROUND", "GHOSTTY_RESOURCES_DIR", "KITTY_WINDOW_ID", "WEZTERM_PANE", "ITERM_PROFILE",
		"TERM_PROGRAM", "WT_SESSION", "ITERM_SESSION_ID", "LC_TERMINAL"} {
		t.Setenv(v, "")
	}
	if !nerdTerminal() {
		t.Fatal("the terminal has the icons and they are not drawn")
	}
	if roundEnds() {
		t.Error("round ends from the fallback font: they come out apart from the button")
	}
	fontFiles = func(string) []string {
		return []string{"/fonts/SymbolsNerdFontMono-Regular.ttf", "/fonts/HackNerdFontMono-Regular.ttf"}
	}
	if !roundEnds() {
		t.Error("a whole Nerd Font is there and the ends are square")
	}
}

// Terminator draws the ends from a fallback font, apart from the button, when its profile has a
// font of its own that is not a Nerd Font: its config tells which one. With the font of the
// system nothing says no, as the screen test of Terminator without a config needs.
func TestTerminatorProfileFont(t *testing.T) {
	for name, c := range map[string]struct {
		config string
		want   bool
	}{
		"nerd font of its own":        {"[profiles]\n  [[default]]\n    use_system_font = False\n    font = Hack Nerd Font Mono 11\n", true},
		"font of the system":          {"[profiles]\n  [[default]]\n    use_system_font = True\n    font = Hack Nerd Font Mono 11\n", true},
		"no word on it":               {"[profiles]\n  [[default]]\n    font = Hack Nerd Font Mono 11\n", true},
		"plain font":                  {"[profiles]\n  [[default]]\n    use_system_font = False\n    font = DejaVu Sans Mono 11\n", false},
		"default is not the one used": {"[profiles]\n  [[default]]\n    use_system_font = True\n  [[work]]\n    use_system_font = False\n    font = Hack Nerd Font Mono 11\n", true},
		"layout names the profile":    {"[layouts]\n  [[default]]\n    [[[t1]]]\n      type = Terminal\n      profile = work\n[profiles]\n  [[default]]\n    use_system_font = True\n  [[work]]\n    use_system_font = False\n    font = Hack Nerd Font Mono 11\n", true},
		"only one, not named default": {"[profiles]\n  [[mine]]\n    use_system_font = False\n    font = Hack Nerd Font Mono 11\n", true},
		"empty":                       {"", true},
	} {
		if got := terminatorProfileFont(c.config); got != c.want {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}

// The round ends only count from a monospace font: a proportional one has them too, and they
// spill over the cell, apart from the button.
func TestFontPatternOfTheRoundEnds(t *testing.T) {
	if got := fcPattern("e0b4 e0b6 mono"); got != ":spacing=100:charset=e0b4 e0b6" {
		t.Errorf("the monospace fonts are asked as %q", got)
	}
	if got := fcPattern(nerdChars); got != ":charset="+nerdChars {
		t.Errorf("the icons are asked as %q", got)
	}
}
