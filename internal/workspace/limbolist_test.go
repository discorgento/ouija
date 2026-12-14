// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

var (
	keyShiftO    = tea.KeyPressMsg{Code: 'o', Text: "O", ShiftedCode: 'O', Mod: tea.ModShift}
	keyAltShiftO = tea.KeyPressMsg{Code: 'o', Mod: tea.ModAlt | tea.ModShift}
	keyAltShiftI = tea.KeyPressMsg{Code: 'i', Mod: tea.ModAlt | tea.ModShift}
)

// textIn is the text of the screen in r's place, a line for each of its rows.
func textIn(w *workspace, r Rect) string {
	lines := strings.Split(text(w), "\n")
	var out []string
	for y := r.Y; y < r.Y+r.H && y < len(lines); y++ {
		out = append(out, ansi.Cut(lines[y], r.X, r.X+r.W))
	}
	return strings.Join(out, "\n")
}

// limboEntry is the place of the k-th tab of the open list, in limboOrder.
func limboEntry(t *testing.T, w *workspace, k int) Rect {
	t.Helper()
	rows, places := w.limboEntries()
	for i, row := range rows {
		if row.at == k {
			return places[i]
		}
	}
	t.Fatalf("no entry %d in sight", k)
	return Rect{}
}

func TestLimboButtonCountsAndOpensTheList(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	p.title = "api"
	if got := textIn(w, w.limboRect()); got != " ☾ limbo " {
		t.Fatalf("with nothing at rest the moon reads %q", got)
	}
	press(w, keyCtrlQ, keyO)
	moon := w.limboRect()
	if got := textIn(w, moon); got != " ☾ limbo 1 " {
		t.Fatalf("the moon reads %q", got)
	}
	if !w.onIcon(moon.X+1, moon.Y) {
		t.Error("no hand over the moon")
	}
	click(w, moon.X+1, moon.Y)
	if !w.limboOpen {
		t.Fatal("the moon did not open the list")
	}
	list := textIn(w, w.limboListRect())
	for _, want := range []string{"Limbo", "api", "codex"} {
		if !strings.Contains(list, want) {
			t.Errorf("%q is not in the list:\n%s", want, list)
		}
	}
	at := limboEntry(t, w, 0)
	if !w.onIcon(at.X+3, at.Y) {
		t.Error("no hand over an entry")
	}
	click(w, moon.X+1, moon.Y)
	if w.limboOpen {
		t.Error("the moon did not close it")
	}

	// One list opens in place of the other.
	w.openInbox()
	click(w, moon.X+1, moon.Y)
	if !w.limboOpen || w.inboxOpen {
		t.Errorf("the moon over the inbox: Limbo %v, inbox %v", w.limboOpen, w.inboxOpen)
	}
	bell := w.bellRect()
	click(w, bell.X, bell.Y)
	if w.limboOpen || !w.inboxOpen {
		t.Errorf("the bell over Limbo: Limbo %v, inbox %v", w.limboOpen, w.inboxOpen)
	}
}

func TestLimboListInvokesWithAClickOrEnter(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex", "claude")
	press(w, keyCtrlQ, keyO, keyO) // the third, then codex
	if len(w.limbo) != 2 {
		t.Fatalf("%d resting", len(w.limbo))
	}
	press(w, keyShiftO)
	second := w.limboOrder()[1]
	want := restName(w.limbo[second]) + " invoked from Limbo."
	press(w, keyDown, keyEnter)
	if w.limboOpen || len(w.limbo) != 1 || len(p.tabs) != 2 || w.note != want {
		t.Fatalf("enter: open %v, %d resting, %d tabs, note %q", w.limboOpen, len(w.limbo), len(p.tabs), w.note)
	}

	press(w, keyAltShiftO)
	at := limboEntry(t, w, 0)
	click(w, at.X+4, at.Y)
	if w.limboOpen || len(w.limbo) != 0 || len(p.tabs) != 3 || w.note != "codex invoked from Limbo." {
		t.Errorf("click: open %v, %d resting, %d tabs, note %q", w.limboOpen, len(w.limbo), len(p.tabs), w.note)
	}
}

