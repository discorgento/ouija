// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
	"strings"
	"testing"
	"time"
)

// The name of a process may hold spaces and parentheses; the fields after it
// must still be the right ones.
func TestParseStatKeepsToItsFields(t *testing.T) {
	line := "4242 (my (odd) term) S 77 4242 4242 0 -1 4194560 1 2 3 4 5 6 7 8 20 0 1 0 987654 1 2 3"
	ppid, start, comm, ok := parseStat(line)
	if !ok || ppid != 77 || start != 987654 || comm != "my (odd) term" {
		t.Errorf("got %d %d %q %v", ppid, start, comm, ok)
	}
	if _, _, _, ok := parseStat("garbage"); ok {
		t.Error("garbage was read")
	}
}

func TestProcStatOfThisProcess(t *testing.T) {
	ppid, start, _, ok := procStat(os.Getpid())
	if !ok || ppid != os.Getppid() || start == 0 {
		t.Errorf("got %d %d %v, parent is %d", ppid, start, ok, os.Getppid())
	}
}

// A font file made now was not there for a terminal that started an hour ago, and
// was for one that starts in an hour; a file that is not there asks nothing.
func TestFileLoadedByIsNoForAFontInstalledAfterTheTerminal(t *testing.T) {
	f := t.TempDir() + "/font.ttf"
	if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if fileLoadedBy(f, time.Now().Add(-time.Hour)) {
		t.Error("a file made now counts as loaded by a terminal that started an hour ago")
	}
	if !fileLoadedBy(f, time.Now().Add(time.Hour)) {
		t.Error("a file made now does not count for a terminal that starts in an hour")
	}
	if !fileLoadedBy("/no/such/font.ttf", time.Now()) {
		t.Error("a file that is not there should not decide")
	}
}

// Under a multiplexer, or with nothing to read, the terminal cannot be told and
// the font counts: the choice stays with the fonts of the machine.
func TestTerminalStartIsReadFromProc(t *testing.T) {
	if _, start, _, ok := procStat(os.Getpid()); !ok || start == 0 {
		t.Fatal("this process cannot be read from /proc")
	}
	if bootTime().IsZero() {
		t.Fatal("the boot time cannot be read from /proc/stat")
	}
}

// A terminal that draws only the font it was given shows a box for an icon whatever
// fonts the machine has, so the fonts of the machine say nothing about it.
func TestNoFallbackTerminalsAreTheOnesThatDrawOnlyTheirFont(t *testing.T) {
	for _, comm := range []string{"xterm", "XTerm", "uxterm", "urxvt", "urxvt256c-ml", "rxvt-unicode", "mrxvt"} {
		found := false
		for _, p := range noFallback {
			if strings.HasPrefix(strings.ToLower(comm), p) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s draws only its font, and is not in the list", comm)
		}
	}
	for _, comm := range []string{"terminator", "gnome-terminal-", "konsole", "alacritty", "kitty", "wezterm-gui", "tilix", "xfce4-terminal", "python3"} {
		for _, p := range noFallback {
			if strings.HasPrefix(strings.ToLower(comm), p) {
				t.Errorf("%s looks for the symbols in other fonts, and is in the list as %s", comm, p)
			}
		}
	}
}
