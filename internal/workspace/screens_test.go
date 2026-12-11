// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// screens writes the README visuals' scenes, with their colors, as ANSI files:
// make screens turns them into PNGs and a GIF (internal/tools/screenshots).
//
//	go test ./internal/workspace -run '^Test(Screenshots|Demo)$' -screens=/abs/dir
//
// A still is <dir>/<name>.ans; the animation is <dir>/workspace/<NNNN>_<ms>.ans.
var screens = flag.String("screens", "", "write the screenshot scenes as .ans files to this directory")

// The scenes' size, the same as the chat's.
const screenCols, screenRows = 100, 30

// iconRows is the height of the stills that compare the icons.
const iconRows = 16

// scenesDir is where the scenes go: the -screens directory, or, without it, a
// temporary one, so that every test run draws every scene and a scene that no
// longer draws fails the tests, not the next screenshot run.
func scenesDir(t *testing.T) string {
	t.Helper()
	if *screens != "" {
		return *screens
	}
	return t.TempDir()
}

// SGR colors for the staged output.
const (
	orange, green, blue, violet, faint, reset = "\x1b[38;5;209m", "\x1b[38;5;149m", "\x1b[38;5;111m",
		"\x1b[38;5;141m", "\x1b[38;5;243m", "\x1b[m"
	cursor = "\x1b[7m \x1b[27m"
)

// stage is a workspace over made-up projects, whose terminals show what the
// scenes write on them.
type stage struct {
	w      *workspace
	opened *[]*terminalFake
	home   string
}

func newStage(t *testing.T) *stage {
	t.Helper()
	home := t.TempDir()
	for name, branch := range map[string]string{"online-store": "feat/free-shipping", "website": "main"} {
		write(t, filepath.Join(home, "code", name, ".git", "HEAD"), "ref: refs/heads/"+branch+"\n")
	}
	w, opened := testWorkspace()
	w.home, w.dir, w.shell, w.rounded = home, home, []string{"zsh"}, true
	w.icons, w.gitOn = nerdIcons, true
	w.Update(tea.WindowSizeMsg{Width: screenCols, Height: screenRows})
	return &stage{w, opened, home}
}

// term sets the folder, the command and the screen of the terminal i.
func (s *stage) term(i int, folder, command string, lines ...string) {
	p := (*s.opened)[i]
	p.dir = s.home
	if folder != "" {
		p.dir = filepath.Join(s.home, "code", folder)
	}
	p.command, p.screen = command, strings.Join(lines, "\n")
}

// is shows the agent of the terminal i in a state; the staged terminals have no
// screen to read it from.
func (s *stage) is(i int, now state, done bool) {
	s.w.locate() // a new command would drop the state
	for _, t := range s.w.terms() {
		if t.pane == paneView((*s.opened)[i]) {
			t.state, t.done = now, done
		}
	}
}

func prompt(folder, typed string) string {
	if folder == "" {
		folder = "~"
	}
	return blue + folder + reset + violet + " ❯ " + reset + typed
}

var claudeOutput = []string{
	orange + "✻ Claude Code" + reset,
	"",
	"❯ add free shipping over $50",
	"",
	"● I'll check the cart total.",
	faint + "  ⎿ Read src/cart/total.ts" + reset,
	"● Edit src/cart/total.ts",
	faint + "  ⎿ " + green + "+12" + faint + " −2" + reset,
	"● Running the tests…",
	faint + "  ⎿ " + green + "✓ 48 passed" + reset,
}

var codexOutput = []string{
	green + "◆ Codex" + reset,
	"",
	"› review the diff",
	"",
	green + "✓" + reset + " Read 2 files",
	green + "✓" + reset + " No problems found",
	faint + "  One nit: name the" + reset,
	faint + "  50 as a constant." + reset,
}

var opencodeOutput = []string{
	blue + "▣ OpenCode" + reset,
	"",
	"┃ make the header sticky",
	"",
	"  Edited src/header.css",
	faint + "  position: sticky;" + reset,
}

