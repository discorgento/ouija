// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

var (
	keyZ         = tea.KeyPressMsg{Code: 'z', Text: "z"}
	keyShiftUp   = tea.KeyPressMsg{Code: tea.KeyUp, Mod: tea.ModShift}
	keyShiftDown = tea.KeyPressMsg{Code: tea.KeyDown, Mod: tea.ModShift}
)

// last is the size a terminal was given last.
func last(p *terminalFake) [2]int { return p.sizes[len(p.sizes)-1] }

func TestZoomShowsOneTerminalAlone(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyS, keyCtrlQ)
	first, second := (*opened)[0], (*opened)[1]
	first.screen, second.screen = "the first", "the second"
	whole := inside(w.paneBoxes(1)[0])
	half := last(first)

	press(w, keyZ)
	if got := last(second); got != [2]int{whole.W, whole.H} {
		t.Errorf("zoomed size %v, want %dx%d", got, whole.W, whole.H)
	}
	shows(t, w, "the second", "(zoom, +1)")
	if strings.Contains(text(w), "the first") {
		t.Errorf("the other one shows:\n%s", text(w))
	}
	// The focus takes the zoom with it.
	press(w, keyTab)
	shows(t, w, "the first")
	if got := last(first); got != [2]int{whole.W, whole.H} {
		t.Errorf("focused size %v", got)
	}
	// A click types into the one in sight.
	click(w, whole.X+1, whole.Y+1)
	if !w.typing || w.projects[0].current().focus != 0 {
		t.Errorf("typing %v, focus %d", w.typing, w.projects[0].current().focus)
	}
	w.Update(tea.KeyPressMsg{Code: 'z', Mod: tea.ModAlt | tea.ModShift})
	shows(t, w, "the first", "the second")
	if got := last(first); got != half {
		t.Errorf("size %v, want %v", got, half)
	}
	// A split ends it, and a tab with one terminal has none.
	press(w, keyCtrlQ, keyZ, keyS)
	if w.projects[0].current().zoom {
		t.Error("zoomed after a split")
	}
	press(w, keyCtrlQ, keyT, keyCtrlQ, keyZ)
	if w.projects[0].current().zoom {
		t.Error("zoomed with one terminal")
	}
}

func TestHiddenSidebarSaysWhoWaits(t *testing.T) {
	testRules(t)
	w, opened := statusWorkspace()
	w.Update(tea.WindowSizeMsg{Width: railMinWidth - 1, Height: 30}) // no rail
	press(w, keyEnter, keyCtrlQ, keyN, keyCtrlQ, keyB)
	shows(t, w, " » ")
	if strings.Contains(text(w), "! 1") {
		t.Fatal("nobody waits")
	}
	(*opened)[0].command, (*opened)[0].screen = "claude", "WAITING"
	read(w, 0)
	shows(t, w, "» ! 1", "1 sh ⚑ ×")
	clickOn(t, w, "! 1", 1)
	if w.collapsed {
		t.Error("a click on the count did not show the sidebar")
	}
}

func TestProjectsMove(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyN, keyCtrlQ, keyN, keyCtrlQ)
	for i, dir := range []string{"/code/a", "/code/b", "/code/c"} {
		(*opened)[i].dir = dir
	}
	w.View()
	names := func() (all []string) {
		for _, p := range w.projects {
			all = append(all, w.name(p))
		}
		return all
	}
	press(w, keyShiftUp)
	if got := names(); !slices.Equal(got, []string{"a", "c", "b"}) || w.cursor != 2 {
		t.Fatalf("up: %q, cursor %d", got, w.cursor)
	}
	press(w, tea.KeyPressMsg{Code: 'k', Text: "K"}, keyShiftUp)
	if got := names(); !slices.Equal(got, []string{"c", "a", "b"}) || w.cursor != 1 {
		t.Fatalf("to the top: %q, cursor %d", got, w.cursor)
	}
	press(w, keyShiftDown)
	if got := names(); !slices.Equal(got, []string{"a", "c", "b"}) || w.cursor != 2 {
		t.Errorf("down: %q, cursor %d", got, w.cursor)
	}
	press(w, keyUp, keyUp, keyShiftUp) // on the button
	if got := names(); !slices.Equal(got, []string{"a", "c", "b"}) {
		t.Errorf("from the button: %q", got)
	}
}

