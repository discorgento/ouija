// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/art"
	"github.com/discorgento/ouija/internal/theme"
)

// summoning turns the summoning of new terminals on for a test.
func summoning(t *testing.T) {
	summonLength = summonFrames
	t.Cleanup(func() { summonLength = 0 })
}

func TestANewTerminalIsSummoned(t *testing.T) {
	summoning(t)
	w, _ := testWorkspace()
	press(w, keyEnter)
	term := w.focused()
	if term.summoned != summonFrames || !w.summoning {
		t.Fatalf("a new terminal shows %d frames of its summoning, clock %v", term.summoned, w.summoning)
	}
	for range summonFrames {
		w.Update(summonMsg{})
	}
	if term.summoned != 0 || w.summoning {
		t.Errorf("after the summoning %d frames are left, clock %v", term.summoned, w.summoning)
	}
}

func TestNoSummoningWithoutMotion(t *testing.T) {
	old := theme.NoMotion
	t.Cleanup(func() { theme.NoMotion = old })
	theme.NoMotion = true
	summoning(t)
	w, _ := testWorkspace()
	press(w, keyEnter)
	if w.focused().summoned != 0 {
		t.Error("a terminal is summoned with motion turned off")
	}
}

func TestTheFireBurnsUnderTheWelcome(t *testing.T) {
	w, _ := testWorkspace()
	w.Update(tea.FocusMsg{})
	for range 20 {
		w.Update(fireMsg{w.flames.run})
	}
	rows := strings.Split(text(w), "\n")
	fire := strings.Join(rows[len(rows)-2-fireRows:len(rows)-2], "\n")
	if !strings.ContainsAny(fire, "▀▄") {
		t.Fatalf("no fire over the status line:\n%s", text(w))
	}
	for _, r := range rows[:len(rows)-2-fireRows] {
		if strings.ContainsAny(r, "▀▄") {
			t.Fatalf("the fire reaches the welcome: %q", r)
		}
	}
	// In a project it goes out.
	press(w, keyEnter)
	if w.Update(fireMsg{w.flames.run}); w.fireOn {
		t.Error("the fire burns with a project in sight")
	}
	if strings.ContainsAny(ansi.Strip(w.View().Content), "▀▄") {
		t.Error("the fire shows with a project in sight")
	}
}

func TestTheLogoShinesAfterTheIntro(t *testing.T) {
	w, _ := testWorkspace()
	w.moving = false
	w.Update(fireMsg{w.flames.run})
	w.glow = 0 // the same fire, with no shine yet
	plain := w.View().Content
	w.glow = art.ShineSpan() / 2
	if lit := w.View().Content; lit == plain || ansi.Strip(lit) != ansi.Strip(plain) {
		t.Error("the shine does not change the logo's colors, or changes its letters")
	}
	if ansi.Strip(plain) == "" || !strings.Contains(ansi.Strip(w.View().Content), "/ __ \\") {
		t.Errorf("the logo is gone:\n%s", text(w))
	}
}

func TestTheFireStopsWhenTheWindowIsAway(t *testing.T) {
	w, _ := testWorkspace()
	w.Update(fireMsg{w.flames.run})
	w.blurred = true
	if cmd := w.stepFire(fireMsg{w.flames.run}); cmd != nil || w.fireOn {
		t.Error("the fire burns in a window out of focus")
	}
}

func TestThePlanchetteFollowsTheMouseOverTheLogo(t *testing.T) {
	w, _ := testWorkspace()
	w.moving = false
	x, y := find(t, w, "/ __ \\")
	w.Update(tea.MouseMotionMsg{X: x + 3, Y: y})
	rows := strings.Split(text(w), "\n")
	under := strings.Index(rows[y+4], "◉") // the logo has five rows; the planchette goes under them
	if under < 0 {
		t.Fatalf("no planchette under the logo:\n%s", text(w))
	}
	w.Update(tea.MouseMotionMsg{X: x + 12, Y: y})
	if moved := strings.Index(strings.Split(text(w), "\n")[y+4], "◉"); moved <= under {
		t.Errorf("the planchette stayed at %d when the mouse moved right", moved)
	}
	w.Update(tea.MouseMotionMsg{X: 1, Y: w.height - 1})
	if strings.Contains(text(w), "◉") {
		t.Error("the planchette stays with the mouse away from the logo")
	}
}

func TestTheMouseStirsTheFire(t *testing.T) {
	w, _ := testWorkspace()
	w.Update(fireMsg{w.flames.run})
	w.View()
	f := &w.flames
	clear(f.heat)
	x := w.layout().status.X + f.w/2
	click(w, x, w.fireTop)
	if f.heat[f.w/2] == 0 {
		t.Error("a click on the fire sends no flame to its top")
	}
}

func TestAWaitingAgentBreathes(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex") // codex in sight, typed into
	waiting := p.tabs[0].current()
	waiting.state = stateWaiting
	if !w.waitsIn(p.tabs[0].terms) || !w.waitsIn(p.terms()) {
		t.Fatal("the tab and project of a waiting agent do not breathe")
	}
	before := w.View().Content
	w.spin++
	if w.View().Content == before {
		t.Error("the names do not change color as the agent waits")
	}
	waiting.state, waiting.done = stateRunning, true
	if !w.waitsIn(p.tabs[0].terms) {
		t.Error("an agent that is done does not breathe")
	}
	// Once the user is in it, it stops.
	p.active = 0
	w.typing = true
	if w.waitsIn(p.tabs[0].terms) {
		t.Error("the agent the user is in still breathes")
	}
}

func TestANewTabGlowsOnTheBar(t *testing.T) {
	summoning(t)
	w, _ := testWorkspace()
	press(w, keyEnter)
	plain := ansi.Strip(w.View().Content)
	if summoningIn(w.projects[0].current().terms) == 0 {
		t.Fatal("a new tab is not summoned")
	}
	for range summonFrames {
		w.Update(summonMsg{})
	}
	if got := ansi.Strip(w.View().Content); got != plain {
		t.Errorf("the glow changes the bar's text:\n%s\nwas\n%s", got, plain)
	}
}

// spellOut runs the planchette's clock until it has nothing left to spell.
func spellOut(w *workspace) {
	for s := w.spelling; s != nil; s = w.spelling {
		w.Update(spellMsg{s})
	}
}

func TestTheLogoAnswersAClick(t *testing.T) {
	w, _ := testWorkspace()
	w.View()
	click(w, w.logoAt.X+3, w.logoAt.Y+2)
	s := w.spelling
	if s == nil || !slices.Contains(boardAnswers, s.word) {
		t.Fatalf("a click on the logo spells %+v", s)
	}
	for range spellFrames {
		w.Update(spellMsg{s})
	}
	if spelled := strings.Join(strings.Split(s.word, ""), " · "); !strings.Contains(text(w), spelled) {
		t.Errorf("the answer %q is not on the welcome:\n%s", spelled, text(w))
	}
	spellOut(w)
	if !strings.Contains(text(w), slogan) {
		t.Error("the slogan does not come back after the answer")
	}
}

func TestNoSpellingWithoutMotion(t *testing.T) {
	old := theme.NoMotion
	t.Cleanup(func() { theme.NoMotion = old })
	theme.NoMotion = true
	w, opened := testWorkspace()
	w.installed = []string{"claude"}
	_, _, buttons := w.welcome()
	click(w, buttons[0].place.X+1, buttons[0].place.Y)
	if w.spelling != nil || len(*opened) != 1 {
		t.Errorf("with motion off the agent waits for a spelling: %+v, %d terminals", w.spelling, len(*opened))
	}
}
