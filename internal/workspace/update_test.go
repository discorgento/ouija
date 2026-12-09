// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/update"
	"github.com/discorgento/ouija/internal/version"
)

var keyU = tea.KeyPressMsg{Code: 'u', Text: "u"}

// installed is a look that found a version installed.
var installed = updateMsg{update.Status{Version: "9.0.0", Installed: true}, time.Hour}

// resize gives w a screen that high.
func resize(w *workspace, height int) { w.Update(tea.WindowSizeMsg{Width: 100, Height: height}) }

func TestWorkspaceTellsAboutANewVersion(t *testing.T) {
	w, _ := testWorkspace()
	if w.checkUpdate() != nil || strings.Contains(text(w), "↑") {
		t.Fatal("with no updater there is nothing to look for or to tell")
	}
	w.check = func() (update.Status, time.Duration) { return update.Status{Version: "9.0.0"}, time.Minute }
	msg := w.checkUpdate()()
	if msg != (updateMsg{update.Status{Version: "9.0.0"}, time.Minute}) {
		t.Fatalf("msg = %+v", msg)
	}
	if _, next := w.Update(msg); next == nil {
		t.Fatal("the next look was not scheduled")
	}
	shows(t, w, "New version", "v"+version.Version+" → v9.0.0", "run ouija update")

	w.Update(installed) // where ouija cannot restart itself
	shows(t, w, "Update ready", "quit and open ouija again")

	w.Update(updateMsg{next: time.Hour}) // a look that found nothing
	shows(t, w, "Update ready")

	// A short sidebar has room for a line only.
	resize(w, updateCardFrom-1)
	shows(t, w, "↑ 9.0.0 ready: restart")
	if _, y := find(t, w, "9.0.0 ready"); y != noteRow {
		t.Fatalf("the line is at row %d; want %d", y, noteRow)
	}

	// A hidden one leaves a mark on its button, and the rest to the status line.
	press(w, tea.KeyPressMsg{Code: 'b', Text: "b"})
	shows(t, w, "» ↑", "9.0.0 ready: restart")

}

func TestWorkspaceLooksAgainByTheClock(t *testing.T) {
	w, _ := testWorkspace()
	looks := 0
	w.check = func() (update.Status, time.Duration) { looks++; return update.Status{}, time.Hour }
	w.Update(updateMsg{next: time.Hour})

	// Not due: the wait goes on, without a look.
	if cmd := w.checkIfDue(w.checkSeq); cmd == nil || looks != 0 {
		t.Fatalf("before its time: cmd %v, %d looks", cmd != nil, looks)
	}
	// The clock passed the time, as after a sleep, however the timers stood.
	w.checkAt = time.Now().Round(0).Add(-time.Second)
	// A wait that another replaced starts nothing.
	if _, cmd := w.Update(checkDueMsg{w.checkSeq - 1}); cmd != nil {
		t.Fatal("an old wait went on")
	}
	_, cmd := w.Update(checkDueMsg{w.checkSeq})
	if cmd == nil {
		t.Fatal("the due look did not start")
	}
	if _, ok := cmd().(updateMsg); !ok || looks != 1 {
		t.Fatalf("looks = %d; want the one that was due", looks)
	}
}

func TestWorkspaceKeepsWhatIsNewThroughALookThatCannotTell(t *testing.T) {
	w, _ := testWorkspace()
	w.Update(updateMsg{update.Status{Version: "9.0.0", Installed: true, Notes: "one"}, time.Hour})
	w.Update(installed) // offline: the same version, with no notes
	if w.newer.Notes != "one" {
		t.Errorf("notes = %q; want them kept", w.newer.Notes)
	}
	w.Update(updateMsg{update.Status{Version: "9.1.0"}, time.Hour})
	if w.newer.Notes != "" {
		t.Errorf("notes = %q; the notes of another version stayed", w.newer.Notes)
	}
}

func TestWorkspaceUpdateCardLeavesRoomForTheRest(t *testing.T) {
	w, panes := testWorkspace()
	w.restartable = true
	resize(w, updateCardFrom)
	for range 4 {
		w.newProject()
	}
	for _, p := range *panes {
		p.command = "claude"
	}
	w.locate()
	w.Update(installed)
	card := w.updatePlace()
	if card.H != updateRows || card.Y+card.H != updateCardFrom-footRows {
		t.Fatalf("card at %+v; want at the foot", card)
	}
	if s := w.sidebarRows(); s.agentTop+s.agents >= card.Y {
		t.Fatalf("the agents list, to row %d, runs into the card at %d", s.agentTop+s.agents, card.Y)
	}
	shows(t, w, "AGENTS", "claude", "Update ready", "↻ Restart  ctrl+q u")
}

func TestWorkspaceRestartsOnlyIntoAnInstalledVersion(t *testing.T) {
	w, _ := testWorkspace()
	w.restartable = true
	w.Update(updateMsg{update.Status{Version: "9.0.0"}, time.Hour})
	if press(w, keyU) || w.dialog != nil || w.restarting {
		t.Fatal("restarted for a version that is not installed")
	}

	w.restartable = false
	w.Update(installed)
	if press(w, keyU) || w.dialog != nil || w.restarting {
		t.Fatal("restarted where ouija cannot")
	}
}

