// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"path/filepath"
	"testing"
	"time"
)

func TestIdleTabsAfterTheSetTime(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex") // the active one, codex
	t0 := time.Now()
	w.markSeen(t0)
	if got := w.idleTabs(t0.Add(2*time.Hour - time.Second)); len(got) != 0 {
		t.Fatalf("%d idle before the time", len(got))
	}
	got := w.idleTabs(t0.Add(2 * time.Hour))
	if len(got) != 1 || got[0].project != p || got[0].tab != p.tabs[0] {
		t.Fatalf("idle %+v, not the claude tab", got)
	}
}

func TestIdleTabsLeaveOut(t *testing.T) {
	for _, tt := range []struct {
		name     string
		commands []string // the last one is in sight
		set      func(w *workspace, first *tab)
	}{
		{"the tab in sight", []string{"claude"}, nil},
		{"a pinned tab", []string{"claude", "codex"}, func(_ *workspace, first *tab) { first.pinned = true }},
		{"a shell tab", []string{"", "codex"}, nil},
		{"a working agent", []string{"claude", "codex"}, func(_ *workspace, first *tab) { first.current().state = stateWorking }},
		{"a waiting agent", []string{"claude", "codex"}, func(_ *workspace, first *tab) { first.current().state = stateWaiting }},
		{"an agent with a note", []string{"claude", "codex"}, func(w *workspace, first *tab) { tell(w, first.current(), stateDone) }},
		{"a kept tab", []string{"claude", "codex"}, func(_ *workspace, first *tab) { first.kept = true }},
		{"off", []string{"claude", "codex"}, func(w *workspace, _ *tab) { w.restAfter = 0 }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w, _, p := agentTabs(t, tt.commands...)
			t0 := time.Now()
			w.markSeen(t0)
			if tt.set != nil {
				tt.set(w, p.tabs[0])
			}
			if got := w.idleTabs(t0.Add(3 * time.Hour)); len(got) != 0 {
				t.Errorf("%d idle", len(got))
			}
		})
	}
}

func TestKeptHoldsUntilTheNextVisit(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	claude := p.tabs[0]
	t0 := time.Now()
	w.markSeen(t0)
	claude.kept = true
	if got := w.idleTabs(t0.Add(3 * time.Hour)); len(got) != 0 {
		t.Fatalf("%d idle while kept", len(got))
	}
	press(w, keyCtrlQ, keyLeft) // to claude
	t1 := t0.Add(4 * time.Hour)
	w.markSeen(t1)
	if claude.kept {
		t.Fatal("still kept after a visit")
	}
	press(w, keyRight) // back to codex
	if got := w.idleTabs(t1.Add(2*time.Hour - time.Second)); len(got) != 0 {
		t.Fatalf("%d idle before the time", len(got))
	}
	if got := w.idleTabs(t1.Add(2 * time.Hour)); len(got) != 1 || got[0].tab != claude {
		t.Errorf("idle %+v, not the claude tab", got)
	}
}

func TestRestAfterCyclesAndIsSaved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workspace.json")
	w, _ := savedWorkspace(path, t.TempDir())
	if w.restAfter != 2*time.Hour {
		t.Fatalf("starts at %v", w.restAfter)
	}
	w.cycleRestAfter(1)
	if w.restAfter != 4*time.Hour || restLabel(w.restAfter) != "4h" {
		t.Fatalf("one up from 2h is %v, %q", w.restAfter, restLabel(w.restAfter))
	}
	w.cycleRestAfter(1)
	w.cycleRestAfter(1)
	if w.restAfter != 0 || restLabel(w.restAfter) != "off" {
		t.Fatalf("one up from 8h is %v, %q", w.restAfter, restLabel(w.restAfter))
	}
	w.cycleRestAfter(-1)
	if w.restAfter != 8*time.Hour {
		t.Fatalf("one down from off is %v", w.restAfter)
	}

	for _, step := range restSteps {
		w.restAfter = step
		w.save()
		again, _ := savedWorkspace(path, t.TempDir())
		again.restAfter = time.Minute // not what it reads
		again.restore()
		if again.restAfter != step {
			t.Errorf("%s comes back as %v", restLabel(step), again.restAfter)
		}
	}

	write(t, path, `{"version":1,"projects":[]}`)
	again, _ := savedWorkspace(path, t.TempDir())
	again.restAfter = 0
	again.restore()
	if again.restAfter != 2*time.Hour {
		t.Errorf("a file without it gives %v", again.restAfter)
	}
}
