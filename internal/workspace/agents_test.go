// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func TestWelcomeOffersTheAgentsFound(t *testing.T) {
	w, opened := testWorkspace()
	shows(t, w, "It opens a terminal")
	hides := func(s string) {
		t.Helper()
		if got := text(w); contains(s)(got) {
			t.Errorf("the screen shows %q:\n%s", s, got)
		}
	}
	hides("starts in")

	w.installed = []string{"claude", "codex", "opencode", "gemini", "aider"}
	shows(t, w, "claude", "codex", "opencode", "gemini", "starts in")
	hides("aider") // no more than maxAgentButtons
	hides("It opens a terminal")

	// Clicking one has the planchette spell it, then opens a project and
	// starts the agent in it, as typed.
	_, _, buttons := w.welcome()
	if len(buttons) != maxAgentButtons {
		t.Fatalf("%d buttons", len(buttons))
	}
	b := buttons[1]
	click(w, b.place.X+2, b.place.Y)
	if w.spelling == nil || w.spelling.word != strings.ToUpper(b.name) || len(w.projects) != 0 {
		t.Fatalf("the click spells %+v, with %d projects", w.spelling, len(w.projects))
	}
	spellOut(w)
	if len(w.projects) != 1 || len(*opened) != 1 || !w.typing {
		t.Fatalf("%d projects, %d terminals, typing %v", len(w.projects), len(*opened), w.typing)
	}
	term := (*opened)[0]
	if term.startDir != startDir || !slices.Equal(term.pastes, []string{"codex"}) || term.keys[len(term.keys)-1] != "enter" {
		t.Errorf("dir %q, pasted %q, keys %q", term.startDir, term.pastes, term.keys)
	}
	if w.focused().entered != "codex" {
		t.Errorf("entered %q", w.focused().entered)
	}
}

func TestWelcomeFitsAgentsInANarrowWindow(t *testing.T) {
	w, _ := testWorkspace()
	w.installed = []string{"claude", "codex", "opencode", "gemini"}
	w.Update(tea.WindowSizeMsg{Width: 60, Height: 31})
	_, _, buttons := w.welcome()
	if len(buttons) == 0 || len(buttons) == len(w.installed) {
		t.Errorf("%d of %d fit", len(buttons), len(w.installed))
	}
	for _, b := range buttons {
		if b.place.X+b.place.W > w.width {
			t.Errorf("%s runs off the screen: %+v", b.name, b.place)
		}
	}
}

func TestWelcomeLooksAgainForAnAgentInstalledLater(t *testing.T) {
	w, _ := testWorkspace()
	found := []string{"claude"}
	w.find = func() []string { return found }
	w.foundAt = time.Now()
	_, _, buttons := w.welcome()
	if len(buttons) != 0 {
		t.Fatalf("%d buttons before it looked", len(buttons))
	}
	w.foundAt = time.Now().Add(-lookEvery) // it is time
	if _, _, buttons = w.welcome(); len(buttons) != 1 {
		t.Fatalf("%d buttons after it looked", len(buttons))
	}
	// A new one waits for the next look, and the PATH is not read for each frame.
	found = []string{"claude", "codex"}
	if _, _, buttons = w.welcome(); len(buttons) != 1 {
		t.Errorf("%d buttons, it looked too soon", len(buttons))
	}
}

func TestWelcomePutsTheAgentsInUseFirst(t *testing.T) {
	w, opened := testWorkspace()
	w.installed = []string{"claude", "opencode", "codex"}
	names := func() (all []string) {
		_, _, buttons := w.welcome()
		for _, b := range buttons {
			all = append(all, b.name)
		}
		return all
	}
	if got := names(); !slices.Equal(got, []string{"claude", "opencode", "codex"}) {
		t.Fatalf("with none in use: %q", got)
	}
	withTabs(w, opened, "codex", "codex", "opencode")
	if got := names(); !slices.Equal(got, []string{"codex", "opencode", "claude"}) {
		t.Errorf("in use: %q", got)
	}
}

func TestUserAgentsAreListedAndStartedByName(t *testing.T) {
	withUserAgents(t, "my-agent", "claude", "bad name", "rm -rf", "$(x)", "-flag", "", "a.b_c", strings.Repeat("x", 40))
	for _, name := range []string{"my-agent", "a.b_c"} {
		if !isAgentName(name) || (savedAgent{Name: name}).command() != name {
			t.Errorf("%q is not an agent that starts by its name", name)
		}
	}
	for _, name := range []string{"bad name", "rm -rf", "$(x)", "-flag", "", strings.Repeat("x", 40)} {
		if isAgentName(name) {
			t.Errorf("%q was taken for an agent", name)
		}
	}
	if n := len(slices.DeleteFunc(allAgents(), func(s string) bool { return s != "claude" })); n != 1 {
		t.Errorf("claude is listed %d times", n)
	}
	if got := (savedAgent{Name: "claude", Alias: "my-agent"}).command(); got == "my-agent" {
		t.Errorf("a known agent starts again as %q", got)
	}
}

// withUserAgents adds the user's agents for one test.
func withUserAgents(t *testing.T, names ...string) {
	t.Helper()
	old := userAgents
	t.Cleanup(func() { userAgents = old })
	userAgents = nil
	addAgents(names)
}