func TestLimboListForgetsWithXOrARightClick(t *testing.T) {
	w, _, _ := agentTabs(t, "claude", "codex")
	press(w, keyCtrlQ, keyO, keyShiftO)
	press(w, keyX)
	if d := w.dialog; d == nil || d.title != "Forget codex?" {
		t.Fatalf("x asked %+v", d)
	}
	press(w, keyN)
	if len(w.limbo) != 1 || !w.limboOpen {
		t.Fatalf("after no: %d resting, open %v", len(w.limbo), w.limboOpen)
	}

	at := limboEntry(t, w, 0)
	w.Update(tea.MouseClickMsg{X: at.X + 4, Y: at.Y, Button: tea.MouseRight})
	if d := w.dialog; d == nil || d.title != "Forget codex?" {
		t.Fatalf("a right click asked %+v", d)
	}
	press(w, keyN)

	x := entryCross(at)
	w.Update(tea.MouseClickMsg{X: x.X + 1, Y: x.Y, Button: tea.MouseLeft})
	if d := w.dialog; d == nil || d.title != "Forget codex?" {
		t.Fatalf("the × asked %+v", d)
	}
	press(w, keyY)
	if len(w.limbo) != 0 || !w.limboOpen {
		t.Errorf("after yes: %d resting, open %v", len(w.limbo), w.limboOpen)
	}
	shows(t, w, "Nothing here yet.")
}

// Once the last tab of the list is forgotten, the keys pick the one now last.
func TestForgettingTheLastPicksTheOneBefore(t *testing.T) {
	w, _, _ := agentTabs(t, "claude", "codex", "claude")
	press(w, keyCtrlQ, keyO, keyO, keyShiftO) // the last claude, then codex
	press(w, keyDown, keyX, keyY)             // the claude, last in the list
	if len(w.limbo) != 1 || restName(w.limbo[0]) != "codex" {
		t.Fatalf("%d resting", len(w.limbo))
	}
	if got := textIn(w, limboEntry(t, w, 0)); !strings.Contains(got, "codex") || !strings.Contains(got, "invoke") {
		t.Errorf("the entry left reads %q", got)
	}
}

func TestLimboListSaysInvokeWhereThePointerIs(t *testing.T) {
	w, _, _ := agentTabs(t, "claude", "codex")
	press(w, keyCtrlQ, keyO, keyShiftO)
	at := limboEntry(t, w, 0)
	if row := textIn(w, at); !strings.Contains(row, "now") || strings.Contains(row, "invoke") {
		t.Fatalf("away from the mouse: %q", row)
	}
	hover(w, at.X+4, at.Y)
	if row := textIn(w, at); !strings.Contains(row, "invoke") || strings.Contains(row, "now") {
		t.Errorf("under the mouse: %q", row)
	}
	r := w.limboListRect()
	last := textIn(w, Rect{X: r.X + 1, Y: r.Y + r.H - 2, W: r.W - 2, H: 1})
	if strings.TrimSpace(last) != "enter invoke · x forget" {
		t.Errorf("last line %q", last)
	}
}

