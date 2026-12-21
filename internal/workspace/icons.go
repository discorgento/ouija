// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"cmp"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/iconfont"
)

// icons are the symbols of the buttons and marks. plainIcons, Unicode symbols,
// show in any terminal; nerdIcons, from the Nerd Fonts, are sharper and all of a
// size, where the terminal can draw them.
type icons struct {
	inbox, pin, limbo, find, branch, sound, muted, split, reopen string
	// close, add, hide and show are the buttons of the cards, tabs and sidebar.
	close, add, hide, show string
	// done and failed are how an agent ended, restart applies an update, folder
	// opens over the agents of a project, and across and along are the ways a
	// tab or a card is dragged.
	done, failed, restart, folder, across, along string
	// files opens Peek, dir and doc go before the names in it, and back leaves a
	// file for the list.
	files, dir, doc, back string
	// changes opens the card of the repository, and the boxes say what of it the
	// next commit takes.
	changes, checked, partial, unchecked string
	heart                                string // of the credit
	liber                                string // opens a tab's page of notes, and marks a tab that has one
	remind                               string // marks a tab, or one at rest, that has a reminder
	// envelopeGap is what follows the envelope: many fonts draw the plain one
	// two cells wide while the terminal counts one, and it needs the cell after
	// it to spill over.
	envelopeGap string
	soundGap    string // what follows the sound's icon, drawn wider in some fonts
	// wordGap is one more space between an icon and its word, or the pin and the ×, where the icons come two cells
	// wide and would touch it (see looseIcons).
	wordGap string
}

var (
	plainIcons = icons{inbox: "✉", pin: "⚑", limbo: "☾", find: "⌕", branch: "⎇", sound: "♪", muted: "♪",
		split: "◫", reopen: "↶", envelopeGap: "  ", soundGap: " ",
		close: "×", add: "+", hide: "«", show: "»",
		done: "✓", failed: "✗", restart: "↻", folder: "▾", across: "↔", along: "↕",
		files: "▤", dir: "▸", doc: "·", back: "‹",
		changes: "±", checked: "■", partial: "◧", unchecked: "□", heart: "♥",
		liber: "✎", remind: "◷"}
	nerdIcons = icons{inbox: "\uf0f3", pin: "\uf08d", limbo: "\uf186", find: "\uf002", branch: "\ue0a0",
		sound: "\uf028", muted: "\uf026", split: "\uf0db", reopen: "\uf0e2", envelopeGap: " ", soundGap: "  ",
		close: "\uf00d", add: "\uf067", hide: "\uf100", show: "\uf101",
		done: "\uf00c", failed: "\uf00d", restart: "\uf01e", folder: "\uf0d7", across: "\uf07e", along: "\uf07d",
		files: "\uf07c", dir: "\uf07b", doc: "\uf15b", back: "‹",
		changes: "\uf126", checked: "\uf14a", partial: "\uf146", unchecked: "\uf096", heart: "\uf004",
		liber: "\uf02d", remind: "\uf017"}
)

// closeLabel is the button that closes, and pairLabel the one that pins with it.
func (i icons) closeLabel() string { return " " + i.close + " " }
func (i icons) pairLabel() string  { return " " + i.pin + i.wordGap + i.closeLabel() }

// pairWidth is the width of pairLabel, and pinAt the column of its pin, for a label that
// ends before the column end.
func (i icons) pairWidth() int    { return ansi.StringWidth(i.pairLabel()) }
func (i icons) pinAt(end int) int { return end - i.pairWidth() + 1 }

// newTabLabel and newProjectLabel are the buttons that open one.
func (i icons) newTabLabel() string     { return " " + i.add + " " }
func (i icons) newProjectLabel() string { return i.add + i.wordGap + " New project" }

// filesLabel is the button that opens Peek, named as the split is.
func (i icons) filesLabel() string { return " " + i.files + i.wordGap + " files " }

// splitLabel is the button that splits the tab.
func (i icons) splitLabel() string { return " " + i.split + i.wordGap + " split " }

// reopenLabel brings a closed tab back; it shows only while there is one.
func (i icons) reopenLabel() string { return " " + i.reopen + " " }

// searchLabel is the sign of the button that goes to a tab by name.
func (i icons) searchLabel() string { return " " + i.find + i.wordGap + " find " }

// iconsFor is the icons the terminal can draw.
func iconsFor() icons {
	if nerdTerminal() {
		if looseIcons() {
			wide := nerdIcons
			wide.wordGap = " "
			return wide
		}
		return nerdIcons
	}
	if covered := machineGlyphs(); covered != nil {
		return plainIcons.drawnWith(covered)
	}
	return plainIcons
}

