// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/plugins/changes"
	"github.com/discorgento/ouija/internal/workspace/plugins/files"
	"github.com/discorgento/ouija/internal/workspace/ui"

	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// fakePane records what it received.
type fakePane struct {
	keys   []string
	pastes []string
	sizes  [][2]int
	screen string
	exited bool
	closed int
}

func (p *fakePane) Resize(w, h int)           { p.sizes = append(p.sizes, [2]int{w, h}) }
func (p *fakePane) SendKey(k tea.KeyPressMsg) { p.keys = append(p.keys, k.String()) }
func (p *fakePane) Paste(s string)            { p.pastes = append(p.pastes, s) }
func (p *fakePane) Render() string            { return p.screen }
func (p *fakePane) Exited() bool              { return p.exited }
func (p *fakePane) Close()                    { p.closed, p.exited = p.closed+1, true }

func quits(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

// terminalFake is a fakePane that takes the mouse and has a location.
type terminalFake struct {
	fakePane
	argv         []string
	startDir     string
	dir, command string
	mouse        []uv.MouseEvent
	scrolled     int
}

func (p *terminalFake) SendMouse(m uv.MouseEvent)  { p.mouse = append(p.mouse, m) }
func (p *terminalFake) Wheel(m uv.MouseWheelEvent) { p.mouse = append(p.mouse, m) }
func (p *terminalFake) Scrolled() int              { return p.scrolled }
func (p *terminalFake) Location() (string, string) { return p.dir, p.command }

// startDir is where the test workspace opens. It is absolute on every system,
// as a saved folder must be: "/start" alone is not on Windows.
var startDir, _ = filepath.Abs("/start")

func testWorkspace() (*workspace, *[]*terminalFake) {
	opened := &[]*terminalFake{}
	w := newWorkspace([]string{"sh"}, startDir, func(argv []string, dir string, _, _ int, _ chan<- struct{}) paneView {
		p := &terminalFake{argv: argv, startDir: dir}
		p.screen = "a shell"
		*opened = append(*opened, p)
		return p
	})
	w.home = "/home/someone"
	w.installed, w.find = nil, nil                                         // what the machine has is not for the tests to see
	w.plugins = []plugins.Plugin{w.plugins[0], files.New(), changes.New()} // the manager stays first
	w.Update(tea.WindowSizeMsg{Width: 100, Height: 31})
	return w, opened
}

var (
	keyCtrlN = tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl}
	keyCtrlQ = tea.KeyPressMsg{Code: 'q', Mod: tea.ModCtrl}
	keyTab   = tea.KeyPressMsg{Code: tea.KeyTab}
	keyEnter = tea.KeyPressMsg{Code: tea.KeyEnter}
	keyUp    = tea.KeyPressMsg{Code: tea.KeyUp}
	keyDown  = tea.KeyPressMsg{Code: tea.KeyDown}
	keyLeft  = tea.KeyPressMsg{Code: tea.KeyLeft}
	keyRight = tea.KeyPressMsg{Code: tea.KeyRight}
	keyEsc   = tea.KeyPressMsg{Code: tea.KeyEscape}
	keyD     = tea.KeyPressMsg{Code: 'd', Text: "d"}
	keyB     = tea.KeyPressMsg{Code: 'b', Text: "b"}
	keyN     = tea.KeyPressMsg{Code: 'n', Text: "n"}
	keyS     = tea.KeyPressMsg{Code: 's', Text: "s"}
	keyQ     = tea.KeyPressMsg{Code: 'q', Text: "q"}
	keyT     = tea.KeyPressMsg{Code: 't', Text: "t"}
	keyX     = tea.KeyPressMsg{Code: 'x', Text: "x"}
	keyY     = tea.KeyPressMsg{Code: 'y', Text: "y"}
)

// press sends the keys and reports whether any of them quit.
func press(w *workspace, keys ...tea.KeyPressMsg) (quit bool) {
	for _, k := range keys {
		_, cmd := w.Update(k)
		// With a field open nothing quits, and its commands wait for the
		// cursor to blink.
		if !w.editing() {
			quit = quit || quits(cmd)
		}
	}
	return quit
}

func click(w *workspace, x, y int) (quit bool) {
	_, cmd := w.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	return quits(cmd)
}

func text(w *workspace) string { return ansi.Strip(w.View().Content) }

// find returns the cell where s first appears on the screen.
func find(t *testing.T, w *workspace, s string) (x, y int) {
	t.Helper()
	for y, line := range strings.Split(text(w), "\n") {
		if before, _, ok := strings.Cut(line, s); ok {
			return ansi.StringWidth(before), y
		}
	}
	t.Fatalf("no %q on the screen:\n%s", s, text(w))
	return 0, 0
}

// clickOn clicks the cell that is offset cells into the first s on the screen.
func clickOn(t *testing.T, w *workspace, s string, offset int) bool {
	t.Helper()
	x, y := find(t, w, s)
	return click(w, x+offset, y)
}

// closeButton clicks the first × after the first s on the screen.
func closeButton(t *testing.T, w *workspace, s string) {
	t.Helper()
	x, y := find(t, w, s)
	rest := ansi.TruncateLeft(strings.Split(text(w), "\n")[y], x, "")
	before, _, ok := strings.Cut(rest, "×")
	if !ok {
		t.Fatalf("no × after %q on %q", s, rest)
	}
	click(w, x+ansi.StringWidth(before), y)
}

func shows(t *testing.T, w *workspace, wants ...string) {
	t.Helper()
	got := text(w)
	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Errorf("the screen misses %q:\n%s", want, got)
		}
	}
}

func TestWorkspaceStartsNothingByItself(t *testing.T) {
	w, opened := testWorkspace()
	if len(*opened) != 0 {
		t.Fatalf("started %d terminals", len(*opened))
	}
	shows(t, w, "ouija", plainIcons.newProjectLabel(), "PROJECTS", "none yet", "AGENTS", "none running",
		"cd into your project", "BOARD")
}

func TestWorkspaceNewProjectIsAShell(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter)
	if len(*opened) != 1 || !w.typing {
		t.Fatalf("%d terminals, typing %v", len(*opened), w.typing)
	}
	p := (*opened)[0]
	if p.startDir != startDir || !slices.Equal(p.argv, []string{"sh"}) {
		t.Errorf("started %q in %s", p.argv, p.startDir)
	}
	shows(t, w, "a shell", "TERMINAL")
}

