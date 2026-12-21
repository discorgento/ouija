// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"strings"
	"testing"

	"charm.land/cvt"
)

func TestRepeatAfterFilter(t *testing.T) {
	t.Parallel()
	tests := []struct{ name, in, want string }{
		{"line drawing", "g\r\n─\x1b[5b", "g\n──────"},
		{"accent", "g\r\né\x1b[3b", "g\néééé"},
		{"wide", "g\r\n世\x1b[2b", "g\n世世世"},
		{"no count is one", "─\x1b[b", "──"},
		{"after a color change", "─\x1b[31m\x1b[2b", "───"},
		{"ascii is left alone", "─a\x1b[2b", "─aaa"},
		{"private sequence is left alone", "─\x1b[?2b", "─"},
	}
	for _, tt := range tests {
		for cut := 0; cut <= len(tt.in); cut++ {
			emu := cvt.NewEmulator(20, 3)
			var f stringFilter
			_, _ = emu.Write(f.filter([]byte(tt.in[:cut])))
			_, _ = emu.Write(f.filter([]byte(tt.in[cut:])))
			// A character is held back until something follows it.
			_, _ = emu.WriteString("\x1b[m")
			if got := strings.TrimRight(emu.String(), "\n"); got != tt.want {
				t.Errorf("%s, cut at %d: %q, want %q", tt.name, cut, got, tt.want)
				break
			}
		}
	}
}

// A program's output is not trusted: many large counts must not add up.
func TestRepeatIsBounded(t *testing.T) {
	t.Parallel()
	var f stringFilter
	in := "─" + strings.Repeat("\x1b[65535b", 4000)
	if got, limit := len(f.filter([]byte(in))), len(in)+maxRepeat*len("─"); got > limit {
		t.Errorf("%d bytes out of %d, want at most %d", got, len(in), limit)
	}
}
