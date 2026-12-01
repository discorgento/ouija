package workspace

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/update"
)

// updateMsg is what a look for a new release found.
type updateMsg struct{ status update.Status }

// checkDueMsg says that it is time to look again.
type checkDueMsg struct{}

// checkUpdate looks for a new release, off the screen's way.
func (w *workspace) checkUpdate() tea.Cmd {
	check := w.check
	if check == nil {
		return nil
	}
	return func() tea.Msg { return updateMsg{check()} }
}

// noteUpdate takes what a look found and schedules the next one. A look that
// found nothing, offline for one, keeps what an earlier one told.
func (w *workspace) noteUpdate(s update.Status) tea.Cmd {
	if s.Version != "" {
		w.newer = s
	}
	return tea.Tick(update.Every, func(time.Time) tea.Msg { return checkDueMsg{} })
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