// The list is as tall as what rests in it, so the setting of auto-rest is
// right under the tabs, not at the foot of the screen.
func TestLimboListFitsWhatRests(t *testing.T) {
	w, _, _ := agentTabs(t, "claude", "codex", "claude")
	under := func() int {
		lines := strings.Split(textIn(w, w.limboListRect()), "\n")
		last, setting := -1, -1
		for i, l := range lines {
			switch {
			case strings.Contains(l, "auto-rest:"):
				setting = i
			case strings.Contains(l, "Right click a tab") || strings.Contains(l, "claude") || strings.Contains(l, "codex"):
				last = i
			}
		}
		if last < 0 || setting < 0 {
			t.Fatalf("no tabs or no setting in the list:\n%s", strings.Join(lines, "\n"))
		}
		return setting - last
	}
	press(w, keyCtrlQ, keyShiftO)
	if gap := under(); gap != 2 {
		t.Errorf("empty, the setting is %d lines under the text", gap)
	}
	press(w, keyEsc, keyO, keyShiftO) // still in the menu
	if len(w.limbo) != 1 || !w.limboOpen {
		t.Fatalf("%d resting, open %v", len(w.limbo), w.limboOpen)
	}
	if gap := under(); gap != 2 {
		t.Errorf("with a tab, the setting is %d lines under it", gap)
	}
	if r := w.limboListRect(); r.H >= w.layout().status.Y-r.Y {
		t.Errorf("the list takes the whole height: %v", r)
	}
}

func TestLimboListWhenEmpty(t *testing.T) {
	w, _, _ := agentTabs(t, "claude")
	press(w, keyCtrlQ, keyShiftO)
	if !w.limboOpen {
		t.Fatal("the list did not open")
	}
	list := textIn(w, w.limboListRect())
	for _, want := range []string{"Limbo", "Nothing here yet.", "Send a tab to Limbo to free space and memory.", "Bring it back whenever you want.", "Right click a tab, press o, or drag it here."} {
		if !strings.Contains(list, want) {
			t.Errorf("%q is not in the list:\n%s", want, list)
		}
	}
}

func TestLimboOpensWithItsKeys(t *testing.T) {
	w, _, _ := agentTabs(t, "claude")
	press(w, keyCtrlQ, keyShiftO)
	if !w.limboOpen {
		t.Fatal("O did not open it")
	}
	press(w, keyShiftO)
	if w.limboOpen {
		t.Fatal("O did not close it")
	}
	press(w, keyEnter, keyAltShiftO)
	if !w.limboOpen || !w.typing {
		t.Fatalf("alt+shift+o: open %v, typing %v", w.limboOpen, w.typing)
	}
	press(w, keyAltShiftO)
	if w.limboOpen || !w.typing {
		t.Fatalf("alt+shift+o again: open %v, typing %v", w.limboOpen, w.typing)
	}

	w.openInbox()
	press(w, keyAltShiftO)
	if !w.limboOpen || w.inboxOpen {
		t.Errorf("over the inbox: Limbo %v, inbox %v", w.limboOpen, w.inboxOpen)
	}
	w.openInbox()
	if w.limboOpen || !w.inboxOpen {
		t.Errorf("openInbox: Limbo %v, inbox %v", w.limboOpen, w.inboxOpen)
	}
	press(w, keyAltShiftO, keyAltShiftI)
	if w.limboOpen || !w.inboxOpen {
		t.Errorf("alt+shift+i: Limbo %v, inbox %v", w.limboOpen, w.inboxOpen)
	}
}

func TestLimboListLetsOuijaKeysThrough(t *testing.T) {
	w, opened, p := agentTabs(t, "claude", "codex", "claude")
	press(w, keyCtrlQ, keyX, keyY) // the third, kept to bring back
	press(w, keyEnter, keyAltShiftO)
	if !w.limboOpen || !w.typing {
		t.Fatalf("open %v, typing %v", w.limboOpen, w.typing)
	}
	press(w, keyA)
	if keys := (*opened)[1].keys; len(keys) != 0 {
		t.Errorf("the terminal got %q", keys)
	}
	press(w, keyAltShiftT)
	if w.limboOpen || len(p.tabs) != 3 {
		t.Errorf("alt+shift+t: open %v, %d tabs", w.limboOpen, len(p.tabs))
	}

	press(w, keyAltShiftO, keyCtrlQ)
	if w.limboOpen || w.typing {
		t.Errorf("ctrl+q: open %v, typing %v", w.limboOpen, w.typing)
	}
}

