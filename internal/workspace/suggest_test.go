// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// longAgo is how long before now the tabs of a test were last in sight: a little
// past the set time, which is 2h.
const longAgo = 2*time.Hour + time.Minute

// idleAPI opens the project api with a claude tab and a codex tab, codex in
// sight, both last seen long ago, and asks about the claude one.
func idleAPI(t *testing.T) (*workspace, *project) {
	t.Helper()
	w, _, p := agentTabs(t, "claude", "codex")
	p.title = "api"
	w.markSeen(time.Now().Add(-longAgo))
	w.suggest(time.Now())
	if len(w.inbox) != 1 || w.inbox[0].idle != p.tabs[0] {
		t.Fatalf("%d notes, not one about the claude tab", len(w.inbox))
	}
	return w, p
}

// messages runs cmd and what it batches, and returns what they send.
func messages(cmd tea.Cmd) (all []tea.Msg) {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, c := range batch {
			all = append(all, messages(c)...)
		}
		return all
	}
	return []tea.Msg{msg}
}

// suggestions are the notes of the inbox that ask about a tab.
func suggestions(w *workspace) (idle []*note) {
	for _, n := range w.inbox {
		if n.idle != nil {
			idle = append(idle, n)
		}
	}
	return idle
}

func TestIdleTabIsSuggestedOnce(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex") // codex in sight
	p.title = "api"
	w.blurred = true // as when news comes to a window out of sight
	w.markSeen(time.Now().Add(-longAgo))
	now := time.Now()
	cmd := w.suggest(now)
	w.suggest(now.Add(time.Minute))
	if len(w.inbox) != 1 {
		t.Fatalf("%d notes", len(w.inbox))
	}
	n := w.inbox[0]
	if n.idle != p.tabs[0] || n.place != p || n.from != nil {
		t.Errorf("the note is about %v of %v, from %v", n.idle, n.place, n.from)
	}
	if w.banner != n {
		t.Error("the balloon does not show it")
	}
	at := w.cursor
	w.Update(tea.FocusMsg{})
	if w.cursor != at || p.active != 1 {
		t.Error("coming back to the window went to it")
	}
	w.blurred = true
	// Its only command is the clock of the balloon: no bell, no sound.
	if cmd == nil {
		t.Fatal("the clock of the balloon does not start")
	}
	for _, msg := range messages(cmd) {
		if _, ok := msg.(noteMsg); !ok {
			t.Errorf("the suggestion sends %T %v", msg, msg)
		}
	}
	reveal(w)
	got := balloon(w)
	for _, want := range []string{"☾ claude · api", "idle for 2h, rest it?", " Rest ", " Keep ", "×"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is not in the balloon:\n%s", want, got)
		}
	}
	if !strings.Contains(text(w), "✉  1") {
		t.Error("the bell does not count it")
	}
}

func TestRestButtonRestsTheTab(t *testing.T) {
	w, p := idleAPI(t)
	reveal(w)
	rest := w.bannerAt().rest
	if got := textIn(w, rest); got != " Rest " {
		t.Fatalf("the button reads %q at %v", got, rest)
	}
	if !w.onIcon(rest.X+1, rest.Y) {
		t.Error("no hand over the button")
	}
	click(w, rest.X+1, rest.Y)
	if len(w.limbo) != 1 || len(p.tabs) != 1 || restName(w.limbo[0]) != "claude" {
		t.Fatalf("%d resting, %d tabs", len(w.limbo), len(p.tabs))
	}
	if len(w.inbox) != 0 || w.banner != nil {
		t.Errorf("%d notes, balloon %v", len(w.inbox), w.banner)
	}
	if w.note != "☾ claude rests in Limbo." {
		t.Errorf("note %q", w.note)
	}
}