// The project takes the name of the folder the user goes to, with its branch,
// and each tab the name of what it runs.
func TestWorkspaceFollowsTheFolder(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter)
	shows(t, w, "● start", "1 sh ⚑ ×", "● sh  "+startDir)
	repo := t.TempDir()
	write(t, filepath.Join(repo, "alpha", ".git", "HEAD"), "ref: refs/heads/main\n")
	w.home = repo
	p := (*opened)[0]
	p.dir, p.command = filepath.Join(repo, "alpha"), "claude"
	shows(t, w, "● alpha", "⎇ main", "1 ● claude ⚑ ×", "● claude  "+filepath.Join("~", "alpha"))
	// Once ended, it keeps the last folder.
	p.dir, p.command, p.exited = "", "", true
	shows(t, w, "○ alpha", "○ sh (exited)  "+filepath.Join("~", "alpha"), "1 ○ sh ⚑ ×")
}

func TestWorkspaceTabs(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter)
	(*opened)[0].dir, (*opened)[0].command = "/code/alpha", "claude"
	w.View() // notes where the first tab is
	press(w, keyCtrlQ, keyT)
	if len(*opened) != 2 || len(w.projects) != 1 || !w.typing {
		t.Fatalf("%d terminals, %d projects", len(*opened), len(w.projects))
	}
	// A new tab starts in the folder of the one it was opened from.
	if got := (*opened)[1].startDir; got != "/code/alpha" {
		t.Errorf("the tab started in %s", got)
	}
	(*opened)[1].dir, (*opened)[1].command = "/code/alpha/web", "opencode"
	shows(t, w, "1 ● claude ⚑ ×", "2 ● opencode ⚑ ×", "● alpha", "2 tabs")
	// Keys go to the active tab; the arrows change it from the menu.
	press(w, keyA, keyCtrlQ, keyLeft, keyEnter, keyQ)
	if !slices.Equal((*opened)[0].keys, []string{"q"}) || !slices.Equal((*opened)[1].keys, []string{"a"}) {
		t.Errorf("keys %q and %q", (*opened)[0].keys, (*opened)[1].keys)
	}
	press(w, keyCtrlQ, keyRight, keyRight) // around
	if w.projects[0].active != 0 {
		t.Errorf("active = %d", w.projects[0].active)
	}
}

func TestWorkspaceSplitsATab(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter)
	(*opened)[0].dir, (*opened)[0].command = "/code/alpha", "claude"
	w.View()
	press(w, keyCtrlQ, keyS)
	if len(*opened) != 2 || len(w.projects[0].tabs) != 1 || !w.typing {
		t.Fatalf("%d terminals", len(*opened))
	}
	if got := (*opened)[1].startDir; got != "/code/alpha" {
		t.Errorf("the split started in %s", got)
	}
	(*opened)[0].screen, (*opened)[1].screen = "left screen", "right screen"
	(*opened)[1].command = "codex"
	shows(t, w, "left screen", "right screen", "● claude", "● codex", "1 ● codex +1 ⚑ ×")
	// Both shrink to share the width.
	last := func(i int) [2]int { s := (*opened)[i].sizes; return s[len(s)-1] }
	if last(0) != [2]int{28, 20} || last(1) != [2]int{30, 20} {
		t.Errorf("sizes = %v and %v", (*opened)[0].sizes, (*opened)[1].sizes)
	}
	// Tab moves the focus from the menu, and keys follow it.
	press(w, keyA, keyCtrlQ, keyTab, keyEnter, keyQ)
	if !slices.Equal((*opened)[1].keys, []string{"a"}) || !slices.Equal((*opened)[0].keys, []string{"q"}) {
		t.Errorf("keys %q and %q", (*opened)[0].keys, (*opened)[1].keys)
	}
	// Four fit; a fifth is not opened and the button goes away.
	press(w, keyCtrlQ, keyS, keyCtrlQ, keyS, keyCtrlQ, keyS)
	if len(*opened) != maxPanes || strings.Contains(text(w), "split ") && strings.Contains(text(w), plainIcons.splitLabel()) {
		t.Errorf("%d terminals:\n%s", len(*opened), text(w))
	}
	// Closing one gives its room back.
	press(w, keyX, keyY)
	if (*opened)[3].closed != 1 || len(w.projects[0].current().terms) != 3 {
		t.Errorf("closed %d", (*opened)[3].closed)
	}
}

func TestWorkspaceSplitsAndFocusesWithTheMouse(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter)
	clickOn(t, w, plainIcons.splitLabel(), 2)
	if len(*opened) != 2 {
		t.Fatalf("%d terminals", len(*opened))
	}
	(*opened)[0].screen, (*opened)[1].screen = "left screen", "right screen"
	press(w, keyCtrlQ)
	clickOn(t, w, "left screen", 3)
	focus := w.projects[0].current().focus
	first := (*opened)[0]
	if focus != 0 || !w.typing || len(first.mouse) != 1 || len((*opened)[1].mouse) != 0 {
		t.Fatalf("focus %d, mouse %v", focus, first.mouse)
	}
	if m := first.mouse[0].Mouse(); m.X != 3 || m.Y != 0 {
		t.Errorf("click = %+v", m)
	}
	// The wheel reaches the one under it without taking the focus.
	x, y := find(t, w, "right screen")
	w.Update(tea.MouseWheelMsg{X: x, Y: y + 1, Button: tea.MouseWheelDown})
	if w.projects[0].current().focus != 0 || len((*opened)[1].mouse) != 1 {
		t.Errorf("mouse %v", (*opened)[1].mouse)
	}
	// The × of a header closes that terminal.
	(*opened)[1].command = "codex"
	closeButton(t, w, "● codex")
	shows(t, w, "Close this terminal (codex)?")
	press(w, keyY)
	if (*opened)[1].closed != 1 || first.closed != 0 || len(w.projects[0].current().terms) != 1 {
		t.Errorf("closed %d and %d", first.closed, (*opened)[1].closed)
	}
}

func TestWorkspaceListsTheAgents(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyS, keyCtrlQ, keyT, keyCtrlQ, keyN, keyCtrlQ)
	set := func(i int, dir, command string) { (*opened)[i].dir, (*opened)[i].command = dir, command }
	set(0, "/code/alpha", "claude")
	set(1, "/code/alpha", "vim") // not an agent
	set(2, "/code/alpha", "opencode")
	set(3, "/code/beta", "codex")
	shows(t, w, "● #1 claude", "● #2 opencode", "● #1 codex")
	w.View()
	var names []string
	for _, a := range w.agents() {
		names = append(names, a.name)
	}
	if !slices.Equal(names, []string{"claude", "opencode", "codex"}) {
		t.Fatalf("agents = %q", names)
	}
	// A click goes to its project, tab and terminal.
	_, button := find(t, w, "AGENTS")
	click(w, 6, button+3) // the first agent, under its folder
	p := w.projects[0]
	if w.cursor != 1 || p.active != 0 || p.current().focus != 0 || !w.typing {
		t.Errorf("cursor %d, tab %d, focus %d", w.cursor, p.active, p.current().focus)
	}
	click(w, 6, button+4)
	if p.active != 1 {
		t.Errorf("tab = %d", p.active)
	}
	// One that ended leaves the list.
	(*opened)[0].exited = true
	if got := len(w.agents()); got != 2 {
		t.Errorf("%d agents", got)
	}
}