// looseIcons reports whether the icons come only from the small Symbols Only font, taken as
// a fallback: the terminal does not fit its glyphs to the cell, and they spill over the
// next one. A whole Nerd Font has them of the size of its cells.
func looseIcons() bool {
	return fallbackTerminal() && !roundTerminal() && !wholeFont() && !roundFont()
}

// drawnWith is the set with a symbol that every font has in the place of each one
// that no font of the machine does, which would be a box with its code in it. It
// changes nothing where the symbols can be drawn.
func (i icons) drawnWith(covered func(rune) bool) icons {
	for _, s := range []struct {
		icon  *string
		basic string
	}{
		{&i.inbox, "@"}, {&i.pin, "^"}, {&i.limbo, "("}, {&i.find, "?"}, {&i.branch, "#"},
		{&i.sound, "~"}, {&i.muted, "~"}, {&i.split, "|"}, {&i.reopen, "<"},
		{&i.done, "v"}, {&i.failed, "x"}, {&i.restart, "*"}, {&i.folder, "v"}, {&i.across, "="}, {&i.along, ":"},
		{&i.files, "="}, {&i.dir, ">"}, {&i.back, "<"},
		{&i.checked, "x"}, {&i.partial, "-"}, {&i.unchecked, "."}, {&i.heart, "*"},
		{&i.liber, "¶"}, {&i.remind, "o"},
	} {
		for _, r := range *s.icon {
			if !covered(r) {
				*s.icon = s.basic
				break
			}
		}
	}
	return i
}

// nerdChars are the Nerd Font symbols of nerdIcons, in hex as fontconfig takes
// them: a font must have every one to be taken for one that draws them, or an
// icon would come out as a box. A test keeps it in step with nerdIcons.
const nerdChars = "f0f3 f08d f186 f002 e0a0 f028 f026 f0db f0e2 f00d f067 f100 f101 f00c f01e f0d7 f07e f07d f07c f07b f15b f126 f14a f146 f096 f004 f02d f017"

// nerdTerminal reports whether the terminal draws the Nerd Font icons. It is yes
// only where ouija knows it, and nobody is asked: an icon the terminal lacks is a
// box, or nothing at all, and the plain symbols are always there instead.
//
//   - Ghostty, kitty and WezTerm bring the icons.
//   - Windows Terminal, Terminal.app and iTerm2 say which font they use, and have it if it was
//     there when they started. A Mac also says whether the font works and has the icons.
//   - The Linux terminals of fallbackTerminals take them from any font of the
//     machine that was there when they started.
//
// OUIJA_ICONS=plain turns them off, and always draws them without looking.
func nerdTerminal() bool {
	set := os.Getenv("OUIJA_ICONS")
	switch set {
	case "plain":
		return false
	case "always":
		return true
	}
	if roundTerminal() {
		return true
	}
	if set == "nerd" {
		// The installer turns this on, for good: a font that was removed since, or
		// that the user changed in the profile of the terminal, is a box where every
		// icon should be, so the plain symbols come back.
		return !fontGone() && fontSet()
	}
	if ownFont() {
		return fontSet() // a Nerd Font the user set in the terminal, whichever it is
	}
	return fallbackTerminal() && len(fontFiles(nerdChars)) > 0
}

// fallbackTerminals are the Linux terminals known to look in the other fonts of the
// machine for a symbol theirs lacks, the private ones of the icons included, by the
// name of their process (which Linux cuts at 15 letters). Most draw with
// VTE, which ouija also knows by its library, and the last ones by themselves; scripts/ci/test-icons.sh looks at their icons on a
// real screen, and another terminal joins the list when that test does the same for it.
var fallbackTerminals = []string{"gnome-terminal", "kgx", "ptyxis", "terminator", "tilix", "xfce4-terminal",
	"mate-terminal", "lxterminal", "guake", "tilda", vteTerminal,
	"konsole", "alacritty"}

// vteTerminal stands for a terminal of any other name that draws with VTE.
const vteTerminal = "vte"

