// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/theme"
)

var keyO = tea.KeyPressMsg{Code: 'o', Text: "o"}

// agentTabs opens a project, saved to a file of the test, with a tab running
// each command, each in a folder of its own.
func agentTabs(t *testing.T, commands ...string) (*workspace, *[]*frontFake, *project) {
	t.Helper()
	w, opened := savedWorkspace(filepath.Join(t.TempDir(), "workspace.json"), t.TempDir())
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	press(w, keyEnter)
	for i, c := range commands {
		if i > 0 {
			press(w, keyCtrlQ, keyT)
		}
		(*opened)[i].dir, (*opened)[i].command = t.TempDir(), c
	}
	w.View() // notes where they are
	return w, opened, w.projects[0]
}

func TestRestEndsTheTabAndInvokeBringsItBack(t *testing.T) {
	w, opened, p := agentTabs(t, "claude", "codex")
	press(w, keyCtrlQ, keyO) // the active one, codex
	if len(w.limbo) != 1 || (*opened)[1].closed != 1 || len(p.tabs) != 1 {
		t.Fatalf("%d resting, closed %d, %d tabs", len(w.limbo), (*opened)[1].closed, len(p.tabs))
	}
	if len(w.closed) != 0 {
		t.Error("a rested tab is kept as a closed one")
	}
	if w.note != "☾ codex rests in Limbo." {
		t.Errorf("note %q", w.note)
	}

	w.invoke(0)
	if len(p.tabs) != 2 || p.active != 1 || !w.typing || len(w.limbo) != 0 {
		t.Fatalf("%d tabs, active %d, typing %v, %d resting", len(p.tabs), p.active, w.typing, len(w.limbo))
	}
	if w.note != "codex invoked from Limbo." {
		t.Errorf("note %q", w.note)
	}
	if last := (*opened)[len(*opened)-1]; !slices.Equal(last.pastes, []string{"codex resume --last"}) {
		t.Errorf("typed %q", last.pastes)
	}
}

func TestRestRefusesWhatCannotComeBack(t *testing.T) {
	t.Run("a shell", func(t *testing.T) {
		w, _, p := agentTabs(t, "claude", "codex")
		press(w, keyCtrlQ, keyS) // the new terminal runs nothing
		press(w, keyCtrlQ, keyO)
		if len(w.limbo) != 0 || len(p.tabs) != 2 {
			t.Fatalf("%d resting, %d tabs", len(w.limbo), len(p.tabs))
		}
		if w.note != "Only agents rest in Limbo: #2[2] runs a shell." {
			t.Errorf("note %q", w.note)
		}
		if got := w.restBlock(p, 1); got != "#2[2] runs a shell" {
			t.Errorf("restBlock = %q", got)
		}
	})
	t.Run("pinned", func(t *testing.T) {
		w, _, p := agentTabs(t, "claude", "codex")
		press(w, keyCtrlQ, keyP, keyO)
		if len(w.limbo) != 0 || len(p.tabs) != 2 {
			t.Fatalf("%d resting, %d tabs", len(w.limbo), len(p.tabs))
		}
		if w.note != "Pinned tabs stay on the bar: unpin it first." {
			t.Errorf("note %q", w.note)
		}
		if got := w.restBlock(p, p.active); got != "pinned: unpin it first" {
			t.Errorf("restBlock = %q", got)
		}
	})
}

func TestRestAsksWhileAnAgentIsBusy(t *testing.T) {
	for _, busy := range []struct {
		state state
		doing string
	}{{stateWorking, "working"}, {stateWaiting, "waiting"}} {
		for _, answer := range []struct {
			key    tea.KeyPressMsg
			rested bool
		}{{keyY, true}, {keyN, false}} {
			t.Run(busy.doing+" "+answer.key.String(), func(t *testing.T) {
				w, _, p := agentTabs(t, "claude", "codex")
				p.current().current().state = busy.state
				press(w, keyCtrlQ, keyO)
				if w.dialog == nil {
					t.Fatalf("rested without asking: %d resting", len(w.limbo))
				}
				want := []string{"codex is " + busy.doing + ": resting stops it.", "Its conversation is kept."}
				if d := w.dialog; d.title != "Rest tab 2 (codex)?" || !slices.Equal(d.body, want) || d.action != "Rest" {
					t.Errorf("asked %q %q %q", d.title, d.body, d.action)
				}
				press(w, answer.key)
				if rested := len(w.limbo) == 1 && len(p.tabs) == 1; rested != answer.rested {
					t.Errorf("%d resting, %d tabs", len(w.limbo), len(p.tabs))
				}
			})
		}
	}
}