func TestWorkspaceHidesTheSidebar(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter)
	clickOn(t, w, "«", 0)
	if !w.collapsed || strings.Contains(text(w), "PROJECTS") {
		t.Fatalf("screen:\n%s", text(w))
	}
	sizes := (*opened)[0].sizes
	if got := sizes[len(sizes)-1]; got != [2]int{79, 20} {
		t.Errorf("size = %v", got)
	}
	shows(t, w, "1 sh ⚑ ×")
	if _, y := find(t, w, "»"); y != w.logoRow() {
		t.Errorf("the button that shows it is at row %d", y)
	}
	clickOn(t, w, "»", 0)
	if w.collapsed {
		t.Fatal("still hidden")
	}
	press(w, keyCtrlQ, keyB)
	if !w.collapsed {
		t.Error("b did not hide it")
	}
	// It can be brought back with no project open too.
	press(w, keyX, keyY)
	clickOn(t, w, "»", 0)
	if w.collapsed {
		t.Error("still hidden")
	}
}

func TestWorkspaceClosesATerminal(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyT, keyCtrlQ, keyX)
	second := (*opened)[1]
	if second.closed != 0 || w.dialog == nil {
		t.Fatalf("x closed at once:\n%s", text(w))
	}
	shows(t, w, "Close this terminal (sh)?", "Close (y)", "Cancel (esc)", "CONFIRM")
	// Enter on its own keeps it: Cancel is the selected button.
	press(w, keyEnter)
	if second.closed != 0 || w.dialog != nil {
		t.Fatal("enter closed it")
	}
	press(w, keyX, keyY)
	if second.closed != 1 || len(w.projects[0].tabs) != 1 || (*opened)[0].closed != 0 {
		t.Fatalf("closed %d, tabs %d", second.closed, len(w.projects[0].tabs))
	}
	(*opened)[0].exited = true
	press(w, keyX) // no question: nothing runs
	if len(w.projects) != 0 || w.cursor != 0 || w.dialog != nil {
		t.Errorf("projects %d, cursor %d", len(w.projects), w.cursor)
	}
}

func TestWorkspaceClosesATabWithTheMouse(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyT, keyCtrlQ, keyT) // typing in the third
	(*opened)[0].command, (*opened)[1].command, (*opened)[2].command = "one", "two", "three"
	closeButton(t, w, "1 one")
	if w.dialog == nil {
		t.Fatal("no question")
	}
	// Nothing reaches the terminal behind the question.
	press(w, keyA)
	w.Update(tea.PasteMsg{Content: "x"})
	click(w, 60, 3)
	if p := (*opened)[2]; len(p.keys)+len(p.pastes)+len(p.mouse) != 0 || w.dialog == nil {
		t.Fatalf("the terminal got %q %q %v", p.keys, p.pastes, p.mouse)
	}
	clickOn(t, w, "Close tab (y)", 2)
	if (*opened)[0].closed != 1 || w.focused().pane != (*opened)[2] || !w.typing {
		t.Errorf("closed %d, active %d", (*opened)[0].closed, w.projects[0].active)
	}
	closeButton(t, w, "1 two")
	clickOn(t, w, "Cancel (esc)", 2)
	if (*opened)[1].closed != 0 || w.dialog != nil || !w.typing {
		t.Error("cancel did not keep the tab")
	}
}

func TestWorkspaceDeletesAProject(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyT, keyCtrlQ, keyN, keyCtrlQ, keyUp, keyD)
	shows(t, w, "Remove project start from ouija?", "Ends 2 terminals", "files are not touched")
	press(w, keyEsc)
	if len(w.projects) != 2 {
		t.Fatal("deleted on cancel")
	}
	press(w, keyD, keyRight, keyEnter) // choosing the button
	if len(w.projects) != 1 || (*opened)[0].closed == 0 || (*opened)[1].closed == 0 || (*opened)[2].closed != 0 {
		t.Fatalf("projects %d", len(w.projects))
	}
	(*opened)[2].exited = true
	press(w, keyD) // nothing runs: no question
	if len(w.projects) != 0 || w.cursor != 0 {
		t.Errorf("projects %d, cursor %d", len(w.projects), w.cursor)
	}
}

// Deleting another project leaves the user where they were.
func TestWorkspaceDeletesAProjectWithTheMouse(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyN) // typing in the second
	(*opened)[0].dir, (*opened)[1].dir = "/code/alpha", "/code/beta"
	closeButton(t, w, "● alpha")
	shows(t, w, "Remove project alpha from ouija?")
	clickOn(t, w, "Remove project (y)", 1)
	if len(w.projects) != 1 || w.cursor != 1 || !w.typing || (*opened)[1].closed != 0 {
		t.Fatalf("projects %d, cursor %d, typing %v", len(w.projects), w.cursor, w.typing)
	}
	closeButton(t, w, "● beta")
	press(w, keyY)
	if len(w.projects) != 0 || w.typing {
		t.Errorf("projects %d, typing %v", len(w.projects), w.typing)
	}
	shows(t, w, "none yet")
}

func TestWorkspaceTypesIntoTheTerminalUntilCtrlQ(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter)
	p := (*opened)[0]
	if press(w, keyA, keyQ, keyX, keyD, keyCtrlC, keyCtrlN, keyEsc, keyY) {
		t.Fatal("quit")
	}
	w.Update(tea.PasteMsg{Content: "pasted"})
	if want := []string{"a", "q", "x", "d", "ctrl+c", "ctrl+n", "esc", "y"}; !slices.Equal(p.keys, want) {
		t.Errorf("keys = %q, want %q", p.keys, want)
	}
	if press(w, keyCtrlQ) || w.typing || p.closed != 0 {
		t.Errorf("ctrl+q: typing %v, closed %d", w.typing, p.closed)
	}
	w.Update(tea.PasteMsg{Content: "late"})
	press(w, keyA)
	if len(p.keys) != 8 || !slices.Equal(p.pastes, []string{"pasted"}) {
		t.Errorf("keys %q, pastes %q", p.keys, p.pastes)
	}
	press(w, keyEnter) // back in
	if !w.typing || len(*opened) != 1 {
		t.Errorf("typing %v, %d terminals", w.typing, len(*opened))
	}
}

