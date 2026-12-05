// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
)

// agentsWithNews opens n projects that run an agent each, and goes to the first.
func agentsWithNews(t *testing.T, names ...string) (*workspace, []*terminal) {
	t.Helper()
	w, opened := testWorkspace()
	withProjects(w, opened, names...)
	var agents []*terminal
	for i, p := range w.projects {
		term := p.tabs[0].terms[0]
		// The pane tells what it runs, and the screen asks it.
		(*opened)[i].command, term.command = "claude", "claude"
		agents = append(agents, term)
	}
	w.cursor, w.typing = 1, false
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	return w, agents
}

// tell gives news to an agent, as the reading of the screens does.
func tell(w *workspace, t *terminal, news state) {
	t.state = news
	w.addNote(t, news, time.Now())
}

// reveal runs the clock until the bar is all in.
func reveal(w *workspace) {
	for range bannerFrames + 1 {
		w.Update(noteMsg{})
	}
}

// balloon is the text of the rows of the balloon.
func balloon(w *workspace) string {
	b := w.bannerAt().whole
	rows := strings.Split(text(w), "\n")
	if b.W == 0 {
		return ""
	}
	var out []string
	for y := b.Y; y < b.Y+b.H && y < len(rows); y++ {
		out = append(out, rows[y])
	}
	return strings.Join(out, "\n")
}

func TestNewsSlidesInAsABalloonUnderTheBell(t *testing.T) {
	w, a := agentsWithNews(t, "a", "b")
	a[1].task = "fix the login"
	tell(w, a[1], stateWaiting)
	if b := w.bannerAt().whole; b.W > 0 && b.X < w.bellRect().X {
		t.Error("the balloon starts in place, with no slide")
	}
	reveal(w)
	got := balloon(w)
	for _, want := range []string{"claude needs you", "fix the login", "×"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is not in the balloon: %q", want, got)
		}
	}
	if !strings.Contains(text(w), "✉  1") {
		t.Error("the bell does not count")
	}
	// It is under the bell, on the tab bar side, and not over the status line.
	if b := w.bannerAt().whole; b.Y <= w.bellRect().Y || b.Y+b.H > w.layout().status.Y {
		t.Errorf("balloon at %v, bell %v", b, w.bellRect())
	}
}

func TestClickOnTheBalloonGoesToTheAgentAndClearsIt(t *testing.T) {
	w, a := agentsWithNews(t, "a", "b")
	tell(w, a[1], stateWaiting)
	reveal(w)
	r := w.bannerAt().whole
	w.Update(tea.MouseClickMsg{X: r.X + 5, Y: r.Y + 1, Button: tea.MouseLeft})
	if w.selected() != w.projects[1] || !w.typing || len(w.inbox) != 0 || w.banner != nil {
		t.Errorf("on the second %v, typing %v, %d in the inbox", w.selected() == w.projects[1], w.typing, len(w.inbox))
	}
}

func TestCloseOfTheBalloonKeepsTheNewsInTheInbox(t *testing.T) {
	w, a := agentsWithNews(t, "a", "b")
	tell(w, a[1], stateWaiting)
	reveal(w)
	cross := w.bannerAt().cross
	w.Update(tea.MouseClickMsg{X: cross.X + 1, Y: cross.Y, Button: tea.MouseLeft})
	if w.banner != nil || len(w.inbox) != 1 || w.selected() != w.projects[0] {
		t.Errorf("bar %v, %d in the inbox, on the first %v", w.banner, len(w.inbox), w.selected() == w.projects[0])
	}
	if strings.Contains(text(w), "claude needs you") {
		t.Error("the balloon is still on the screen")
	}
	if !strings.Contains(text(w), "✉  1") {
		t.Error("the bell lost the count")
	}
}

func TestBalloonLeavesByItselfWaitsUnderTheMouseAndKeepsTheNews(t *testing.T) {
	w, a := agentsWithNews(t, "a", "b")
	tell(w, a[1], stateWaiting)
	reveal(w)
	r := w.bannerAt().whole
	w.Update(tea.MouseMotionMsg{X: r.X + 5, Y: r.Y + 1})
	left := w.bannerLeft
	for range 3 {
		w.Update(noteMsg{})
	}
	if w.bannerLeft != left {
		t.Errorf("it ran out under the mouse: %v of %v", w.bannerLeft, left)
	}
	w.Update(tea.MouseMotionMsg{X: 1, Y: 1})
	for i := 0; w.banner != nil && i < 20; i++ {
		w.Update(noteMsg{})
	}
	if w.banner != nil || w.noting {
		t.Errorf("the bar stayed: %v, clock %v", w.banner, w.noting)
	}
	if len(w.inbox) != 1 {
		t.Errorf("%d in the inbox, want the news kept", len(w.inbox))
	}
}