func TestHintOverTheLimboButton(t *testing.T) {
	w, _, _ := agentTabs(t, "claude", "codex")
	press(w, keyCtrlQ, keyO)
	w.typing = false
	moon := w.limboRect()
	hover(w, moon.X, moon.Y)
	if text, _ := w.hint(); text != "Limbo: invoke resting tabs · O" {
		t.Errorf("hint %q", text)
	}
	if row := hintRow(w); !strings.Contains(row, "Limbo: invoke resting tabs · O") {
		t.Errorf("row %q", row)
	}
	w.typing = true
	if text, _ := w.hint(); text != chordText(runtime.GOOS, "Limbo: invoke resting tabs · alt+shift+o") {
		t.Errorf("typing: hint %q", text)
	}
	w.limboOpen = false
	w.limbo = nil
	moon = w.limboRect() // it is shorter with nothing in it
	hover(w, moon.X, moon.Y)
	if text, _ := w.hint(); text != "Limbo: send a tab away, bring it back later · O" && text != chordText(runtime.GOOS, "Limbo: send a tab away, bring it back later · alt+shift+o") {
		t.Errorf("empty: hint %q", text)
	}
	w.openLimbo()
	if text, _ := w.hint(); text != "" {
		t.Errorf("over the open list: hint %q", text)
	}
}

func TestTabBarLeavesRoomForLimbo(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex", "claude", "codex", "claude", "codex")
	for _, resting := range []bool{false, true} {
		if resting {
			press(w, keyCtrlQ, keyO)
		}
		for width := 60; width <= 140; width++ {
			w.Update(tea.WindowSizeMsg{Width: width, Height: 36})
			moon := w.limboRect()
			for _, l := range w.tabLabels(p) {
				if at := (Rect{X: l.x, Y: moon.Y, W: l.width(), H: 1}); at.Overlaps(moon) {
					t.Errorf("width %d, %d resting: %q at %v is over the moon at %v", width, len(w.limbo), l.text, at, moon)
				}
			}
		}
	}
}

// Limbo is grouped by project, the newest first, and tells apart two projects of
// one name, the one that went with its last tab included.
func TestLimboListGroupsByProject(t *testing.T) {
	w, opened, p := agentTabs(t, "claude", "codex", "claude")
	press(w, keyCtrlQ, keyO) // the third, of the first project
	press(w, keyN)
	(*opened)[3].dir, (*opened)[3].command = t.TempDir(), "claude"
	w.View()
	second := w.selected()
	p.title, second.title = "api", "api"
	press(w, keyCtrlQ, keyO) // the second project's only tab, and the project with it
	press(w, keyO)           // back on the first, its active tab: codex
	if len(w.limbo) != 3 || len(w.projects) != 1 {
		t.Fatalf("%d resting, %d projects", len(w.limbo), len(w.projects))
	}
	if got := w.limboOrder(); !slices.Equal(got, []int{2, 0, 1}) {
		t.Errorf("order %v", got)
	}
	press(w, keyShiftO)
	list := textIn(w, w.limboListRect())
	first, gone := strings.Index(list, "api #1"), strings.Index(list, "api #2")
	if first < 0 || gone < 0 || first > gone {
		t.Errorf("the headers are not api #1, then api #2:\n%s", list)
	}
}

// A project that went with its last tab is named in Limbo as it will be back,
// after a restart too.
func TestLimboNamesTheProjectThatWent(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	name := filepath.Base(p.tabs[0].current().dir)
	press(w, keyCtrlQ, keyO, keyO)
	if len(w.projects) != 0 {
		t.Fatalf("%d projects", len(w.projects))
	}
	press(w, keyShiftO)
	if list := textIn(w, w.limboListRect()); !strings.Contains(list, " "+name+" ") {
		t.Errorf("%q is not in the list:\n%s", name, list)
	}
	w, _ = restart(w)
	press(w, keyShiftO)
	if list := textIn(w, w.limboListRect()); !strings.Contains(list, " "+name+" ") {
		t.Errorf("after a restart, %q is not in the list:\n%s", name, list)
	}
}

