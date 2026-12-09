// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

// A tab's liber page is saved with it, and comes back with it.
func TestNoteGoesThroughTheSavedTab(t *testing.T) {
	tab := &tab{terms: []*terminal{{dir: startDir, pane: asleepPane{}}}, note: "revisar PR #42\ntoken"}
	back, _ := restoredTab(savedTabOf(tab))
	if back == nil || back.note != tab.note {
		t.Fatalf("note back = %+v, want %q", back, tab.note)
	}
	tab.note = ""
	data, err := json.Marshal(savedTabOf(tab))
	if err != nil || strings.Contains(string(data), `"note"`) {
		t.Errorf("a tab with no note saves %s (%v)", data, err)
	}
}

// A note is text to show: what a terminal would act on is dropped, and it has
// a size.
func TestNoteIsCleaned(t *testing.T) {
	got := cleanNote("a\x1b]52;c;eA==\x07b\n\tc")
	if strings.ContainsAny(got, "\x1b\x07") || !strings.Contains(got, "\n\tc") {
		t.Errorf("cleaned = %q", got)
	}
	long := cleanNote(strings.Repeat("é", maxNote))
	if len(long) > maxNote || !utf8.ValidString(long) {
		t.Errorf("long note: %d bytes, valid %v", len(long), utf8.ValidString(long))
	}
	back, _ := restoredTab(savedTab{Folders: []string{startDir}, Note: "x\x1b[2J"})
	if back == nil || strings.Contains(back.note, "\x1b") {
		t.Errorf("restored note = %+v", back)
	}
}

func TestNoteRestsInLimboAndComesBack(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	p.tabs[1].note = "why it rests"
	w.rest(p, 1)
	w.invoke(0)
	if len(p.tabs) != 2 || p.tabs[1].note != "why it rests" {
		t.Fatalf("%d tabs, note %q", len(p.tabs), p.tabs[len(p.tabs)-1].note)
	}
}

func TestNoteComesBackWithAClosedTab(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	p.tabs[1].note = "half done"
	w.closeTab(p, 1)
	w.reopenClosed()
	if len(p.tabs) != 2 || p.tabs[1].note != "half done" {
		t.Fatalf("%d tabs, note %q", len(p.tabs), p.tabs[len(p.tabs)-1].note)
	}
}
