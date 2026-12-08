// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"slices"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// A notice names the tab of the agent, the agent, its project and what it
// wants.
func TestNewsNamesTheTabTheAgentAndWhatItWants(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter)
	term := w.projects[0].tabs[0].terms[0]
	term.command = "claude"
	tag, name, project := w.about(term)
	if tag != "#1" || name != "claude" || project != w.name(w.projects[0]) {
		t.Errorf("%q, %q, %q", tag, name, project)
	}
	for news, want := range map[state]string{
		stateDone:    "is done",
		stateFailed:  "failed",
		stateWaiting: "needs you",
	} {
		if got := wants(news); got != want {
			t.Errorf("news %d: %q", news, got)
		}
	}
}

// An agent in a tab the user named goes by that name, and the task it was given
// is told with nothing in it that a terminal would act on.
func TestNewsTellsTheNameOfTheTabAndTheTask(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyT, keyEnter)
	p := w.projects[0]
	if len(p.tabs) != 2 {
		t.Fatalf("%d tabs", len(p.tabs))
	}
	for _, tab := range p.tabs {
		tab.terms[0].command = "claude"
	}
	p.tabs[1].title = "auth\x1b[31m-fix"
	if tag, name, _ := w.about(p.tabs[1].terms[0]); tag != "#2" || name != "auth[31m-fix" {
		t.Errorf("%q, %q", tag, name)
	}
	if tag, name, _ := w.about(p.tabs[0].terms[0]); tag != "#1" || name != "claude" {
		t.Errorf("the tab with no name: %q, %q", tag, name)
	}
	if got := taskLine("❯ fix the login\nbug   in \x1b]52;c;ZXZpbA==\x07the form"); got != "fix the login bug in ]52;c;ZXZpbA==the form" {
		t.Errorf("task %q", got)
	}
}

// Agents that share a tab are told apart by their place in it, whatever runs
// in them.
func TestAgentsThatShareATabSayTheirPlace(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyS)
	tab := w.projects[0].tabs[0]
	if len(tab.terms) != 2 {
		t.Fatalf("%d terminals", len(tab.terms))
	}
	tab.terms[0].command, tab.terms[1].command, tab.title = "claude", "codex", "api"
	for i, want := range []string{"#1[1]", "#1[2]"} {
		if tag, name, _ := w.about(tab.terms[i]); tag != want || name != "api" {
			t.Errorf("terminal %d: %q, %q", i, tag, name)
		}
	}
	tab.terms[1].command = "" // a shell is not an agent: the tab has one
	if tag, _, _ := w.about(tab.terms[0]); tag != "#1" {
		t.Errorf("alone in the tab: %q", tag)
	}
}

// Coming back to the window soon after a notice goes to the agent that it was
// for, once; later, or with nothing told, it stays where it was.
func TestComingBackGoesToTheAgentOfTheNotice(t *testing.T) {
	w, opened := testWorkspace()
	withProjects(w, opened, "a", "b")
	for _, p := range w.projects {
		p.tabs[0].terms[0].command = "claude"
	}
	w.cursor = 1 // on the first project
	at := time.Unix(100, 0)
	w.noticed = notice{w.projects[1].tabs[0].terms[0], at}
	w.goToNotice(at.Add(30 * time.Second))
	if w.selected() != w.projects[1] || !w.typing {
		t.Errorf("on the second %v, typing %v", w.selected() == w.projects[1], w.typing)
	}
	w.cursor, w.typing = 1, false
	w.goToNotice(at.Add(31 * time.Second)) // it went once
	if w.selected() != w.projects[0] || w.typing {
		t.Error("it went twice")
	}
	w.noticed = notice{w.projects[1].tabs[0].terms[0], at}
	w.goToNotice(at.Add(noticeFor + time.Second)) // too late
	if w.selected() != w.projects[0] {
		t.Error("it went long after the notice")
	}
}

// The menu of a tab, as a dialog does, keeps the user where they are when they
// come back to the window: the menu stays in its place, and once it closes a
// paste goes to the terminal.
func TestComingBackLeavesAnOpenTabMenu(t *testing.T) {
	w, a := agentsWithNews(t, "a", "b")
	w.typing = true // in the first project's agent
	rightClickTab(t, w, 0)
	w.Update(tea.BlurMsg{})
	a[1].state = stateWaiting
	w.announce(stateWaiting, a[1], time.Now())
	w.Update(tea.FocusMsg{})
	if w.selected() != w.projects[0] {
		t.Fatal("it went to the agent of the notice, away from the menu")
	}
	if w.tabMenu == nil || w.tabMenuRect().W == 0 {
		t.Fatal("the menu is not in sight")
	}
	press(w, keyEsc)
	w.Update(tea.PasteMsg{Content: "hello"})
	if pane := w.projects[0].tabs[0].terms[0].pane.(*terminalFake); !slices.Equal(pane.pastes, []string{"hello"}) {
		t.Errorf("the terminal got %q", pane.pastes)
	}
}

// Each kind of news has tones of its own, and they render as whole stereo samples.
func TestTonesDifferByNews(t *testing.T) {
	seen := map[string]state{}
	for _, news := range []state{stateDone, stateFailed, stateWaiting} {
		b := pcm(tonesOf(news), toneVolume)
		if len(b) == 0 || len(b)%4 != 0 {
			t.Fatalf("%v: %d bytes is not whole samples", news, len(b))
		}
		if other, ok := seen[string(b)]; ok {
			t.Errorf("%v sounds like %v", news, other)
		}
		seen[string(b)] = news
	}
}
