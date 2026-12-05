// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSignalReachesItsTerminal(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	id := newPaneID()
	t.Setenv(paneEnv, id)

	if _, ok := readSignal(id); ok {
		t.Fatal("a state before any was said")
	}
	for word, want := range map[string]state{
		"working": stateWorking, "waiting": stateWaiting, "done": stateIdle, " Idle\n": stateIdle,
	} {
		if err := Signal(word); err != nil {
			t.Fatal(err)
		}
		if got, ok := readSignal(id); !ok || got != want {
			t.Errorf("%q: %d %t, want %d", word, got, ok, want)
		}
	}
	if fi, err := os.Stat(signalFile(id)); err == nil && fi.Mode().Perm()&0o077 != 0 && os.PathSeparator == '/' {
		t.Errorf("the file is open to others: %v", fi.Mode())
	}
	if err := Signal("finished"); !errors.Is(err, ErrSignalWord) {
		t.Errorf("an unknown word: %v", err)
	}
	dropSignal(id)
	if _, ok := readSignal(id); ok {
		t.Error("the state outlives its terminal")
	}
}

// Out of the workspace, or with a name that is not one, a hook must not fail
// the agent, nor write anywhere.
func TestSignalOutOfTheWorkspaceDoesNothing(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", dir)
	for _, id := range []string{"", "../../etc/x", "ABC", newPaneID() + "x"} {
		t.Setenv(paneEnv, id)
		if err := Signal("done"); err != nil {
			t.Errorf("%q: %v", id, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "ouija", "signals")); err == nil {
		t.Error("something was written")
	}
}

// What the agent says outweighs its screen, even a phrase on it: that may be
// in what it printed.
func TestWhatTheAgentSaysTellsTheState(t *testing.T) {
	w, opened := statusWorkspace()
	press(w, keyEnter, keyCtrlQ)
	p := (*opened)[0]
	p.command = "kimi"
	at := 0
	reads := func(n int, said state, screen func(int) string) {
		for range n {
			at++
			p.said, p.saying, p.screen = said, said != stateRunning, screen(at)
			w.readStates(time.Unix(0, 0).Add(time.Duration(at) * readEvery))
		}
	}
	still := func(int) string { return "a prompt" }
	moving := func(i int) string { return fmt.Sprint("count ", i) }
	term := w.projects[0].tabs[0].terms[0]
	reads(1, stateRunning, still)

	// Work it was not given through ouija, on a still screen.
	reads(2, stateWorking, still)
	if term.state != stateWorking {
		t.Fatalf("said working: state %d", term.state)
	}
	// Done, while the screen keeps moving.
	reads(4*recent, stateIdle, moving)
	if term.state == stateWorking || term.shown() != stateDone {
		t.Errorf("said done: state %d, shown %d", term.state, term.shown())
	}
	// Working, with an approval quoted in what it printed.
	reads(2, stateWorking, func(int) string { return `return "Permission required"` })
	if term.state != stateWorking {
		t.Errorf("a phrase in the output: state %d", term.state)
	}
	reads(2, stateWaiting, still)
	if term.state != stateWaiting {
		t.Errorf("said waiting: state %d", term.state)
	}
}

// The program in a pane finds it by paneEnv, and what it says there is heard.
func TestPaneTellsItsNameToItsProgram(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	p := startPane(t, "sh", "-c", `printf 'id=%s.' "$`+paneEnv+`"; sleep 30`)
	waitScreen(t, p, contains("id="+p.id+"."))
	t.Setenv(paneEnv, p.id)
	if err := Signal("working"); err != nil {
		t.Fatal(err)
	}
	if s, ok := p.Said(); !ok || s != stateWorking {
		t.Errorf("said %d %t", s, ok)
	}
	p.ResetSignals()
	if _, ok := p.Said(); ok {
		t.Error("the state outlives its program")
	}
}

// An agent that only says when it is done, as Codex does, is read from its
// screen again once the user is back.
func TestDoneIsOverWhenTheUserIsBack(t *testing.T) {
	w, opened := statusWorkspace()
	press(w, keyEnter, keyCtrlQ)
	p := (*opened)[0]
	p.command = "codex"
	at := 0
	reads := func(n int, screen func(int) string) {
		for range n {
			at++
			p.screen = screen(at)
			w.readStates(time.Unix(0, 0).Add(time.Duration(at) * readEvery))
		}
	}
	moving := func(i int) string { return fmt.Sprint("count ", i) }
	term := w.projects[0].tabs[0].terms[0]
	reads(1, func(int) string { return "" })
	p.said, p.saying = stateIdle, true
	reads(warmup+3*burst, moving)
	if term.state != stateIdle {
		t.Fatalf("said done: state %d", term.state)
	}
	term.heard()
	term.asked = true
	reads(3*burst, moving)
	if p.saying || term.state != stateWorking {
		t.Errorf("back at it: saying %t, state %d", p.saying, term.state)
	}
	// What says it works stays.
	p.said, p.saying = stateWorking, true
	term.heard()
	if !p.saying {
		t.Error("working was forgotten")
	}
}

// An agent says it works when it starts, but not always when the user stops
// it: Esc or Ctrl+C in its terminal forgets what it said.
func TestInterruptForgetsTheWorkSaid(t *testing.T) {
	w, opened := statusWorkspace()
	press(w, keyEnter, keyCtrlQ)
	p := (*opened)[0]
	p.command = "claude"
	term := w.projects[0].tabs[0].terms[0]
	w.readStates(time.Unix(0, 0))
	p.said, p.saying = stateWorking, true
	w.readStates(time.Unix(0, 0).Add(readEvery))
	if !term.saying {
		t.Fatal("not heard")
	}
	w.typing = true
	press(w, keyEsc)
	if p.saying || term.saying {
		t.Errorf("working outlives Esc: pane %t, terminal %t", p.saying, term.saying)
	}
}

// An agent that says it works and then shows no sign of it for a long time
// has stopped without saying so, or is gone: its screen tells again.
func TestWorkSaidGoesStale(t *testing.T) {
	w, opened := statusWorkspace()
	press(w, keyEnter, keyCtrlQ)
	p := (*opened)[0]
	p.command = "kimi"
	at := 0
	reads := func(n int, title string) {
		for range n {
			at++
			p.title, p.screen = title, "a prompt"
			w.readStates(time.Unix(0, 0).Add(time.Duration(at) * readEvery))
		}
	}
	term := w.projects[0].tabs[0].terms[0]
	reads(1, "")
	p.said, p.saying = stateWorking, true

	// A spinning title is a sign of work, however long.
	reads(2*staleReads, "⠋ kimi")
	if term.state != stateWorking || !p.saying {
		t.Fatalf("spinning: state %d, saying %t", term.state, p.saying)
	}
	reads(staleReads-1, "kimi")
	if term.state != stateWorking {
		t.Fatalf("not stale yet: state %d", term.state)
	}
	reads(10, "kimi")
	if p.saying || term.state == stateWorking {
		t.Errorf("stale: saying %t, state %d", p.saying, term.state)
	}
}