func TestKeepButtonKeepsItUntilTheNextVisit(t *testing.T) {
	w, p := idleAPI(t)
	claude := p.tabs[0]
	reveal(w)
	keep := w.bannerAt().keep
	if got := textIn(w, keep); got != " Keep " {
		t.Fatalf("the button reads %q at %v", got, keep)
	}
	click(w, keep.X+1, keep.Y)
	if !claude.kept || len(w.inbox) != 0 || w.banner != nil || len(p.tabs) != 2 {
		t.Fatalf("kept %v, %d notes, balloon %v, %d tabs", claude.kept, len(w.inbox), w.banner, len(p.tabs))
	}
	w.suggest(time.Now().Add(4 * time.Hour))
	if len(w.inbox) != 0 {
		t.Fatalf("asked again: %d notes", len(w.inbox))
	}
	// Once the user has been in it and left, the clock starts again.
	press(w, keyCtrlQ, keyLeft)
	w.markSeen(time.Now().Add(-longAgo))
	press(w, keyRight)
	w.suggest(time.Now())
	if got := suggestions(w); len(got) != 1 || got[0].idle != claude {
		t.Errorf("after a visit, %d suggestions", len(got))
	}
}

func TestSuggestionInTheInbox(t *testing.T) {
	open := func(t *testing.T) (*workspace, *project, Rect) {
		t.Helper()
		w, p := idleAPI(t)
		press(w, keyCtrlQ, tea.KeyPressMsg{Code: 'i', Text: "i"})
		if !w.inboxOpen {
			t.Fatal("the inbox did not open")
		}
		_, places := w.entries()
		if len(places) != 1 {
			t.Fatalf("%d entries", len(places))
		}
		entry := textIn(w, places[0])
		for _, want := range []string{"☾ claude · api", "idle for 2h, rest it?", " Rest ", " Keep "} {
			if !strings.Contains(entry, want) {
				t.Errorf("%q is not in the entry:\n%s", want, entry)
			}
		}
		return w, p, places[0]
	}

	t.Run("o rests it", func(t *testing.T) {
		w, p, _ := open(t)
		press(w, keyO)
		if len(w.limbo) != 1 || len(p.tabs) != 1 || len(w.inbox) != 0 {
			t.Errorf("%d resting, %d tabs, %d notes", len(w.limbo), len(p.tabs), len(w.inbox))
		}
	})
	t.Run("x keeps it", func(t *testing.T) {
		w, p, _ := open(t)
		press(w, keyX)
		if !p.tabs[0].kept || len(w.inbox) != 0 || len(p.tabs) != 2 {
			t.Errorf("kept %v, %d notes, %d tabs", p.tabs[0].kept, len(w.inbox), len(p.tabs))
		}
	})
	t.Run("enter goes to it", func(t *testing.T) {
		w, p, _ := open(t)
		press(w, keyEnter)
		if p.active != 0 || !w.typing || w.inboxOpen || len(w.inbox) != 0 {
			t.Fatalf("active %d, typing %v, open %v, %d notes", p.active, w.typing, w.inboxOpen, len(w.inbox))
		}
		now := time.Now()
		w.markSeen(now)
		if !p.tabs[0].seen.Equal(now) {
			t.Error("going to it is not a visit")
		}
	})
	t.Run("its Rest", func(t *testing.T) {
		w, p, at := open(t)
		rest, _ := suggestButtons(at)
		if got := textIn(w, rest); got != " Rest " {
			t.Fatalf("the button reads %q at %v", got, rest)
		}
		click(w, rest.X+1, rest.Y)
		if len(w.limbo) != 1 || len(p.tabs) != 1 || len(w.inbox) != 0 {
			t.Errorf("%d resting, %d tabs, %d notes", len(w.limbo), len(p.tabs), len(w.inbox))
		}
	})
	t.Run("its Keep", func(t *testing.T) {
		w, p, at := open(t)
		_, keep := suggestButtons(at)
		if got := textIn(w, keep); got != " Keep " {
			t.Fatalf("the button reads %q at %v", got, keep)
		}
		click(w, keep.X+1, keep.Y)
		if !p.tabs[0].kept || len(w.inbox) != 0 || len(p.tabs) != 2 {
			t.Errorf("kept %v, %d notes, %d tabs", p.tabs[0].kept, len(w.inbox), len(p.tabs))
		}
	})
	// Taken away any other way, it is kept too, or it would be back at once.
	t.Run("its ×", func(t *testing.T) {
		w, p, at := open(t)
		x := entryCross(at)
		click(w, x.X+1, x.Y)
		w.suggest(time.Now())
		if !p.tabs[0].kept || len(w.inbox) != 0 {
			t.Errorf("kept %v, %d notes", p.tabs[0].kept, len(w.inbox))
		}
	})
	t.Run("clear all", func(t *testing.T) {
		w, p, _ := open(t)
		press(w, tea.KeyPressMsg{Code: 'c', Text: "c"})
		w.suggest(time.Now())
		if !p.tabs[0].kept || len(w.inbox) != 0 {
			t.Errorf("kept %v, %d notes", p.tabs[0].kept, len(w.inbox))
		}
	})
}

