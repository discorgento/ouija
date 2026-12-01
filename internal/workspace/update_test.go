package workspace

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/update"
)

func TestWorkspaceTellsAboutANewVersion(t *testing.T) {
	w, _ := testWorkspace()
	if w.checkUpdate() != nil || strings.Contains(text(w), "↑") {
		t.Fatal("with no updater there is nothing to look for or to tell")
	}
	w.check = func() update.Status { return update.Status{Version: "9.0.0"} }
	msg := w.checkUpdate()()
	if _, next := w.Update(msg); next == nil {
		t.Fatal("the next look was not scheduled")
	}
	shows(t, w, "9.0.0 out: ouija update")

	w.Update(updateMsg{update.Status{Version: "9.0.0", Installed: true}})
	shows(t, w, "9.0.0 ready: restart")

	w.Update(updateMsg{}) // a look that found nothing
	shows(t, w, "9.0.0 ready: restart")

	// The hidden sidebar leaves it to the status line.
	press(w, tea.KeyPressMsg{Code: 'b', Text: "b"})
	shows(t, w, "9.0.0 ready: restart")

	if _, again := w.Update(checkDueMsg{}); again == nil {
		t.Fatal("the due look did not start")
	}
}
