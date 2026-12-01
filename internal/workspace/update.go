package workspace

import (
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

// updateNote is what to tell about a newer version, or "".
func (w *workspace) updateNote() string {
	switch {
	case w.newer.Version == "":
		return ""
	case w.newer.Installed:
		return w.newer.Version + " ready: restart"
	}
	return w.newer.Version + " out: ouija update"
}