func TestWorkspaceAsksBeforeQuitting(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter, keyCtrlQ)
	if press(w, keyQ) {
		t.Fatal("q quit at once")
	}
	shows(t, w, "Quit ouija?", "Ends 1 terminal ")
	if press(w, keyQ, keyEsc) || (*opened)[0].closed != 0 {
		t.Fatal("quit without a yes")
	}
	if !press(w, keyQ, keyY) || (*opened)[0].closed == 0 {
		t.Error("did not close the terminal and quit")
	}
}

func TestWorkspaceQuitsFromTheDialogButton(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyQ)
	if !clickOn(t, w, "Quit (y)", 1) {
		t.Error("the button did not quit")
	}
}

func TestWorkspaceQuitsAtOnceWithNothingOpen(t *testing.T) {
	w, _ := testWorkspace()
	if !press(w, keyQ) {
		t.Error("q did not quit")
	}
}

func TestWorkspaceMouse(t *testing.T) {
	w, opened := testWorkspace()
	clickOn(t, w, plainIcons.newProjectLabel(), 0) // the sidebar's button comes first
	clickOn(t, w, plainIcons.newProjectLabel(), 0)
	if len(w.projects) != 2 || w.cursor != 2 || !w.typing {
		t.Fatalf("%d projects, cursor %d, typing %v", len(w.projects), w.cursor, w.typing)
	}
	(*opened)[0].dir, (*opened)[1].dir = "/code/alpha", "/code/beta"
	clickOn(t, w, "● alpha", 3)
	if w.cursor != 1 || !w.typing {
		t.Errorf("cursor %d, typing %v", w.cursor, w.typing)
	}
	click(w, 3, 15) // empty sidebar
	if w.typing || w.cursor != 1 || len(*opened) != 2 {
		t.Errorf("cursor %d, typing %v", w.cursor, w.typing)
	}
	// Over the terminal the wheel is passed on, placed inside its screen.
	screen := inside(w.paneBoxes(1)[0])
	w.Update(tea.MouseWheelMsg{X: screen.X + 4, Y: screen.Y + 2, Button: tea.MouseWheelUp})
	first := (*opened)[0]
	if len(first.mouse) != 1 || w.typing {
		t.Fatalf("mouse %v, typing %v", first.mouse, w.typing)
	}
	if m := first.mouse[0].Mouse(); m.X != 4 || m.Y != 2 || m.Button != uv.MouseWheelUp {
		t.Errorf("wheel = %+v", m)
	}
	click(w, screen.X, screen.Y)
	if !w.typing || len(first.mouse) != 2 || len((*opened)[1].mouse) != 0 {
		t.Errorf("typing %v, mouse %v", w.typing, first.mouse)
	}
	// The frame around it and the status line are nobody's.
	click(w, screen.X-1, screen.Y)
	click(w, screen.X, screen.Y-1)
	click(w, screen.X+4, 30)
	if len(first.mouse) != 2 {
		t.Errorf("mouse %v", first.mouse)
	}
}

func TestWorkspaceWelcomeButton(t *testing.T) {
	w, _ := testWorkspace()
	_, button, _ := w.welcome()
	// The sidebar has a button too: this one is the last on its line.
	line := strings.Split(text(w), "\n")[button.Y]
	at := strings.LastIndex(line, "     "+plainIcons.newProjectLabel()+"     ")
	if at < 0 || ansi.StringWidth(line[:at]) != button.X {
		t.Errorf("the button is not drawn at %d: %q", button.X, line)
	}
	click(w, button.X+1, button.Y)
	if len(w.projects) != 1 {
		t.Errorf("%d projects", len(w.projects))
	}
}

func TestWorkspaceClicksTheTabBar(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter)
	for _, l := range w.tabLabels(w.projects[0]) { // the sidebar has a + too
		if l.tab == addTab {
			click(w, l.x+1, tabRow)
		}
	}
	if len(*opened) != 2 || len(w.projects) != 1 || w.projects[0].active != 1 {
		t.Fatalf("%d terminals, %d projects", len(*opened), len(w.projects))
	}
	press(w, keyCtrlQ)
	clickOn(t, w, "1 sh", 0)
	if w.projects[0].active != 0 || !w.typing || w.dialog != nil {
		t.Errorf("active %d, typing %v", w.projects[0].active, w.typing)
	}
}

func TestWorkspaceKeepsTheActiveTabInSight(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter)
	for range 30 {
		press(w, keyCtrlQ, keyT)
	}
	for range 31 {
		active := w.projects[0].active
		shows(t, w, fmt.Sprintf(" %d sh ⚑ × ", active+1), " + ")
		if t.Failed() {
			return
		}
		press(w, keyCtrlQ, keyLeft)
	}
}

func TestWorkspaceClickFindsScrolledProjects(t *testing.T) {
	w, _ := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 100, Height: 20})
	for range 12 {
		press(w, keyN, keyCtrlQ)
	}
	s := w.sidebarRows()
	if s.count >= 12 || s.first != 12-s.count {
		t.Fatalf("plan = %+v", s)
	}
	click(w, 8, listRow) // the first line of the list
	if w.cursor != s.first+1 {
		t.Errorf("cursor = %d, want %d", w.cursor, s.first+1)
	}
}

func TestWorkspaceResizesEveryTab(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyT)
	w.Update(tea.WindowSizeMsg{Width: 150, Height: 41})
	for i, p := range *opened {
		if got := p.sizes[len(p.sizes)-1]; got != [2]int{113, 30} {
			t.Errorf("tab %d size = %v", i, got)
		}
	}
}