// terminatorFontFits reports whether the ends of the buttons may be round for the font of
// the terminal. Only Terminator says it, in its config: a profile with a font of its own that
// is not a Nerd Font takes the ends from a fallback font, which does not fit the cell, so they
// come out apart from the button. With the font of the system, in another terminal, or where
// the config cannot be read, nothing says no. Tests replace it.
var terminatorFontFits = func() bool {
	if _, comm, ok := terminalProc(); !ok || !namedAs(comm, []string{"terminator"}) {
		return true
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return true
	}
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		dir = filepath.Join(home, ".config")
	}
	for _, file := range []string{filepath.Join(dir, "terminator", "config"), filepath.Join(home, ".terminator", "config")} {
		if data, err := os.ReadFile(file); err == nil {
			return terminatorProfileFont(string(data))
		}
	}
	return true // no config: the font of the system, which says nothing against them
}

// terminatorProfileFont reports whether the ends may be round for the profile that Terminator
// opens, in its config: it is yes with the font of the system, and with a Nerd Font of its own. That is the profile
// its layout gives to the terminals, or else "default", or else the only one there is.
func terminatorProfileFont(config string) bool {
	type profile struct {
		own  bool // not the font of the system
		font string
	}
	profiles := map[string]*profile{}
	var section, current, used string
	for _, line := range strings.Split(config, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			depth := len(line) - len(strings.TrimLeft(line, "["))
			name := strings.Trim(line, "[]")
			switch depth {
			case 1:
				section, current = name, ""
			case 2:
				if section == "profiles" {
					current = name
					profiles[name] = &profile{}
				}
			}
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		switch {
		case section == "layouts" && key == "profile" && used == "":
			used = value
		case section == "profiles" && current != "" && key == "use_system_font":
			profiles[current].own = !strings.EqualFold(value, "True")
		case section == "profiles" && current != "" && key == "font":
			profiles[current].font = value
		}
	}
	p := profiles[used]
	if p == nil {
		p = profiles["default"]
	}
	if p == nil && len(profiles) == 1 {
		for _, only := range profiles {
			p = only
		}
	}
	if p == nil || !p.own {
		return true // the font of the system: nothing says the ends do not fit
	}
	// The size goes at the end of the name: "Hack Nerd Font Mono 11".
	font := p.font
	if i := strings.LastIndex(font, " "); i > 0 {
		font = font[:i]
	}
	return iconfont.IsNerdName(font)
}

// RoundWhy says why the ends of the buttons are round or square here, for ouija doctor; and
// where the font of the terminal is what makes them square, what to change.
func RoundWhy() (why, fix string) {
	switch os.Getenv("OUIJA_ROUND") {
	case "1":
		return "OUIJA_ROUND=1 asks for them", ""
	case "0":
		return "OUIJA_ROUND=0 asks for them square", ""
	}
	switch {
	case roundEnds():
		return "this terminal draws them with the font it uses", ""
	case !nerdTerminal():
		return "they follow the icons, and the icons are plain symbols here", ""
	case !terminatorFontFits():
		return "the font of the Terminator profile is not a Nerd Font, so the ends would come out apart from the button",
			"Terminator: Preferences > Profiles > General > untick \"Use the system fixed width font\" and choose a Nerd Font (a \"Nerd Font Mono\" one)"
	}
	return "no Nerd Font with the round ends is known to be the font of this terminal", ""
}

// otherTerminals are, with those, the ones that can be started from a terminal that
// brings the icons, and get its variables without its icons.
var otherTerminals = []string{"yakuake", "qterminal", "xterm", "uxterm", "urxvt", "rxvt", "st", "foot", "code", "codium",
	// on a Mac
	"terminal", "iterm2", "itermserver", "code helper", "cursor helper", "hyper", "tabby", "warp", "stable"}

// fallbackTerminal reports whether ouija runs in one of fallbackTerminals. Under a
// multiplexer it cannot tell, and it is no. Tests replace it.
var fallbackTerminal = func() bool {
	_, comm, ok := terminalProc()
	return ok && namedAs(comm, fallbackTerminals)
}

// otherTerminal reports whether ouija runs in a terminal that does not bring the
// icons, whatever the variables it was started with say. Tests replace it.
var otherTerminal = func() bool {
	_, comm, ok := terminalProc()
	return ok && (namedAs(comm, fallbackTerminals) || namedAs(comm, otherTerminals))
}

// namedAs reports whether a process is one of names: the name itself, or with
// something after a dash (gnome-terminal-server, ptyxis-agent).
func namedAs(comm string, names []string) bool {
	comm = strings.ToLower(comm)
	for _, n := range names {
		if comm == n || strings.HasPrefix(comm, n+"-") {
			return true
		}
	}
	return false
}

