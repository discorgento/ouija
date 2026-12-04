// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestModifiedKey(t *testing.T) {
	press := func(code rune, mod tea.KeyMod) tea.KeyPressMsg { return tea.KeyPressMsg{Code: code, Mod: mod} }
	for _, tt := range []struct {
		key  tea.KeyPressMsg
		want string // "" leaves the key to the emulator
	}{
		{press(tea.KeyEnter, tea.ModShift), "\x1b\r"},
		{press(tea.KeyEnter, tea.ModAlt), "\x1b\r"},
		{press(tea.KeyEnter, tea.ModCtrl), "\n"},
		{press(tea.KeyLeft, tea.ModCtrl), "\x1b[1;5D"},
		{press(tea.KeyRight, tea.ModAlt), "\x1b[1;3C"},
		{press(tea.KeyUp, tea.ModShift), "\x1b[1;2A"},
		{press(tea.KeyDown, tea.ModCtrl|tea.ModShift), "\x1b[1;6B"},
		{press(tea.KeyHome, tea.ModCtrl), "\x1b[1;5H"},
		{press(tea.KeyDelete, tea.ModCtrl), "\x1b[3;5~"},
		{press(tea.KeyPgUp, tea.ModShift), "\x1b[5;2~"},
		{press(tea.KeyF5, tea.ModShift), "\x1b[15;2~"},
		{press(tea.KeyBackspace, tea.ModCtrl), "\b"},
		{press(tea.KeyBackspace, tea.ModShift), "\x7f"},
		{press(tea.KeyBackspace, tea.ModAlt), ""},
		{press(tea.KeyEnter, 0), ""},
		{press(tea.KeyLeft, 0), ""},
		{press(tea.KeyTab, tea.ModShift), ""},
		{press('c', tea.ModCtrl), ""},
		{tea.KeyPressMsg{Code: 'a', Text: "A", Mod: tea.ModShift}, ""},
	} {
		got, ok := modifiedKey(tt.key)
		if got != tt.want || ok != (tt.want != "") {
			t.Errorf("%s = %q, %v, want %q", tt.key.Keystroke(), got, ok, tt.want)
		}
	}
}

// The program receives them, a lock key being on or not.
func TestPaneSendsModifiedKeys(t *testing.T) {
	p := startPane(t, "sh", "-c", `stty raw -echo; printf ready; head -c 8 | od -An -c; sleep 30`)
	waitScreen(t, p, contains("ready"))
	p.SendKey(tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModShift | tea.ModNumLock})
	p.SendKey(tea.KeyPressMsg{Code: tea.KeyLeft, Mod: tea.ModCtrl})
	waitScreen(t, p, contains(`033  \r 033   [   1   ;   5   D`))
}