func TestInboxListsWhatWasNotOpened(t *testing.T) {
	w, a := agentsWithNews(t, "a", "b", "c")
	a[1].task = "first task"
	a[2].task = "second task"
	tell(w, a[1], stateDone)
	tell(w, a[2], stateWaiting)
	press(w, tea.KeyPressMsg{Code: 'i', Text: "i"})
	if !w.inboxOpen {
		t.Fatal("the inbox did not open")
	}
	got := text(w)
	for _, want := range []string{"Notifications", "claude needs you", "claude is done", "first task", "second task", "clear all"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is not in the inbox:\n%s", want, got)
		}
	}
	if strings.Index(got, "claude needs you") > strings.Index(got, "claude is done") {
		t.Error("the newest is not first")
	}
	press(w, keyEsc)
	if w.inboxOpen {
		t.Error("Esc did not close it")
	}
}

func TestInboxEntryGoesToItsAgentAndTheCrossAndRightClickRemove(t *testing.T) {
	w, a := agentsWithNews(t, "a", "b", "c")
	for _, t2 := range a[1:] {
		tell(w, t2, stateWaiting)
	}
	w.openInbox()
	_, places := w.entries()
	if len(places) != 2 {
		t.Fatalf("%d entries", len(places))
	}
	// The newest is first: the third project's. Its × removes it.
	x := entryCross(places[0])
	w.Update(tea.MouseClickMsg{X: x.X + 1, Y: x.Y, Button: tea.MouseLeft})
	if len(w.inbox) != 1 || w.selected() != w.projects[0] || !w.inboxOpen {
		t.Fatalf("× on an entry: %d in the inbox, open %v", len(w.inbox), w.inboxOpen)
	}
	_, places = w.entries()
	w.Update(tea.MouseClickMsg{X: places[0].X + 4, Y: places[0].Y, Button: tea.MouseRight})
	if len(w.inbox) != 0 {
		t.Fatalf("right click: %d in the inbox", len(w.inbox))
	}
	tell(w, a[2], stateDone)
	_, places = w.entries()
	w.Update(tea.MouseClickMsg{X: places[0].X + 4, Y: places[0].Y + 1, Button: tea.MouseLeft})
	if w.selected() != w.projects[2] || !w.typing || w.inboxOpen || len(w.inbox) != 0 {
		t.Errorf("click on an entry: on the third %v, typing %v, open %v, %d in the inbox",
			w.selected() == w.projects[2], w.typing, w.inboxOpen, len(w.inbox))
	}
}

func TestInboxClearAllAndClickAwayClose(t *testing.T) {
	w, a := agentsWithNews(t, "a", "b", "c")
	tell(w, a[1], stateWaiting)
	tell(w, a[2], stateWaiting)
	w.openInbox()
	_, wipe := inboxButtons(w.inboxRect())
	w.Update(tea.MouseClickMsg{X: wipe.X + 2, Y: wipe.Y, Button: tea.MouseLeft})
	if len(w.inbox) != 0 || !w.inboxOpen {
		t.Fatalf("clear all: %d in the inbox, open %v", len(w.inbox), w.inboxOpen)
	}
	if !strings.Contains(text(w), "You are all caught up.") {
		t.Error("the empty inbox says nothing")
	}
	w.Update(tea.MouseClickMsg{X: 2, Y: 2, Button: tea.MouseLeft})
	if w.inboxOpen {
		t.Error("a click away did not close it")
	}
}

func TestInboxScrollsWhenThereAreMany(t *testing.T) {
	names := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"}
	w, a := agentsWithNews(t, names...)
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 24})
	for _, t2 := range a[1:] {
		tell(w, t2, stateWaiting)
	}
	w.openInbox()
	list, _ := w.entries()
	if len(list) >= len(w.inbox) {
		t.Fatalf("%d in sight of %d: nothing to scroll", len(list), len(w.inbox))
	}
	if !strings.Contains(text(w), "more · ↑↓ enter x") {
		t.Error("the rest is not told")
	}
	r := w.inboxRect()
	w.Update(tea.MouseWheelMsg{X: r.X + 3, Y: r.Y + 5, Button: tea.MouseWheelDown})
	if w.inboxTop != 1 {
		t.Errorf("scrolled to %d, want 1", w.inboxTop)
	}
	press(w, tea.KeyPressMsg{Code: 'k', Text: "k"})
	if w.inboxTop != 0 {
		t.Errorf("k left it at %d", w.inboxTop)
	}
}