// releaseReaches clicks the screen of the terminal of p in sight, lets the
// button go there and reports whether the release reached the program in it.
func releaseReaches(w *workspace, p *project) bool {
	tab := p.current()
	screen := inside(w.boxes(tab)[tab.focus])
	pane := tab.current().pane.(*frontFake)
	pane.mouse = nil
	x, y := screen.X+screen.W/2, screen.Y+screen.H/2
	w.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	w.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
	return slices.ContainsFunc(pane.mouse, func(e uv.MouseEvent) bool {
		_, release := e.(uv.MouseReleaseEvent)
		return release
	})
}

// A click on the list or the balloon that opens a dialog has its release, even
// with the dialog open: once the dialog is gone, the next release is not taken
// for it, and reaches the terminal it is let go over.
func TestReleaseOfAClickThatOpensADialog(t *testing.T) {
	t.Run("forget, in Limbo", func(t *testing.T) {
		w, _, p := agentTabs(t, "claude", "codex")
		// Codex rests, and claude gets a shell beside it, which takes the mouse.
		press(w, keyCtrlQ, keyO, keyS, keyCtrlQ, keyShiftO)
		at := limboEntry(t, w, 0)
		w.Update(tea.MouseClickMsg{X: at.X + 4, Y: at.Y, Button: tea.MouseRight})
		if d := w.dialog; d == nil || d.title != "Forget codex?" {
			t.Fatalf("a right click asked %+v", d)
		}
		w.Update(tea.MouseReleaseMsg{X: at.X + 4, Y: at.Y, Button: tea.MouseRight})
		press(w, keyN)
		if w.limboHeld {
			t.Error("Limbo still holds the click")
		}
		press(w, keyEsc)
		if !releaseReaches(w, p) {
			t.Error("the release did not reach the terminal")
		}
	})
	t.Run("Rest, on the balloon", func(t *testing.T) {
		w, p := idleAPI(t)
		press(w, keyCtrlQ, keyS) // the codex tab gets a shell beside it, which takes the mouse
		reveal(w)
		p.tabs[0].current().state = stateWorking // since the question
		rest := w.bannerAt().rest
		w.Update(tea.MouseClickMsg{X: rest.X + 1, Y: rest.Y, Button: tea.MouseLeft})
		if d := w.dialog; d == nil || d.title != "Rest tab 1 (claude)?" {
			t.Fatalf("Rest asked %+v", d)
		}
		w.Update(tea.MouseReleaseMsg{X: rest.X + 1, Y: rest.Y, Button: tea.MouseLeft})
		press(w, keyN)
		if w.noticeHeld {
			t.Error("the balloon still holds the click")
		}
		if !releaseReaches(w, p) {
			t.Error("the release did not reach the terminal")
		}
	})
}

// The balloon does not come over the open list, where it would take its clicks.
func TestNoBalloonOverLimbo(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	press(w, keyCtrlQ, keyShiftO)
	tell(w, p.tabs[0].current(), stateDone)
	reveal(w)
	if b := w.bannerAt().whole; b.W > 0 {
		t.Errorf("a balloon at %v", b)
	}
}

// The moon comes after the split, side by side with it and the bell, whether
// anything rests there or not.
func TestMoonStaysBetweenTheSplitAndTheBell(t *testing.T) {
	w, _, p := agentTabs(t, "claude", "codex")
	beside := func() {
		t.Helper()
		for _, l := range w.tabLabels(p) {
			if l.tab != addSplit {
				continue
			}
			moon, bell := w.limboRect(), w.bellRect()
			if l.x+l.width() != moon.X || moon.X+moon.W != bell.X {
				t.Errorf("split at %d, %d wide, moon %v, bell %v", l.x, l.width(), moon, bell)
			}
			return
		}
		t.Fatal("no split")
	}
	beside()
	press(w, keyCtrlQ, keyO)
	beside()
}
