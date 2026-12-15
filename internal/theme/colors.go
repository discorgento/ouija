// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package theme

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/colorprofile"
)

// directXterm is the first xterm that takes a color by its red, green and blue.
const directXterm = 331

// XtermColors is how many colors a real xterm has, which names itself TERM=xterm, the
// name of a terminal of sixteen, and says which xterm it is in XTERM_VERSION. It is
// false for any other terminal, and where the user has said which colors to use.
func XtermColors(env []string) (colorprofile.Profile, bool) {
	var version string
	for _, e := range env {
		k, v, _ := strings.Cut(e, "=")
		switch k {
		case "XTERM_VERSION":
			version = v
		case "TMUX", "STY":
			if v != "" {
				return 0, false // the terminal is the multiplexer
			}
		case "TERM":
			if !strings.HasPrefix(v, "xterm") {
				return 0, false
			}
		}
	}
	_, number, _ := strings.Cut(version, "(")
	n, err := strconv.Atoi(strings.TrimSuffix(number, ")"))
	if err != nil || colorprofile.Env(env) < colorprofile.ANSI {
		return 0, false // NO_COLOR among them
	}
	if n < directXterm {
		return colorprofile.ANSI256, true
	}
	return colorprofile.TrueColor, true
}
