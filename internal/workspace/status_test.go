// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
)

// statusPane is a fake terminal whose screen can be read.
type statusPane struct {
	terminalFake
	title      string
	inProgress bool
	calls      uint64
	said       state
	saying     bool
}

func (p *statusPane) Said() (state, bool) { return p.said, p.saying }
func (p *statusPane) ForgetSaid()         { p.said, p.saying = 0, false }

func (p *statusPane) Calls() uint64 { return p.calls }

func (p *statusPane) InProgress() bool { return p.inProgress }
func (p *statusPane) ResetSignals()    {}

func (p *statusPane) Screen() []string     { return strings.Split(p.screen, "\n") }
func (p *statusPane) ProgramTitle() string { return p.title }

// testRules makes a screen show its state by naming it, for one test.
func testRules(t *testing.T) {
	t.Helper()
	old := screenRules
	t.Cleanup(func() { screenRules = old })
	one := func(s string) []*regexp.Regexp { return patterns(s) }
	screenRules = rules{lines: 3, waiting: one("WAITING"), working: one("WORKING"), idle: one("IDLE")}
}

// listed are the lines of the agents list, with single spaces.
func listed(w *workspace) (lines []string) {
	rows := strings.Split(text(w), "\n")
	above := strings.Join(rows[:max(len(rows)-footRows, 0)], "\n") // the logo is under the list
	_, after, _ := strings.Cut(above, "AGENTS")
	for _, l := range strings.Split(after, "\n")[1:] {
		if side := ansi.Truncate(l, w.layout().side.W, ""); strings.TrimSpace(side) != "" {
			lines = append(lines, strings.Join(strings.Fields(side), " "))
		}
	}
	return lines
}

func lists(t *testing.T, w *workspace, wants ...string) {
	t.Helper()
	got := listed(w)
	for _, want := range wants {
		if !slices.Contains(got, want) {
			t.Errorf("the agents list misses %q: %q", want, got)
		}
	}
}

// branchLine is the plain line of the first project's card that has the markers.
func branchLine(w *workspace) string { return strings.Split(text(w), "\n")[listRow+2] }

// statusWorkspace is a workspace whose terminals' screens can be read.
func statusWorkspace() (*workspace, *[]*statusPane) {
	opened := &[]*statusPane{}
	w, _ := testWorkspace()
	w.start = func(argv []string, dir string, _, _ int, _ chan<- struct{}) paneView {
		p := &statusPane{terminalFake: terminalFake{argv: argv, startDir: dir, dir: dir}}
		*opened = append(*opened, p)
		return p
	}
	return w, opened
}

// read sends a tick, at that long after the start of the test.
func read(w *workspace, at time.Duration) bool {
	_, cmd := w.Update(statusMsg{time.Unix(0, 0).Add(at)})
	return cmd != nil
}