func TestRestingTheLastTabTakesTheProjectAlong(t *testing.T) {
	w, opened, _ := agentTabs(t, "claude")
	press(w, keyCtrlQ, keyN)
	(*opened)[1].dir, (*opened)[1].command = t.TempDir(), "claude"
	w.View()
	press(w, keyCtrlQ, keyShiftP) // to the top, with the pinned ones
	second := w.projects[0]
	press(w, keyO)
	if slices.Contains(w.projects, second) || len(w.projects) != 1 {
		t.Fatalf("%d projects left", len(w.projects))
	}

	w.invoke(0)
	if len(w.projects) != 2 || w.projects[0] != second || w.cursor != 1 {
		t.Fatalf("back at %d of %d, cursor %d", slices.Index(w.projects, second), len(w.projects), w.cursor)
	}
	if len(second.tabs) != 1 || !second.pinned {
		t.Errorf("%d tabs, pinned %v", len(second.tabs), second.pinned)
	}
}

func TestRestClearsTheTabsNews(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	tell(w, p.current().current(), stateDone)
	if len(w.inbox) != 1 || w.banner == nil {
		t.Fatalf("%d notes, banner %v", len(w.inbox), w.banner)
	}
	press(w, keyCtrlQ, keyO)
	if len(w.limbo) != 1 {
		t.Fatalf("%d resting", len(w.limbo))
	}
	if len(w.inbox) != 0 || w.banner != nil {
		t.Errorf("%d notes, banner %v", len(w.inbox), w.banner)
	}
}

// restart closes w and opens what it saved, with a size.
func restart(w *workspace) (*workspace, *[]*frontFake) {
	path, claude := w.statePath, w.claude
	w.close()
	w, opened := savedWorkspace(path, claude)
	w.restore()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	return w, opened
}

func TestLimboComesBackAfterARestart(t *testing.T) {
	t.Run("into their projects", func(t *testing.T) {
		w, opened, p := agentTabs(t, "claude", "codex", "claude")
		codex := p.tabs[1].current().dir
		press(w, keyCtrlQ, keyLeft, keyO) // codex, in the middle
		press(w, keyN)
		(*opened)[3].dir, (*opened)[3].command = t.TempDir(), "claude"
		w.View()
		press(w, keyCtrlQ, keyO) // and the only tab of the second project
		if len(w.limbo) != 2 || len(w.projects) != 1 {
			t.Fatalf("%d resting, %d projects", len(w.limbo), len(w.projects))
		}

		w, opened = restart(w)
		if len(w.limbo) != 2 || len(w.projects) != 1 {
			t.Fatalf("after: %d resting, %d projects", len(w.limbo), len(w.projects))
		}
		if len(*opened) != 2 {
			t.Fatalf("%d started, not only the live tabs", len(*opened))
		}
		first := w.projects[0]
		w.invoke(0)
		if len(w.projects) != 1 || len(first.tabs) != 3 || first.tabs[1].current().dir != codex {
			t.Fatalf("%d projects, %d tabs", len(w.projects), len(first.tabs))
		}
		if last := (*opened)[len(*opened)-1]; !slices.Equal(last.pastes, []string{"codex resume --last"}) {
			t.Errorf("typed %q", last.pastes)
		}
		w.invoke(0)
		if len(w.projects) != 2 || len(w.projects[1].tabs) != 1 || len(w.limbo) != 0 {
			t.Errorf("%d projects, %d resting", len(w.projects), len(w.limbo))
		}
	})
	t.Run("of the same gone project", func(t *testing.T) {
		w, _, p := agentTabs(t, "claude", "codex")
		dirs := []string{p.tabs[0].current().dir, p.tabs[1].current().dir}
		press(w, keyCtrlQ, keyO, keyO) // codex, then claude, and the project with it
		if len(w.limbo) != 2 || len(w.projects) != 0 {
			t.Fatalf("%d resting, %d projects", len(w.limbo), len(w.projects))
		}

		w, _ = restart(w)
		w.invoke(0)
		w.invoke(0)
		if len(w.projects) != 1 {
			t.Fatalf("%d projects", len(w.projects))
		}
		var got []string
		for _, tab := range w.projects[0].tabs {
			got = append(got, tab.current().dir)
		}
		if !slices.Equal(got, dirs) {
			t.Errorf("tabs in %q, were in %q", got, dirs)
		}
	})
}

