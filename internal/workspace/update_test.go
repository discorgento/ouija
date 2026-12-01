package workspace

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/update"
)

var keyU = tea.KeyPressMsg{Code: 'u', Text: "u"}

// installed is a look that found a version installed.
var installed = updateMsg{update.Status{Version: "9.0.0", Installed: true}, time.Hour}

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
	shows(t, w, "9.0.0 out: ouija update")

	w.Update(installed) // where ouija cannot restart itself
	shows(t, w, "9.0.0 ready: restart")

	w.Update(updateMsg{next: time.Hour}) // a look that found nothing
	shows(t, w, "9.0.0 ready: restart")

	// The hidden sidebar leaves it to the status line.
	press(w, tea.KeyPressMsg{Code: 'b', Text: "b"})
	shows(t, w, "9.0.0 ready: restart")

	if _, again := w.Update(checkDueMsg{}); again == nil {
		t.Fatal("the due look did not start")
	}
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
	shows(t, w, "9.0.0 ready: press u")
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
	shows(t, w, "9.0.0 ready: ctrl+q u")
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

	// The notice can be clicked too.
	_, y := find(t, w, "9.0.0 ready")
	if y != noteRow || click(w, 6, y) || w.dialog == nil {
		t.Fatalf("a click on the notice, at row %d, did not ask", y)
	}
	if !press(w, tea.KeyPressMsg{Code: 'y', Text: "y"}) || !w.restarting || (*panes)[0].closed == 0 {
		t.Fatal("y did not end the terminals and quit to restart")
	}
}