// terminalEnv is a variable of the environment, with the one of Windows Terminal there
// also where it draws this window and did not set it (see inWindowsTerminal).
// It is not there in another terminal that was started from it and got it.
func terminalEnv(key string) string {
	v := os.Getenv(key)
	if key != "WT_SESSION" {
		return v
	}
	switch {
	case inWindowsTerminal():
		return cmp.Or(v, "window")
	case saysItIsAnother():
		return ""
	}
	return v
}

// saysItIsAnother reports whether TERM_PROGRAM, which a terminal sets for what runs in
// it, names one that is not of own: the variables of those came from where it was
// started, as with a VS Code opened from them. Many terminals do not set it, and tmux
// puts its own name there, so neither says anything.
func saysItIsAnother(own ...string) bool {
	program := os.Getenv("TERM_PROGRAM")
	return program != "" && program != "tmux" && !slices.Contains(own, program)
}

// IconKind is how ouija can get the icons for the terminal it runs in. A Linux
// terminal that ouija does not know to take them from the machine's fonts has no
// way: a font would change nothing there.
func IconKind() iconfont.Kind {
	kind := iconfont.Detect(runtime.GOOS, terminalEnv)
	if kind == iconfont.Symbols && !fallbackTerminal() {
		return iconfont.None
	}
	return kind
}

// fontGone reports whether the font that ouija installed for OUIJA_ICONS=nerd is no
// longer there (Mac and Windows). Tests replace it.
var fontGone = func() bool {
	home, err := os.UserHomeDir()
	return err == nil && iconfont.FontGone(runtime.GOOS, home)
}

// ownFont reports whether ouija runs where the terminal says which font it uses, so that a
// Nerd Font of the user's own is seen with nothing set. Tests replace it.
var ownFont = func() bool {
	program := os.Getenv("TERM_PROGRAM")
	return runtime.GOOS == "darwin" && (program == "Apple_Terminal" || program == "iTerm.app") ||
		runtime.GOOS == "windows" && terminalEnv("WT_SESSION") != ""
}

// fontSet reports whether the font of the terminal profile (Terminal.app and iTerm2 on a
// Mac, Windows Terminal) is a Nerd Font, which the installer set and the user may have changed
// since, and the terminal has loaded it; false too where it cannot be read, or the
// terminal is another one. On Linux it is true: OUIJA_ICONS=nerd is the user's own word
// there. It looks once per run. Tests replace it.
var fontSet = sync.OnceValue(func() bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	if runtime.GOOS == "darwin" || runtime.GOOS == "windows" {
		if started, ok := fontTerminal(); !ok || !nerdFontsLoaded(iconfont.Folders(runtime.GOOS, home), started) {
			return false
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return iconfont.FontOK(ctx, runtime.GOOS, home, nerdChars+" e0b4 e0b6", terminalEnv)
})

// FontWaits reports whether a Nerd Font is there that came after the terminal started, which will draw it the next time it starts (Terminal.app, Windows Terminal).
func FontWaits() bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	started, ok := fontTerminal()
	return ok && !nerdFontsLoaded(iconfont.Folders(runtime.GOOS, home), started)
}

// nerdFontsLoaded reports whether the terminal that started at started has the Nerd Fonts
// of dirs: one that came after it may be the font of its profile and still not be drawn.
// Which file is the one of the profile is not known, so a single new one is a no.
func nerdFontsLoaded(dirs []string, started time.Time) bool {
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue // no such folder: no font in it
		}
		for _, e := range entries {
			name := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
			if !iconfont.IsNerdName(name) {
				continue
			}
			if fi, err := e.Info(); err != nil || fileTime(fi).After(started) {
				return false
			}
		}
	}
	return true
}

// windowsTerminalRound reports whether the ends of the buttons come out round in Windows
// Terminal: it draws them with the font of the profile, and a font without them, which
// the user picked after the installer, would show boxes. Once per run. Tests replace it.
var windowsTerminalRound = func() bool {
	if terminalEnv("WT_SESSION") == "" {
		return false
	}
	return roundSet()
}

var roundSet = sync.OnceValue(func() bool {
	home, err := os.UserHomeDir()
	return err == nil && iconfont.RoundOK(runtime.GOOS, home, terminalEnv)
})

// fontFiles are the files of the fonts that have every one of chars and that the
// terminal can draw. Over SSH the fonts here are not the ones on screen, and the
// Linux console takes no font but its own: none then. Tests replace it.
var fontFiles = func(chars string) []string {
	if runtime.GOOS != "linux" || os.Getenv("SSH_CONNECTION") != "" || os.Getenv("TERM") == "linux" {
		return nil
	}
	if lacksFallback() {
		return nil
	}
	return filesDrawn(fontList(chars), loadedBy)
}

