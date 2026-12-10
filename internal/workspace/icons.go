// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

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
	// envelopeGap is what follows the envelope: many fonts draw the plain one
	// two cells wide while the terminal counts one, and it needs the cell after
	// it to spill over.
	envelopeGap string
	soundGap    string // what follows the sound's icon, drawn wider in some fonts
}

var (
	plainIcons = icons{inbox: "✉", pin: "⚑", limbo: "☾", find: "⌕", branch: "⎇", sound: "♪", muted: "♪",
		split: "◫", reopen: "↶", envelopeGap: "  ", soundGap: " ",
		close: "×", add: "+", hide: "«", show: "»",
		done: "✓", failed: "✗", restart: "↻", folder: "▾", across: "↔", along: "↕",
		files: "▤", dir: "▸", doc: "·", back: "‹",
		changes: "±", checked: "■", partial: "◧", unchecked: "□", heart: "♥",
		liber: "✎"}
	nerdIcons = icons{inbox: "\uf0f3", pin: "\uf08d", limbo: "\uf186", find: "\uf002", branch: "\ue0a0",
		sound: "\uf028", muted: "\uf026", split: "\uf0db", reopen: "\uf0e2", envelopeGap: " ", soundGap: "  ",
		close: "\uf00d", add: "\uf067", hide: "\uf100", show: "\uf101",
		done: "\uf00c", failed: "\uf00d", restart: "\uf01e", folder: "\uf0d7", across: "\uf07e", along: "\uf07d",
		files: "\uf07c", dir: "\uf07b", doc: "\uf15b", back: "‹",
		changes: "\uf126", checked: "\uf14a", partial: "\uf146", unchecked: "\uf096", heart: "\uf004",
		liber: "\uf02d"}
)

// closeLabel is the button that closes, and pairLabel the one that pins with it.
func (i icons) closeLabel() string { return " " + i.close + " " }
func (i icons) pairLabel() string  { return " " + i.pin + i.closeLabel() }

// newTabLabel and newProjectLabel are the buttons that open one.
func (i icons) newTabLabel() string     { return " " + i.add + " " }
func (i icons) newProjectLabel() string { return i.add + " New project" }

// filesLabel is the button that opens Peek, named as the split is.
func (i icons) filesLabel() string { return " " + i.files + " files " }

// splitLabel is the button that splits the tab.
func (i icons) splitLabel() string { return " " + i.split + " split " }

// reopenLabel brings a closed tab back; it shows only while there is one.
func (i icons) reopenLabel() string { return " " + i.reopen + " " }

// searchLabel is the sign of the button that goes to a tab by name.
func (i icons) searchLabel() string { return " " + i.find + " find " }

// iconsFor is the icons the terminal can draw.
func iconsFor() icons {
	if nerdTerminal() {
		return nerdIcons
	}
	return plainIcons
}

// nerdChars are the Nerd Font symbols of nerdIcons, in hex as fontconfig takes
// them: a font must have every one to be taken for one that draws them, or an
// icon would come out as a box. A test keeps it in step with nerdIcons.
const nerdChars = "f0f3 f08d f186 f002 e0a0 f028 f026 f0db f0e2 f00d f067 f100 f101 f00c f01e f0d7 f07e f07d f07c f07b f15b f126 f14a f146 f096 f004 f02d"

// nerdTerminal reports whether the terminal can draw the Nerd Font icons: Ghostty,
// kitty and WezTerm bring them, and another local Linux terminal takes them from
// an installed font. OUIJA_ICONS=nerd or plain decides it instead.
func nerdTerminal() bool {
	switch os.Getenv("OUIJA_ICONS") {
	case "nerd":
		// The installer turns this on, for good: a font that was removed since, or
		// that the user changed in the profile of the terminal, is a box where every
		// icon should be, so the plain symbols come back.
		return !fontGone() && fontSet()
	case "plain":
		return false
	}
	if roundTerminal() {
		return true
	}
	// Any other terminal is only guessed at from the fonts of the machine, and a
	// guess that is wrong is a box where an icon should be: the icons wait for the
	// user to say that, in this terminal with these fonts, they see them.
	fp := iconsFingerprint()
	return fp != "" && fp == savedIconsAnswer().Seen
}

// fontGone reports whether the font that ouija installed for OUIJA_ICONS=nerd is no
// longer there (Mac and Windows). Tests replace it.
var fontGone = func() bool {
	home, err := os.UserHomeDir()
	return err == nil && iconfont.FontGone(runtime.GOOS, home)
}

// fontSet reports whether the font of the terminal profile (Terminal.app on a Mac,
// Windows Terminal) is a Nerd Font, which the installer set and the user may have
// changed since; false too where it cannot be read. It is true for any other
// terminal: that is what the user set. It looks once per run, since the terminal
// asks a program for the answer. Tests replace it.
var fontSet = sync.OnceValue(func() bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return iconfont.FontOK(ctx, runtime.GOOS, home, os.Getenv)
})

// windowsTerminalRound reports whether the ends of the buttons come out round in Windows
// Terminal: it draws them with the font of the profile, and a font without them, which
// the user picked after the installer, would show boxes. Once per run. Tests replace it.
var windowsTerminalRound = func() bool {
	if os.Getenv("WT_SESSION") == "" {
		return false
	}
	return roundSet()
}

var roundSet = sync.OnceValue(func() bool {
	home, err := os.UserHomeDir()
	return err == nil && iconfont.RoundOK(runtime.GOOS, home, os.Getenv)
})

// iconsAnswer is what the user said to "do you see icons?": the fingerprint of the
// terminal and the fonts where they said yes, and where they said no.
type iconsAnswer struct{ Seen, Denied string }

// savedIconsAnswer reads the answer from the state file.
var savedIconsAnswer = func() iconsAnswer {
	var s savedState
	if data, err := os.ReadFile(statePath()); err != nil || json.Unmarshal(data, &s) != nil {
		return iconsAnswer{}
	}
	return iconsAnswer{Seen: s.IconsSeen, Denied: s.IconsDenied}
}

// iconsFingerprint says which terminal, with which icon fonts, ouija guesses can
// draw the icons: "" when it has no guess to make. An answer holds for that and
// no other, so a new terminal or another font asks again.
func iconsFingerprint() string {
	files := fontFiles(nerdChars)
	if len(files) == 0 {
		return ""
	}
	_, comm, _ := terminalProc()
	sort.Strings(files)
	return comm + "|" + strings.Join(files, ",")
}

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
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "fc-list", "-f", "%{file}\t%{family}\n", ":charset="+chars).Output()
	if err != nil {
		return nil
	}
	return filesDrawn(string(out), loadedBy)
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