// A pinned project that went with its last tab comes back after a restart as it
// was: pinned, with its name, and with the cursor on it.
func TestPinnedProjectComesBackFromLimboAfterARestart(t *testing.T) {
	w, opened, _ := agentTabs(t, "claude")
	press(w, keyCtrlQ, keyN)
	(*opened)[1].dir, (*opened)[1].command = t.TempDir(), "claude"
	w.View()
	press(w, keyCtrlQ, keyShiftP) // to the top, with the pinned ones
	w.projects[0].title = "web"
	press(w, keyO)
	if len(w.limbo) != 1 || len(w.projects) != 1 {
		t.Fatalf("%d resting, %d projects", len(w.limbo), len(w.projects))
	}

	w, _ = restart(w)
	if len(w.limbo) != 1 || len(w.projects) != 1 {
		t.Fatalf("after: %d resting, %d projects", len(w.limbo), len(w.projects))
	}
	w.invoke(0)
	if len(w.projects) != 2 || w.cursor != 1 {
		t.Fatalf("%d projects, cursor %d", len(w.projects), w.cursor)
	}
	if back := w.projects[0]; !back.pinned || w.name(back) != "web" || len(back.tabs) != 1 {
		t.Errorf("back pinned %v, named %q, %d tabs", back.pinned, w.name(back), len(back.tabs))
	}
}

func TestForgetAsksAndDrops(t *testing.T) {
	w, _, _ := agentTabs(t, "claude", "codex")
	press(w, keyCtrlQ, keyO)
	w.askForget(0)
	want := []string{"Its conversation stays with codex, but ouija will not bring it back."}
	if d := w.dialog; d == nil || d.title != "Forget codex?" || !slices.Equal(d.body, want) || d.action != "Forget" {
		t.Fatalf("asked %+v", d)
	}
	press(w, keyN)
	if len(w.limbo) != 1 {
		t.Fatalf("%d resting after no", len(w.limbo))
	}
	w.askForget(0)
	press(w, keyY)
	if len(w.limbo) != 0 {
		t.Errorf("%d resting", len(w.limbo))
	}
}

func TestDropOnTheMoonRestsTheTab(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	moon := w.limboPlace()
	click(w, labelAt(t, w, 1).x+2, tabRow)
	w.Update(tea.MouseMotionMsg{X: moon.X, Y: moon.Y, Button: tea.MouseLeft})
	// The moon lights up under the tab.
	if lit := w.pill(" ☾ limbo ", theme.Bright, theme.Purple); !strings.Contains(w.View().Content, lit) {
		t.Errorf("the moon is not lit under the tab: %q", textIn(w, moon))
	}
	w.Update(tea.MouseReleaseMsg{X: moon.X, Y: moon.Y, Button: tea.MouseLeft})
	if len(w.limbo) != 1 || len(p.tabs) != 1 || w.held != nil {
		t.Fatalf("%d resting, %d tabs, held %v", len(w.limbo), len(p.tabs), w.held)
	}
	if w.note != "☾ codex rests in Limbo." {
		t.Errorf("note %q", w.note)
	}
}

func TestDragOverTheMoonDoesNotScroll(t *testing.T) {
	w, _, p := agentTabs(t, slices.Repeat([]string{"claude", "codex"}, 5)...)
	press(w, keyCtrlQ, keyRight) // round to the first, the last ones out of sight
	if slices.ContainsFunc(w.tabLabels(p), func(l tabLabel) bool { return l.tab == len(p.tabs)-1 }) {
		t.Fatalf("all the tabs are in sight:\n%s", text(w))
	}
	held, top, moon := p.tabs[1], p.top, w.limboPlace()
	click(w, labelAt(t, w, 1).x+2, tabRow)
	for i := range 4 {
		w.Update(tea.MouseMotionMsg{X: moon.X + i%2, Y: moon.Y, Button: tea.MouseLeft})
		if at := slices.Index(p.tabs, held); at != 1 || p.top != top {
			t.Fatalf("move %d: the tab went to %d, the bar from %d to %d", i, at, top, p.top)
		}
	}
	w.Update(tea.MouseReleaseMsg{X: labelAt(t, w, 1).x + 2, Y: tabRow, Button: tea.MouseLeft})
	if len(w.limbo) != 0 || w.held != nil {
		t.Errorf("released off the moon: %d resting, held %v", len(w.limbo), w.held)
	}
}