// fontList is the fonts of the machine that have every one of chars, as fontsDrawn
// reads them, or "" where they cannot be listed.
func fontList(chars string) string {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "fc-list", "-f", "%{file}\t%{family}\n", fcPattern(chars)).Output()
	if err != nil {
		return ""
	}
	return string(out)
}

// fcPattern is what fc-list is asked for: the fonts that have chars. A trailing "mono" asks
// only for the monospace ones, whose symbols are of the size of the cell: those of a
// proportional font spill over it, whatever its name.
func fcPattern(chars string) string {
	if rest, ok := strings.CutSuffix(chars, " mono"); ok {
		return ":spacing=100:charset=" + rest
	}
	return ":charset=" + chars
}

// HaveFont reports whether the machine has a font with the icons already, so that
// nobody is asked to install one: the font that ouija installs or one the user put there. It may be too new for the terminal that is open,
// which will draw it the next time it starts.
func HaveFont(kind iconfont.Kind, home string) bool {
	return iconfont.Have(kind, runtime.GOOS, home) || kind == iconfont.Symbols && anyFont()
}

// anyFont is whether some font of this Linux machine has the icons. Tests replace it.
var anyFont = func() bool {
	return runtime.GOOS == "linux" && fontsDrawn(fontList(nerdChars), func(string) bool { return true })
}

// fontsDrawn reports whether one of the fonts that fc-list gave, a "file<TAB>family"
// line each, is made for the icons and was there when the terminal started
// (loaded says it of a file): a font that came after is not drawn by that terminal,
// and its icons would come out as boxes.
func fontsDrawn(list string, loaded func(file string) bool) bool {
	return len(filesDrawn(list, loaded)) > 0
}

// filesDrawn are those fonts' files.
func filesDrawn(list string, loaded func(file string) bool) (files []string) {
	for _, l := range strings.Split(list, "\n") {
		file, family, _ := strings.Cut(l, "\t")
		if drawsThem(family) && loaded(file) {
			files = append(files, file)
		}
	}
	return files
}

// drawsThem reports whether one of the font families, a line each, is made for
// these symbols. Others use the same private codes for drawings of their own,
// as an Ω where a round end should be.
func drawsThem(families string) bool {
	return strings.Contains(families, "Nerd Font") || strings.Contains(families, "Powerline")
}

// Look says how the workspace looks in this terminal, for ouija doctor: with
// the Nerd Font icons or not, with round ends or not, and on which background.
func Look() (nerd, round bool, background string) {
	background = "the terminal's"
	if os.Getenv("OUIJA_BACKGROUND") != "" && ownBackground() != nil {
		background = "its own"
	}
	return nerdTerminal(), roundEnds(), background
}

// fontGlyphs tells which characters the fonts of the machine have that were there when
// the terminal started, or is nil where they cannot be listed.
func fontGlyphs() func(rune) bool {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "fc-list", "-f", "%{file}\t%{charset}\n").Output()
	if err != nil {
		return nil
	}
	return parseCharsets(charsetsLoaded(string(out), loadedBy))
}

// charsetsLoaded are the characters of the fonts that were there when the terminal
// started, out of a "file<TAB>charset" line for each: it draws nothing of the others.
func charsetsLoaded(list string, loaded func(file string) bool) string {
	var b strings.Builder
	for _, l := range strings.Split(list, "\n") {
		if file, chars, ok := strings.Cut(l, "\t"); ok && loaded(file) {
			b.WriteString(chars + "\n")
		}
	}
	return b.String()
}

// parseCharsets reads the characters of the fonts as fontconfig writes them, ranges
// in hex ("20-7e a0 2190-21ff"), a font a line; nil when there are none.
func parseCharsets(list string) func(rune) bool {
	type span struct{ from, to rune }
	seen := map[span]bool{}
	for _, f := range strings.Fields(list) {
		from, to, isRange := strings.Cut(f, "-")
		if !isRange {
			to = from
		}
		a, errA := strconv.ParseInt(from, 16, 32)
		b, errB := strconv.ParseInt(to, 16, 32)
		if errA == nil && errB == nil {
			seen[span{rune(a), rune(b)}] = true
		}
	}
	if len(seen) == 0 {
		return nil
	}
	return func(r rune) bool {
		for s := range seen {
			if s.from <= r && r <= s.to {
				return true
			}
		}
		return false
	}
}
