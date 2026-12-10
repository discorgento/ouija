// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package theme

import (
	"testing"

	"github.com/charmbracelet/colorprofile"
)

func TestXtermColors(t *testing.T) {
	for _, c := range []struct {
		name string
		env  []string
		want colorprofile.Profile
		ok   bool
	}{
		{"xterm", []string{"TERM=xterm", "XTERM_VERSION=XTerm(414)"}, colorprofile.TrueColor, true},
		{"xterm of 256 colors", []string{"TERM=xterm-256color", "XTERM_VERSION=XTerm(372)"}, colorprofile.TrueColor, true},
		{"old xterm", []string{"TERM=xterm", "XTERM_VERSION=XTerm(330)"}, colorprofile.ANSI256, true},
		{"another terminal", []string{"TERM=xterm"}, 0, false},
		{"tmux in xterm", []string{"TERM=xterm", "XTERM_VERSION=XTerm(414)", "TMUX=/tmp/tmux,1,0"}, 0, false},
		{"another TERM", []string{"TERM=screen", "XTERM_VERSION=XTerm(414)"}, 0, false},
		{"no color", []string{"TERM=xterm", "XTERM_VERSION=XTerm(414)", "NO_COLOR=1"}, 0, false},
		{"no number", []string{"TERM=xterm", "XTERM_VERSION=XTerm"}, 0, false},
	} {
		if got, ok := XtermColors(c.env); got != c.want || ok != c.ok {
			t.Errorf("%s: %v, %v, want %v, %v", c.name, got, ok, c.want, c.ok)
		}
	}
}
