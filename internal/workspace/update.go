package workspace

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/update"
)

const (
	// maxChanges is how many changes of a new version the question lists.
	maxChanges = 4
	// lookAtClock is the longest wait before the clock is looked at again for a
	// check that is due. A timer stands still while the machine sleeps: one long
	// wait would come due as much later.
	lookAtClock = 5 * time.Minute
)

// updateMsg is what a look for a new release found, and when to look again.
type updateMsg struct {
	status update.Status
	next   time.Duration
}

// checkDueMsg says that it may be time to look again.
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

// noteUpdate takes what a look found and sets the time of the next one. A look
// that found nothing, offline for one, keeps what an earlier one told.
func (w *workspace) noteUpdate(msg updateMsg) tea.Cmd {
	if s := msg.status; s.Version != "" {
		// Offline, the installed version is known but not what is new in it.
		if s.Version == w.newer.Version && s.Notes == "" {
			s.Notes = w.newer.Notes
		}
		w.newer = s
	}
	w.checkAt = time.Now().Round(0).Add(msg.next) // by the wall clock
	return w.awaitCheck()
}

// awaitCheck waits for the next look to be due, or for part of the wait.
func (w *workspace) awaitCheck() tea.Cmd {
	wait := min(max(time.Until(w.checkAt), 0), lookAtClock)
	return tea.Tick(wait, func(time.Time) tea.Msg { return checkDueMsg{} })
}

// checkIfDue looks for a new release if it is time to, and else waits on.
func (w *workspace) checkIfDue() tea.Cmd {
	if time.Now().Before(w.checkAt) {
		return w.awaitCheck()
	}
	return w.checkUpdate()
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
	d := &dialog{
		title: "Restart into ouija " + w.newer.Version + "?",
		body: []string{
			fmt.Sprintf("Ends %s and what runs there.", count(n)),
			"Agents come back in their conversations;",
			"work under way and other programs do not.",
		},
		warning: busyWarning(w.terms()),
		action:  "Restart",
		act:     restart,
	}
	w.dialog = d
	// What is new goes first, where the screen has the height for it.
	if news := whatIsNew(w.newer.Notes); len(news) > 0 {
		short := d.body
		d.body = append(news, short...)
		if box, _, _ := w.dialogLayout(); box.H > w.height {
			d.body = short
		}
	}
	return nil
}

// whatIsNew is the lines that tell the changes of notes, a change a line.
func whatIsNew(notes string) []string {
	if notes == "" {
		return nil
	}
	changes := strings.Split(notes, "\n")
	lines := []string{"What's new:"}
	for _, c := range changes[:min(len(changes), maxChanges)] {
		lines = append(lines, "• "+termsafe.Clean(c))
	}
	if more := len(changes) - maxChanges; more > 0 {
		lines = append(lines, fmt.Sprintf("  and %d more", more))
	}
	return append(lines, "")
}

// busyWarning says how many agents of terms a restart would cut off, or "".
func busyWarning(terms []*terminal) string {
	busy := 0
	for _, t := range terms {
		if isAgent(t) && (t.shown() == stateWorking || t.shown() == stateWaiting) {
			busy++
		}
	}
	switch busy {
	case 0:
		return ""
	case 1:
		return "! 1 agent is busy: restarting stops it."
	}
	return fmt.Sprintf("! %d agents are busy: restarting stops them.", busy)
}
