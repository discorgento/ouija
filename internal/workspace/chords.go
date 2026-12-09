// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"regexp"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// The keys of ouija are written once, as "alt+shift+d". What the screen shows
// follows the keyboard: the Alt key is called Option on a Mac, so the chord reads
// "option+shift+d" there, written out as "Alt" is on Windows and Linux.

var altKey = regexp.MustCompile(`\b([Aa])lt(\+[Ss]hift)`)

// chordText writes the chords in s as the keys of goos are named: on a Mac,
// "alt+shift+d" is "option+shift+d" and "Alt+Shift+I" is "Option+Shift+I".
// Elsewhere s stays.
func chordText(goos, s string) string {
	if goos != "darwin" {
		return s
	}
	return altKey.ReplaceAllStringFunc(s, func(m string) string {
		if m[0] == 'A' {
			return "Option" + m[3:]
		}
		return "option" + m[3:]
	})
}

// chords is s with its chords written as this system names them.
func (w *workspace) chords(s string) string { return chordText(w.goos, s) }

// optionSymbols are what the Option key types on a Mac, instead of being Alt, for
// the letters the chords of ouija use and others; they are signs, not letters of
// any language, so that typing one does not look like a chord that failed.
const optionSymbols = "∫∂ƒ˙∆˚¬µπ®†√∑≈¥Ω◊˝ˇ„¸"

// optionTypedSymbol reports whether k is one of those signs, which is the terminal
// typing for Option and not sending it as Alt.
func optionTypedSymbol(k tea.KeyPressMsg) bool {
	r := []rune(k.Text)
	return len(r) == 1 && k.Mod&(tea.ModAlt|tea.ModCtrl) == 0 && strings.ContainsRune(optionSymbols, r[0])
}

// optionHelp is what to say to a Mac user whose Option key types symbols, naming the
// setting of the terminal they are in, which program tells.
func optionHelp(program string) string {
	where := "Turn on “Option as Alt” in your terminal"
	switch program {
	case "ghostty":
		where = "Ghostty: set macos-option-as-alt = true"
	case "iTerm.app":
		where = "iTerm2: Profiles › Keys › Left Option key: Esc+"
	case "Apple_Terminal":
		where = "Terminal: Settings › Profiles › Keyboard › Use Option as Meta key"
	}
	return "Option types symbols, so the option+shift keys do not work. " + where + ", or press ctrl+q and the letter."
}

// noteOptionKey says it once, when a Mac's Option key types a symbol in ouija.
func (w *workspace) noteOptionKey(k tea.KeyPressMsg) {
	if w.goos != "darwin" || w.optionNoted || !optionTypedSymbol(k) {
		return
	}
	w.optionNoted = true
	w.note = optionHelp(w.program)
}