func TestWorkspaceViewFillsTheScreen(t *testing.T) {
	for _, size := range [][2]int{{160, 45}, {80, 24}, {40, 12}, {30, 8}} {
		for _, collapsed := range []bool{false, true} {
			w, opened := testWorkspace()
			w.collapsed = collapsed
			w.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			check := func(state string) {
				lines := strings.Split(w.View().Content, "\n")
				if len(lines) != size[1] {
					t.Fatalf("%s %v %v: %d lines", state, size, collapsed, len(lines))
				}
				for i, line := range lines {
					if got := ansi.StringWidth(line); got != size[0] {
						t.Fatalf("%s %v %v: line %d is %d wide", state, size, collapsed, i, got)
					}
				}
			}
			check("welcome")
			for i := range 24 {
				key := []tea.KeyPressMsg{keyN, keyT, keyS, keyS, keyS, keyS}[i%6]
				press(w, key)
				p := (*opened)[len(*opened)-1]
				p.screen = strings.Repeat("ç✅", 300) + strings.Repeat("\nline", 80)
				p.dir, p.command = "/code/"+strings.Repeat("long-name-✅", 8), "claude"
				check("terminal")
				press(w, keyCtrlQ)
			}
			selected := strings.Contains(text(w), "\n │ ● ")
			if size[1] >= 24 && !collapsed && !selected {
				t.Errorf("%v: the cursor scrolled out of sight:\n%s", size, text(w))
			}
			press(w, keyD)
			check("dialog")
		}
	}
	for _, size := range [][2]int{{0, 0}, {1, 1}, {5, 3}, {12, 6}, {20, 9}} {
		w, _ := testWorkspace()
		w.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		click(w, 0, 0)
		w.View()
		press(w, keyEnter, keyCtrlQ, keyDown, keyT, keyCtrlQ, keyS, keyCtrlQ, keyX)
		click(w, 1, 1)
		click(w, size[0]-1, size[1]-1)
		w.View() // must not panic
		press(w, keyEsc, keyB)
		w.View()
	}
}

func TestWorkspaceShowsTheKeys(t *testing.T) {
	w, opened := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 100, Height: 50}) // room for every key, and the mode under them
	press(w, keyEnter, keyCtrlQ, tea.KeyPressMsg{Code: '?', Text: "?"})
	shows(t, w, "Keys", "remove the project", "scroll back", "HELP",
		"rename the tab (or right-click it)", "rename the project (or right-click)")
	// Any key closes it, and does nothing else.
	press(w, keyQ)
	if w.help || w.dialog != nil || len(w.projects) != 1 {
		t.Fatalf("help %v, dialog %v", w.help, w.dialog)
	}
	press(w, tea.KeyPressMsg{Code: '?', Text: "?"})
	click(w, 50, 12)
	if w.help || w.typing || len((*opened)[0].mouse) != 0 {
		t.Errorf("help %v, typing %v", w.help, w.typing)
	}
}

// The mouse moving on its own lights what it is over and does nothing else.
func TestWorkspaceHover(t *testing.T) {
	// The credit's underscore blinks by the clock, so two Views a moment apart can differ on a slow
	// machine. This test compares them, and wants only the hover to change.
	old := theme.NoMotion
	t.Cleanup(func() { theme.NoMotion = old })
	theme.NoMotion = true
	w, opened := testWorkspace()
	press(w, keyEnter)
	plain := w.View().Content
	x, y := find(t, w, "×")
	w.Update(tea.MouseMotionMsg{X: x, Y: y}) // what it asks of the terminal is the pointer's
	// Apart from the hint on the rule under the bar, only the colors change.
	without := func(s string) string {
		rows := strings.Split(ansi.Strip(s), "\n")
		return strings.Join(slices.Delete(rows, tabRow+1, tabRow+2), "\n")
	}
	if w.View().Content == plain || without(w.View().Content) != without(plain) {
		t.Error("the × under the mouse did not light up")
	}
	if !strings.Contains(hintRow(w), "Close tab · ctrl+q x") { // typing in the terminal
		t.Errorf("no hint under the ×: %q", hintRow(w))
	}
	screen := inside(w.paneBoxes(1)[0])
	w.Update(tea.MouseMotionMsg{X: screen.X, Y: screen.Y})
	if p := (*opened)[0]; len(p.mouse) != 0 || !w.typing || w.dialog != nil {
		t.Errorf("mouse %v, typing %v", p.mouse, w.typing)
	}
	// Dragging is passed on.
	w.Update(tea.MouseMotionMsg{X: screen.X, Y: screen.Y, Button: tea.MouseLeft})
	if len((*opened)[0].mouse) != 1 {
		t.Errorf("mouse %v", (*opened)[0].mouse)
	}
}

func TestWorkspaceShowsHowFarItScrolled(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter)
	(*opened)[0].scrolled = 42
	shows(t, w, "↑ 42")
}

func TestRoundEnds(t *testing.T) {
	for _, c := range []struct {
		name string
		env  map[string]string
		want bool
	}{
		{"asked for", map[string]string{"OUIJA_ROUND": "1", "TERM": "linux"}, true},
		{"refused", map[string]string{"OUIJA_ROUND": "0", "KITTY_WINDOW_ID": "1"}, false},
		{"kitty", map[string]string{"KITTY_WINDOW_ID": "1"}, true},
		{"VS Code", map[string]string{"TERM_PROGRAM": "vscode"}, true},
		{"Windows Terminal", map[string]string{"WT_SESSION": "1"}, true},
		{"over SSH", map[string]string{"SSH_CONNECTION": "a b c d"}, false},
		{"Linux console", map[string]string{"TERM": "linux"}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, k := range []string{"OUIJA_ROUND", "GHOSTTY_RESOURCES_DIR", "KITTY_WINDOW_ID",
				"WEZTERM_PANE", "ITERM_PROFILE", "TERM_PROGRAM", "WT_SESSION", "SSH_CONNECTION", "TERM"} {
				t.Setenv(k, c.env[k])
			}
			if got := roundEnds(); got != c.want {
				t.Errorf("roundEnds() = %v, want %v", got, c.want)
			}
		})
	}
}

// The terminal's background is kept unless another is asked for.
func TestOwnBackground(t *testing.T) {
	for value, want := range map[string]bool{
		"": false, "0": false, "purple": false, "#12345": false, "#zzzzzz": false,
		"1": true, "#241b2f": true, "#241B2F": true,
	} {
		t.Setenv("OUIJA_BACKGROUND", value)
		w, _ := testWorkspace()
		w.background = ownBackground()
		if got := w.View().BackgroundColor != nil; got != want {
			t.Errorf("OUIJA_BACKGROUND=%q paints a background: %v", value, got)
		}
	}
}

// The Nerd Font icons take the place of the others: nothing moves.
func TestNerdIconsKeepTheLayout(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyT, keyCtrlQ)
	before := strings.Split(text(w), "\n")
	w.icons = nerdIcons
	after := text(w)
	if !strings.Contains(after, nerdIcons.pin) || strings.Contains(after, plainIcons.pin) {
		t.Fatalf("the icons did not change:\n%s", after)
	}
	for i, line := range strings.Split(after, "\n") {
		if got, want := ansi.StringWidth(line), ansi.StringWidth(before[i]); got != want {
			t.Errorf("line %d is %d wide, not %d:\n%s", i, got, want, line)
		}
	}
}