func TestDetect(t *testing.T) {
	testRules(t)
	for _, c := range []struct {
		name, screen string
		want         state
	}{
		{"waiting", "WAITING", stateWaiting},
		{"working", "WORKING", stateWorking},
		{"idle", "IDLE", stateIdle},
		{"waiting comes first", "IDLE\nWORKING\nWAITING", stateWaiting},
		{"working comes before idle", "IDLE\nWORKING", stateWorking},
		{"unknown screen", "something else", stateRunning},
		{"empty screen", "", stateRunning},
		{"far above the bottom", "WAITING\n1\n2\n3", stateRunning},
		{"blank lines below do not count", "WAITING\n1\n2\n \n\n", stateWaiting},
	} {
		if got := detect(strings.Split(c.screen, "\n")); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}

func TestStateLeavesWorkingAfterItHolds(t *testing.T) {
	term := &terminal{}
	for i, step := range []struct {
		at         time.Duration
		seen, want state
	}{
		{0, stateWorking, stateWorking},
		{200, stateIdle, stateWorking},
		{1000, stateIdle, stateWorking},
		{1200, stateIdle, stateIdle},
		{1400, stateWorking, stateWorking},
		{1600, stateWaiting, stateWaiting}, // at once
		{1800, stateIdle, stateIdle},       // only "working" is held
		{2000, stateWorking, stateWorking},
		{2200, stateIdle, stateWorking},
		{3000, stateRunning, stateWorking}, // another state starts over
		{3800, stateRunning, stateWorking},
		{4000, stateRunning, stateRunning},
		{5000, stateWorking, stateWorking},
		{5200, stateIdle, stateWorking},
		{5400, stateWorking, stateWorking}, // it was a flicker
		{6400, stateIdle, stateWorking},
	} {
		term.observe(step.seen, time.Unix(0, 0).Add(step.at*time.Millisecond))
		if term.state != step.want {
			t.Fatalf("step %d: got %d, want %d", i, term.state, step.want)
		}
	}
}

func TestWorkspaceShowsWhatAgentsDo(t *testing.T) {
	testRules(t)
	w, opened := statusWorkspace()
	press(w, keyEnter)
	p := (*opened)[0]
	p.command, p.screen = "claude", "IDLE"
	read(w, 0)
	lists(t, w, "└─ ● #1 claude idle")
	shows(t, w, "1 ● claude ⚑ ×")
	p.screen = "WORKING"
	read(w, time.Second)
	lists(t, w, "└─ "+spinner[w.spin%len(spinner)]+" #1 claude working")
	p.screen = "WAITING"
	read(w, 2*time.Second)
	lists(t, w, "└─ ! #1 claude waiting")
	shows(t, w, "1 ! claude ⚑ ×")
	if !strings.Contains(branchLine(w), "!") || strings.Contains(nameLine(w), "!") {
		t.Errorf("card %q, %q", nameLine(w), branchLine(w))
	}
}

// nameLine is the plain name line of the first project's card.
func nameLine(w *workspace) string { return strings.Split(text(w), "\n")[listRow+1] }

func TestCardMarksAWaitingAgentOnce(t *testing.T) {
	testRules(t)
	w, opened := statusWorkspace()
	press(w, keyEnter)
	p := (*opened)[0]
	p.command = "claude"
	for _, screen := range []string{"IDLE", "WORKING", "", "WAITING", "IDLE"} {
		p.screen = screen
		w.projects[0].tabs[0].terms[0].forget()
		read(w, 0)
		card := nameLine(w) + branchLine(w)
		if got := strings.Count(card, "!"); (got == 1) != (screen == "WAITING") || got > 1 {
			t.Errorf("%q: card %q", screen, card)
		}
	}
}

func TestTabShowsItsHighestState(t *testing.T) {
	testRules(t)
	w, opened := statusWorkspace()
	press(w, keyEnter, keyCtrlQ, keyS, keyCtrlQ, keyS)
	set := func(i int, command, screen string) {
		(*opened)[i].command, (*opened)[i].screen = command, screen
	}
	set(0, "claude", "")
	set(1, "codex", "IDLE")
	set(2, "", "") // a shell
	read(w, 0)
	shows(t, w, "1 ● sh +2 ⚑ ×")
	set(0, "claude", "WORKING")
	read(w, 0)
	shows(t, w, "1 "+spinner[w.spin%len(spinner)]+" sh +2 ⚑ ×")
	set(1, "codex", "WAITING")
	read(w, 0)
	shows(t, w, "1 ! sh +2 ⚑ ×")
}

func TestHiddenTabsAndProjectsChangeState(t *testing.T) {
	testRules(t)
	w, opened := statusWorkspace()
	press(w, keyEnter, keyCtrlQ, keyT, keyCtrlQ, keyN, keyCtrlQ)
	hidden := (*opened)[0]
	hidden.command, hidden.screen = "claude", "WAITING"
	read(w, 0)
	if got := w.projects[0].tabs[0].terms[0].state; got != stateWaiting {
		t.Fatalf("state %d", got)
	}
	lists(t, w, "└─ ! #1 claude waiting")
}

func TestReadingStopsWithNoAgent(t *testing.T) {
	testRules(t)
	w, opened := statusWorkspace()
	press(w, keyEnter)
	if w.reading {
		t.Fatal("reading with no agent")
	}
	p := (*opened)[0]
	p.command, p.screen = "claude", "WORKING"
	if _, cmd := w.Update(redrawMsg{}); cmd == nil || !w.reading {
		t.Fatal("an agent started and nothing reads it")
	}
	if !read(w, 0) || !w.reading {
		t.Fatal("the reading stopped with an agent running")
	}
	p.exited = true
	if read(w, time.Second) || w.reading {
		t.Fatal("still reading with no agent")
	}
	if got := w.projects[0].tabs[0].terms[0].state; got != stateRunning {
		t.Errorf("an ended terminal keeps the state %d", got)
	}
}

func TestStateIsDroppedWithTheCommand(t *testing.T) {
	testRules(t)
	w, opened := statusWorkspace()
	press(w, keyEnter)
	p := (*opened)[0]
	p.command, p.screen = "claude", "WORKING"
	read(w, 0)
	p.command = "codex"
	w.View()
	if got := w.projects[0].tabs[0].terms[0].state; got != stateRunning {
		t.Errorf("state %d", got)
	}
}

func TestEndedAndOtherTerminalsLookAsBefore(t *testing.T) {
	testRules(t)
	w, opened := statusWorkspace()
	press(w, keyEnter)
	p := (*opened)[0]
	p.command, p.screen = "vim", "WAITING"
	read(w, 0)
	shows(t, w, "● vim", "1 vim ⚑ ×", "none running")
	p.command, p.exited = "claude", true
	read(w, 0)
	shows(t, w, "○ claude (exited)", "1 ○ claude ⚑ ×", "none running")
	if strings.Contains(nameLine(w), "!") {
		t.Errorf("card %q", nameLine(w))
	}
}

func TestMarkerStandsStillWithoutMotion(t *testing.T) {
	old := theme.NoMotion
	t.Cleanup(func() { theme.NoMotion = old })
	theme.NoMotion = true
	w, _ := testWorkspace()
	var got []string
	for w.spin = range 3 {
		glyph, _ := w.marker("claude", stateWorking)
		got = append(got, glyph)
	}
	if !slices.Equal(got, []string{stillWorking, stillWorking, stillWorking}) {
		t.Errorf("got %q", got)
	}
}

// These screens are written by hand after what agents show; they are not
// captures.
func TestScreenRules(t *testing.T) {
	for _, c := range []struct {
		screen string
		want   state
	}{
		{" Do you want to proceed?\n ❯ 1. Yes\n   2. No\n\n Esc to cancel", stateWaiting},
		{"› 1. Yes, allow once", stateWaiting},
		{"Enter to select · ↑/↓ to navigate · Esc to cancel", stateWaiting},
		{"△ Permission required\n  Allow once   Allow always   Reject", stateWaiting},
		{"Allow this command? (y/n)", stateWaiting},
		{"❯ 1. Resume\n  2. Start a new conversation\n\n Enter to confirm · Esc to resume", stateWaiting},
		{"Type y or n to answer a (y/n) question.", stateRunning},
		{"✻ Thinking… (esc to interrupt)\n❯ \n", stateWorking},
		{"❯ \n  ⏵⏵ auto mode on (shift+tab to cycle) · esc to interrupt", stateWorking},
		{"⬝⬝⬝ esc interrupt          ctrl+p commands", stateWorking},
		{"❯ \n  ? for shortcuts", stateIdle},
		{"● The footer says esc to interrupt while it works.\n❯ ", stateRunning},
		{"❯ 1. add free shipping\n● Done.", stateRunning},
		{"● API Error: 500 overloaded\n❯ \n  ? for shortcuts", stateFailed},
		{"  ⎿  API Error: 529\n❯ ", stateFailed},
		{"■ stream error: disconnected\n› ", stateFailed},
		{"  ⎿  API Error: 529\n✻ Retrying (esc to interrupt)", stateWorking},
		{"  ⎿  API Error: 529\n● Done.\n❯ \n  ? for shortcuts", stateIdle},
		{"● I handle the API Error case.\n❯ ", stateRunning},
		// A question quoted in what the agent printed, above the line that says
		// it works, is not one.
		{"● Bash(sed 's/x/return \"Permission required\"/')\n  Running…\n❯ \n  ⏵⏵ auto mode on · esc to interrupt", stateWorking},
		{"  ❯ 1. Yes\n✻ Thinking… (esc to interrupt)", stateWorking},
		{"✻ Thinking… (esc to interrupt)\n Do you want to proceed?\n ❯ 1. Yes", stateWaiting},
	} {
		if got := detect(strings.Split(c.screen, "\n")); got != c.want {
			t.Errorf("%q: got %d, want %d", c.screen, got, c.want)
		}
	}
}

func TestObserveTellsTheNews(t *testing.T) {
	term := &terminal{asked: true}
	for i, step := range []struct {
		at         time.Duration
		seen, news state
		shown      state
	}{
		{0, stateIdle, stateRunning, stateIdle}, // nothing was being done
		{1000, stateWorking, stateRunning, stateWorking},
		{2000, stateRunning, stateRunning, stateWorking}, // not held yet
		{3000, stateRunning, stateDone, stateDone},
		{4000, stateIdle, stateRunning, stateDone}, // told once, and it stays
		{5000, stateWaiting, stateWaiting, stateWaiting},
		{6000, stateWaiting, stateRunning, stateWaiting},
		{7000, stateIdle, stateRunning, stateIdle}, // it was not working
	} {
		news := term.observe(step.seen, time.Unix(0, 0).Add(step.at*time.Millisecond))
		if news != step.news || term.shown() != step.shown {
			t.Fatalf("step %d: news %d, shown %d", i, news, term.shown())
		}
	}
}

func TestDoneStaysUntilTheUserIsBack(t *testing.T) {
	testRules(t)
	w, opened := statusWorkspace()
	press(w, keyEnter, keyCtrlQ)
	p := (*opened)[0]
	p.command, p.screen = "claude", "WORKING"
	read(w, 0)
	w.projects[0].tabs[0].terms[0].asked = true
	p.screen = "IDLE"
	read(w, time.Second)
	if got := w.readStates(time.Unix(2, 0)); got != stateDone {
		t.Fatalf("news %d", got)
	}
	lists(t, w, "└─ ✓ #1 claude done")
	shows(t, w, "1 ✓ claude ⚑ ×")
	if !strings.Contains(branchLine(w), "✓") || strings.Contains(nameLine(w), "✓") {
		t.Errorf("card %q, %q", nameLine(w), branchLine(w))
	}
	press(w, keyDown) // still on the menu
	lists(t, w, "└─ ✓ #1 claude done")
	press(w, keyEnter)
	if strings.Contains(text(w), "done") || strings.Contains(branchLine(w), "✓") {
		t.Errorf("still done:\n%s", text(w))
	}
}

func TestSidebarTellsWorkAndErrors(t *testing.T) {
	w, opened := statusWorkspace()
	press(w, keyEnter, keyCtrlQ)
	p := (*opened)[0]
	p.command, p.screen = "claude", "✻ Thinking… (esc to interrupt)"
	read(w, 0)
	glyph := spinner[w.spin%len(spinner)]
	lists(t, w, "└─ "+glyph+" #1 claude working")
	if !strings.Contains(branchLine(w), glyph) {
		t.Errorf("working card %q", branchLine(w))
	}
	p.screen = "● API Error: 500"
	read(w, time.Second)
	if got := w.readStates(time.Unix(2, 0)); got != stateFailed {
		t.Fatalf("news %d", got)
	}
	lists(t, w, "└─ ✗ #1 claude error")
	shows(t, w, "1 ✗ claude ⚑ ×")
	if !strings.Contains(branchLine(w), "✗") {
		t.Errorf("failed card %q", branchLine(w))
	}
}

// Any agent is seen working by its screen moving, and done once it stops.
func TestMovingScreenMeansWorking(t *testing.T) {
	w, opened := statusWorkspace()
	press(w, keyEnter, keyCtrlQ)
	p := (*opened)[0]
	p.command = "codex"
	at := 0
	reads := func(n int, screen func(int) string) (news state) {
		for range n {
			at++
			p.screen = screen(at)
			news = max(news, w.readStates(time.Unix(0, 0).Add(time.Duration(at)*readEvery)))
		}
		return news
	}
	moving := func(i int) string { return fmt.Sprint("frame ", i) }
	still := func(int) string { return "a prompt" }
	term := w.projects[0].tabs[0].terms[0]

	// With nothing asked of it, its screen moving says nothing.
	if news := reads(warmup+2*burst, moving) + reads(2*recent, still); news != stateRunning || term.shown() != stateIdle {
		t.Fatalf("nothing asked: news %d, shown %d", news, term.shown())
	}
	term.forget()
	read(w, 0) // an agent again
	term.asked = true

	reads(warmup, moving)
	if term.state >= stateWorking {
		t.Fatalf("drawing itself: state %d", term.state)
	}
	reads(burst, moving)
	if term.state != stateWorking {
		t.Fatalf("moving: state %d", term.state)
	}
	if news := reads(2*recent, still); news != stateDone || term.shown() != stateDone {
		t.Fatalf("stopped: news %d, shown %d", news, term.shown())
	}
	// A clock that ticks every second is not work.
	reads(3*recent, func(i int) string { return fmt.Sprint("time ", i/5) })
	if term.state == stateWorking {
		t.Error("a clock counts as work")
	}
}

// Whatever the agent, a status line at the bottom that keeps changing is not
// work, while its spinner and its answer, above it, are.
func TestStatusLineAtTheBottomIsNotWork(t *testing.T) {
	w, opened := statusWorkspace()
	press(w, keyEnter, keyCtrlQ)
	p := (*opened)[0]
	p.command = "kimi" // no phrase of its own is known
	at := 0
	reads := func(n int, screen func(int) string) {
		for range n {
			at++
			p.screen = screen(at)
			w.readStates(time.Unix(0, 0).Add(time.Duration(at) * readEvery))
		}
	}
	rows := func(first, last string) string {
		body := strings.Repeat("a line of the conversation\n", 12)
		return "title\nbar\nbar\n" + first + "\n" + body + "> \n" + last + "\n\n"
	}
	term := w.projects[0].tabs[0].terms[0]
	reads(1, func(int) string { return "" })
	term.asked = true

	// Only the three lines at the bottom change, on every read.
	reads(warmup+4*recent, func(i int) string { return rows("answer", fmt.Sprint("cost $", i)) })
	if term.state == stateWorking {
		t.Fatalf("a status line counts as work: state %d", term.state)
	}
	// The answer above it moves: work.
	reads(3*burst, func(i int) string { return rows(fmt.Sprint("answer ", i), "cost $1") })
	if term.state != stateWorking {
		t.Errorf("an answer that grows is not seen: state %d", term.state)
	}
}

// An agent that animates the title of its terminal says by it whether it works,
// whatever it is and whatever else moves on its screen.
func TestSpinnerInTheTitleTellsTheWork(t *testing.T) {
	w, opened := statusWorkspace()
	press(w, keyEnter, keyCtrlQ)
	p := (*opened)[0]
	p.command = "someagent"
	withUserAgents(t, "someagent")
	at := 0
	reads := func(n int, title string, screen func(int) string) {
		for range n {
			at++
			p.title, p.screen = title, screen(at)
			w.readStates(time.Unix(0, 0).Add(time.Duration(at) * readEvery))
		}
	}
	quiet := func(int) string { return "a prompt" }
	term := w.projects[0].tabs[0].terms[0]
	reads(1, "", quiet)
	term.asked = true

	// The title spins: work, though the screen does not move.
	reads(3, "⠋ someagent", quiet)
	if term.state != stateWorking {
		t.Fatalf("spinning title: state %d", term.state)
	}
	// It stops spinning and its screen is still: the work is done.
	reads(4*recent, "✳ someagent", quiet)
	if term.state == stateWorking || term.shown() != stateDone {
		t.Errorf("title at rest: state %d, shown %d", term.state, term.shown())
	}
}

// A title at rest does not outweigh a screen that moves: some agents spin it
// only while they think, and not while their tools run.
func TestTitleAtRestLeavesTheScreenToTell(t *testing.T) {
	w, opened := statusWorkspace()
	press(w, keyEnter, keyCtrlQ)
	p := (*opened)[0]
	p.command = "claude"
	at := 0
	reads := func(n int, title string, screen func(int) string) {
		for range n {
			at++
			p.title, p.screen = title, screen(at)
			w.readStates(time.Unix(0, 0).Add(time.Duration(at) * readEvery))
		}
	}
	term := w.projects[0].tabs[0].terms[0]
	reads(1, "", func(int) string { return "" })
	term.asked = true

	reads(warmup, "⠋ claude", func(int) string { return "a prompt" })
	reads(4*recent, "✳ claude", func(i int) string { return fmt.Sprint("tool output ", i) })
	if term.state != stateWorking {
		t.Errorf("a tool that prints, after the title stopped: state %d", term.state)
	}
}

// An agent that calls for the user, with a bell or a notification, has
// finished or waits on them, though its screen keeps moving; once the user
// types, the screen tells again.
func TestACallForTheUserEndsTheWork(t *testing.T) {
	w, opened := statusWorkspace()
	press(w, keyEnter, keyCtrlQ)
	p := (*opened)[0]
	p.command = "kimi"
	at := 0
	reads := func(n int, screen func(int) string) {
		for range n {
			at++
			p.screen = screen(at)
			w.readStates(time.Unix(0, 0).Add(time.Duration(at) * readEvery))
		}
	}
	moving := func(i int) string { return fmt.Sprint("count ", i) }
	term := w.projects[0].tabs[0].terms[0]
	reads(1, func(int) string { return "" })
	term.asked = true

	reads(warmup+3*burst, moving)
	if term.state != stateWorking {
		t.Fatalf("moving: state %d", term.state)
	}
	p.calls++
	reads(4*recent, moving)
	if term.state == stateWorking || term.shown() != stateDone {
		t.Errorf("after the call: state %d, shown %d", term.state, term.shown())
	}
	if !term.activity.called {
		t.Errorf("the call is not kept")
	}
}

// An agent that sets its progress with OSC 9;4 says by it whether it works.
func TestProgressSequenceTellsTheWork(t *testing.T) {
	w, opened := statusWorkspace()
	press(w, keyEnter, keyCtrlQ)
	p := (*opened)[0]
	p.command = "claude"
	at := 0
	reads := func(n int, on bool, screen func(int) string) {
		for range n {
			at++
			p.inProgress, p.screen = on, screen(at)
			w.readStates(time.Unix(0, 0).Add(time.Duration(at) * readEvery))
		}
	}
	term := w.projects[0].tabs[0].terms[0]
	reads(1, false, func(int) string { return "" })
	term.asked = true

	reads(3, true, func(int) string { return "a prompt" })
	if term.state != stateWorking {
		t.Fatalf("in progress: state %d", term.state)
	}
	reads(4*recent, false, func(int) string { return "a prompt" })
	if term.state == stateWorking || term.shown() != stateDone {
		t.Errorf("progress cleared: state %d, shown %d", term.state, term.shown())
	}
}

func TestTitleWithoutASpinnerChangesNothing(t *testing.T) {
	for title, want := range map[string]bool{
		"⠋ Claude Code": true, "⠂ x": true, "✳ Claude Code": false, "": false, "vim": false,
		"a long title and only then ⠋": false,
	} {
		if got := titleSpins(title); got != want {
			t.Errorf("titleSpins(%q) = %v, want %v", title, got, want)
		}
	}
}

func TestTypingIsNotWork(t *testing.T) {
	w, opened := statusWorkspace()
	press(w, keyEnter)
	p := (*opened)[0]
	p.command = "codex"
	for i := range warmup + 2*recent {
		press(w, keyY)
		p.screen = strings.Repeat("y", i)
		read(w, time.Duration(i)*readEvery)
	}
	if got := w.projects[0].tabs[0].terms[0].state; got != stateIdle {
		t.Errorf("state %d", got)
	}
}

// With several agents, each one shows its own state, in the list and on its
// project's card, and the pressing ones are never hidden.
func TestEachAgentShowsItsState(t *testing.T) {
	testRules(t)
	w, opened := statusWorkspace()
	press(w, keyEnter, keyCtrlQ)
	for range 4 {
		press(w, keyT, keyCtrlQ)
	}
	for i, screen := range []string{"IDLE", "IDLE", "IDLE", "WORKING", "WAITING"} {
		(*opened)[i].command, (*opened)[i].screen = "claude", screen
	}
	(*opened)[1].command = "codex"
	read(w, 0)
	glyph := spinner[w.spin%len(spinner)]
	list := []string{"▾ start", "├─ ● #1 claude idle", "├─ ● #2 codex idle", "├─ ● #3 claude idle",
		"├─ " + glyph + " #4 claude working", "└─ ! #5 claude waiting"}
	if got := listed(w); !slices.Equal(got, list) {
		t.Errorf("the agents list is %q", got)
	}
	card := ansi.Strip(w.card(0, listRow, 30)[2])
	if want := "● ● " + glyph + " ! +1"; !strings.Contains(card, want) {
		t.Errorf("card %q, want %q", card, want)
	}
}

// Each project has its folder, and a click on it or on an agent goes there.
func TestAgentsAreListedByProject(t *testing.T) {
	testRules(t)
	w, opened := statusWorkspace()
	press(w, keyEnter, keyCtrlQ, keyS, keyCtrlQ, keyN, keyCtrlQ)
	(*opened)[2].dir = "/code/beta"
	for i, command := range []string{"opencode", "claude", "codex"} {
		(*opened)[i].command, (*opened)[i].screen = command, "IDLE"
	}
	read(w, 0)
	want := []string{"▾ start", "├─ ● #1[1] opencode idle", "└─ ● #1[2] claude idle", "▾ beta", "└─ ● #1 codex idle"}
	if got := listed(w); !slices.Equal(got, want) {
		t.Fatalf("the agents list is %q", got)
	}
	clickOn(t, w, "▾ start", 3)
	if w.cursor != 1 || !w.typing {
		t.Errorf("folder: cursor %d, typing %v", w.cursor, w.typing)
	}
	clickOn(t, w, "─ ● #1[2] claude", 5)
	if got := w.focused().command; got != "claude" {
		t.Errorf("agent: focused %q", got)
	}
	clickOn(t, w, "─ ● #1 codex", 5)
	if w.cursor != 2 || w.focused().command != "codex" {
		t.Errorf("other project: cursor %d", w.cursor)
	}
}

// "a" goes to who waits, then to who failed, then to who is done, and the
// heading says how many wait.
func TestAttendGoesToWhoNeedsTheUser(t *testing.T) {
	testRules(t)
	w, opened := statusWorkspace()
	press(w, keyEnter, keyCtrlQ)
	for range 3 {
		press(w, keyN, keyCtrlQ)
	}
	set := func(screens ...string) {
		for i, screen := range screens {
			(*opened)[i].command, (*opened)[i].screen = "claude", screen
		}
	}
	next := tea.KeyPressMsg{Code: 'a', Mod: tea.ModAlt | tea.ModShift}
	set("IDLE", "IDLE", "IDLE", "IDLE")
	read(w, 0)
	w.cursor = 1
	press(w, keyA)
	if w.cursor != 1 || w.typing || strings.Contains(text(w), "waiting") {
		t.Fatalf("nobody needs the user: cursor %d, typing %v", w.cursor, w.typing)
	}
	set("IDLE", "WORKING", "IDLE", "WAITING")
	read(w, 0)
	w.projects[1].tabs[0].terms[0].asked = true
	set("IDLE", "IDLE", "IDLE", "WAITING") // the second one is done
	read(w, time.Second)
	read(w, 2*time.Second)
	shows(t, w, "AGENTS · 1 waiting")
	press(w, keyA)
	if w.cursor != 4 || !w.typing {
		t.Fatalf("to who waits: cursor %d, typing %v", w.cursor, w.typing)
	}
	press(w, next)
	if w.cursor != 2 {
		t.Fatalf("to who is done: cursor %d", w.cursor)
	}
	if got := w.focused().shown(); got != stateIdle {
		t.Errorf("visited, it is still %d", got)
	}
	press(w, next)
	if w.cursor != 4 {
		t.Errorf("back to who waits: cursor %d", w.cursor)
	}
	if len((*opened)[3].keys) != 0 {
		t.Errorf("the key reached the terminal: %q", (*opened)[3].keys)
	}
}

// Two agents of a name in a project say where each one is.
func TestAgentsOfANameSayWhereTheyAre(t *testing.T) {
	testRules(t)
	w, opened := statusWorkspace()
	press(w, keyEnter, keyCtrlQ, keyS, keyCtrlQ, keyT, keyCtrlQ, keyN, keyCtrlQ)
	for i := range 4 {
		(*opened)[i].command, (*opened)[i].screen = "claude", "IDLE"
	}
	(*opened)[3].dir = "/code/beta"
	read(w, 0)
	want := []string{"▾ start", "├─ ● #1[1] claude idle", "├─ ● #1[2] claude idle",
		"└─ ● #2 claude idle", "▾ beta", "└─ ● #1 claude idle"}
	if got := listed(w); !slices.Equal(got, want) {
		t.Errorf("the agents list is %q", got)
	}
}

// The agent being watched makes no sound; one out of sight, or in a window that
// lost the focus, does.
func TestNoNewsFromTheWatchedTerminal(t *testing.T) {
	testRules(t)
	for _, c := range []struct {
		name string
		then []tea.Msg
		want state
	}{
		{"watched", nil, stateRunning},
		{"on the menu", []tea.Msg{keyCtrlQ}, stateWaiting},
		{"window left", []tea.Msg{tea.BlurMsg{}}, stateWaiting},
		{"window back", []tea.Msg{tea.BlurMsg{}, tea.FocusMsg{}}, stateRunning},
		{"another terminal", []tea.Msg{keyCtrlQ, keyT}, stateWaiting},
	} {
		w, opened := statusWorkspace()
		press(w, keyEnter)
		for _, msg := range c.then {
			w.Update(msg)
		}
		(*opened)[0].command, (*opened)[0].screen = "claude", "WAITING"
		if got := w.readStates(time.Unix(0, 0)); got != c.want {
			t.Errorf("%s: news %d, want %d", c.name, got, c.want)
		}
	}
	w, _ := testWorkspace()
	if !w.View().ReportFocus {
		t.Error("the focus of the window is not asked for")
	}
}

// A bar that moves at the top of the screen is not work.
func TestMovingHeaderIsNotWork(t *testing.T) {
	for _, c := range []struct {
		row  int
		want bool
	}{{0, false}, {headerLines - 1, false}, {headerLines, true}, {9, true}} {
		var a activity
		moving := false
		for i := range warmup + 2*recent {
			screen := make([]string, 10)
			screen[c.row] = fmt.Sprint(i)
			moving = a.busy(screen)
		}
		if moving != c.want {
			t.Errorf("changes on row %d: moving %v", c.row, moving)
		}
	}
}

// A bell right after the user typed is a program refusing a key, not the end
// of the work; and an agent that works again after a call is seen working.
func TestCallsAfterTypingAndAfterWorkAgain(t *testing.T) {
	w, opened := statusWorkspace()
	press(w, keyEnter, keyCtrlQ)
	p := (*opened)[0]
	p.command = "kimi"
	at := 0
	reads := func(n int, title string, screen func(int) string) {
		for range n {
			at++
			p.title, p.screen = title, screen(at)
			w.readStates(time.Unix(0, 0).Add(time.Duration(at) * readEvery))
		}
	}
	moving := func(i int) string { return fmt.Sprint("count ", i) }
	term := w.projects[0].tabs[0].terms[0]
	reads(1, "", func(int) string { return "" })
	term.asked = true
	reads(warmup+3*burst, "", moving)

	term.activity.hush = callHush // as when the user types
	p.calls++
	reads(4*recent, "", moving)
	if term.activity.called || term.state != stateWorking {
		t.Errorf("a bell after typing: called %t, state %d", term.activity.called, term.state)
	}

	p.calls++
	reads(2, "", moving)
	if !term.activity.called {
		t.Fatal("a call is not heard")
	}
	reads(3, "⠋ kimi", moving)
	reads(4*recent, "kimi", moving)
	if term.activity.called || term.state != stateWorking {
		t.Errorf("at work again after the call: called %t, state %d", term.activity.called, term.state)
	}
}

// The agent the user is looking at is heard when it is done, with no balloon or
// inbox, since it is in sight; one out of sight is told as before.
func TestAgentInSightIsHeardNotNoted(t *testing.T) {
	testRules(t)
	w, opened := statusWorkspace()
	press(w, keyEnter) // into the terminal: the user is typing in it
	p := (*opened)[0]
	p.command, p.screen = "claude", "WORKING"
	read(w, 0)
	w.projects[0].tabs[0].terms[0].asked = true
	p.screen = "IDLE"
	read(w, time.Second)
	news, from, seen := w.readNews(time.Unix(2, 0))
	if news != stateRunning || from != nil || seen != stateDone {
		t.Fatalf("news %d from %v, heard %d", news, from, seen)
	}
	if cmd := w.chime(seen); cmd == nil {
		t.Error("no sound for the agent in sight")
	}
	w.muted = true
	if cmd := w.chime(seen); cmd != nil {
		t.Error("sound while muted")
	}
	if cmd := w.chime(stateRunning); cmd != nil {
		t.Error("sound for no news")
	}
}

// The screen reads ring the bell for the agent in sight, and ring it once when
// another, out of sight, has news at the same time.
func TestScreenReadRingsOnceForNews(t *testing.T) {
	testRules(t)
	for _, tt := range []struct {
		name   string
		agents int
	}{{"the agent in sight", 1}, {"one more out of sight", 2}} {
		w, opened := statusWorkspace()
		w.volume = 0 // the bell alone
		press(w, keyEnter)
		if tt.agents == 2 {
			press(w, keyCtrlQ, keyS)
		}
		for _, p := range *opened {
			p.command, p.screen = "claude", "WORKING"
		}
		read(w, 0)
		for _, term := range w.terms() {
			term.asked = true
		}
		for _, p := range *opened {
			p.screen = "IDLE"
		}
		read(w, time.Second) // quiet for a moment before it counts as done
		_, cmd := w.Update(statusMsg{time.Unix(2, 0)})
		bells := 0
		for _, msg := range messages(cmd) {
			if raw, ok := msg.(tea.RawMsg); ok && raw.Msg == "\a" {
				bells++
			}
		}
		if bells != 1 {
			t.Errorf("%s: %d bells, want 1", tt.name, bells)
		}
	}
}
