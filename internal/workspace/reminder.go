// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/termsafe"
)

// A tab can carry a reminder: the user asks, from its menu, to be told after a
// while to come back to it. It is always a wait ("in 30 minutes"), never a time of
// day. It is saved with the tab, so it outlives ouija, and goes on while the tab
// rests in Limbo.

// reminder is when to tell the user about a tab, and what they wrote for it.
type reminder struct {
	due  time.Time // by the wall clock: a timer stands still while the machine sleeps
	text string    // one line, as a tab name is; may be empty
}

// maxRemind is the longest wait a reminder takes.
const maxRemind = 30 * 24 * time.Hour

// parseWait reads how long the user wants to wait: a bare number is minutes,
// anything else is a duration as Go writes them, "45m" or "1h30m". It is not ok for
// no time, a wait that is not a positive one, or one past maxRemind.
func parseWait(s string) (time.Duration, bool) {
	s = strings.TrimSpace(s)
	var d time.Duration
	if n, err := strconv.Atoi(s); err == nil {
		if n < 0 || n > int(maxRemind/time.Minute) {
			return 0, false
		}
		d = time.Duration(n) * time.Minute
	} else if d, err = time.ParseDuration(s); err != nil {
		return 0, false
	}
	return d, d > 0 && d <= maxRemind
}

// leftText says how long is left, rounded up to the minute and as short as it
// can be: "now", "12m", "1h" or "1h5m".
func leftText(d time.Duration) string {
	if d <= 0 {
		return "now"
	}
	m := int((d + time.Minute - 1) / time.Minute)
	switch {
	case m < 60:
		return fmt.Sprintf("%dm", m)
	case m%60 == 0:
		return fmt.Sprintf("%dh", m/60)
	}
	return fmt.Sprintf("%dh%dm", m/60, m%60)
}

// remindMsg says that it may be time for a reminder. Each wait starts one, and seq
// tells the one in force.
type remindMsg struct{ seq int }

// pendingDue is the time of the earliest reminder, on the bar or at rest, and
// whether there is one.
func (w *workspace) pendingDue() (earliest time.Time, ok bool) {
	see := func(d time.Time) {
		if !ok || d.Before(earliest) {
			earliest, ok = d, true
		}
	}
	for _, p := range w.projects {
		for _, t := range p.tabs {
			if t.remind != nil {
				see(t.remind.due)
			}
		}
	}
	for _, r := range w.limbo {
		if r.tab.Remind != nil {
			see(r.tab.Remind.Due)
		}
	}
	return earliest, ok
}

// awaitReminder waits for the next reminder to be due, or for part of the wait: a
// timer stands still while the machine sleeps, so it looks at the clock again
// after lookAtClock at the most. It starts a wait of its own and the one before
// ends. With no reminder it waits still, so that a tab that comes back with one,
// from the closed ones, is seen.
func (w *workspace) awaitReminder() tea.Cmd {
	w.remindSeq++
	seq, wait := w.remindSeq, lookAtClock
	if due, ok := w.pendingDue(); ok {
		wait = min(max(time.Until(due), 0), lookAtClock)
	}
	return tea.Tick(wait, func(time.Time) tea.Msg { return remindMsg{seq} })
}

// fireReminders tells the user about each reminder whose time has come, as news
// is told, with a note in the inbox and the balloon, and the bell and a tone
// unless muted. It never moves the user.
func (w *workspace) fireReminders(now time.Time) tea.Cmd {
	var cmds []tea.Cmd
	tell := func(n *note) {
		cmds = append(cmds, w.post(n))
		if !w.muted {
			cmds = append(cmds, notify(stateWaiting, w.volume))
		}
	}
	for _, p := range w.projects {
		for _, t := range p.tabs {
			if r := t.remind; r != nil && !r.due.After(now) {
				t.remind = nil
				tell(&note{remind: t, place: p, memo: r.text, at: now})
			}
		}
	}
	for i := range w.limbo {
		if r := w.limbo[i].tab.Remind; r != nil && !r.Due.After(now) {
			w.limbo[i].tab.Remind = nil
			tell(&note{rested: w.limbo[i].since, place: w.limbo[i].project, memo: cleanTitle(r.Note), at: now})
		}
	}
	return tea.Batch(cmds...)
}

// restingBy is the place in Limbo of the tab that rested at since, or -1.
func (w *workspace) restingBy(since time.Time) int {
	return slices.IndexFunc(w.limbo, func(r resting) bool { return r.since.Equal(since) })
}

// remindAbout is the tab a reminder is about and its project, as the tab bar and
// the sidebar name them, read each time as the inbox reads the rest.
func (w *workspace) remindAbout(n *note) (name, project string) {
	if n.remind != nil {
		return w.aboutTab(n.place, n.remind)
	}
	if i := w.restingBy(n.rested); i >= 0 {
		r := w.limbo[i]
		return restName(r), termsafe.Clean(w.restingName(r.project))
	}
	return "", ""
}
