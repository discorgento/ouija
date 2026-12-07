// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// icons are the symbols of the buttons and marks. plainIcons, Unicode symbols,
// show in any terminal; nerdIcons, from the Nerd Fonts, are sharper and all of a
// size, where the terminal can draw them.
type icons struct {
	inbox, pin, limbo, find, branch, sound, muted, split, reopen string
	// envelopeGap is what follows the envelope: many fonts draw the plain one
	// two cells wide while the terminal counts one, and it needs the cell after
	// it to spill over.
	envelopeGap string
	soundGap    string // what follows the sound's icon, drawn wider in some fonts
}

var (
	plainIcons = icons{inbox: "✉", pin: "⚑", limbo: "☾", find: "⌕", branch: "⎇", sound: "♪", muted: "♪",
		split: "◫", reopen: "↶", envelopeGap: "  ", soundGap: " "}
	nerdIcons = icons{inbox: "\uf0f3", pin: "\uf08d", limbo: "\uf186", find: "\uf002", branch: "\ue0a0",
		sound: "\uf028", muted: "\uf026", split: "\uf0db", reopen: "\uf0e2", envelopeGap: " ", soundGap: "  "}
)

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

// nerdTerminal reports whether the terminal can draw the Nerd Font icons: Ghostty,
// kitty and WezTerm bring them, and another local Linux terminal takes them from
// an installed font. OUIJA_ICONS=nerd or plain decides it instead.
func nerdTerminal() bool {
	switch os.Getenv("OUIJA_ICONS") {
	case "nerd":
		return true
	case "plain":
		return false
	}
	return roundTerminal() || fontHas("f0f3 f08d f186 f002 e0a0 f028 f026 f0db f0e2")
}

// fontHas reports whether a Nerd Font or Powerline font installed here has every
// one of chars, given in hex as fontconfig takes them, for a terminal that shows
// them from this machine's fonts: a local one on Linux. Over SSH the fonts here
// are not the ones on screen, and the Linux console takes no font but its own.
func fontHas(chars string) bool {
	if runtime.GOOS != "linux" || os.Getenv("SSH_CONNECTION") != "" || os.Getenv("TERM") == "linux" {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	fonts, err := exec.CommandContext(ctx, "fc-list", ":charset="+chars, "family").Output()
	return err == nil && drawsThem(string(fonts))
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
