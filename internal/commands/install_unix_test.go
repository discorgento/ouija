// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows

package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallWithoutATerminalAsksNothing(t *testing.T) {
	home := t.TempDir()
	r := &installRecord{pathAnswer: true, chatAnswer: true}
	out := runPlan(t, r.plan(home, false))
	if r.paths+r.chats+r.setups != 0 {
		t.Errorf("asked: %+v", r)
	}
	if _, err := os.Stat(filepath.Join(home, ".zshrc")); err == nil {
		t.Error("changed the rc file with nobody to agree")
	}
	for _, want := range []string{"is not on your PATH", `export PATH="` + home + `/.local/bin:$PATH"`, "ouija setup", "your projects and agents"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestInstallAsksAndDoesWhatIsAnswered(t *testing.T) {
	home := t.TempDir()
	r := &installRecord{pathAnswer: true, chatAnswer: false}
	out := runPlan(t, r.plan(home, true))
	if r.paths != 1 || r.chats != 1 || r.setups != 0 {
		t.Errorf("%+v", r)
	}
	if data, _ := os.ReadFile(filepath.Join(home, ".zshrc")); !strings.Contains(string(data), ".local/bin") {
		t.Errorf("the rc file: %q", data)
	}
	if !strings.Contains(out, "open a new terminal and type") || strings.Contains(out, "ouija chat") && !strings.Contains(out, "Want ouija's built-in AI assistant too") {
		t.Errorf("output:\n%s", out)
	}

	// No to the PATH: nothing is written, and the line is shown.
	home = t.TempDir()
	r = &installRecord{pathAnswer: false, chatAnswer: true}
	out = runPlan(t, r.plan(home, true))
	if _, err := os.Stat(filepath.Join(home, ".zshrc")); err == nil {
		t.Error("wrote the rc file after a no")
	}
	if r.setups != 1 || !strings.Contains(out, "export PATH=") || !strings.Contains(out, "ouija chat") ||
		strings.Contains(out, "Want ouija's built-in AI assistant too") {
		t.Errorf("%+v\n%s", r, out)
	}
}

func TestInstallNoPathLeavesThePathAlone(t *testing.T) {
	home := t.TempDir()
	r := &installRecord{pathAnswer: true}
	p := r.plan(home, true)
	p.noPath = true
	out := runPlan(t, p)
	if r.paths != 0 || strings.Contains(out, "PATH") && strings.Contains(out, "export PATH") {
		t.Errorf("%+v\n%s", r, out)
	}
	if _, err := os.Stat(filepath.Join(home, ".zshrc")); err == nil {
		t.Error("wrote the rc file")
	}
}

// The install ends by saying what it did to the machine and how to undo it.
func TestInstallSummaryNamesWhatChangedAndTheUndo(t *testing.T) {
	home := t.TempDir()
	r := &installRecord{pathAnswer: true, chatAnswer: false}
	out := runPlan(t, r.plan(home, true))
	for _, want := range []string{"installed", "changed", "ouija's folder on your PATH", "to undo", "ouija uninstall"} {
		if !strings.Contains(out, want) {
			t.Errorf("the summary misses %q:\n%s", want, out)
		}
	}
	// With nothing changed, it says so.
	home = t.TempDir()
	r = &installRecord{pathAnswer: false, chatAnswer: false}
	out = runPlan(t, r.plan(home, true))
	if !strings.Contains(out, "nothing else on your machine") {
		t.Errorf("a no to everything:\n%s", out)
	}
}
