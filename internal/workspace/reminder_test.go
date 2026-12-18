// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestParseWait(t *testing.T) {
	for _, tt := range []struct {
		in   string
		want time.Duration
	}{
		{"45m", 45 * time.Minute},
		{"1h30m", 90 * time.Minute},
		{"90", 90 * time.Minute},
		{" 2h ", 2 * time.Hour},
		{"1", time.Minute},
	} {
		if got, ok := parseWait(tt.in); !ok || got != tt.want {
			t.Errorf("parseWait(%q) = %v, %v; want %v", tt.in, got, ok, tt.want)
		}
	}
	for _, in := range []string{"", "0", "-5m", "abc", "1h30", "14:30", "99999h"} {
		if got, ok := parseWait(in); ok {
			t.Errorf("parseWait(%q) = %v, true; want it refused", in, got)
		}
	}
}

func TestLeftText(t *testing.T) {
	for _, tt := range []struct {
		d    time.Duration
		want string
	}{
		{0, "now"},
		{-time.Minute, "now"},
		{time.Second, "1m"},
		{12 * time.Minute, "12m"},
		{90 * time.Second, "2m"},
		{time.Hour, "1h"},
		{65 * time.Minute, "1h5m"},
	} {
		if got := leftText(tt.d); got != tt.want {
			t.Errorf("leftText(%v) = %q; want %q", tt.d, got, tt.want)
		}
	}
}

func TestReminderIsSaved(t *testing.T) {
	due := time.Now().Add(time.Hour).Round(0)
	tb := &tab{terms: []*terminal{{dir: startDir, pane: asleepPane{}}}, remind: &reminder{due: due, text: "check the deploy"}}
	back, _ := restoredTab(savedTabOf(tb))
	if back == nil || back.remind == nil {
		t.Fatal("the reminder did not come back")
	}
	if !back.remind.due.Equal(due) || back.remind.text != "check the deploy" {
		t.Errorf("came back as %v %q", back.remind.due, back.remind.text)
	}
	tb.remind = nil
	data, err := json.Marshal(savedTabOf(tb))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "remind") {
		t.Errorf("a tab with no reminder saves %s", data)
	}
}

func TestSavedReminderThatIsNotOneIsDropped(t *testing.T) {
	st := savedTab{Folders: []string{startDir}, Remind: &savedRemind{}}
	if back, _ := restoredTab(st); back == nil || back.remind != nil {
		t.Errorf("a reminder with no time came back as %v", back)
	}
	st.Remind = &savedRemind{Due: time.Now().Add(time.Hour), Note: "\x1b[31mhi\nthere"}
	back, _ := restoredTab(st)
	if back == nil || back.remind == nil {
		t.Fatal("the reminder did not come back")
	}
	if want := cleanTitle(st.Remind.Note); back.remind.text != want || strings.ContainsAny(back.remind.text, "\x1b\n") {
		t.Errorf("the note came back as %q, want %q", back.remind.text, want)
	}
}

// reminderTabs opens the project api with two tabs, auth and docs, and no sound
// but the bell: a tone would play on the machine that runs the test.
func reminderTabs(t *testing.T) (*workspace, *project) {
	t.Helper()
	w, opened := testWorkspace()
	p := withTabs(w, opened, "a", "b")
	p.title = "api"
	p.tabs[0].title, p.tabs[1].title = "auth", "docs"
	w.volume = 0
	return w, p
}

// due is a reminder whose time came a second ago.
func due(text string) *reminder {
	return &reminder{due: time.Now().Add(-time.Second), text: text}
}

