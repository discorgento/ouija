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
	"github.com/charmbracelet/x/ansi"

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
// anything else is a duration as Go writes them, "45m" or "1h30m", or "1h30" with
// the last m left out. It is not ok for no time, a wait that is not a positive
// one, or one past maxRemind.
func parseWait(s string) (time.Duration, bool) {
	s = strings.TrimSpace(s)
	var d time.Duration
	if n, err := strconv.Atoi(s); err == nil {
		if n < 0 || n > int(maxRemind/time.Minute) {
			return 0, false
		}
		d = time.Duration(n) * time.Minute
	} else {
		if _, after, ok := strings.Cut(s, "h"); ok && after != "" && strings.Trim(after, "0123456789") == "" {
			s += "m"
		}
		if d, err = time.ParseDuration(s); err != nil {
			return 0, false
		}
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

// tabClosedNote is said when the tab of a reminder closed before it was set.
const tabClosedNote = "The tab closed, no reminder set."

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
			if t.unread != nil && !w.inboxHas(t) {
				see(time.Time{}) // to be told again at once
			}
		}
	}
	for _, r := range w.limbo {
		if r.tab.Remind != nil {
			see(r.tab.Remind.Due)
		}
		if r.tab.Unread != nil && !w.inboxHasRested(r.since) {
			see(time.Time{})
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
				t.remind, t.unread = nil, r
				tell(&note{remind: t, place: p, memo: r.text, at: now})
			} else if r := t.unread; r != nil && !w.inboxHas(t) {
				tell(&note{remind: t, place: p, memo: r.text, at: now})
			}
		}
	}
	for i := range w.limbo {
		rest := &w.limbo[i]
		r := rest.tab.Remind
		switch {
		case r != nil && !r.Due.After(now):
			rest.tab.Remind, rest.tab.Unread = nil, r
		case rest.tab.Unread != nil && !w.inboxHasRested(rest.since):
			r = rest.tab.Unread
		default:
			continue
		}
		tell(&note{atRest: true, rested: rest.since, place: rest.project, memo: cleanTitle(r.Note), at: now})
	}
	return tea.Batch(cmds...)
}

// inboxHas reports whether the inbox holds a reminder about t.
func (w *workspace) inboxHas(t *tab) bool {
	return slices.ContainsFunc(w.inbox, func(n *note) bool { return n.remind == t })
}

// inboxHasRested is inboxHas for the tab at rest since since.
func (w *workspace) inboxHasRested(since time.Time) bool {
	return slices.ContainsFunc(w.inbox, func(n *note) bool { return n.atRest && n.rested.Equal(since) })
}

// readReminder forgets the reminder of n, which the user has seen or let go of.
func (w *workspace) readReminder(n *note) {
	if n.remind != nil {
		n.remind.unread = nil
	} else if n.atRest {
		if i := w.restingBy(n.rested); i >= 0 {
			w.limbo[i].tab.Unread = nil
		}
	}
}

// hasTab reports whether t is on the bar.
func (w *workspace) hasTab(t *tab) bool {
	return slices.ContainsFunc(w.projects, func(p *project) bool { return slices.Contains(p.tabs, t) })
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

// remindPresets are the waits the box of a reminder suggests while nothing is typed.
var remindPresets = []struct {
	name string
	wait time.Duration
}{
	{"15 minutes", 15 * time.Minute}, {"30 minutes", 30 * time.Minute}, {"1 hour", time.Hour},
	{"2 hours", 2 * time.Hour}, {"4 hours", 4 * time.Hour},
}

// askRemind opens the box that asks how long until the reminder of t: a field for
// the wait, with the presets under it while it is empty, and what was typed once
// it is not. It goes on to ask for a note.
func (w *workspace) askRemind(t *tab) tea.Cmd {
	option := func(name string, wait time.Duration) choice {
		return choice{name: name, plain: true, run: func() tea.Cmd { return w.askRemindNote(t, wait) }}
	}
	var presets []choice
	for _, pre := range remindPresets {
		presets = append(presets, option(pre.name, pre.wait))
	}
	cmd := w.choose("Remind me in", "Next", "Not a time, try 45m or 1h30.", presets)
	d := w.dialog
	d.tab = t
	d.input.Prompt, d.input.Placeholder = w.icons.remind+" ", "45m, 1h30…"
	w.fitField()
	// What is typed is what counts, and it is all the list shows.
	d.onEdit = func() {
		d.pick.shown, d.pick.at, d.pick.first = d.pick.shown[:0], 0, 0
		typed := strings.TrimSpace(d.input.Value())
		if typed == "" {
			d.pick.shown = append(d.pick.shown, presets...)
		} else if wait, ok := parseWait(typed); ok {
			d.pick.shown = append(d.pick.shown, option("In "+leftText(wait), wait))
		}
	}
	chosen := d.act
	d.act = func() tea.Cmd {
		if len(d.pick.shown) == 0 {
			w.dialog = d // not a time: the box stays for it to be mended
			return nil
		}
		return chosen()
	}
	return cmd
}

// askRemindNote opens the box that takes what to say when the time comes. Enter on
// an empty field says nothing; Esc sets no reminder at all.
func (w *workspace) askRemindNote(t *tab, d time.Duration) tea.Cmd {
	input := newField("")
	w.dialog = &dialog{
		tab:      t,
		title:    "Note (optional)",
		input:    &input,
		body:     []string{"Enter to skip."},
		action:   "Remind",
		onAction: true,
		act:      func() tea.Cmd { return w.setReminder(t, d, input.Value()) },
	}
	w.fitField()
	return input.Focus()
}

// setReminder asks to be told about t in d, with text, and starts the wait for it.
func (w *workspace) setReminder(t *tab, d time.Duration, text string) tea.Cmd {
	// Its program may have ended while the boxes were open.
	if !w.hasTab(t) {
		w.note = tabClosedNote
		return nil
	}
	t.remind, t.unread = &reminder{due: time.Now().Round(0).Add(d), text: cleanTitle(text)}, nil
	w.note = "Reminder set for " + leftText(d) + "."
	return w.awaitReminder()
}

// cancelReminder takes back the reminder of t.
func (w *workspace) cancelReminder(t *tab) {
	t.remind = nil
	w.note = "Reminder cancelled."
}

// remindLine is what the menu says of the reminder of its tab: the time left, and
// the note after it; "" with none.
func (w *workspace) remindLine() string {
	p, i, ok := w.menuTab()
	if !ok || w.tabMenu.items != nil || p.tabs[i].remind == nil {
		return ""
	}
	r := p.tabs[i].remind
	line := leftText(time.Until(r.due))
	if r.text != "" {
		line += " · " + r.text
	}
	return line
}

// remindRows is remindLine broken to fit room columns: one row, or two when the
// note is long.
func (w *workspace) remindRows(room int) []string {
	rows := strings.Split(ansi.Wrap(w.remindLine(), max(room, 1), ""), "\n")
	if len(rows) > 2 {
		rows = []string{rows[0], strings.Join(rows[1:], " ")}
	}
	return rows
}
