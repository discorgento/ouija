// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/plugins/liber"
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

// A card reaches the tab in sight through the host, and none on the welcome.
func TestHostGivesTheTabInSight(t *testing.T) {
	w, _ := testWorkspace()
	if h := (host{w}).Tab(); h != nil {
		t.Fatalf("tab on the welcome screen: %v", h)
	}
	press(w, keyEnter)
	p := w.selected()
	first := (host{w}).Tab()
	if first == nil || first.Name() != w.tabName(p.current()) {
		t.Fatalf("tab %v, want one named %q", first, w.tabName(p.current()))
	}
	first.SetNote("x\x1b")
	if p.current().note != "x" {
		t.Errorf("note = %q, want it cleaned", p.current().note)
	}
	if (host{w}).Tab() != first {
		t.Error("the same tab is not the same")
	}
	press(w, keyCtrlQ, keyT)
	if (host{w}).Tab() == first {
		t.Error("another tab is the same")
	}
}

// withLiber is the test workspace with liber among its plugins, and the plugin.
func withLiber() (*workspace, plugins.Plugin) {
	w, _ := testWorkspace()
	l := liber.New()
	w.plugins = append(w.plugins, l)
	return w, l
}

func TestTabWithANoteShowsTheMark(t *testing.T) {
	w, l := withLiber()
	press(w, keyEnter, keyCtrlQ, keyT)
	p := w.selected()
	p.tabs[1].note = "mine"
	labels := func() (with, without string) {
		for _, label := range w.tabLabels(p) {
			switch label.tab {
			case 0:
				without = label.text
			case 1:
				with = label.text
			}
		}
		return with, without
	}
	with, without := labels()
	if !strings.Contains(with, "✎") || strings.Contains(without, "✎") {
		t.Errorf("with a note %q, without %q", with, without)
	}
	w.setOn(l, false)
	if with, _ = labels(); strings.Contains(with, "✎") {
		t.Errorf("liber off, the mark stays: %q", with)
	}
	if savedTabOf(p.tabs[1]).Note != "mine" {
		t.Error("turning liber off lost the note")
	}
}

func TestLimboShowsTheFirstLineOfTheNote(t *testing.T) {
	w, l := withLiber()
	r := resting{tab: savedTab{Name: "auth-fix", Note: "\n  revisar PR #42\nmore"}}
	plain := lipgloss.NewStyle()
	line := ansi.Strip(w.restLine(r, plain, 80))
	if !strings.Contains(line, "revisar PR #42") || strings.Contains(line, "more") {
		t.Errorf("line %q", line)
	}
	if short := ansi.Strip(w.restLine(r, plain, 20)); !strings.Contains(short, "auth-fix") {
		t.Errorf("the note took the name's room: %q", short)
	}
	w.setOn(l, false)
	if line := ansi.Strip(w.restLine(r, plain, 80)); strings.Contains(line, "revisar") {
		t.Errorf("liber off, the note shows: %q", line)
	}
}
