// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
	"os/exec"
	"path/filepath"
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

// Ctrl+Alt+T opens the terminal of Debian and Ubuntu by the link x-terminal-emulator,
// and Linux names the process after the link: the terminal must still be known.
func TestTerminalOpenedByAnotherNameIsKnown(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Fatal("python3 is needed: Terminator is written in it")
	}
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "terminator")
	if err := os.WriteFile(script, []byte("#!"+python+"\nimport time\nprint('up', flush=True)\ntime.sleep(60)\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(dir, "konsole")
	data, err := os.ReadFile(sleep)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(binary, data, 0o755); err != nil {
		t.Fatal(err)
	}
	link := func(target, sub string) string {
		at := filepath.Join(dir, sub, "x-terminal-emulator")
		if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, at); err != nil {
			t.Fatal(err)
		}
		return at
	}
	for _, c := range []struct {
		how, want string
		args      []string
	}{
		{"by its name", "terminator", []string{script}},
		{"by the link", "terminator", []string{link(script, "a")}},
		{"by Python", "terminator", []string{python, script}},
		{"by Python, with an option", "terminator", []string{python, "-s", script}},
	} {
		cmd := exec.Command(c.args[0], c.args[1:]...)
		out, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		_, err = out.Read(make([]byte, 8)) // the script runs
		_, _, comm, ok := procStat(cmd.Process.Pid)
		got := ownName(cmd.Process.Pid, comm)
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		if err != nil || !ok || got != c.want {
			t.Errorf("a terminal opened %s: the process is %q and ouija takes it for %q, want %q (%v)", c.how, comm, got, c.want, err)
		}
	}

	// A terminal that is a binary, as most are. Start returns once it runs.
	if strings.HasPrefix(string(data), "\x7fELF") && !isMultiCall(sleep) {
		cmd := exec.Command(link(binary, "b"), "60")
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		_, _, comm, _ := procStat(cmd.Process.Pid)
		got := ownName(cmd.Process.Pid, comm)
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		if comm != "x-terminal-emul" || got != "konsole" {
			t.Errorf("a binary opened by the link: the process is %q and ouija takes it for %q, want konsole", comm, got)
		}
	}

	if got := ownName(os.Getpid(), "konsole"); got != "konsole" {
		t.Errorf("a name that says what it is became %q", got)
	}
}

// isMultiCall reports whether the program is many in one, which looks at the name it was
// started by (busybox, uutils) and would not run under another.
func isMultiCall(program string) bool {
	real, err := filepath.EvalSymlinks(program)
	return err != nil || filepath.Base(real) != "sleep"
}

// A terminal that draws with VTE is known by the library, whatever its name is.
func TestVTETerminalOfAnyNameIsKnown(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Fatal("python3 is needed")
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "some-new-term")
	if err := os.WriteFile(script, []byte("#!"+python+`
import mmap, sys, time
f = open(sys.argv[1], "rb")
m = mmap.mmap(f.fileno(), 0, access=mmap.ACCESS_READ)
print("up", flush=True)
time.sleep(60)
`), 0o755); err != nil {
		t.Fatal(err)
	}
	for lib, want := range map[string]bool{
		"libvte-2.91.so.0.7600.3": true, "libvte-2.91-gtk4.so.0": true, "libc.so.6": false, "notlibvte-2.so": false,
	} {
		file := filepath.Join(dir, lib)
		if err := os.WriteFile(file, []byte("a library"), 0o644); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(script, file)
		out, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		_, err = out.Read(make([]byte, 8)) // the library is loaded
		got := drawsWithVTE(cmd.Process.Pid)
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		if err != nil || got != want {
			t.Errorf("with %s: %v, want %v (%v)", lib, got, want, err)
		}
	}
	if !namedAs(vteTerminal, fallbackTerminals) {
		t.Error("a terminal of VTE is not taken for one that looks in the other fonts")
	}
	if drawsWithVTE(0) {
		t.Error("a process that is not there draws with VTE")
	}
}