func TestDueReminderPostsANote(t *testing.T) {
	w, p := reminderTabs(t)
	tb := p.tabs[0]
	tb.remind = due("check the deploy")
	cursor, active := w.cursor, p.active
	if cmd := w.fireReminders(time.Now()); cmd == nil {
		t.Error("nothing rings or starts the clock of the balloon")
	}
	if tb.remind != nil {
		t.Error("the reminder is still pending after it fired")
	}
	if len(w.inbox) != 1 || w.inbox[0].remind != tb || w.inbox[0].place != p {
		t.Fatalf("inbox %v", w.inbox)
	}
	reveal(w)
	got := balloon(w)
	for _, want := range []string{w.icons.remind, "auth", "api", "check the deploy"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is not in the balloon:\n%s", want, got)
		}
	}
	if !strings.Contains(text(w), "✉  1") {
		t.Error("the bell does not count it")
	}
	if w.cursor != cursor || p.active != active {
		t.Error("firing moved the user")
	}
}

func TestReminderWithoutANoteSaysReminder(t *testing.T) {
	w, p := reminderTabs(t)
	p.tabs[0].remind = due("")
	w.fireReminders(time.Now())
	reveal(w)
	if got := balloon(w); !strings.Contains(got, "Reminder") {
		t.Errorf("the balloon does not say reminder:\n%s", got)
	}
}

func TestReminderNotDueYetStaysPending(t *testing.T) {
	w, p := reminderTabs(t)
	p.tabs[0].remind = &reminder{due: time.Now().Add(time.Minute)}
	w.fireReminders(time.Now())
	if p.tabs[0].remind == nil || len(w.inbox) != 0 {
		t.Errorf("remind %v, %d notes", p.tabs[0].remind, len(w.inbox))
	}
}

func TestSeveralDueRemindersEachPostANote(t *testing.T) {
	w, p := reminderTabs(t)
	p.tabs[0].remind, p.tabs[1].remind = due("one"), due("two")
	w.fireReminders(time.Now())
	if len(w.inbox) != 2 || w.inbox[0].remind == w.inbox[1].remind {
		t.Errorf("%d notes", len(w.inbox))
	}
}

func TestMutedReminderPostsTheNoteWithoutTheBell(t *testing.T) {
	w, p := reminderTabs(t)
	w.muted = true
	p.tabs[0].remind = due("x")
	for _, msg := range messages(w.fireReminders(time.Now())) {
		if _, ok := msg.(noteMsg); !ok {
			t.Errorf("muted, it sends %T", msg)
		}
	}
	if len(w.inbox) != 1 {
		t.Errorf("%d notes", len(w.inbox))
	}
	w.muted = false
	p.tabs[1].remind = due("y")
	var other bool
	for _, msg := range messages(w.fireReminders(time.Now())) {
		if _, ok := msg.(noteMsg); !ok {
			other = true
		}
	}
	if !other {
		t.Error("with the sound on, it does not ring the bell")
	}
}

func TestReminderClock(t *testing.T) {
	w, p := reminderTabs(t)
	if w.awaitReminder() == nil {
		t.Error("with no reminder the clock stops, and a tab that comes back with one is missed")
	}
	p.tabs[0].remind = due("x")
	cmd := w.awaitReminder()
	if got := messages(cmd); len(got) != 1 || got[0] != (remindMsg{w.remindSeq}) {
		t.Fatalf("a reminder past due waits %v", got)
	}
	old := w.remindSeq
	w.awaitReminder()
	if w.remindSeq != old+1 {
		t.Errorf("seq %d after %d", w.remindSeq, old)
	}
	w.Update(remindMsg{seq: old})
	if p.tabs[0].remind == nil || len(w.inbox) != 0 {
		t.Error("a wait that another replaced fired the reminder")
	}
	_, cmd = w.Update(remindMsg{seq: w.remindSeq})
	if p.tabs[0].remind != nil || len(w.inbox) != 1 {
		t.Errorf("remind %v, %d notes", p.tabs[0].remind, len(w.inbox))
	}
	if cmd == nil {
		t.Error("the clock does not go on")
	}
}