// Round ends take the place of the spaces: nothing moves.
func TestWorkspaceRoundPills(t *testing.T) {
	// The credit's scramble and underscore move by the clock, so two Views a moment apart can
	// differ on a slow machine. This test compares them, and wants only the ends to change.
	old := theme.NoMotion
	t.Cleanup(func() { theme.NoMotion = old })
	theme.NoMotion = true
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyT, keyCtrlQ)
	square := text(w)
	w.rounded = true
	round := text(w)
	if !strings.Contains(round, ui.LeftCap) || strings.Contains(square, ui.LeftCap) {
		t.Fatal("the ends are round only where asked")
	}
	if got := strings.NewReplacer(ui.LeftCap, " ", ui.RightCap, " ").Replace(round); got != square {
		t.Errorf("the rounded screen moved things:\n%s\n%s", square, round)
	}
	press(w, keyD)
	for i, line := range strings.Split(w.View().Content, "\n") {
		if got := ansi.StringWidth(line); got != 100 {
			t.Fatalf("line %d is %d wide", i, got)
		}
	}
}

// play runs the animation to its end, and returns the screens it went through.
func play(t *testing.T, w *workspace) (screens []string) {
	t.Helper()
	for range welcomeTicks + 2 {
		screens = append(screens, w.View().Content)
		if _, cmd := w.Update(animMsg{w.run}); cmd == nil {
			return screens
		}
	}
	t.Fatal("the animation never rests")
	return nil
}

func TestWorkspaceWelcomeMoves(t *testing.T) {
	w, _ := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	if w.animate() == nil {
		t.Fatal("nothing moves")
	}
	_, button, _ := w.welcome()
	// The intro: the planchette moves and spells the name, the button stays.
	shows(t, w, "◉", "O")
	screens := play(t, w)
	if len(screens) != welcomeTicks+1 {
		t.Errorf("%d screens", len(screens))
	}
	for i, s := range screens {
		lines := strings.Split(ansi.Strip(s), "\n")
		if !strings.Contains(lines[button.Y], plainIcons.newProjectLabel()) {
			t.Fatalf("screen %d: the button moved", i)
		}
		if intro := strings.Contains(ansi.Strip(s), "◉"); intro != (i < introTicks) {
			t.Fatalf("screen %d: intro %v", i, intro)
		}
	}
	if !strings.Contains(ansi.Strip(screens[5]), "O · U · I") {
		t.Errorf("screen 5:\n%s", ansi.Strip(screens[5]))
	}
	// The colors keep flowing after the letters are all there.
	last := len(screens) - 1
	if screens[last] == screens[last-1] || ansi.Strip(screens[last]) == "" {
		t.Error("the gradient stood still")
	}
	shows(t, w, slogan, "/ __ \\")
}

func TestWorkspaceWelcomePlaysAgain(t *testing.T) {
	w, _ := testWorkspace()
	w.animate()
	old := animMsg{w.run}
	press(w, keyEnter) // a project: nothing to show
	if _, cmd := w.Update(old); cmd != nil || w.moving {
		t.Fatal("it moves out of sight")
	}
	_, cmd := w.Update(keyCtrlQ)
	if cmd != nil {
		t.Fatal("nothing changed in sight")
	}
	if _, cmd := w.Update(keyUp); cmd == nil || !w.moving || w.tick != 0 {
		t.Fatalf("back on the welcome: moving %v, tick %d", w.moving, w.tick)
	}
	// A step left over from the first run moves nothing.
	if _, cmd := w.Update(old); cmd != nil || w.tick != 0 {
		t.Errorf("tick = %d", w.tick)
	}
}

// The shortcuts change tab and project without leaving the terminal.
func TestWorkspaceJumps(t *testing.T) {
	w, opened := testWorkspace()
	alt := func(code rune) tea.KeyPressMsg {
		return tea.KeyPressMsg{Code: code, Mod: tea.ModAlt | tea.ModShift | tea.ModNumLock}
	}
	press(w, alt(tea.KeyLeft), alt(tea.KeyDown))       // nothing to go to
	press(w, keyEnter, keyCtrlQ, keyT, keyCtrlQ, keyN) // 2 tabs, then another project
	where := func() [2]int { return [2]int{w.cursor, w.selected().active} }
	for i, tt := range []struct {
		key  rune
		want [2]int
	}{
		{tea.KeyUp, [2]int{1, 1}}, {tea.KeyLeft, [2]int{1, 0}}, {tea.KeyLeft, [2]int{1, 1}},
		{tea.KeyRight, [2]int{1, 0}}, {tea.KeyDown, [2]int{2, 0}}, {tea.KeyDown, [2]int{1, 0}},
	} {
		press(w, alt(tt.key))
		if where() != tt.want || !w.typing {
			t.Fatalf("step %d: %v, typing %v, want %v", i, where(), w.typing, tt.want)
		}
	}
	for i, p := range *opened {
		if len(p.keys) != 0 {
			t.Errorf("terminal %d got %q", i, p.keys)
		}
	}
	// Without both modifiers the key is the terminal's.
	press(w, tea.KeyPressMsg{Code: tea.KeyLeft, Mod: tea.ModAlt})
	if got := (*opened)[0].keys; !slices.Equal(got, []string{"alt+left"}) {
		t.Errorf("keys = %q", got)
	}
	// They work from the menu too, which stays.
	press(w, keyCtrlQ, alt(tea.KeyDown))
	if w.cursor != 2 || w.typing {
		t.Errorf("cursor %d, typing %v", w.cursor, w.typing)
	}
}

var (
	keyR      = tea.KeyPressMsg{Code: 'r', Text: "r"}
	keyShiftR = tea.KeyPressMsg{Code: 'r', Text: "R", ShiftedCode: 'R', Mod: tea.ModShift}
)

