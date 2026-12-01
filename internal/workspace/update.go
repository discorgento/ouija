package workspace

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/update"
)

// updateMsg is what a look for a new release found, and when to look again.
type updateMsg struct {
	status update.Status
	next   time.Duration
}

// checkDueMsg says that it is time to look again.
type checkDueMsg struct{}

// checkUpdate looks for a new release, off the screen's way.
func (w *workspace) checkUpdate() tea.Cmd {
	check := w.check
	if check == nil {
		return nil
	}
	return func() tea.Msg {
		status, next := check()
		return updateMsg{status, next}
	}
}

// noteUpdate takes what a look found and schedules the next one. A look that
// found nothing, offline for one, keeps what an earlier one told.
func (w *workspace) noteUpdate(msg updateMsg) tea.Cmd {
	if msg.status.Version != "" {
		w.newer = msg.status
	}
	return tea.Tick(msg.next, func(time.Time) tea.Msg { return checkDueMsg{} })
}

// canApply reports whether starting ouija again, from here, would bring a new
// version in.
func (w *workspace) canApply() bool { return w.restartable && w.newer.Installed }

// updateNote is what to tell about a newer version, or "".
func (w *workspace) updateNote() string {
	var what string
	switch {
	case w.newer.Version == "":
		return ""
	case !w.newer.Installed:
		what = " out: ouija update"
	case !w.restartable:
		what = " ready: restart"
	case w.typing:
		what = " ready: ctrl+q u"
	default:
		what = " ready: press u"
	}
	return w.newer.Version + what
}

// askRestart quits to start ouija again in its new version, asking first while
// any terminal runs.
func (w *workspace) askRestart() tea.Cmd {
	if !w.canApply() {
		return nil
	}
	restart := func() tea.Cmd {
		w.restarting = true
		w.close()
		return tea.Quit
	}
	n := running(w.terms())
	if n == 0 {
		return restart()
	}
	w.dialog = &dialog{
		title: "Restart into ouija " + w.newer.Version + "?",
		body: []string{
			fmt.Sprintf("Ends %s and what runs there.", count(n)),
			"Agents come back in their conversations;",
			"work under way and other programs do not.",
		},
		action: "Restart",
		act:    restart,
	}
	return nil
}
