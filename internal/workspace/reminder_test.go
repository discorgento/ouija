// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var keyM = tea.KeyPressMsg{Code: 'm', Text: "m"}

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
		{"1h30", 90 * time.Minute},
		{"2h05", 125 * time.Minute},
	} {
		if got, ok := parseWait(tt.in); !ok || got != tt.want {
			t.Errorf("parseWait(%q) = %v, %v; want %v", tt.in, got, ok, tt.want)
		}
	}
	for _, in := range []string{"", "0", "-5m", "abc", "h30", "1h-30", "14:30", "99999h"} {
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

// restorable gives the terminals of p folders a saved tab comes back to: those
// of withTabs are not absolute on Windows.
func restorable(p *project) {
	for _, t := range p.tabs {
		for _, term := range t.terms {
			term.dir = startDir
			if f, ok := term.pane.(*terminalFake); ok {
				f.dir = startDir // or the next look at it puts the old one back
			}
		}
	}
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

func TestRestingATabKeepsItsFiredReminder(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	w.volume = 0
	p.tabs[1].remind = due("back to codex")
	w.fireReminders(time.Now())
	if len(w.inbox) != 1 {
		t.Fatalf("%d notes", len(w.inbox))
	}
	press(w, keyCtrlQ, keyO)
	if len(w.limbo) != 1 || len(w.inbox) != 1 {
		t.Fatalf("%d resting, %d notes", len(w.limbo), len(w.inbox))
	}
	reveal(w)
	if got := balloon(w); !strings.Contains(got, "back to codex") {
		t.Errorf("the note was lost:\n%s", got)
	}
	w.openNote(w.inbox[0])
	if len(w.limbo) != 0 || len(w.inbox) != 0 {
		t.Errorf("opening it left %d resting, %d notes", len(w.limbo), len(w.inbox))
	}
}

func TestRestedReminderWithoutATimeOfRestIsStillAReminder(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	w.volume = 0
	p.tabs[1].remind = due("x")
	press(w, keyCtrlQ, keyO)
	w.limbo[0].since = time.Time{} // as a hand-edited file would have it
	w.fireReminders(time.Now())
	if len(w.inbox) != 1 {
		t.Fatalf("%d notes", len(w.inbox))
	}
	reveal(w)
	if got := balloon(w); !strings.Contains(got, "codex") {
		t.Errorf("the balloon does not name the tab:\n%s", got)
	}
}

func TestSavedLimboReminderWithoutATimeIsDropped(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	p.tabs[1].remind = &reminder{due: time.Now().Add(time.Hour), text: "later"}
	press(w, keyCtrlQ, keyO)
	w.limbo[0].tab.Remind = &savedRemind{Note: "no time"}
	path, claude := w.statePath, w.claude
	w.View()
	w.close()
	w, _ = savedWorkspace(path, claude)
	w.restore()
	if len(w.limbo) != 1 || w.limbo[0].tab.Remind != nil {
		t.Fatalf("limbo %+v", w.limbo)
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

// remindMenu opens the menu of tab a of two shells, with no sound but the bell.
func remindMenu(t *testing.T) (*workspace, *project) {
	t.Helper()
	w, opened := testWorkspace()
	p := withTabs(w, opened, "a", "b")
	w.volume = 0
	rightClickTab(t, w, 0)
	return w, p
}

func TestRemindMeItemSetsAPresetReminder(t *testing.T) {
	w, p := remindMenu(t)
	rows := menuRows(t, w)
	if got := strings.Fields(rows[3]); !slices.Equal(got, []string{"Remind", "me…", "m"}) {
		t.Fatalf("item 3 reads %q", rows[3])
	}
	press(w, keyM)
	shows(t, w, "Remind me in", "15 minutes", "30 minutes", "1 hour", "2 hours", "4 hours")
	if strings.Contains(text(w), "Other…") {
		t.Error("Other… is still offered")
	}
	press(w, keyDown, keyEnter) // 30 minutes
	shows(t, w, "Note (optional)")
	seq := w.remindSeq
	before := time.Now()
	_, cmd := w.Update(keyEnter)
	r := p.tabs[0].remind
	if r == nil {
		t.Fatal("no reminder was set")
	}
	if d := r.due.Sub(before.Add(30 * time.Minute)); d < 0 || d > 5*time.Second || r.text != "" {
		t.Errorf("due %v from the start, text %q", r.due.Sub(before), r.text)
	}
	if w.dialog != nil || w.note != "Reminder set for 30m." {
		t.Errorf("dialog %v, note %q", w.dialog, w.note)
	}
	if w.remindSeq != seq+1 || cmd == nil {
		t.Errorf("the clock was not set again: seq %d from %d, cmd %v", w.remindSeq, seq, cmd != nil)
	}
	if p.tabs[1].remind != nil {
		t.Error("the other tab got one too")
	}
}

func TestEveryPresetIsItsWait(t *testing.T) {
	for k, want := range []time.Duration{15 * time.Minute, 30 * time.Minute, time.Hour, 2 * time.Hour, 4 * time.Hour} {
		w, p := remindMenu(t)
		press(w, keyM)
		for range k {
			press(w, keyDown)
		}
		press(w, keyEnter)
		w.Update(keyEnter) // not press: its command waits for the time
		r := p.tabs[0].remind
		if r == nil || time.Until(r.due) > want || time.Until(r.due) < want-5*time.Second {
			t.Errorf("preset %d: %v, want about %v", k, r, want)
		}
	}
}

func TestReminderNoteIsKept(t *testing.T) {
	w, p := remindMenu(t)
	press(w, keyM, keyEnter)
	typed(w, "check the deploy")
	w.Update(keyEnter) // not press: its command waits for the time
	if r := p.tabs[0].remind; r == nil || r.text != "check the deploy" {
		t.Errorf("reminder %v", r)
	}
}

func TestSetReminderCleansTheNote(t *testing.T) {
	w, p := reminderTabs(t)
	w.setReminder(p.tabs[0], time.Minute, "\x1b[31mred\nline  "+strings.Repeat("x", 200))
	text := p.tabs[0].remind.text
	if strings.ContainsAny(text, "\x1b\n") || len([]rune(text)) > maxTitle {
		t.Errorf("note %q", text)
	}
	w.setReminder(p.tabs[1], time.Minute, "")
	if p.tabs[1].remind == nil || p.tabs[1].remind.text != "" {
		t.Errorf("reminder %v", p.tabs[1].remind)
	}
}

func TestTypingShowsOnlyWhatWillBeSet(t *testing.T) {
	w, p := remindMenu(t)
	press(w, keyM)
	typed(w, "1h30")
	shows(t, w, "In 1h30m")
	if got := text(w); strings.Contains(got, "hour") || strings.Contains(got, "minutes") {
		t.Errorf("suggestions beside what was typed:\n%s", got)
	}
	erase(w, 4)
	shows(t, w, "15 minutes", "4 hours")
	typed(w, "abc")
	shows(t, w, "Not a time, try 45m or 1h30.")
	press(w, keyEnter)
	if p.tabs[0].remind != nil || w.dialog == nil {
		t.Fatalf("remind %v, dialog %v", p.tabs[0].remind, w.dialog)
	}
	shows(t, w, "Remind me in", "abc")
	erase(w, 3)
	typed(w, "45")
	press(w, keyEnter)
	shows(t, w, "Note (optional)")
}

func TestAWaitTypedInTheListIsThatWait(t *testing.T) {
	for typedIn, want := range map[string]time.Duration{
		"1": time.Minute, "45m": 45 * time.Minute, "1h30m": 90 * time.Minute,
		"1h30": 90 * time.Minute, "90": 90 * time.Minute,
	} {
		w, p := remindMenu(t)
		press(w, keyM)
		typed(w, typedIn)
		press(w, keyEnter)
		shows(t, w, "Note (optional)")
		w.Update(keyEnter) // not press: its command waits for the time
		r := p.tabs[0].remind
		if r == nil {
			t.Errorf("%q set no reminder", typedIn)
		} else if left := time.Until(r.due); left > want || left < want-5*time.Second {
			t.Errorf("%q waits %v, want %v", typedIn, left, want)
		}
	}
}

func TestEscapeAtTheNoteBoxSetsNothing(t *testing.T) {
	w, p := remindMenu(t)
	press(w, keyM, keyEnter, keyEsc)
	if p.tabs[0].remind != nil || w.dialog != nil {
		t.Errorf("remind %v, dialog %v", p.tabs[0].remind, w.dialog)
	}
}

func TestMenuOfATabWithAReminderOffersToCancelIt(t *testing.T) {
	w, p := remindMenu(t)
	press(w, keyEsc)
	p.tabs[0].remind = &reminder{due: time.Now().Add(12 * time.Minute), text: "check"}
	rightClickTab(t, w, 0)
	rows := menuRows(t, w)
	if got := strings.Fields(rows[3]); !slices.Equal(got, []string{"Cancel", "reminder", "m"}) {
		t.Fatalf("item 3 reads %q", rows[3])
	}
	// a is not an agent, which cannot rest, and the line says why; the time left
	// shows when the item is the one the keys are on.
	if why := strings.TrimSpace(rows[5]); why != "#1 runs a" {
		t.Errorf("says %q", why)
	}
	press(w, keyDown, keyDown)
	if got := strings.TrimSpace(menuRows(t, w)[5]); got != "12m · check" {
		t.Errorf("says %q", got)
	}
	press(w, keyEnter)
	if p.tabs[0].remind != nil || w.tabMenu != nil || w.note != "Reminder cancelled." {
		t.Errorf("remind %v, menu %v, note %q", p.tabs[0].remind, w.tabMenu, w.note)
	}
}

func TestMenuSaysTheTimeLeftWhereNothingIsOff(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	p.tabs[0].remind = &reminder{due: time.Now().Add(2 * time.Hour), text: ""}
	rightClickTab(t, w, 0)
	if got := strings.TrimSpace(menuRows(t, w)[5]); got != "2h" {
		t.Errorf("says %q", got)
	}
}

func TestTabShowsAMarkerWhileAReminderIsPending(t *testing.T) {
	w, p := reminderTabs(t)
	w.icons = plainIcons
	icon := w.icons.remind
	if strings.Contains(labelAt(t, w, 0).text, icon) {
		t.Fatal("a marker with no reminder")
	}
	p.tabs[0].remind = &reminder{due: time.Now().Add(time.Hour)}
	got := labelAt(t, w, 0).text
	if at := strings.Index(got, icon); at < 0 || at > strings.Index(got, "auth") {
		t.Errorf("the label reads %q", got)
	}
	if strings.Contains(labelAt(t, w, 1).text, icon) {
		t.Error("the other tab has the marker too")
	}
	w.icons = nerdIcons
	if got := labelAt(t, w, 0).text; !strings.Contains(got, "\uf017") {
		t.Errorf("with the Nerd icons it reads %q", got)
	}
	p.tabs[0].remind = due("")
	w.fireReminders(time.Now())
	if strings.Contains(labelAt(t, w, 0).text, w.icons.remind) {
		t.Error("the marker stays once it fired")
	}
}

func TestLimboListMarksARestedTabWithAReminder(t *testing.T) {
	w, _ := testWorkspace()
	w.icons = plainIcons
	r := resting{tab: savedTab{Name: "codex", Folders: []string{startDir}}}
	style := lipgloss.NewStyle()
	if got := w.restLine(r, style, 60); strings.Contains(got, w.icons.remind) {
		t.Errorf("a marker with no reminder: %q", got)
	}
	r.tab.Remind = &savedRemind{Due: time.Now().Add(time.Hour)}
	got := w.restLine(r, style, 60)
	if at := strings.Index(got, w.icons.remind); at < 0 || at > strings.Index(got, "codex") {
		t.Errorf("the line reads %q", got)
	}
}

func TestReminderForATabThatClosedIsNotSet(t *testing.T) {
	w, p := reminderTabs(t)
	tb := p.tabs[0]
	w.askRemindNote(tb, time.Hour)
	p.tabs = p.tabs[1:]
	w.dialog.act()
	if tb.remind != nil || strings.Contains(w.note, "Reminder set") {
		t.Errorf("remind %v, status %q", tb.remind, w.note)
	}
}

func TestUnreadReminderStaysWhenItsTabIsInvoked(t *testing.T) {
	w, p := reminderTabs(t)
	restorable(p)
	p.tabs[0].remind = due("deploy")
	w.fireReminders(time.Now())
	w.rest(p, 0)
	w.invoke(0)
	w.dropStaleNotes()
	if len(w.inbox) != 1 || w.inbox[0].atRest || !slices.Contains(p.tabs, w.inbox[0].remind) {
		t.Fatalf("inbox %v", w.inbox)
	}
}

func TestFullInboxKeepsReminders(t *testing.T) {
	w, p := reminderTabs(t)
	p.tabs[0].remind = due("first")
	w.fireReminders(time.Now())
	for range inboxKept {
		w.post(&note{idle: p.tabs[1], place: p, at: time.Now()})
	}
	if len(w.inbox) != inboxKept || w.inbox[0].memo != "first" {
		t.Errorf("%d notes, the first says %q", len(w.inbox), w.inbox[0].memo)
	}
}

func TestUnreadReminderIsToldAgainAfterARestart(t *testing.T) {
	w, p := reminderTabs(t)
	restorable(p)
	p.tabs[0].remind = due("deploy")
	w.fireReminders(time.Now())
	back, _ := restoredTab(savedTabOf(p.tabs[0]))
	p.tabs[0], w.inbox, w.banner = back, nil, nil // as ouija opens: the tab, and an empty inbox
	if d, ok := w.pendingDue(); !ok || d.After(time.Now()) {
		t.Fatalf("it is not due at once: %v %v", d, ok)
	}
	w.fireReminders(time.Now())
	w.fireReminders(time.Now())
	if len(w.inbox) != 1 || w.inbox[0].memo != "deploy" {
		t.Fatalf("inbox %v", w.inbox)
	}
	w.dismiss(w.inbox[0])
	if back.unread != nil || savedTabOf(back).Unread != nil {
		t.Error("a reminder let go of is still kept")
	}
}

func TestReopenedTabWaitsForItsReminderAnew(t *testing.T) {
	w, p := reminderTabs(t)
	restorable(p)
	p.tabs[0].remind = due("x")
	w.closeTab(p, 0)
	seq := w.remindSeq
	w.reopenClosed()
	w.Update(statusMsg{})
	if w.remindSeq == seq {
		t.Error("the wait in force goes on")
	}
}

func TestReminderBoxClosesWithItsTab(t *testing.T) {
	w, p := reminderTabs(t)
	w.askRemind(p.tabs[0])
	w.dropTab(p, 0)
	w.Update(statusMsg{})
	if w.dialog != nil || w.note != tabClosedNote {
		t.Errorf("dialog %v, status %q", w.dialog, w.note)
	}
}

func TestMenuShowsALongNoteWhole(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	note := "check the deploy of the api, then tell"
	p.tabs[0].remind = &reminder{due: time.Now().Add(90 * time.Minute), text: note}
	rightClickTab(t, w, 0)
	rows := menuRows(t, w)
	got := strings.Join(strings.Fields(rows[5]+" "+rows[6]), " ")
	if want := "1h30m · " + note; got != want {
		t.Errorf("says %q, want %q", got, want)
	}
}