func TestSuggestionLeaves(t *testing.T) {
	for _, c := range []struct {
		name string
		do   func(w *workspace, p *project)
	}{
		{"the user goes into the tab", func(w *workspace, _ *project) { press(w, keyCtrlQ, keyLeft) }},
		{"an agent of it starts working", func(_ *workspace, p *project) { p.tabs[0].current().state = stateWorking }},
		{"an agent of it gets news", func(w *workspace, p *project) { tell(w, p.tabs[0].current(), stateDone) }},
		{"the tab is closed", func(w *workspace, p *project) { w.closeTab(p, 0) }},
		{"the tab is rested", func(w *workspace, p *project) { w.rest(p, 0) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			w, p := idleAPI(t)
			c.do(w, p)
			w.dropStaleNotes()
			if got := suggestions(w); len(got) != 0 {
				t.Errorf("%d suggestions left", len(got))
			}
			if w.banner != nil && w.banner.idle != nil {
				t.Error("the balloon still asks")
			}
		})
	}
	t.Run("the news stays", func(t *testing.T) {
		w, p := idleAPI(t)
		agent := p.tabs[0].current()
		tell(w, agent, stateDone)
		w.dropStaleNotes()
		if len(w.inbox) != 1 || w.inbox[0].from != agent {
			t.Errorf("%d notes", len(w.inbox))
		}
	})
}

// readTabs opens a project of a claude, a codex and a claude tab, the last in
// sight, whose screens are read and quiet, all last seen long ago.
func readTabs(t *testing.T) (*workspace, *[]*statusPane, *project) {
	t.Helper()
	testRules(t)
	w, opened := statusWorkspace()
	press(w, keyEnter, keyCtrlQ, keyT, keyCtrlQ, keyT)
	for i, c := range []string{"claude", "codex", "claude"} {
		(*opened)[i].command, (*opened)[i].screen = c, "IDLE"
	}
	w.View() // notes what they run
	w.markSeen(time.Now().Add(-longAgo))
	return w, opened, w.projects[0]
}

// idleNews is readTabs where the agents of the first two tabs are done, and the
// user has not been back to them: their news keeps their tabs from being asked
// about.
func idleNews(t *testing.T) (*workspace, *project) {
	t.Helper()
	w, _, p := readTabs(t)
	for _, tab := range p.tabs[:2] {
		agent := tab.current()
		agent.state, agent.done = stateIdle, true
		w.addNote(agent, stateDone, time.Now())
	}
	w.Update(statusMsg{time.Now()})
	if len(w.inbox) != 2 || len(suggestions(w)) != 0 {
		t.Fatalf("%d notes, %d suggestions", len(w.inbox), len(suggestions(w)))
	}
	return w, p
}

