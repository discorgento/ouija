// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"testing"
	"time"
)

// slowFake is a fake shell that tells how long it has been quiet.
type slowFake struct {
	frontFake
	quiet time.Duration
}

func (p *slowFake) Quiet() time.Duration { return p.quiet }

func TestPromptLike(t *testing.T) {
	for line, want := range map[string]bool{
		"user@host ~/x $ ": true, "~/x ❯": true, "➜  x git:(main) ": false,
		"root# ": true, "Update ohmyzsh? [Y/n] ": false, "Password: ": false, "": false, "   ": false,
	} {
		if got := promptLike(line); got != want {
			t.Errorf("promptLike(%q) = %v", line, got)
		}
	}
}

// The command is typed once the shell is quiet and shows its prompt, not while a
// startup file may still be asking something.
func TestCommandWaitsForTheShell(t *testing.T) {
	start := time.Now()
	for _, c := range []struct {
		name   string
		line   string
		quiet  time.Duration
		at     time.Duration
		typed  bool
		answer string
	}{
		{"quiet with a prompt", "~/x $ ", time.Second, 0, true, ""},
		{"still writing", "~/x $ ", 50 * time.Millisecond, time.Second, false, ""},
		{"asking a question", "Update? [Y/n] ", time.Second, time.Second, false, ""},
		{"no prompt, waited", "something", time.Second, shellWait, true, ""},
		{"never quiet, given up", "", 0, shellGiveUp, true, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			w, _ := testWorkspace()
			p := &slowFake{frontFake: frontFake{line: c.line}, quiet: c.quiet}
			term := &terminal{pane: p, dir: t.TempDir(), entered: "claude --continue", queued: "claude --continue", queuedAt: start}
			w.projects = []*project{{tabs: []*tab{{terms: []*terminal{term}}}}}
			w.typeQueued(start.Add(c.at))
			if got := len(p.pastes) == 1 && p.pastes[0] == "claude --continue"; got != c.typed {
				t.Errorf("typed %v, want %v (%q %q)", got, c.typed, p.pastes, p.keys)
			}
			if c.typed && (term.queued != "" || len(p.keys) != 1) {
				t.Errorf("queued %q, keys %q", term.queued, p.keys)
			}
			if !c.typed && term.queued == "" {
				t.Error("forgot the command")
			}
		})
	}
}

// A shell that ended is not typed into.
func TestQueuedCommandIsNotTypedIntoAShellThatEnded(t *testing.T) {
	w, _ := testWorkspace()
	p := &slowFake{frontFake: frontFake{line: "$ "}, quiet: time.Second}
	gone := &slowFake{frontFake: frontFake{line: "$ "}, quiet: time.Second}
	gone.exited = true
	a := &terminal{pane: p, queued: "codex resume --last", entered: "codex resume --last", queuedAt: time.Now()}
	b := &terminal{pane: gone, queued: "x", entered: "x", queuedAt: time.Now()}
	w.projects = []*project{{tabs: []*tab{{terms: []*terminal{a, b}}}}}
	if !w.queuedAny() {
		t.Fatal("nothing queued")
	}
	w.typeQueued(time.Now())
	if len(gone.pastes) != 0 || b.queued != "" {
		t.Errorf("typed into a shell that ended: %q, %q", gone.pastes, b.queued)
	}
	if len(p.pastes) != 1 || w.queuedAny() {
		t.Errorf("not typed: %q", p.pastes)
	}
}

// With a real terminal: nothing is typed while the shell is still starting up,
// and the command goes in once its prompt shows.
func TestCommandIsTypedAtThePrompt(t *testing.T) {
	p := startPane(t, "sh", "-c", `sleep 0.7; printf '~/x $ '; exec cat`)
	w, _ := testWorkspace()
	term := &terminal{pane: p, entered: "echo ready"}
	w.projects = []*project{{tabs: []*tab{{terms: []*terminal{term}}}}}
	w.queue(term)
	if term.queued == "" {
		t.Fatal("a real shell is not typed into at once")
	}
	start := time.Now()
	for term.queued != "" {
		if time.Since(start) > 5*time.Second {
			t.Fatalf("never typed; screen:\n%s", screen(p))
		}
		w.typeQueued(time.Now())
		time.Sleep(20 * time.Millisecond)
	}
	if took := time.Since(start); took < 600*time.Millisecond {
		t.Errorf("typed after %v, before the prompt", took)
	}
	waitScreen(t, p, contains("echo ready"))
}
