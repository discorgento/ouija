// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/plugins/liber"
)

// A tab's liber page is saved with it, and comes back with it.
func TestNoteGoesThroughTheSavedTab(t *testing.T) {
	tab := &tab{terms: []*terminal{{dir: startDir, pane: asleepPane{}}}, note: "revisar PR #42\ntoken"}
	back, _ := restoredTab(savedTabOf(tab))
	if back == nil || back.note != tab.note {
		t.Fatalf("note back = %+v, want %q", back, tab.note)
	}
	tab.note = ""
	data, err := json.Marshal(savedTabOf(tab))
	if err != nil || strings.Contains(string(data), `"note"`) {
		t.Errorf("a tab with no note saves %s (%v)", data, err)
	}
}

// A note is text to show: what a terminal would act on is dropped, and it has
// a size.
func TestNoteIsCleaned(t *testing.T) {
	got := cleanNote("a\x1b]52;c;eA==\x07b\n\tc")
	if strings.ContainsAny(got, "\x1b\x07") || !strings.Contains(got, "\n\tc") {
		t.Errorf("cleaned = %q", got)
	}
	long := cleanNote(strings.Repeat("é", maxNote))
	if len(long) > maxNote || !utf8.ValidString(long) {
		t.Errorf("long note: %d bytes, valid %v", len(long), utf8.ValidString(long))
	}
	back, _ := restoredTab(savedTab{Folders: []string{startDir}, Note: "x\x1b[2J"})
	if back == nil || strings.Contains(back.note, "\x1b") {
		t.Errorf("restored note = %+v", back)
	}
}

func TestNoteRestsInLimboAndComesBack(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	p.tabs[1].note = "why it rests"
	w.rest(p, 1)
	w.invoke(0)
	if len(p.tabs) != 2 || p.tabs[1].note != "why it rests" {
		t.Fatalf("%d tabs, note %q", len(p.tabs), p.tabs[len(p.tabs)-1].note)
	}
}

func TestNoteComesBackWithAClosedTab(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	p.tabs[1].note = "half done"
	w.closeTab(p, 1)
	w.reopenClosed()
	if len(p.tabs) != 2 || p.tabs[1].note != "half done" {
		t.Fatalf("%d tabs, note %q", len(p.tabs), p.tabs[len(p.tabs)-1].note)
	}
}

// A card reaches the tab in sight through the host, and none on the welcome.
func TestHostGivesTheTabInSight(t *testing.T) {
	w, _ := testWorkspace()
	if h := (host{w}).Tab(); h != nil {
		t.Fatalf("tab on the welcome screen: %v", h)
	}
	press(w, keyEnter)
	p := w.selected()
	first := (host{w}).Tab()
	if first == nil || first.Name() != w.tabName(p.current()) {
		t.Fatalf("tab %v, want one named %q", first, w.tabName(p.current()))
	}
	first.SetNote("x\x1b")
	if p.current().note != "x" {
		t.Errorf("note = %q, want it cleaned", p.current().note)
	}
	if (host{w}).Tab() != first {
		t.Error("the same tab is not the same")
	}
	press(w, keyCtrlQ, keyT)
	if (host{w}).Tab() == first {
		t.Error("another tab is the same")
	}
}

// withLiber is the test workspace with liber among its plugins, and the plugin.
func withLiber() (*workspace, plugins.Plugin) {
	w, _ := testWorkspace()
	l := liber.New()
	w.plugins = append(w.plugins, l)
	return w, l
}

func TestTabWithANoteShowsTheMark(t *testing.T) {
	w, l := withLiber()
	press(w, keyEnter, keyCtrlQ, keyT)
	p := w.selected()
	p.tabs[1].note = "mine"
	labels := func() (with, without string) {
		for _, label := range w.tabLabels(p) {
			switch label.tab {
			case 0:
				without = label.text
			case 1:
				with = label.text
			}
		}
		return with, without
	}
	with, without := labels()
	if !strings.Contains(with, "✎") || strings.Contains(without, "✎") {
		t.Errorf("with a note %q, without %q", with, without)
	}
	w.setOn(l, false)
	if with, _ = labels(); strings.Contains(with, "✎") {
		t.Errorf("liber off, the mark stays: %q", with)
	}
	if savedTabOf(p.tabs[1]).Note != "mine" {
		t.Error("turning liber off lost the note")
	}
}