func TestOpeningAReminderGoesToItsTab(t *testing.T) {
	w, p := reminderTabs(t)
	p.active = 1
	p.tabs[0].remind = due("x")
	w.fireReminders(time.Now())
	w.openNote(w.inbox[0])
	if p.active != 0 || len(w.inbox) != 0 {
		t.Errorf("active %d, %d notes", p.active, len(w.inbox))
	}
}

func TestReminderOfAGoneTabLeavesTheInbox(t *testing.T) {
	w, p := reminderTabs(t)
	p.tabs[0].remind = due("x")
	w.fireReminders(time.Now())
	w.dropStaleNotes()
	if len(w.inbox) != 1 {
		t.Fatal("a reminder of a tab that is there went")
	}
	w.dropTab(p, 0)
	w.dropStaleNotes()
	if len(w.inbox) != 0 {
		t.Errorf("%d notes of a tab that is gone", len(w.inbox))
	}
}

func TestRestingATabTakesItsFiredReminderAway(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	w.volume = 0
	p.tabs[1].remind = due("x")
	w.fireReminders(time.Now())
	if len(w.inbox) != 1 {
		t.Fatalf("%d notes", len(w.inbox))
	}
	press(w, keyCtrlQ, keyO)
	if len(w.limbo) != 1 || len(w.inbox) != 0 {
		t.Errorf("%d resting, %d notes", len(w.limbo), len(w.inbox))
	}
}

func TestReminderFiresForATabAtRest(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	w.volume = 0
	p.tabs[1].remind = due("back to codex")
	press(w, keyCtrlQ, keyO)
	if len(w.limbo) != 1 || w.limbo[0].tab.Remind == nil {
		t.Fatal("the reminder did not go to Limbo with the tab")
	}
	w.fireReminders(time.Now())
	if w.limbo[0].tab.Remind != nil || len(w.limbo) != 1 {
		t.Errorf("remind %v, %d resting", w.limbo[0].tab.Remind, len(w.limbo))
	}
	if len(w.inbox) != 1 || w.inbox[0].rested != w.limbo[0].since {
		t.Fatalf("inbox %v", w.inbox)
	}
	reveal(w)
	got := balloon(w)
	for _, want := range []string{"codex", "back to codex"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is not in the balloon:\n%s", want, got)
		}
	}
}

func TestOpeningARestedTabsReminderInvokesIt(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	w.volume = 0
	p.tabs[1].remind = due("x")
	press(w, keyCtrlQ, keyO)
	w.fireReminders(time.Now())
	w.openNote(w.inbox[0])
	if len(w.limbo) != 0 || len(p.tabs) != 2 || p.active != 1 || len(w.inbox) != 0 {
		t.Errorf("%d resting, %d tabs, active %d, %d notes", len(w.limbo), len(p.tabs), p.active, len(w.inbox))
	}
}

func TestReminderOfAForgottenTabLeavesTheInbox(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	w.volume = 0
	p.tabs[1].remind = due("x")
	press(w, keyCtrlQ, keyO)
	w.fireReminders(time.Now())
	w.dropStaleNotes()
	if len(w.inbox) != 1 {
		t.Fatal("the reminder of a tab at rest went")
	}
	w.limbo = slices.Delete(w.limbo, 0, 1) // as the box of Forget does
	w.dropStaleNotes()
	if len(w.inbox) != 0 {
		t.Errorf("%d notes of a tab that was forgotten", len(w.inbox))
	}
}

func TestRestedReminderSurvivesARestart(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	p.tabs[1].remind = &reminder{due: time.Now().Add(time.Hour), text: "later"}
	press(w, keyCtrlQ, keyO)
	path, claude := w.statePath, w.claude
	w.View()
	w.close()
	w, _ = savedWorkspace(path, claude)
	w.restore()
	if len(w.limbo) != 1 || w.limbo[0].tab.Remind == nil || w.limbo[0].tab.Remind.Note != "later" {
		t.Fatalf("limbo %+v", w.limbo)
	}
}