func TestWorkspaceRestartsAtOnceWithNothingRunning(t *testing.T) {
	w, _ := testWorkspace()
	w.restartable = true
	w.Update(installed)
	shows(t, w, "Update ready", "↻ Restart  u")
	if !press(w, keyU) || !w.restarting {
		t.Fatal("u did not quit to restart")
	}
}

func TestWorkspaceAsksBeforeRestarting(t *testing.T) {
	w, panes := testWorkspace()
	w.restartable = true
	w.newProject()
	w.Update(installed)

	// In a terminal the key is the program's.
	shows(t, w, "↻ Restart  ctrl+q u")
	if press(w, keyU) || w.dialog != nil {
		t.Fatal("u in a terminal did not reach it alone")
	}

	w.typing = false
	if press(w, keyU) {
		t.Fatal("restarted without asking")
	}
	shows(t, w, "Restart into ouija 9.0.0?", "Ends 1 terminal")
	if press(w, tea.KeyPressMsg{Code: tea.KeyEnter}) || w.restarting || (*panes)[0].closed != 0 {
		t.Fatal("Cancel is not the selected button")
	}

	// The card can be clicked too, anywhere on it.
	if clickOn(t, w, "Update ready", 0) || w.dialog == nil {
		t.Fatal("a click on the card did not ask")
	}
	if !press(w, tea.KeyPressMsg{Code: 'y', Text: "y"}) || !w.restarting || (*panes)[0].closed == 0 {
		t.Fatal("y did not end the terminals and quit to restart")
	}
}

func TestWorkspaceRestartTellsWhatIsNewAndWhoIsBusy(t *testing.T) {
	w, panes := testWorkspace()
	w.restartable = true
	w.newProject()
	(*panes)[0].command = "claude"
	w.locate()
	w.terms()[0].state = stateWorking
	w.typing = false
	w.Update(updateMsg{update.Status{Version: "9.0.0", Installed: true,
		Notes: "one\ntwo\nthree\nfour\nfive\nsix"}, time.Hour})

	press(w, keyU)
	shows(t, w, "What's new:", "• one", "• four", "and 2 more", "1 agent is busy", "Restart (y)")
	if strings.Contains(text(w), "• five") {
		t.Error("more changes are listed than there is room for")
	}
	press(w, keyEsc)

	// A short screen keeps the question and its buttons.
	resize(w, 16)
	press(w, keyU)
	shows(t, w, "Ends 1 terminal", "1 agent is busy", "Restart (y)")
	if strings.Contains(text(w), "What's new") {
		t.Error("the changes push the buttons off a short screen")
	}
}

func TestBusyWarning(t *testing.T) {
	w, panes := testWorkspace()
	w.newProject()
	w.split(w.projects[0])
	for _, p := range *panes {
		p.command = "claude"
	}
	w.locate()
	terms := w.terms()
	if got := busyWarning(terms); got != "" {
		t.Errorf("idle agents: %q", got)
	}
	terms[0].state, terms[1].state = stateWorking, stateWaiting
	if got := busyWarning(terms); !strings.Contains(got, "2 agents are busy") {
		t.Errorf("two busy: %q", got)
	}
}

func TestWorkspaceSaysWhyAnUpdateFailed(t *testing.T) {
	w, _ := testWorkspace()
	w.restartable = true
	looks := 0
	w.check = func() (update.Status, time.Duration) { looks++; return update.Status{}, time.Hour }
	why := "provenance check failed, not installed: exit status 1: \x1b[2Jno attestation was found for the archive that was downloaded"
	w.Update(updateMsg{update.Status{Version: "9.0.0", Problem: why}, time.Hour})
	shows(t, w, "Update failed", "u shows why")

	if press(w, keyU) || w.dialog == nil || w.restarting {
		t.Fatal("u did not explain")
	}
	shows(t, w, "ouija 9.0.0 was not installed", "provenance check failed", "downloaded", "Try again")
	press(w, keyEsc)

	if clickOn(t, w, "Update failed", 0) || w.dialog == nil {
		t.Fatal("a click on the card did not explain")
	}
	_, cmd := w.Update(keyEnter) // Try again is the selected button
	if cmd == nil {
		t.Fatal("nothing was tried")
	}
	if _, ok := cmd().(updateMsg); !ok || looks != 1 {
		t.Fatalf("looks = %d; want one more", looks)
	}

	// A short sidebar and a terminal say it in a line.
	resize(w, updateCardFrom-1)
	shows(t, w, "9.0.0 failed: press u")
	w.newProject()
	shows(t, w, "9.0.0 failed: ctrl+q u")

	// Once a later look installs it, the problem is gone.
	w.Update(installed)
	if w.hasProblem() {
		t.Error("the problem stayed")
	}
}