func TestLimboShowsTheFirstLineOfTheNote(t *testing.T) {
	w, l := withLiber()
	r := resting{tab: savedTab{Name: "auth-fix", Note: "\n  revisar PR #42\nmore"}}
	plain := lipgloss.NewStyle()
	line := ansi.Strip(w.restLine(r, plain, 80))
	if !strings.Contains(line, "revisar PR #42") || strings.Contains(line, "more") {
		t.Errorf("line %q", line)
	}
	if short := ansi.Strip(w.restLine(r, plain, 20)); !strings.Contains(short, "auth-fix") {
		t.Errorf("the note took the name's room: %q", short)
	}
	w.setOn(l, false)
	if line := ansi.Strip(w.restLine(r, plain, 80)); strings.Contains(line, "revisar") {
		t.Errorf("liber off, the note shows: %q", line)
	}
}

// bodyOf is what the open question says, on one line.
func bodyOf(w *workspace) string {
	if w.dialog == nil {
		return ""
	}
	return strings.Join(w.dialog.body, "\n")
}

const closeLine = "Its liber page goes with it: T brings it back until you quit."

func TestClosingATabWithANoteSaysSo(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyT)
	p := w.selected()
	w.askCloseTab(p, 1)
	if strings.Contains(bodyOf(w), "liber") {
		t.Errorf("a tab with no note: %q", bodyOf(w))
	}
	w.dialog = nil
	p.tabs[1].note = "mine"
	w.askCloseTab(p, 1)
	if !strings.Contains(bodyOf(w), closeLine) {
		t.Errorf("a tab with a note: %q", bodyOf(w))
	}
}

func TestATabThatEndsWithANoteSaysSo(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyT, keyCtrlQ, keyT)
	p := w.selected()
	p.tabs[1].title, p.tabs[1].note = "front", "mine"
	ended(w, 0, 1, 0)
	w.Update(redrawMsg{})
	if want := "front closed, with its liber page. T brings it back until you quit."; w.note != want {
		t.Errorf("note %q, want %q", w.note, want)
	}
	w.note = ""
	ended(w, 0, 1, 0) // the one that was third, with no note
	w.Update(redrawMsg{})
	if strings.Contains(w.note, "liber") {
		t.Errorf("a tab with no note: %q", w.note)
	}
}

func TestForgettingANoteAsks(t *testing.T) {
	w, _ := testWorkspace()
	w.limbo = []resting{{tab: savedTab{Name: "a", Note: "mine"}}, {tab: savedTab{Name: "b"}}}
	w.askForget(0)
	if !strings.Contains(bodyOf(w), "Its liber page goes with it.") {
		t.Errorf("with a note: %q", bodyOf(w))
	}
	w.askForget(1)
	if strings.Contains(bodyOf(w), "liber") {
		t.Errorf("with none: %q", bodyOf(w))
	}
}

func TestRemovingAProjectCountsItsNotes(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyT, keyCtrlQ, keyT)
	p := w.selected()
	for _, tt := range []struct {
		notes []string
		want  string
	}{
		{[]string{"", "", ""}, ""},
		{[]string{"a", "", ""}, "Its liber page goes with it."},
		{[]string{"a", "", "c"}, "Its 2 liber pages go with it."},
	} {
		for i, n := range tt.notes {
			p.tabs[i].note = n
		}
		w.dialog = nil
		w.askDelete(p)
		body := bodyOf(w)
		if tt.want == "" && strings.Contains(body, "liber") || tt.want != "" && !strings.Contains(body, tt.want) {
			t.Errorf("notes %q: %q", tt.notes, body)
		}
	}
}