// The list shows the last thing asked of each agent, whichever it is.
func TestAgentsShowWhatWasAsked(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter)
	p := (*opened)[0]
	say := func(s string) {
		for _, r := range s {
			press(w, tea.KeyPressMsg{Code: r, Text: string(r)})
		}
	}
	say("cd /code/my shop") // to the shell: not a task
	press(w, keyEnter)
	p.dir, p.command = startDir, "codex"
	w.View()
	want := func(task string) {
		t.Helper()
		list := []string{"▾ start", "└─ ● #1 codex"}
		if task != "" {
			list = append(list, task)
		}
		if got := listed(w); !slices.Equal(got, list) {
			t.Errorf("the agents list is %q, want %q", got, list)
		}
	}
	want("")
	say("fix the cartt")
	press(w, tea.KeyPressMsg{Code: tea.KeyBackspace})
	want("") // not sent yet
	press(w, keyEnter)
	want("fix the cart")
	// Answers and commands to the agent keep the task.
	for _, line := range []string{"y", "Yes", "12", "/model gpt five"} {
		say(line)
		press(w, keyEnter)
	}
	say("oi") // short, and still asked of it
	press(w, keyEnter)
	want("oi")
	say("fix the cart")
	press(w, keyEnter)
	say("forget this line")
	press(w, keyEsc, keyEnter)
	want("fix the cart")
	w.Update(tea.PasteMsg{Content: "now\nthe header"})
	press(w, keyEnter)
	want("now the header")
	say(strings.Repeat("long ", maxDraft))
	if got := len(w.focused().draft); got != maxDraft {
		t.Errorf("a draft of %d", got)
	}
	clickOn(t, w, "now the header", 1)
	if !w.typing {
		t.Error("a click on the task did not go to the agent")
	}
	// Another program in the terminal starts over.
	p.command = "claude"
	w.View()
	if got := listed(w); len(got) != 2 {
		t.Errorf("the task stayed: %q", got)
	}
}

// However the message gets in, by the terminal's paste or by the agent's own,
// it shows; and so does one that starts with a path.
func TestPastedMessagesShow(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter)
	(*opened)[0].command = "claude"
	w.View()
	for content, want := range map[string]string{
		"review this\ndiff\n":            "review this diff",
		"/home/someone/shop/cart.go bug": "/home/someone/shop/cart.go bug",
		strings.Repeat("log ", maxDraft): strings.TrimSpace(strings.Repeat("log ", maxDraft/4)),
	} {
		w.focused().task = ""
		w.Update(tea.PasteMsg{Content: content})
		press(w, keyEnter)
		if got := w.focused().task; got != want {
			t.Errorf("pasted %.20q: task %q", content, got)
		}
	}
	w.focused().task = "kept"
	w.Update(tea.PasteMsg{Content: "/compact now"})
	press(w, keyEnter)
	if got := w.focused().task; got != "kept" {
		t.Errorf("a command replaced the task: %q", got)
	}
}

// promptFake is a fake terminal whose screen shows a message being written.
type promptFake struct {
	terminalFake
	prompt string
}

func (p *promptFake) Prompt() string { return p.prompt }

// A message the agent pasted by itself, which ouija never got, is read from its
// screen.
func TestTaskIsReadFromTheScreen(t *testing.T) {
	w, _ := testWorkspace()
	p := &promptFake{}
	w.start = func([]string, string, int, int, chan<- struct{}) paneView { return p }
	press(w, keyEnter)
	p.command = "opencode"
	w.View()
	paste := tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl}
	send := func(shown string, keys ...tea.KeyPressMsg) string {
		p.prompt = shown
		press(w, append(keys, keyEnter)...)
		return w.focused().task
	}
	for _, c := range []struct {
		name, shown, want string
		keys              []tea.KeyPressMsg
	}{
		{"pasted by a click", "review the cart", "review the cart", nil},
		{"pasted with ctrl+v", "fix the header", "fix the header", []tea.KeyPressMsg{paste}},
		{"typed, then pasted", "see this bug", "see this bug", []tea.KeyPressMsg{{Code: 's', Text: "see"}, paste}},
		{"nothing to read", "", unread, []tea.KeyPressMsg{paste}},
		{"the screen shows something else", "Ask anything", "hi there", []tea.KeyPressMsg{{Code: 'h', Text: "hi there"}}},
		{"a command", "/models", "hi there", nil},
	} {
		if got := send(c.shown, c.keys...); got != c.want {
			t.Errorf("%s: task %q, want %q", c.name, got, c.want)
		}
	}
	w.focused().state = stateWaiting
	if got := send("1. Yes"); got != "hi there" {
		t.Errorf("an answer became the task: %q", got)
	}
}

// These screens are written by hand after what agents show.
func TestPromptAt(t *testing.T) {
	for _, c := range []struct {
		name, screen, want string
		x                  int
	}{
		{"a bar at the side", "  answer\n\n  ┃\n  ┃  fix the cart|\n  ┃\n  ┃  Code · Model", "fix the cart", 0},
		{"two lines of it", "  ┃\n  ┃  fix the cart\n  ┃  and the header|", "fix the cart and the header", 0},
		{"a sign", "● Done.\n──────\n❯ run the tests|", "run the tests", 0},
		{"wrapped after the sign", "──────\n❯ run all of\n  the tests|", "run all of the tests", 0},
		{"in a box", "╭────╮\n > hi|    │", "hi", 0},
		{"text far to the right", "  ┃  hi|          Context 3%", "hi", 0},
		{"nothing written", "  ┃\n  ┃  |Ask anything", "", 0},
	} {
		lines := strings.Split(c.screen, "\n")
		for y, l := range lines {
			if before, after, ok := strings.Cut(l, "|"); ok {
				lines[y] = before + after
				if got := promptAt(lines, ansi.StringWidth(before), y); got != c.want {
					t.Errorf("%s: %q, want %q", c.name, got, c.want)
				}
				break
			}
		}
	}
}