func TestBellIsAlwaysThereCountsAndOpensTheInbox(t *testing.T) {
	w, a := agentsWithNews(t, "a", "b", "c")
	b := w.bellRect()
	if b.W == 0 || !strings.Contains(text(w), "✉") || strings.Contains(text(w), "✉  0") {
		t.Fatalf("no bell at rest: %v", b)
	}
	tell(w, a[1], stateWaiting)
	tell(w, a[2], stateDone)
	if !strings.Contains(text(w), "✉  2") {
		t.Fatalf("no count:\n%s", text(w))
	}
	b = w.bellRect()
	if !w.onIcon(b.X+1, b.Y) {
		t.Error("no hand over the bell")
	}
	w.Update(tea.MouseClickMsg{X: b.X + 1, Y: b.Y, Button: tea.MouseLeft})
	if !w.inboxOpen {
		t.Fatal("the bell did not open the inbox")
	}
	w.Update(tea.MouseClickMsg{X: b.X + 1, Y: b.Y, Button: tea.MouseLeft})
	if w.inboxOpen {
		t.Error("the bell did not close it")
	}
}

func TestStaleNewsLeavesTheInbox(t *testing.T) {
	w, a := agentsWithNews(t, "a", "b", "c")
	tell(w, a[1], stateWaiting)
	tell(w, a[2], stateWaiting)
	a[1].state = stateWorking // it went on
	w.dropStaleNotes()
	if len(w.inbox) != 1 || w.inbox[0].from != a[2] {
		t.Fatalf("%d in the inbox", len(w.inbox))
	}
	tell(w, a[2], stateWaiting) // the same agent again: one note
	if len(w.inbox) != 1 {
		t.Errorf("%d notes for one agent", len(w.inbox))
	}
}

func TestNoInboxOnATinyScreen(t *testing.T) {
	w, a := agentsWithNews(t, "a", "b")
	w.Update(tea.WindowSizeMsg{Width: 40, Height: 12})
	tell(w, a[1], stateWaiting)
	w.openInbox()
	if w.inboxOpen || w.note == "" {
		t.Errorf("open %v, note %q", w.inboxOpen, w.note)
	}
}

func TestPointerIsAHandOverTheBalloonAndTheInbox(t *testing.T) {
	w, a := agentsWithNews(t, "a", "b")
	tell(w, a[1], stateWaiting)
	reveal(w)
	r := w.bannerAt().whole
	if !w.onIcon(r.X+5, r.Y+1) {
		t.Error("no hand over the balloon")
	}
	w.openInbox()
	_, places := w.entries()
	shut, _ := inboxButtons(w.inboxRect())
	if !w.onIcon(places[0].X+3, places[0].Y) || !w.onIcon(shut.X+1, shut.Y) {
		t.Error("no hand over an entry or the ×")
	}
	if w.onIcon(w.inboxRect().X+3, w.inboxRect().Y+1) {
		t.Error("a hand over the title")
	}
}

// Projects with the same name are told apart.
func TestNewsTellsProjectsOfOneNameApart(t *testing.T) {
	w, a := agentsWithNews(t, "demo", "demo", "other")
	_, _, first := w.about(a[0])
	_, _, second := w.about(a[1])
	_, _, other := w.about(a[2])
	if first != "demo #1" || second != "demo #2" || other != "other" {
		t.Errorf("names %q, %q, %q", first, second, other)
	}
}

// The balloon names the tab as the tab bar numbers it, and the name the user
// gave it; renamed or moved after the news, it follows the tab. The task is shown
// without the prompt of the agent.
func TestBalloonFollowsTheTab(t *testing.T) {
	w, opened := testWorkspace()
	p := withTabs(w, opened, "claude", "zsh")
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	agent := p.tabs[0].terms[0]
	agent.command, agent.task = "claude", "❯ fix the login"
	tell(w, agent, stateWaiting)
	reveal(w)
	if got := balloon(w); !strings.Contains(got, "#1 claude needs you") || !strings.Contains(got, "— fix the login") {
		t.Errorf("balloon %q", got)
	}
	p.tabs[0].title = "auth-fix"
	w.moveTab(p, p.tabs[0], 1)
	if got := balloon(w); !strings.Contains(got, "#2 auth-fix needs you") {
		t.Errorf("after a rename and a move: %q", got)
	}
}

