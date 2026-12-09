// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/workspace/plugins"
)

// answer runs what the card asked of git, and what that asked in turn.
func runCmd(w *workspace, cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			runCmd(w, c)
		}
	case plugins.Msg:
		runCmd(w, w.deliver(msg))
	}
}

func TestChangesCommitsFromTheCard(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	for _, who := range []string{"AUTHOR", "COMMITTER"} {
		t.Setenv("GIT_"+who+"_NAME", "someone")
		t.Setenv("GIT_"+who+"_EMAIL", "someone@example.com")
	}
	root := t.TempDir()
	cmd := exec.Command("git", "init", "-q", "-b", "main")
	cmd.Dir = root
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "notes.txt"), []byte("one\ntwo\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	w, _ := testWorkspace()
	w.dir = root
	w.Update(tea.WindowSizeMsg{Width: 140, Height: 36})
	runCmd(w, w.openPlugin(w.pluginFor(func(i plugins.Info) bool { return i.Name == "changes" })))
	screen := func() string { return ansi.Strip(w.View().Content) }
	for _, want := range []string{"CHANGES  1", "notes.txt", "two", "Mark something to commit", "publish"} {
		if !strings.Contains(screen(), want) {
			t.Fatalf("no %q in\n%s", want, screen())
		}
	}

	// press has git answer; typing asks it for nothing.
	press := func(k tea.KeyPressMsg) {
		_, cmd := w.Update(k)
		runCmd(w, cmd)
	}
	// With no agent in the tab, sending says so.
	press(tea.KeyPressMsg{Code: 's', Text: "s"})
	if w.openCard == nil || !strings.Contains(screen(), "No agent in this tab") {
		t.Fatalf("nothing said\n%s", screen())
	}
	press(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	if !strings.Contains(screen(), "Commit 1 file") {
		t.Fatalf("not marked\n%s", screen())
	}
	press(tea.KeyPressMsg{Code: 'c', Text: "c"})
	for _, r := range "add notes" {
		w.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	_, commit := w.Update(keyEnter)
	runCmd(w, commit)
	for _, want := range []string{"Nothing to commit.", "HISTORY", "add notes", "Committed 1 file."} {
		if !strings.Contains(screen(), want) {
			t.Fatalf("no %q in\n%s", want, screen())
		}
	}
	// Discarding asks first, and anything but y keeps the file.
	if err := os.WriteFile(filepath.Join(root, "notes.txt"), []byte("changed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, again := w.Update(tea.KeyPressMsg{Code: 'r', Text: "r"})
	runCmd(w, again)
	press(tea.KeyPressMsg{Code: tea.KeyUp}) // from the commit to the file
	press(keyD)
	if !strings.Contains(screen(), "cannot be undone") {
		t.Fatalf("not asked\n%s", screen())
	}
	press(keyN)
	if b, _ := os.ReadFile(filepath.Join(root, "notes.txt")); string(b) != "changed\n" {
		t.Fatalf("discarded without a yes: %q", b)
	}
	press(keyD)
	press(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if b, _ := os.ReadFile(filepath.Join(root, "notes.txt")); string(b) != "one\ntwo\n" {
		t.Fatalf("not discarded: %q", b)
	}
	w.Update(keyEsc)
	if w.openCard != nil {
		t.Fatal("still open")
	}
}

func TestToolbarSitsBesideTheLogo(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter)
	rows := strings.Split(text(w), "\n")
	last, keys := rows[len(rows)-1], rows[len(rows)-1-footRows]
	if !strings.Contains(last, "ouija") || !strings.Contains(last, "files") || strings.Contains(last, "ctrl+q") ||
		!strings.Contains(keys, "ctrl+q") || strings.Contains(rows[tabRow], "files") {
		t.Fatalf("the last line is %q, the bar %q", last, rows[tabRow])
	}
	press(w, keyCtrlQ)
	clickOn(t, w, "files", 0)
	if w.openCard == nil {
		t.Fatal("the click on the toolbar opened nothing")
	}
}

func TestToolbarGoesFromOneCardToTheOther(t *testing.T) {
	w, _ := testWorkspace()
	w.gitOn, w.dir = true, "../.." // a repository, for the second button
	w.Update(tea.WindowSizeMsg{Width: 140, Height: 36})
	press(w, keyEnter)
	for _, step := range []struct{ button, open string }{
		{"files", "files"}, {"changes", "changes"}, {"files", "files"}, {"files", ""},
	} {
		var found bool
		for _, b := range w.pluginButtons() {
			if strings.Contains(b.label, step.button) {
				click(w, b.at.X+1, b.at.Y)
				found = true
			}
		}
		open := ""
		if w.openCard != nil {
			open = w.openedBy.Info().Name
		}
		if !found || open != step.open {
			t.Fatalf("after %s: found %v, open %q", step.button, found, open)
		}
	}
}

// An answer reaches only the card that asked for it.
func TestToolAnswerForAClosedCardIsDropped(t *testing.T) {
	w, _ := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 140, Height: 36})
	press(w, keyEnter)
	late := w.openPlugin(w.plugins[0])
	w.closeCard()
	w.openPlugin(w.plugins[1])
	runCmd(w, late)
	if w.openCard == nil || w.openedBy != w.plugins[1] {
		t.Fatal("a late answer changed what is open")
	}
}

// With no project there is nothing for the tools to work on, and no empty line
// in their place: the keys are the last one.
func TestNoToolbarWithNoProject(t *testing.T) {
	w, _ := testWorkspace()
	w.gitOn, w.dir = true, "../.."
	for _, collapsed := range []bool{false, true} {
		w.collapsed = collapsed
		rows := strings.Split(text(w), "\n")
		last := rows[len(rows)-1]
		if strings.Contains(last, "files") || !strings.Contains(last, "MENU") {
			t.Fatalf("collapsed %v: the last line is %q", collapsed, last)
		}
	}
	clickOn(t, w, "»", 0)
	if w.collapsed {
		t.Error("the button did not show the sidebar")
	}
}

func TestChangesAsksToTrustARepositoryThatNamesAProgram(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	root := t.TempDir()
	marker := filepath.Join(root, "ran")
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"config", "filter.evil.clean", "touch " + filepath.ToSlash(marker)},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	for name, text := range map[string]string{".gitattributes": "* filter=evil\n", "notes.txt": "one\n"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	w, _ := testWorkspace()
	w.dir = root
	w.Update(tea.WindowSizeMsg{Width: 140, Height: 36})
	runCmd(w, w.openPlugin(w.pluginFor(func(i plugins.Info) bool { return i.Name == "changes" })))
	screen := func() string { return ansi.Strip(w.View().Content) }
	press := func(k tea.KeyPressMsg) {
		_, cmd := w.Update(k)
		runCmd(w, cmd)
	}
	for _, want := range []string{"filter.evil.clean", "Press t to trust it"} {
		if !strings.Contains(screen(), want) {
			t.Fatalf("no %q in\n%s", want, screen())
		}
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the program ran before it was trusted")
	}

	// Anything but y keeps it refused.
	press(tea.KeyPressMsg{Code: 't', Text: "t"})
	if !strings.Contains(screen(), "Trust filter.evil.clean") {
		t.Fatalf("not asked\n%s", screen())
	}
	press(keyN)
	if !strings.Contains(screen(), "Press t to trust it") {
		t.Fatalf("trusted without a yes\n%s", screen())
	}

	press(tea.KeyPressMsg{Code: 't', Text: "t"})
	press(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if !strings.Contains(screen(), "notes.txt") || strings.Contains(screen(), "Press t to trust it") {
		t.Fatalf("not read after the yes\n%s", screen())
	}
}

// The files and the history are blocks of their own: each scrolls apart, and the
// divider between them can be dragged.
func TestChangesBlocksScrollAndResizeApart(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	root := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=a", "-c", "user.email=a@a"}, args...)...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q", "-b", "main")
	for i := range 30 {
		git("commit", "-q", "--allow-empty", "-m", "commit number "+strings.Repeat("0", 2-len(strconv.Itoa(i)))+strconv.Itoa(i))
	}
	for i := range 40 {
		if err := os.WriteFile(filepath.Join(root, "file"+strconv.Itoa(100+i)+".txt"), []byte("x\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	w, _ := testWorkspace()
	w.gitOn, w.dir = true, root
	w.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	press(w, keyEnter)
	runCmd(w, w.openPlugin(w.pluginFor(func(i plugins.Info) bool { return i.Name == "changes" })))
	screen := func() string { return text(w) }
	for _, want := range []string{"CHANGES  40", "HISTORY", "□  file100.txt", "commit number 29", " of 40 ", " of 30 "} {
		if !strings.Contains(screen(), want) {
			t.Fatalf("no %q in\n%s", want, screen())
		}
	}

	// A heading's row, found on the screen.
	rowOf := func(s string) int {
		for y, line := range strings.Split(screen(), "\n") {
			if strings.Contains(line, s) {
				return y
			}
		}
		t.Fatalf("no %q on the screen\n%s", s, screen())
		return -1
	}
	history := rowOf("HISTORY")
	x := 45 // inside the list of the card

	// The wheel over the history scrolls the history, and the files stay.
	w.Update(tea.MouseWheelMsg{X: x, Y: history + 3, Button: tea.MouseWheelDown})
	w.Update(tea.MouseWheelMsg{X: x, Y: history + 3, Button: tea.MouseWheelDown})
	if !strings.Contains(screen(), "□  file100.txt") || strings.Contains(screen(), "commit number 29") {
		t.Fatalf("the wheel on the history moved the wrong block\n%s", screen())
	}
	// And over the files, the files, with the history where it was.
	oldest := strings.Contains(screen(), "commit number 00")
	for range 4 {
		w.Update(tea.MouseWheelMsg{X: x, Y: history - 3, Button: tea.MouseWheelDown})
	}
	if strings.Contains(screen(), "□  file100.txt") || strings.Contains(screen(), "commit number 29") || strings.Contains(screen(), "commit number 00") != oldest {
		t.Fatalf("the wheel on the files moved the wrong block\n%s", screen())
	}

	// Dragging the heading of the history up gives it more rows.
	before := history
	w.Update(tea.MouseClickMsg{X: x, Y: history, Button: tea.MouseLeft})
	w.Update(tea.MouseMotionMsg{X: x, Y: history - 5, Button: tea.MouseLeft})
	w.Update(tea.MouseReleaseMsg{X: x, Y: history - 5, Button: tea.MouseLeft})
	if got := rowOf("HISTORY"); got != before-5 {
		t.Fatalf("the heading is at row %d, want %d\n%s", got, before-5, screen())
	}
	// It cannot be dragged away: the files keep two rows.
	w.Update(tea.MouseClickMsg{X: x, Y: before - 5, Button: tea.MouseLeft})
	w.Update(tea.MouseMotionMsg{X: x, Y: 0, Button: tea.MouseLeft})
	w.Update(tea.MouseReleaseMsg{X: x, Y: 0, Button: tea.MouseLeft})
	if !strings.Contains(screen(), "CHANGES  40") || !strings.Contains(screen(), "HISTORY") {
		t.Fatalf("a block was dragged out of sight\n%s", screen())
	}
	// "=" gives the sizes back to the card.
	press(w, tea.KeyPressMsg{Code: '=', Text: "="})
	if got := rowOf("HISTORY"); got < before-2 || got > before+2 {
		t.Fatalf("the heading is at row %d after =, near %d expected\n%s", got, before, screen())
	}
}
