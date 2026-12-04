// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

// The final byte of the keys xterm writes as CSI 1 ; modifiers byte, and the
// number of those it writes as CSI number ; modifiers ~.
var (
	letterKeys = map[rune]byte{
		tea.KeyUp: 'A', tea.KeyDown: 'B', tea.KeyRight: 'C', tea.KeyLeft: 'D',
		tea.KeyHome: 'H', tea.KeyEnd: 'F',
		tea.KeyF1: 'P', tea.KeyF2: 'Q', tea.KeyF3: 'R', tea.KeyF4: 'S',
	}
	numberKeys = map[rune]int{
		tea.KeyInsert: 2, tea.KeyDelete: 3, tea.KeyPgUp: 5, tea.KeyPgDown: 6,
		tea.KeyF5: 15, tea.KeyF6: 17, tea.KeyF7: 18, tea.KeyF8: 19,
		tea.KeyF9: 20, tea.KeyF10: 21, tea.KeyF11: 23, tea.KeyF12: 24,
	}
)

// modifiedKey is what to send for a key held with modifiers that the emulator
// would send nothing for, or ok false to leave the key to it.
func modifiedKey(k tea.KeyPressMsg) (seq string, ok bool) {
	mod := k.Mod & (tea.ModShift | tea.ModAlt | tea.ModCtrl)
	if mod == 0 {
		return "", false
	}
	// xterm's parameter: one, plus a bit for each modifier.
	param := 1
	for bit, m := range []tea.KeyMod{tea.ModShift, tea.ModAlt, tea.ModCtrl} {
		if mod&m != 0 {
			param += 1 << bit
		}
	}
	if final, found := letterKeys[k.Code]; found {
		return fmt.Sprintf("\x1b[1;%d%c", param, final), true
	}
	if number, found := numberKeys[k.Code]; found {
		return fmt.Sprintf("\x1b[%d;%d~", number, param), true
	}
	switch k.Code {
	case tea.KeyEnter:
		// No terminal encoding all programs know exists. A line feed (ctrl+j)
		// and ESC CR (alt+enter) are how agents and shells take a new line.
		if mod == tea.ModCtrl {
			return "\n", true
		}
		return "\x1b\r", true
	case tea.KeyBackspace:
		switch mod {
		case tea.ModCtrl:
			return "\b", true
		case tea.ModShift:
			return "\x7f", true
		}
	}
	return "", false
}