// typed sends s key by key.
func typed(w *workspace, s string) {
	for _, r := range s {
		press(w, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

// erase presses backspace n times.
func erase(w *workspace, n int) {
	for range n {
		press(w, tea.KeyPressMsg{Code: tea.KeyBackspace})
	}
}

// rightClickOn right clicks the cell that is offset cells into the first s on
// the screen.
func rightClickOn(t *testing.T, w *workspace, s string, offset int) {
	t.Helper()
	x, y := find(t, w, s)
	w.Update(tea.MouseClickMsg{X: x + offset, Y: y, Button: tea.MouseRight})
	w.Update(tea.MouseReleaseMsg{X: x + offset, Y: y, Button: tea.MouseRight})
}

// agentLines are the sidebar's lines under the AGENTS heading.
func agentLines(t *testing.T, w *workspace) string {
	t.Helper()
	_, y := find(t, w, "AGENTS")
	var b strings.Builder
	for _, line := range strings.Split(text(w), "\n")[y+1:] {
		b.WriteString(ansi.Truncate(line, w.layout().side.W, "") + "\n")
	}
	return b.String()
}

func TestWorkspaceRenamesATab(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter)
	p := (*opened)[0]
	p.command = "claude"
	w.View()
	press(w, keyCtrlQ, keyR)
	// The automatic name is only a placeholder.
	shows(t, w, "Rename tab", "> claude", "Leave empty for the automatic name.",
		"Save (enter)", "Cancel (esc)", "RENAME", "enter save", "esc cancel")
	// The keys that answer a question are letters here.
	if press(w, keyY, keyN, keyQ) {
		t.Fatal("quit")
	}
	typed(w, "hl ?")
	shows(t, w, "> ynqhl ?")
	press(w, keyEnter)
	shows(t, w, "1 ● ynqhl ? ⚑ ×", "BOARD")
	if w.dialog != nil || w.typing || len(p.keys) != 0 {
		t.Errorf("dialog %v, typing %v, keys %q", w.dialog, w.typing, p.keys)
	}
	// It stays whatever runs, and the question to close it uses it.
	p.command = "vim"
	shows(t, w, "1 ynqhl ? ⚑ ×", "● vim")
	press(w, keyX)
	shows(t, w, "Close this terminal (vim)?")
	press(w, keyEsc)
	closeButton(t, w, "1 ynqhl")
	shows(t, w, "Close tab 1 (ynqhl ?)?")
}

func TestWorkspaceGoesBackToTheAutomaticName(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter)
	p := (*opened)[0]
	p.command = "claude"
	w.View()
	// Saving without typing does not freeze the automatic name.
	press(w, keyCtrlQ, keyR, keyEnter)
	p.command = "vim"
	shows(t, w, "1 vim ⚑ ×")
	press(w, keyR)
	typed(w, "web")
	press(w, keyEnter, keyR)
	shows(t, w, "> web") // the field starts with the given name
	typed(w, "site")
	press(w, keyEsc)
	shows(t, w, "1 web ⚑ ×")
	press(w, keyR)
	erase(w, 3)
	shows(t, w, "> vim")
	press(w, keyEnter)
	p.command = "codex"
	shows(t, w, "1 ● codex ⚑ ×")
	// Spaces alone are empty too.
	press(w, keyR)
	typed(w, "   ")
	press(w, keyEnter)
	shows(t, w, "1 ● codex ⚑ ×")
}

func TestWorkspaceRenamesAProject(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter)
	p := (*opened)[0]
	p.dir, p.command = "/code/alpha", "claude"
	w.View()
	press(w, keyCtrlQ, keyShiftR)
	shows(t, w, "Rename project", "> alpha", "RENAME")
	typed(w, "shop")
	press(w, keyEnter)
	p.dir = "/code/beta"
	shows(t, w, "● shop", "1 ● claude ⚑ ×")
	if got := agentLines(t, w); !strings.Contains(got, "shop") {
		t.Errorf("agents:\n%s", got)
	}
	press(w, keyD)
	shows(t, w, "Remove project shop from ouija?")
	press(w, keyEsc, keyShiftR)
	erase(w, 4)
	press(w, keyEnter)
	shows(t, w, "● beta")
}

func TestWorkspaceRenamesNothingOnTheButton(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyR, keyShiftR) // with no project at all
	press(w, keyEnter, keyCtrlQ, keyUp, keyR, keyShiftR)
	if w.cursor != 0 || w.dialog != nil {
		t.Errorf("cursor %d, dialog %v", w.cursor, w.dialog)
	}
}

func TestWorkspaceRenamesAProjectWithoutTheSidebar(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyB, keyShiftR)
	typed(w, "shop")
	press(w, keyEnter, keyB)
	shows(t, w, "● shop")
}

func TestWorkspaceNamedSplitTab(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyS, keyCtrlQ, keyR)
	shows(t, w, "> sh +1")
	typed(w, "pair")
	press(w, keyEnter)
	shows(t, w, "1 pair +1 ⚑ ×")
}

func TestWorkspaceRenamesATabWithTheMouse(t *testing.T) {
	for _, collapsed := range []bool{false, true} {
		w, opened := testWorkspace()
		press(w, keyEnter, keyCtrlQ, keyT) // typing in the second
		if collapsed {
			w.toggleSidebar()
		}
		(*opened)[0].command, (*opened)[1].command = "one", "two"
		rightClickOn(t, w, "1 one", 2)
		menuClick(w, 0) // Rename
		shows(t, w, "Rename tab", "> one")
		if w.projects[0].active != 1 || !w.typing {
			t.Fatalf("active %d, typing %v", w.projects[0].active, w.typing)
		}
		typed(w, "first")
		clickOn(t, w, "Save (enter)", 2)
		shows(t, w, "1 first ⚑ ×", "2 two ⚑ ×", "TERMINAL")
		if w.dialog != nil || w.projects[0].active != 1 || !w.typing {
			t.Errorf("dialog %v, active %d, typing %v", w.dialog, w.projects[0].active, w.typing)
		}
		// The × is part of the tab: it opens the menu too, and closes nothing.
		x, y := find(t, w, "2 two ⚑ ×")
		w.Update(tea.MouseClickMsg{X: x + 6, Y: y, Button: tea.MouseRight})
		menuClick(w, 0) // Rename
		shows(t, w, "Rename tab", "> two")
		typed(w, "second")
		clickOn(t, w, "Cancel (esc)", 2)
		shows(t, w, "2 two ⚑ ×", "TERMINAL")
		// The buttons of the bar take only the left click.
		rightClickOn(t, w, plainIcons.newTabLabel(), 1)
		rightClickOn(t, w, plainIcons.splitLabel(), 2)
		if w.dialog != nil || w.tabMenu != nil || len(*opened) != 2 {
			t.Errorf("dialog %v, menu %v, %d terminals", w.dialog, w.tabMenu, len(*opened))
		}
		for i, p := range *opened {
			if len(p.keys)+len(p.mouse) != 0 || p.closed != 0 {
				t.Errorf("terminal %d got %q %v", i, p.keys, p.mouse)
			}
		}
	}
}