// busy is a stage in the middle of the work: two projects, three agents.
func busy(t *testing.T) *stage {
	t.Helper()
	s := newStage(t)
	press(s.w, keyEnter, keyCtrlQ, keyS, keyCtrlQ, keyT, keyCtrlQ, keyN, keyCtrlQ)
	s.term(0, "online-store", "claude", claudeOutput...)
	s.term(1, "online-store", "codex", append(slices.Clone(codexOutput), "", "Apply the fix? (y/n)")...)
	s.term(2, "online-store", "", prompt("~/code/online-store", "npm run dev"), green+"  ready on :3000"+reset)
	s.term(3, "website", "opencode", opencodeOutput...)
	press(s.w, keyUp, keyEnter)
	s.w.projects[0].active, s.w.projects[0].tabs[0].focus = 0, 0
	s.is(0, stateWorking, false)
	s.is(1, stateWaiting, false)
	s.is(3, stateIdle, true)
	return s
}

func writeScene(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestScreenshots writes the stills: the welcome, agents side by side, and the
// question asked before deleting.
func TestScreenshots(t *testing.T) {
	dir := scenesDir(t)
	save := func(s *stage, name string) {
		writeScene(t, filepath.Join(dir, name+".ans"), s.shot())
	}
	save(newStage(t), "workspace-welcome")
	s := atWork(t)
	save(s, "workspace-split")
	press(s.w, keyCtrlQ, keyD)
	save(s, "workspace-delete")
}

// TestDemo writes assets/workspace.gif's frames: the welcome, a project opened,
// an agent started in it, a second one beside it, another project, and back.
func TestDemo(t *testing.T) {
	dir := scenesDir(t)
	s := newStage(t)
	w := s.w
	frames := 0
	shoot := func(ms int) {
		writeScene(t, filepath.Join(dir, "workspace", fmt.Sprintf("%04d_%d.ans", frames, ms)), w.View().Content)
		frames++
	}
	// typing shows text being typed after the lines already there.
	typing := func(i int, folder, command string, above []string, line func(string) string, text string) {
		for n := range len(text) + 1 {
			s.term(i, folder, command, append(append([]string(nil), above...), line(text[:n])+cursor)...)
			shoot(55)
		}
		shoot(350)
	}
	// reply shows an agent's output a line at a time.
	reply := func(i int, folder, command string, lines []string) {
		for n := 1; n <= len(lines); n++ {
			s.term(i, folder, command, lines[:n]...)
			s.is(i, stateWorking, false)
			if lines[n-1] != "" {
				w.spin++
				shoot(300)
			}
		}
		s.is(i, stateIdle, true)
	}

	w.moving = true
	for w.tick = 0; w.tick < introTicks+14; w.tick++ {
		shoot(int(animStep.Milliseconds()))
	}
	w.moving = false
	_, button, _ := w.welcome()
	w.mouseAt = Rect{X: button.X + 6, Y: button.Y, W: 1, H: 1}
	shoot(700)
	w.mouseAt = Rect{}

	// A new project: a shell, taken to the folder, where claude starts.
	press(w, keyEnter)
	typing(0, "", "", nil, func(v string) string { return prompt("", v) }, "cd code/online-store")
	typing(0, "online-store", "", []string{prompt("", "cd code/online-store")},
		func(v string) string { return prompt("~/code/online-store", v) }, "claude")
	reply(0, "online-store", "claude", claudeOutput)
	shoot(900)

	// Another agent beside it.
	press(w, keyCtrlQ, keyS)
	typing(1, "online-store", "", nil, func(v string) string { return prompt("~/code/online-store", v) }, "codex")
	reply(1, "online-store", "codex", codexOutput)
	shoot(900)

	// Another project, and back to the first.
	press(w, keyCtrlQ, keyN)
	typing(2, "", "", nil, func(v string) string { return prompt("", v) }, "cd code/website")
	s.term(2, "website", "opencode", opencodeOutput[:1]...)
	reply(2, "website", "opencode", opencodeOutput)
	shoot(1500)
	press(w, tea.KeyPressMsg{Code: tea.KeyUp, Mod: tea.ModAlt | tea.ModShift})
	shoot(3000)
}

// TestIconScreens writes the stills that compare the icons: a short window with
// the Nerd Font ones and with the plain ones.
func TestIconScreens(t *testing.T) {
	dir := scenesDir(t)
	for name, set := range map[string]icons{"workspace-icons-nerd": nerdIcons, "workspace-icons-plain": plainIcons} {
		s := atWork(t)
		s.w.icons = set
		s.w.Update(tea.WindowSizeMsg{Width: screenCols, Height: iconRows})
		press(s.w, keyCtrlQ, keyP) // a pinned tab shows its flag lit
		writeScene(t, filepath.Join(dir, name+".ans"), s.shot())
	}
}