// News let go of unread starts the time of its tab again, as a visit would, but
// does not keep it: the question comes once that time has passed.
func TestDismissedNewsStartsTheTimeAgain(t *testing.T) {
	later := func(t *testing.T, w *workspace, want ...*tab) {
		t.Helper()
		w.Update(statusMsg{time.Now()})
		if got := suggestions(w); len(got) != 0 {
			t.Fatalf("the next read asks about %d tabs", len(got))
		}
		w.Update(statusMsg{time.Now().Add(w.restAfter + time.Minute)})
		var got []*tab
		for _, n := range suggestions(w) {
			got = append(got, n.idle)
		}
		if !slices.Equal(got, want) {
			t.Errorf("after %v, asked about %d tabs, not %d", w.restAfter, len(got), len(want))
		}
	}
	t.Run("clear all", func(t *testing.T) {
		w, p := idleNews(t)
		w.openInbox()
		press(w, tea.KeyPressMsg{Code: 'c', Text: "c"})
		if len(w.inbox) != 0 || p.tabs[0].kept || p.tabs[1].kept {
			t.Fatalf("%d notes, kept %v %v", len(w.inbox), p.tabs[0].kept, p.tabs[1].kept)
		}
		later(t, w, p.tabs[0], p.tabs[1])
	})
	t.Run("x on one", func(t *testing.T) {
		w, p := idleNews(t)
		w.openInbox()
		press(w, keyX) // the newest, of the codex tab
		if len(w.inbox) != 1 || w.inbox[0].from != p.tabs[0].current() || p.tabs[1].kept {
			t.Fatalf("%d notes, kept %v", len(w.inbox), p.tabs[1].kept)
		}
		later(t, w, p.tabs[1]) // the other has news still
	})
}

// On a screen of 80 columns the question is whole, in its short form; on a
// wider one it keeps the long one (see TestIdleTabIsSuggestedOnce).
func TestQuestionIsWholeOnANarrowScreen(t *testing.T) {
	w, _ := idleAPI(t)
	w.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	reveal(w)
	if got := balloon(w); !strings.Contains(got, "idle 2h, rest it?") || strings.Contains(got, "…") {
		t.Errorf("the balloon reads:\n%s", got)
	}
	w.openInbox()
	_, places := w.entries()
	if len(places) != 1 {
		t.Fatalf("%d entries", len(places))
	}
	if got := textIn(w, places[0]); !strings.Contains(got, "idle 2h, rest it?") || strings.Contains(got, "…") {
		t.Errorf("the entry reads:\n%s", got)
	}
}

// A question does not take the balloon from news: it waits in the inbox.
func TestSuggestionLeavesTheBalloonToNews(t *testing.T) {
	t.Run("on the same read", func(t *testing.T) {
		w, opened, p := readTabs(t)
		(*opened)[1].screen = "WAITING" // codex, out of sight
		w.Update(statusMsg{time.Now()})
		if got := suggestions(w); len(got) != 1 || got[0].idle != p.tabs[0] {
			t.Fatalf("%d suggestions", len(got))
		}
		if w.banner == nil || w.banner.from != p.tabs[1].current() {
			t.Fatalf("the balloon does not show the news (a question: %v)", w.banner != nil && w.banner.idle != nil)
		}
		reveal(w)
		if got := balloon(w); !strings.Contains(got, "codex needs you") || strings.Contains(got, "rest it?") {
			t.Errorf("the balloon reads:\n%s", got)
		}
	})
	t.Run("while news shows", func(t *testing.T) {
		w, _, p := agentTabs(t, "claude", "codex", "claude") // the last in sight
		w.markSeen(time.Now().Add(-longAgo))
		codex := p.tabs[1].current()
		tell(w, codex, stateDone)
		reveal(w)
		w.suggest(time.Now()) // about the first
		if got := suggestions(w); len(got) != 1 || got[0].idle != p.tabs[0] {
			t.Fatalf("%d suggestions", len(got))
		}
		if w.banner == nil || w.banner.from != codex || w.bannerFrame < bannerFrames {
			t.Fatalf("the balloon does not show the news (a question: %v), frame %d",
				w.banner != nil && w.banner.idle != nil, w.bannerFrame)
		}
		if got := balloon(w); !strings.Contains(got, "codex is done") || !strings.Contains(got, "+1 more") {
			t.Errorf("the balloon reads:\n%s", got)
		}
	})
}