func TestDropOnTheMoonRefusesAndSaysWhy(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	press(w, keyCtrlQ, keyS) // the new terminal runs nothing
	moon := w.limboPlace()
	click(w, labelAt(t, w, 1).x+2, tabRow)
	w.Update(tea.MouseMotionMsg{X: moon.X, Y: moon.Y, Button: tea.MouseLeft})
	if got := textIn(w, moon); !strings.Contains(got, "✗") {
		t.Errorf("the moon reads %q under a tab that cannot rest", got)
	}
	w.Update(tea.MouseReleaseMsg{X: moon.X, Y: moon.Y, Button: tea.MouseLeft})
	if len(w.limbo) != 0 || len(p.tabs) != 2 {
		t.Fatalf("%d resting, %d tabs", len(w.limbo), len(p.tabs))
	}
	if w.note != "Only agents rest in Limbo: #2[2] runs a shell." {
		t.Errorf("note %q", w.note)
	}
	if got := w.limboRect(); got.W != 0 {
		t.Errorf("after the release the empty moon stays at %v", got)
	}
}

func TestDropOnTheMoonAsksWhileBusy(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	p.tabs[1].current().state = stateWorking
	moon := w.limboPlace()
	drags(w, labelAt(t, w, 1).x+2, tabRow, [2]int{moon.X, moon.Y})
	if w.dialog == nil || w.dialog.title != "Rest tab 2 (codex)?" {
		t.Fatalf("dropped without asking: dialog %+v, %d resting", w.dialog, len(w.limbo))
	}
	press(w, keyY)
	if len(w.limbo) != 1 || len(p.tabs) != 1 {
		t.Errorf("%d resting, %d tabs", len(w.limbo), len(p.tabs))
	}
}

// A tab carried past the others to the moon goes back to its place there: it
// rests from it, and comes back to it. Off the moon it moves on again.
func TestDropOnTheMoonRestsFromItsPlace(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex", "claude")
	held, moon, far := p.tabs[0], w.limboPlace(), labelAt(t, w, 2).x+2
	click(w, labelAt(t, w, 0).x+2, tabRow)
	carry := func(x, y, want int) {
		t.Helper()
		w.Update(tea.MouseMotionMsg{X: x, Y: y, Button: tea.MouseLeft})
		if at := slices.Index(p.tabs, held); at != want {
			t.Fatalf("at %d,%d the tab is at %d, not %d", x, y, at, want)
		}
	}
	carry(far, tabRow, 2)
	carry(moon.X+1, moon.Y, 0)
	carry(far, tabRow, 2)
	carry(moon.X+1, moon.Y, 0)
	w.Update(tea.MouseReleaseMsg{X: moon.X + 1, Y: moon.Y, Button: tea.MouseLeft})
	if len(w.limbo) != 1 || w.limbo[0].at != 0 {
		t.Fatalf("%d resting, %+v", len(w.limbo), w.limbo)
	}
	w.invoke(0)
	if p.active != 0 || len(p.tabs) != 3 {
		t.Errorf("invoked to %d of %d tabs", p.active, len(p.tabs))
	}
}

// A tab the moon refuses, or whose rest is cancelled, is left in its place, not
// where the drag took it on the way.
func TestDropOnTheMoonLeavesTheTabInPlace(t *testing.T) {
	carry := func(w *workspace, p *project) *tab {
		held, moon := p.tabs[0], w.limboPlace()
		drags(w, labelAt(t, w, 0).x+2, tabRow, [2]int{labelAt(t, w, 2).x + 2, tabRow}, [2]int{moon.X + 1, moon.Y})
		return held
	}
	t.Run("refused", func(t *testing.T) {
		w, _, p := agentTabs(t, "claude", "codex", "claude")
		drags(w, labelAt(t, w, 0).x+2, tabRow) // into it
		press(w, keyCtrlQ, keyS)               // a shell beside the agent
		held := carry(w, p)
		if !strings.HasPrefix(w.note, "Only agents rest in Limbo") || p.tabs[0] != held {
			t.Errorf("note %q, the tab at %d", w.note, slices.Index(p.tabs, held))
		}
	})
	t.Run("cancelled", func(t *testing.T) {
		w, _, p := agentTabs(t, "claude", "codex", "claude")
		p.tabs[0].current().state = stateWorking
		held := carry(w, p)
		if w.dialog == nil {
			t.Fatal("dropped without asking")
		}
		press(w, keyEsc)
		if len(w.limbo) != 0 || p.tabs[0] != held {
			t.Errorf("%d resting, the tab at %d", len(w.limbo), slices.Index(p.tabs, held))
		}
	})
}