func TestWarningsStayWithLiberOff(t *testing.T) {
	w, l := withLiber()
	w.setOn(l, false)
	press(w, keyEnter, keyCtrlQ, keyT)
	p := w.selected()
	p.tabs[1].note = "mine"
	w.askCloseTab(p, 1)
	if !strings.Contains(bodyOf(w), closeLine) {
		t.Errorf("liber off: %q", bodyOf(w))
	}
}

// A project removed is not kept to bring back: with a page of liber in it, ouija
// asks even when nothing runs there, as after a restart, when its tabs sleep.
func TestRemovingAQuietProjectWithANoteAsks(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyT)
	p := w.selected()
	for _, tab := range p.tabs {
		tab.terms[0].pane = asleepPane{}
	}
	p.tabs[1].note = "mine"
	w.askDelete(p)
	if !strings.Contains(bodyOf(w), "Its liber page goes with it.") || len(w.projects) != 1 {
		t.Fatalf("removed with no question: %d projects, body %q", len(w.projects), bodyOf(w))
	}
	if strings.Contains(bodyOf(w), "Ends") {
		t.Errorf("says something ends: %q", bodyOf(w))
	}
}

// liber's letter is one the menu does not take: L moves the tab.
func TestLiberLeavesTheMenuItsKeys(t *testing.T) {
	w, _ := withLiber()
	press(w, keyEnter, keyCtrlQ, keyT)
	p := w.selected()
	first := p.tabs[0]
	p.active = 0
	press(w, keyCtrlQ, tea.KeyPressMsg{Code: 'L', Text: "L"})
	if w.openCard != nil || p.tabs[1] != first {
		t.Fatalf("L opened a card (%v) or did not move the tab", w.openCard != nil)
	}
	press(w, tea.KeyPressMsg{Code: 'B', Text: "B"}) // still in the menu
	if w.openCard == nil || w.openedBy.Info().Name != liber.Name {
		t.Error("B did not open liber")
	}
}

// x closes the last terminal of a tab, and the tab with it.
func TestClosingTheLastTerminalOfATabWithANoteSaysSo(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyT)
	p := w.selected()
	p.tabs[1].note = "mine"
	w.askCloseTerm(p, 1, 0)
	if !strings.Contains(bodyOf(w), closeLine) {
		t.Errorf("body %q", bodyOf(w))
	}
}

// The card is over the status line: a tab that goes with liber's card open
// takes the card away, so that what the status line says is seen.
func TestATabThatEndsUnderTheCardIsToldOf(t *testing.T) {
	w, _ := withLiber()
	press(w, keyEnter, keyCtrlQ, keyT)
	p := w.selected()
	p.tabs[1].title, p.tabs[1].note = "front", "mine"
	press(w, keyCtrlQ, tea.KeyPressMsg{Code: 'B', Text: "B"})
	ended(w, 0, 1, 0)
	w.Update(redrawMsg{})
	if w.openCard != nil || !strings.Contains(text(w), "front closed, with its liber page.") {
		t.Errorf("card open %v, screen:\n%s", w.openCard != nil, text(w))
	}
}

// liberText opens the page of the tab in sight, with note, and returns where its
// text is.
func liberText(t *testing.T, w *workspace, note string) Rect {
	t.Helper()
	press(w, keyEnter)
	w.selected().current().note = note
	press(w, keyCtrlQ, tea.KeyPressMsg{Code: 'B', Text: "B"})
	box, ok := w.openCard.(plugins.Placer)
	if !ok {
		t.Fatal("liber did not open")
	}
	r := box.Place(w.pluginCard())
	return Rect{X: r.X + 2, Y: r.Y + 2}
}