// News and suggestions share the inbox, and each opens as its kind does.
func TestAgentNewsStillWorks(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex", "claude") // the last in sight
	p.title = "api"
	w.markSeen(time.Now().Add(-longAgo))
	codex := p.tabs[1].current()
	tell(w, codex, stateDone)
	w.suggest(time.Now()) // about the first: the second has news
	if len(w.inbox) != 2 || len(suggestions(w)) != 1 {
		t.Fatalf("%d notes, %d suggestions", len(w.inbox), len(suggestions(w)))
	}
	w.openInbox()
	list, places := w.entries()
	if len(list) != 2 || list[0].idle != p.tabs[0] || list[1].from != codex {
		t.Fatalf("the newest is not the suggestion: %d entries", len(list))
	}
	if got := textIn(w, places[0]); !strings.Contains(got, "☾ claude · api") || !strings.Contains(got, " Keep ") {
		t.Errorf("the suggestion reads:\n%s", got)
	}
	if got := textIn(w, places[1]); !strings.Contains(got, "#2 codex is done") || strings.Contains(got, " Keep ") {
		t.Errorf("the news reads:\n%s", got)
	}

	press(w, keyEnter) // the suggestion: into its tab
	if p.active != 0 || w.inboxOpen || len(w.inbox) != 1 || w.inbox[0].from != codex {
		t.Fatalf("active %d, open %v, %d notes", p.active, w.inboxOpen, len(w.inbox))
	}
	w.openInbox()
	press(w, keyEnter) // the news: to its agent
	if p.active != 1 || w.focused() != codex || len(w.inbox) != 0 {
		t.Errorf("active %d, %d notes", p.active, len(w.inbox))
	}
	if len(w.limbo) != 0 {
		t.Errorf("%d resting", len(w.limbo))
	}
}

func TestLimboFooterChangesTheSetting(t *testing.T) {
	w, _, _ := agentTabs(t, "claude")
	press(w, keyCtrlQ, keyShiftO)
	footer := func() string {
		r := w.limboListRect()
		return strings.TrimSpace(textIn(w, Rect{X: r.X + 1, Y: r.Y + r.H - 3, W: r.W - 2, H: 1}))
	}
	if got := footer(); got != "auto-rest: ask after 2h ‹›" {
		t.Fatalf("the footer reads %q", got)
	}
	less, more := w.restArrows()
	if textIn(w, less) != "‹" || textIn(w, more) != "›" {
		t.Fatalf("the arrows read %q and %q", textIn(w, less), textIn(w, more))
	}
	if !w.onIcon(more.X, more.Y) {
		t.Error("no hand over ›")
	}
	click(w, more.X, more.Y)
	if w.restAfter != 4*time.Hour || footer() != "auto-rest: ask after 4h ‹›" || !w.limboOpen {
		t.Fatalf("› gives %v, %q, open %v", w.restAfter, footer(), w.limboOpen)
	}
	press(w, keyLeft)
	if w.restAfter != 2*time.Hour || footer() != "auto-rest: ask after 2h ‹›" {
		t.Fatalf("← gives %v, %q", w.restAfter, footer())
	}
	press(w, keyLeft, keyLeft)
	if w.restAfter != 0 || footer() != "auto-rest: off ‹›" {
		t.Fatalf("off reads %q", footer())
	}
	less, _ = w.restArrows()
	click(w, less.X, less.Y)
	if w.restAfter != 8*time.Hour {
		t.Errorf("‹ from off gives %v", w.restAfter)
	}
	press(w, keyRight)
	if w.restAfter != 0 || !w.limboOpen {
		t.Errorf("→ from 8h gives %v, open %v", w.restAfter, w.limboOpen)
	}
}
