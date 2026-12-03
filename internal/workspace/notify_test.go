package workspace

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestEachSystemHasItsSounds(t *testing.T) {
	for system, player := range map[string]string{"linux": "pw-play", "darwin": "afplay", "windows": "powershell"} {
		done, needed := soundCommands(system, stateDone), soundCommands(system, stateWaiting)
		if done[0][0] != player || needed[0][0] != player {
			t.Errorf("%s: %q, %q", system, done, needed)
		}
		if slices.Equal(done[0], needed[0]) {
			t.Errorf("%s: the same sound for both", system)
		}
		if got := strings.Join(soundCommands(system, stateFailed)[0], " "); got != strings.Join(needed[0], " ") {
			t.Errorf("%s: a failure plays %q", system, got)
		}
	}
}

// A notice names the project, the agent and what it wants.
func TestPartsNameTheAgentAndWhatItWants(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter)
	term := w.projects[0].tabs[0].terms[0]
	term.command = "claude"
	for news, want := range map[state]string{
		stateDone:    "claude is done",
		stateFailed:  "claude failed",
		stateWaiting: "claude needs you",
	} {
		project, headline, task := w.parts(term, news)
		if project != w.name(w.projects[0]) || headline != want || task != "" {
			t.Errorf("news %d: %q, %q, %q", news, project, headline, task)
		}
	}
}

// With others of its name, the notice says which tab, and it carries the task
// that the agent was given, with nothing in it that a terminal would act on.
func TestPartsTellTheTabAndTheTask(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyT, keyEnter)
	p := w.projects[0]
	if len(p.tabs) != 2 {
		t.Fatalf("%d tabs", len(p.tabs))
	}
	for _, tab := range p.tabs {
		tab.terms[0].command = "claude"
	}
	second := p.tabs[1].terms[0]
	second.task = "fix the login\nbug   in \x1b]52;c;ZXZpbA==\x07the form"
	_, headline, task := w.parts(second, stateWaiting)
	if headline != "claude #2 needs you" || task != "fix the login bug in ]52;c;ZXZpbA==the form" {
		t.Errorf("%q, %q", headline, task)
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