// While a tab that can rest is carried, the moon stands out as a place to let it
// go; not for a tab it would refuse.
func TestMoonInvitesACarriedTab(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	invite := w.pill(" ☾ limbo ", theme.Lavender, highlight)
	click(w, labelAt(t, w, 0).x+2, tabRow)
	w.Update(tea.MouseMotionMsg{X: labelAt(t, w, 1).x + 2, Y: tabRow, Button: tea.MouseLeft})
	if !strings.Contains(w.View().Content, invite) {
		t.Errorf("the moon does not stand out while a tab is carried: %q", textIn(w, w.limboPlace()))
	}
	w.Update(tea.MouseReleaseMsg{X: labelAt(t, w, 1).x + 2, Y: tabRow, Button: tea.MouseLeft})
	if strings.Contains(w.View().Content, invite) {
		t.Error("the moon still stands out after the drop")
	}
	press(w, keyCtrlQ, keyS) // the carried tab, now the second, gets a shell
	held := p.current()
	click(w, labelAt(t, w, 1).x+2, tabRow)
	w.Update(tea.MouseMotionMsg{X: labelAt(t, w, 0).x + 2, Y: tabRow, Button: tea.MouseLeft})
	if w.carried().tab != held || strings.Contains(w.View().Content, invite) {
		t.Errorf("carried %v, the moon stands out for a tab it refuses", w.carried().tab == held)
	}
}

// The moon flashes as a tab goes to rest, so the eye follows it there.
func TestMoonFlashesAsATabRests(t *testing.T) {
	w, _, _ := agentTabs(t, "claude", "codex")
	steady := w.pill(" ☾ limbo 1 ", theme.Surface, theme.Lavender)
	lit := w.pill(" ☾ limbo 1 ", theme.Surface, theme.Pink)
	press(w, keyCtrlQ, keyO)
	if !w.flashing {
		t.Fatal("no clock for the flash")
	}
	seen := 0
	for range moonFrames {
		if strings.Contains(w.View().Content, lit) {
			seen++
		}
		w.Update(moonMsg{})
	}
	if seen == 0 {
		t.Error("the moon never flashed")
	}
	if w.flashing || !strings.Contains(w.View().Content, steady) {
		t.Errorf("after the flash: flashing %v, %q", w.flashing, textIn(w, w.limboPlace()))
	}
}

// Over the moon a tab that can rest shows the moon, not the arrows of a tab
// being moved along the bar: let go there, it rests and does not move.
func TestCarriedTabShowsTheMoonOverIt(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	moon := w.limboPlace()
	click(w, labelAt(t, w, 0).x+2, tabRow)
	w.Update(tea.MouseMotionMsg{X: labelAt(t, w, 1).x + 2, Y: tabRow, Button: tea.MouseLeft})
	if bar := text(w); !strings.Contains(bar, "claude ↔") {
		t.Fatalf("off the moon the tab has no arrows:\n%s", bar)
	}
	w.Update(tea.MouseMotionMsg{X: moon.X + 1, Y: moon.Y, Button: tea.MouseLeft})
	if row := strings.Split(text(w), "\n")[tabRow]; !strings.Contains(row, "claude ☾") || strings.Contains(row, "↔") {
		t.Errorf("over the moon the tab reads %q", row)
	}
	w.Update(tea.MouseReleaseMsg{X: moon.X + 1, Y: moon.Y, Button: tea.MouseLeft})
	if len(w.limbo) != 1 {
		t.Fatalf("%d resting", len(w.limbo))
	}
	// A tab the moon refuses keeps its arrows: the moon says no, with its ✗.
	press(w, keyCtrlQ, keyS)
	click(w, labelAt(t, w, 0).x+2, tabRow)
	w.Update(tea.MouseMotionMsg{X: moon.X + 1, Y: moon.Y, Button: tea.MouseLeft})
	if row := strings.Split(text(w), "\n")[tabRow]; strings.Contains(row, "codex ☾") || !strings.Contains(row, "↔") {
		t.Errorf("over the moon a refused tab reads %q", row)
	}
	if len(p.tabs) != 1 {
		t.Errorf("%d tabs", len(p.tabs))
	}
}