// The name gives way to what the agent wants when the headline does not fit.
func TestHeadlineKeepsWhatTheAgentWants(t *testing.T) {
	w, a := agentsWithNews(t, "a")
	w.projects[0].tabs[0].title = "a-very-long-name-for-a-tab"
	headline, _ := w.noteText(&note{from: a[0], news: stateDone}, paint(theme.Bright), 20, 20)
	if got := ansi.Strip(headline); got != "#1 a-very-l… is done" {
		t.Errorf("headline %q", got)
	}
}

func TestInboxKeysPickOpenAndRemove(t *testing.T) {
	w, a := agentsWithNews(t, "a", "b", "c")
	tell(w, a[1], stateWaiting)
	tell(w, a[2], stateWaiting)
	w.openInbox() // the newest, the third project, is picked
	press(w, tea.KeyPressMsg{Code: tea.KeyDown})
	if w.inboxSel != 1 {
		t.Fatalf("picked %d, want 1", w.inboxSel)
	}
	press(w, tea.KeyPressMsg{Code: 'x', Text: "x"})
	if len(w.inbox) != 1 || w.inbox[0].from != a[2] || w.inboxSel != 0 {
		t.Fatalf("x removed the wrong one: %d left, picked %d", len(w.inbox), w.inboxSel)
	}
	press(w, tea.KeyPressMsg{Code: tea.KeyEnter})
	if w.selected() != w.projects[2] || w.inboxOpen || len(w.inbox) != 0 {
		t.Errorf("enter: on the third %v, open %v, %d left", w.selected() == w.projects[2], w.inboxOpen, len(w.inbox))
	}
}

func TestNewsOfAClosedTerminalLeavesTheInbox(t *testing.T) {
	w, a := agentsWithNews(t, "a", "b", "c")
	tell(w, a[1], stateWaiting)
	tell(w, a[2], stateWaiting)
	w.projects = w.projects[:2] // the third project was deleted
	w.dropStaleNotes()
	if len(w.inbox) != 1 || w.inbox[0].from != a[1] {
		t.Errorf("%d in the inbox, want only the one of the project that is left", len(w.inbox))
	}
}

// A drag that began in a terminal ends where the button is let go, even over the
// inbox: the release is not the inbox's, so it must reach the drag.
func TestReleaseOverTheInboxEndsADragThatBeganElsewhere(t *testing.T) {
	w, a := agentsWithNews(t, "a", "b")
	tell(w, a[1], stateWaiting)
	w.openInbox()
	r := w.inboxRect()
	if w.noticeMouse(tea.MouseReleaseMsg{X: r.X + 3, Y: r.Y + 5, Button: tea.MouseLeft}) {
		t.Error("the inbox took the release of a drag it did not see begin")
	}
	// The release of a click it did take is its own.
	_, places := w.entries()
	if !w.noticeMouse(tea.MouseClickMsg{X: places[0].X + 3, Y: places[0].Y, Button: tea.MouseRight}) {
		t.Fatal("the inbox did not take its click")
	}
	if !w.noticeMouse(tea.MouseReleaseMsg{X: places[0].X + 3, Y: places[0].Y, Button: tea.MouseRight}) {
		t.Error("the release of its click went elsewhere")
	}
	if w.noticeMouse(tea.MouseReleaseMsg{X: 1, Y: 1, Button: tea.MouseLeft}) {
		t.Error("a second release was taken")
	}
}

// The keys of ouija itself work with the inbox open: they close it and do their
// part, and the keys that are not its own stay with the inbox, so that typing
// into it does not reach an agent.
func TestInboxLetsTheKeysOfOuijaThrough(t *testing.T) {
	open := func() *workspace {
		w, a := agentsWithNews(t, "a", "b", "c")
		tell(w, a[1], stateDone)
		press(w, tea.KeyPressMsg{Code: 'i', Text: "i"})
		if !w.inboxOpen {
			t.Fatal("the inbox did not open")
		}
		return w
	}

	w := open()
	press(w, tea.KeyPressMsg{Code: 'q', Mod: tea.ModCtrl})
	if w.inboxOpen || w.dialog == nil {
		t.Errorf("Ctrl+Q: open %v, dialog %v", w.inboxOpen, w.dialog != nil)
	}

	w = open()
	press(w, tea.KeyPressMsg{Code: 'f', Mod: tea.ModAlt | tea.ModShift})
	if w.inboxOpen || w.dialog == nil {
		t.Errorf("Alt+Shift+F: open %v, dialog %v", w.inboxOpen, w.dialog != nil)
	}

	w = open()
	press(w, tea.KeyPressMsg{Code: 'z', Text: "z"})
	if !w.inboxOpen {
		t.Error("a plain key closed the inbox")
	}
}