// A drag over the page copies from it as one over a terminal does, and says so.
func TestDragOverTheLiberPageCopies(t *testing.T) {
	w, _ := withLiber()
	text := liberText(t, w, "token expires friday\n")
	if got := copied(w, cell{0, 0}, cell{4, 0}, text); got != "token" {
		t.Errorf("copied %q", got)
	}
	if view := ansi.Strip(w.View().Content); !strings.Contains(view, "copied 1 line") {
		t.Errorf("not said:\n%s", view)
	}
	// A last line break would run it in a shell.
	if got := copied(w, cell{0, 0}, cell{9, 3}, text); got != "token expires friday" {
		t.Errorf("copied %q", got)
	}
}

// What the status line would say of a copy is said on the card, which is over it,
// and for as long.
func TestTheLiberCardSaysWhatCameOfACopy(t *testing.T) {
	w, _ := withLiber()
	w.copiedFor = time.Second
	area := liberText(t, w, "token")
	copied(w, cell{0, 0}, cell{4, 0}, area)
	w.Update(uncopiedMsg{w.copyCount})
	if got := text(w); strings.Contains(got, "copied 1 line") || !strings.Contains(got, "drag to copy") {
		t.Errorf("still said:\n%s", got)
	}
	copied(w, cell{0, 0}, cell{4, 0}, area)
	w.Update(copiedMsg{errors.New("no clipboard")})
	w.Update(uncopiedMsg{w.copyCount}) // a warning stays
	if got := text(w); !strings.Contains(got, "not pasting? Shift+drag selects") {
		t.Errorf("no word of the clipboard:\n%s", got)
	}
}

// The mouse moving with no button says the release did not reach ouija.
func TestALostReleaseOverTheLiberPageGivesUpTheDrag(t *testing.T) {
	w, _ := withLiber()
	area := liberText(t, w, "token")
	marked := paint(theme.Bright).Background(theme.Purple).Render("token")
	click(w, area.X, area.Y)
	w.Update(tea.MouseMotionMsg{X: area.X + 4, Y: area.Y, Button: tea.MouseLeft})
	if !strings.Contains(w.View().Content, marked) {
		t.Fatal("no mark while dragging")
	}
	w.moves.every = 0 // each motion gets its frame
	w.Update(tea.MouseMotionMsg{X: area.X + 4, Y: area.Y + 2})
	if strings.Contains(w.View().Content, marked) {
		t.Error("the mark stayed")
	}
	if cmd := w.mouse(tea.MouseReleaseMsg{X: area.X + 4, Y: area.Y, Button: tea.MouseLeft}); cmd != nil {
		t.Error("copied after the drag was given up")
	}
}

// agentWithLiber is a workspace with the page of liber open over a tab, and the
// terminals it started; the first is an agent when asked.
func agentWithLiber(t *testing.T, agent bool) (*workspace, *[]*terminalFake) {
	t.Helper()
	w, opened := testWorkspace()
	w.plugins = append(w.plugins, liber.New())
	liberText(t, w, "a note")
	if agent {
		(*opened)[0].command = "claude"
		w.View() // the workspace learns what runs there
	}
	return w, opened
}

// A line of the page goes to the agent as typed, to be sent with the user's own
// Enter, and the card gives way to it.
func TestSendingTextTypesItIntoTheAgentAndClosesTheCard(t *testing.T) {
	w, opened := agentWithLiber(t, true)
	if !(host{w}).CanSend() {
		t.Fatal("an agent is in the tab")
	}
	if why := (host{w}).SendText("what is\n  this fail\x1bure?\r\nplease look"); why != "" {
		t.Fatalf("not sent: %q", why)
	}
	// One line: a line break would submit what came before it.
	if got := strings.Join((*opened)[0].pastes, "|"); got != "what is this failure? please look" {
		t.Errorf("typed %q", got)
	}
	if len((*opened)[0].keys) != 0 {
		t.Errorf("keys %q: nothing is submitted", (*opened)[0].keys)
	}
	if w.openCard != nil || !w.typing {
		t.Errorf("card %v, typing %v", w.openCard, w.typing)
	}
}