func TestWorkspaceRenamesAProjectWithTheMouse(t *testing.T) {
	for _, typing := range []bool{false, true} {
		w, opened := testWorkspace()
		press(w, keyEnter, keyCtrlQ, keyN) // the second is selected
		if !typing {
			press(w, keyCtrlQ)
		}
		(*opened)[0].dir, (*opened)[1].dir = "/code/alpha", "/code/beta"
		rightClickOn(t, w, "● alpha", 3)
		shows(t, w, "Rename project", "> alpha")
		if w.cursor != 2 || w.typing != typing {
			t.Fatalf("cursor %d, typing %v", w.cursor, w.typing)
		}
		typed(w, "shop")
		press(w, keyEnter)
		shows(t, w, "● shop", "● beta")
		if w.cursor != 2 || w.typing != typing {
			t.Errorf("cursor %d, typing %v", w.cursor, w.typing)
		}
		// Elsewhere in the sidebar the right button does nothing.
		rightClickOn(t, w, plainIcons.newProjectLabel(), 2)
		rightClickOn(t, w, "«", 0)
		rightClickOn(t, w, "AGENTS", 0)
		if w.dialog != nil || w.collapsed || len(w.projects) != 2 || w.typing != typing {
			t.Errorf("dialog %v, collapsed %v, typing %v", w.dialog, w.collapsed, w.typing)
		}
	}
}

// A card is renamed from the welcome too.
func TestWorkspaceRenamesFromTheWelcome(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyUp)
	rightClickOn(t, w, "● start", 3)
	typed(w, "shop")
	press(w, keyEnter)
	shows(t, w, "● shop")
	if w.cursor != 0 {
		t.Errorf("cursor = %d", w.cursor)
	}
}

func TestWorkspaceRightClickInATerminal(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter)
	screen := inside(w.paneBoxes(1)[0])
	w.Update(tea.MouseClickMsg{X: screen.X, Y: screen.Y, Button: tea.MouseRight})
	if p := (*opened)[0]; w.dialog != nil || len(p.mouse) != 1 {
		t.Errorf("dialog %v, mouse %v", w.dialog, p.mouse)
	}
}

func TestWorkspaceRenameBoxKeepsTheInput(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyT, keyCtrlQ, keyEnter) // typing in the second
	rightClickOn(t, w, "1 sh", 2)
	menuClick(w, 0) // Rename
	alt := tea.KeyPressMsg{Code: tea.KeyLeft, Mod: tea.ModAlt | tea.ModShift}
	press(w, keyA, keyCtrlQ, keyCtrlC, alt, keyTab)
	w.Update(tea.PasteMsg{Content: " pasted\nname"})
	x, y := find(t, w, "a shell")
	w.Update(tea.MouseWheelMsg{X: x, Y: y, Button: tea.MouseWheelUp})
	click(w, x, y)
	shows(t, w, "> a pasted name", "RENAME")
	if w.dialog == nil || w.projects[0].active != 1 || !w.typing || w.View().Cursor != nil {
		t.Fatalf("dialog %v, active %d, typing %v", w.dialog, w.projects[0].active, w.typing)
	}
	for i, p := range *opened {
		if len(p.keys)+len(p.pastes)+len(p.mouse) != 0 {
			t.Errorf("terminal %d got %q %q %v", i, p.keys, p.pastes, p.mouse)
		}
	}
}

// The field's own messages, such as its cursor's blink, reach it.
func TestWorkspaceRenameCursorBlinks(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ)
	_, cmd := w.Update(keyR)
	if cmd == nil {
		t.Fatal("the cursor does not start")
	}
	lit := w.View().Content
	if _, next := w.Update(cmd()); next == nil || w.View().Content == lit {
		t.Error("the cursor did not blink")
	}
	press(w, keyEsc)
	x, y := find(t, w, "1 sh")
	w.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseRight})
	x, y = find(t, w, "Rename")
	if _, cmd := w.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft}); cmd == nil {
		t.Error("the cursor does not start from the menu of a right click")
	}
}

func TestWorkspaceLimitsAName(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyShiftR)
	w.Update(tea.PasteMsg{Content: strings.Repeat("a", 39) + "bc"})
	press(w, keyEnter)
	if got, want := w.name(w.projects[0]), strings.Repeat("a", 39)+"b"; got != want {
		t.Errorf("name = %q", got)
	}
}

// The box fits any screen, and follows it when it changes size.
func TestWorkspaceRenameBoxFitsTheScreen(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyShiftR)
	typed(w, "abcdefghijklmnopqrstuvwxyz0123456789END")
	shows(t, w, "> abcdefghij", "6789END")
	w.Update(tea.WindowSizeMsg{Width: 30, Height: 20})
	shows(t, w, "6789END")
	w.Update(tea.WindowSizeMsg{Width: 100, Height: 31})
	shows(t, w, "> abcdefghij", "6789END")
	for _, size := range [][2]int{{80, 24}, {40, 12}, {20, 9}, {9, 6}, {5, 3}, {1, 1}, {0, 0}} {
		w, _ := testWorkspace()
		w.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		press(w, keyEnter, keyCtrlQ, keyR)
		w.View() // the placeholder, without panicking
		typed(w, strings.Repeat("ç✅", 30))
		click(w, size[0]/2, size[1]/2)
		view := w.View().Content
		if size[0] == 0 {
			continue
		}
		lines := strings.Split(view, "\n")
		for i, line := range lines {
			if got := ansi.StringWidth(line); got != size[0] {
				t.Fatalf("%v: line %d is %d wide", size, i, got)
			}
		}
		press(w, keyEsc)
	}
}

// A folder's name is the placeholder, whatever it is made of.
func TestWorkspaceRenameBoxWithAnOddFolder(t *testing.T) {
	for _, name := range []string{"项目", "\u0301"} {
		w, opened := testWorkspace()
		press(w, keyEnter)
		(*opened)[0].dir = filepath.Join(startDir, name)
		w.View()
		press(w, keyCtrlQ, keyShiftR)
		if view := w.View().Content; strings.Contains(view, "\x00") {
			t.Errorf("%q: the screen holds a NUL", name)
		}
		shows(t, w, "Rename project", "> "+strings.Trim(name, "\u0301"))
	}
}

func TestCtrlQAsksEvenWithNothingOpen(t *testing.T) {
	w, _ := testWorkspace()
	first := press(w, keyCtrlQ)
	second := press(w, keyCtrlQ) // again, with the box open
	if first || second {
		t.Fatal("ctrl+q quit without a yes")
	}
	shows(t, w, "Quit ouija?", "Nothing is running.")
	if !press(w, keyY) {
		t.Error("yes did not quit")
	}
}