// A shell at its prompt takes what is typed as a line to read: that is as safe as
// an agent. A program running there would take it as keys.
func TestSendingTextTypesItAtAShellPrompt(t *testing.T) {
	w, opened := agentWithLiber(t, false)
	if got := (host{w}).TextTarget(); got != "terminal" {
		t.Fatalf("target %q, want terminal", got)
	}
	if why := (host{w}).SendText("make test"); why != "" {
		t.Fatalf("not sent: %q", why)
	}
	if got := strings.Join((*opened)[0].pastes, "|"); got != "make test" || w.openCard != nil {
		t.Errorf("typed %q, card %v", got, w.openCard)
	}
}

func TestSendingTextToAProgramRunningSaysSo(t *testing.T) {
	w, opened := agentWithLiber(t, false)
	(*opened)[0].command = "vim"
	w.View()
	if got := (host{w}).TextTarget(); got != "" {
		t.Errorf("target %q: vim would take it as keys", got)
	}
	if why := (host{w}).SendText("hello"); !strings.Contains(why, "No agent") {
		t.Errorf("why = %q", why)
	}
	if len((*opened)[0].pastes) != 0 || w.openCard == nil {
		t.Errorf("typed %q, card %v", (*opened)[0].pastes, w.openCard)
	}
}

// The terminal in focus is the one the user is at, if it can take the text; else
// the agent beside it.
func TestSendingTextGoesToTheTerminalInFocusOrElseToTheAgent(t *testing.T) {
	for _, tt := range []struct {
		name         string
		focus        int
		commands     [2]string
		want, target string // the terminal that gets it; what the card is told
	}{
		{"an agent in focus", 0, [2]string{"claude", ""}, "claude", "agent"},
		{"a shell in focus", 1, [2]string{"claude", ""}, "shell", "terminal"},
		{"a program in focus", 1, [2]string{"claude", "vim"}, "claude", "agent"},
		{"two shells", 0, [2]string{"", ""}, "first", "terminal"},
	} {
		w, opened := testWorkspace()
		press(w, keyEnter, keyCtrlQ, keyS)
		w.plugins = append(w.plugins, liber.New())
		(*opened)[0].command, (*opened)[1].command = tt.commands[0], tt.commands[1]
		w.projects[0].current().focus = tt.focus
		w.View()
		if got := (host{w}).TextTarget(); got != tt.target {
			t.Errorf("%s: target %q, want %q", tt.name, got, tt.target)
		}
		if why := (host{w}).SendText("go"); why != "" {
			t.Errorf("%s: not sent: %q", tt.name, why)
		}
		got := ""
		for i, p := range *opened {
			if len(p.pastes) > 0 {
				got = []string{"first", "second"}[i]
			}
		}
		want := map[string]string{"claude": "first", "shell": "second", "first": "first"}[tt.want]
		if got != want {
			t.Errorf("%s: it went to the %s terminal, want the %s", tt.name, got, want)
		}
	}
}

// The menu asks where the text would go each time it is drawn: only sending
// takes the focus there.
func TestAskingWhereTextGoesLeavesTheFocus(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyS)
	w.plugins = append(w.plugins, liber.New())
	(*opened)[0].command, (*opened)[1].command = "claude", "vim"
	tab := w.projects[0].current()
	tab.focus = 1
	w.View()
	if got := (host{w}).TextTarget(); got != "agent" || tab.focus != 1 {
		t.Fatalf("target %q, focus %d; want agent, 1", got, tab.focus)
	}
	if why := (host{w}).SendText("go"); why != "" || tab.focus != 0 {
		t.Errorf("why %q, focus %d; want sent, 0", why, tab.focus)
	}
}

func TestSendingNothingSaysSo(t *testing.T) {
	w, opened := agentWithLiber(t, true)
	for _, s := range []string{"", " \n\t ", "\x1b"} {
		if why := (host{w}).SendText(s); why == "" {
			t.Errorf("%q was sent", s)
		}
	}
	if len((*opened)[0].pastes) != 0 || w.openCard == nil {
		t.Errorf("typed %q, card %v", (*opened)[0].pastes, w.openCard)
	}
}
