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
		if strings.Contains(last, "files") || !strings.Contains(last, "BOARD") {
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

// The line between the lists and the diff is taken by the mouse and moved, as
// the divider of a split is, and the diff takes what the lists give up.
func TestChangesListMovesWithItsDivider(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	root := t.TempDir()
	cmd := exec.Command("git", "init", "-q", "-b", "main")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	if err := os.WriteFile(filepath.Join(root, "file100.txt"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	w, _ := testWorkspace()
	w.gitOn, w.dir = true, root
	w.Update(tea.WindowSizeMsg{Width: 160, Height: 40})
	press(w, keyEnter)
	runCmd(w, w.openPlugin(w.pluginFor(func(i plugins.Info) bool { return i.Name == "changes" })))

	// The column of the divider: the second line of the box on the row of the file.
	divider := func() (x, y int) {
		for y, line := range strings.Split(text(w), "\n") {
			if i := strings.Index(line, "□  file100.txt"); i >= 0 {
				rest := line[i:]
				j := strings.IndexAny(rest, "│┃") // thick while the mouse is on it
				if j < 0 {
					t.Fatalf("no divider on %q", line)
				}
				return ansi.StringWidth(line[:i+j]), y
			}
		}
		t.Fatalf("no file on the screen\n%s", text(w))
		return 0, 0
	}
	x, y := divider()
	w.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	w.Update(tea.MouseMotionMsg{X: x + 14, Y: y, Button: tea.MouseLeft})
	w.Update(tea.MouseReleaseMsg{X: x + 14, Y: y, Button: tea.MouseLeft})
	if got, _ := divider(); got != x+14 {
		t.Fatalf("divider at %d after a drag of 14 from %d", got, x)
	}
	// Once let go, the mouse moving does not drag it.
	w.Update(tea.MouseMotionMsg{X: x + 3, Y: y, Button: tea.MouseLeft})
	if got, _ := divider(); got != x+14 {
		t.Fatalf("divider moved after release: %d", got)
	}
	// A card opened again is as wide as the user left it.
	w.closeCard()
	runCmd(w, w.openPlugin(w.pluginFor(func(i plugins.Info) bool { return i.Name == "changes" })))
	if got, _ := divider(); got != x+14 {
		t.Fatalf("divider at %d after opening again, want %d", got, x+14)
	}
	// The key of the card gives the size back.
	press(w, tea.KeyPressMsg{Code: '=', Text: "="})
	if got, _ := divider(); got != x {
		t.Fatalf("divider at %d after =, want %d", got, x)
	}
}

// The branches open from the card: go to one, make one, delete one, with the
// repository showing what was done.
func TestChangesGoesToMakesAndDeletesBranches(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	for _, who := range []string{"AUTHOR", "COMMITTER"} {
		t.Setenv("GIT_"+who+"_NAME", "someone")
		t.Setenv("GIT_"+who+"_EMAIL", "someone@example.com")
	}
	root := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q", "-b", "main")
	git("commit", "-q", "--allow-empty", "-m", "first")
	git("branch", "old-work")

	w, _ := testWorkspace()
	w.gitOn, w.dir = true, root
	w.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	press(w, keyEnter)
	runCmd(w, w.openPlugin(w.pluginFor(func(i plugins.Info) bool { return i.Name == "changes" })))
	// Keys that start a command give it back, and it runs as the program would.
	key := func(k tea.KeyPressMsg) {
		t.Helper()
		_, cmd := w.Update(k)
		runCmd(w, cmd)
	}
	screen := func() string { return text(w) }

	key(keyB)
	for _, want := range []string{"BRANCHES", "LOCAL", "main", "old-work", "enter go to"} {
		if !strings.Contains(screen(), want) {
			t.Fatalf("no %q in\n%s", want, screen())
		}
	}
	// The one it is on is marked; down goes to old-work, and enter goes to it.
	key(keyDown)
	key(keyEnter)
	if got := git("symbolic-ref", "--short", "HEAD"); got != "old-work" {
		t.Fatalf("on %q after enter", got)
	}
	if strings.Contains(screen(), "BRANCHES") || !strings.Contains(screen(), "old-work ▾") {
		t.Fatalf("the card did not go back to the changes\n%s", screen())
	}

	// A new one, named on the spot, from where it is.
	key(keyB)
	key(keyN)
	typeText(w, "feat/new")
	key(keyEnter)
	if got := git("symbolic-ref", "--short", "HEAD"); got != "feat/new" {
		t.Fatalf("on %q after making feat/new", got)
	}

	// Delete asks first, and a no leaves it.
	key(keyB)
	key(keyDown) // feat/new, main, old-work: the marked one is feat/new, go to main
	key(keyD)
	if !strings.Contains(screen(), "Delete branch main") {
		t.Fatalf("no question\n%s", screen())
	}
	key(keyN)
	if got := git("branch", "--list", "main"); got == "" {
		t.Fatal("main was deleted without a yes")
	}
	// The one it is on cannot go.
	key(keyEsc)
	key(keyB)
	key(keyD)
	if strings.Contains(screen(), "Delete branch") || !strings.Contains(screen(), "Go to another branch first") {
		t.Fatalf("offered to delete the branch it is on\n%s", screen())
	}
	// A merged one goes after a yes.
	key(keyDown)
	key(keyDown)
	key(keyD)
	key(keyY)
	if got := git("branch", "--list", "old-work"); got != "" {
		t.Fatalf("old-work is still there: %q", got)
	}
	if !strings.Contains(screen(), "BRANCHES") {
		t.Fatalf("the list closed after a delete\n%s", screen())
	}
}

// The right button opens the menu of a branch, and a new branch from there starts
// at that branch, not where the repository is.
func TestChangesRightClickMenuOfABranch(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	for _, who := range []string{"AUTHOR", "COMMITTER"} {
		t.Setenv("GIT_"+who+"_NAME", "someone")
		t.Setenv("GIT_"+who+"_EMAIL", "someone@example.com")
	}
	root := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q", "-b", "main")
	git("commit", "-q", "--allow-empty", "-m", "first")
	git("switch", "-q", "-c", "side")
	git("commit", "-q", "--allow-empty", "-m", "only on side")
	git("switch", "-q", "main")

	w, _ := testWorkspace()
	w.gitOn, w.dir = true, root
	w.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	press(w, keyEnter)
	runCmd(w, w.openPlugin(w.pluginFor(func(i plugins.Info) bool { return i.Name == "changes" })))
	key := func(k tea.KeyPressMsg) {
		t.Helper()
		_, cmd := w.Update(k)
		runCmd(w, cmd)
	}
	mouse := func(msg tea.Msg) {
		t.Helper()
		_, cmd := w.Update(msg)
		runCmd(w, cmd)
	}
	key(keyB)
	x, y := find(t, w, "side")
	mouse(tea.MouseClickMsg{X: x + 1, Y: y, Button: tea.MouseRight})
	for _, want := range []string{"Go to this branch", "New branch from here", "Delete this branch"} {
		if !strings.Contains(text(w), want) {
			t.Fatalf("no %q in the menu\n%s", want, text(w))
		}
	}
	// A click away closes it and does nothing else.
	mouse(tea.MouseClickMsg{X: 3, Y: 3, Button: tea.MouseLeft})
	if strings.Contains(text(w), "Go to this branch") || git("symbolic-ref", "--short", "HEAD") != "main" {
		t.Fatalf("the menu stayed, or the click did something\n%s", text(w))
	}
	// The menu of main, the one it is on, offers no go and no delete.
	mx, my := find(t, w, "● main")
	mouse(tea.MouseClickMsg{X: mx + 3, Y: my, Button: tea.MouseRight})
	if strings.Contains(text(w), "Go to this branch") || strings.Contains(text(w), "Delete this branch") || !strings.Contains(text(w), "New branch from here") {
		t.Fatalf("the menu of the current branch\n%s", text(w))
	}
	key(keyEsc)
	// New branch from side.
	mouse(tea.MouseClickMsg{X: x + 1, Y: y, Button: tea.MouseRight})
	fx, fy := find(t, w, "New branch from here")
	mouse(tea.MouseClickMsg{X: fx + 1, Y: fy, Button: tea.MouseLeft})
	if !strings.Contains(text(w), "new branch from side") {
		t.Fatalf("no prompt naming where it starts\n%s", text(w))
	}
	typeText(w, "child")
	key(keyEnter)
	if got := git("symbolic-ref", "--short", "HEAD"); got != "child" {
		t.Fatalf("on %q", got)
	}
	if got := git("log", "-1", "--format=%s"); got != "only on side" {
		t.Fatalf("the new branch starts at %q, not at side", got)
	}
}

// What git refuses shows in a box in the middle of the card, whole, and the first
// key reads it away.
func TestChangesShowsWhatGitRefusedInTheMiddle(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	for _, who := range []string{"AUTHOR", "COMMITTER"} {
		t.Setenv("GIT_"+who+"_NAME", "someone")
		t.Setenv("GIT_"+who+"_EMAIL", "someone@example.com")
	}
	root := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(s string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, "f.txt"), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q", "-b", "main")
	write("one\n")
	git("add", ".")
	git("commit", "-q", "-m", "first")
	git("switch", "-q", "-c", "other")
	write("two\n")
	git("commit", "-qam", "other changes the file")
	git("switch", "-q", "main")
	write("mine, not saved\n")

	w, _ := testWorkspace()
	w.gitOn, w.dir = true, root
	w.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	press(w, keyEnter)
	runCmd(w, w.openPlugin(w.pluginFor(func(i plugins.Info) bool { return i.Name == "changes" })))
	key := func(k tea.KeyPressMsg) {
		t.Helper()
		_, cmd := w.Update(k)
		runCmd(w, cmd)
	}
	key(keyB)
	key(keyDown)
	key(keyEnter)
	screen := text(w)
	if !strings.Contains(screen, "Git did not do that") || !strings.Contains(screen, "overwritten") || !strings.Contains(screen, "BRANCHES") {
		t.Fatalf("no box with the reason, over the list\n%s", screen)
	}
	if got := git("symbolic-ref", "--short", "HEAD"); got != "main" {
		t.Fatalf("on %q after a refused switch", got)
	}
	// The key that reads it away does nothing else: the list stays.
	key(keyDown)
	if strings.Contains(text(w), "Git did not do that") || !strings.Contains(text(w), "BRANCHES") {
		t.Fatalf("the box stayed, or the key closed the list\n%s", text(w))
	}
}

// A branch is merged from its menu, after a yes. When the branches clash the card
// shows the conflicted files and a button to abort, and the abort gives back the
// branch as it was.
func TestChangesMergesFromTheMenuAndCanAbortAClash(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	for _, who := range []string{"AUTHOR", "COMMITTER"} {
		t.Setenv("GIT_"+who+"_NAME", "someone")
		t.Setenv("GIT_"+who+"_EMAIL", "someone@example.com")
	}
	root := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(name, s string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q", "-b", "main")
	write("f.txt", "one\n")
	git("add", ".")
	git("commit", "-q", "-m", "first")
	git("switch", "-q", "-c", "clean")
	write("g.txt", "new file\n")
	git("add", ".")
	git("commit", "-q", "-m", "adds g")
	git("switch", "-q", "main")
	git("switch", "-q", "-c", "clash")
	write("f.txt", "from clash\n")
	git("commit", "-qam", "clash changes f")
	git("switch", "-q", "main")
	write("f.txt", "from main\n")
	git("commit", "-qam", "main changes f")

	w, _ := testWorkspace()
	w.gitOn, w.dir = true, root
	w.Update(tea.WindowSizeMsg{Width: 150, Height: 40})
	press(w, keyEnter)
	runCmd(w, w.openPlugin(w.pluginFor(func(i plugins.Info) bool { return i.Name == "changes" })))
	run := func(msg tea.Msg) {
		t.Helper()
		_, cmd := w.Update(msg)
		runCmd(w, cmd)
	}
	menuOf := func(branch string) {
		t.Helper()
		x, y := find(t, w, "  "+branch+" ")
		run(tea.MouseClickMsg{X: x + 3, Y: y, Button: tea.MouseRight})
	}

	// A branch with nothing in the way: the menu asks, a no leaves things as they are.
	run(keyB)
	menuOf("clean")
	mx, my := find(t, w, "Merge into main")
	run(tea.MouseClickMsg{X: mx + 2, Y: my, Button: tea.MouseLeft})
	if !strings.Contains(text(w), "Merge clean into main?") {
		t.Fatalf("no question\n%s", text(w))
	}
	run(keyN)
	if _, err := os.Stat(filepath.Join(root, "g.txt")); err == nil {
		t.Fatal("merged on a no")
	}
	menuOf("clean")
	mx, my = find(t, w, "Merge into main")
	run(tea.MouseClickMsg{X: mx + 2, Y: my, Button: tea.MouseLeft})
	run(keyY)
	if _, err := os.Stat(filepath.Join(root, "g.txt")); err != nil {
		t.Fatalf("not merged after a yes: %v\n%s", err, text(w))
	}
	if got := git("log", "-1", "--format=%P"); len(strings.Fields(got)) != 2 {
		t.Fatalf("no merge commit: %q", got)
	}
	if strings.Contains(text(w), "BRANCHES") {
		t.Fatalf("the list stayed after the merge\n%s", text(w))
	}

	// A branch that clashes: the card says so, shows the file and the way out.
	run(keyB)
	menuOf("clash")
	mx, my = find(t, w, "Merge into main")
	run(tea.MouseClickMsg{X: mx + 2, Y: my, Button: tea.MouseLeft})
	run(keyY)
	screen := text(w)
	for _, want := range []string{"Merge stopped on conflicts", "abort merge", "f.txt"} {
		if !strings.Contains(screen, want) {
			t.Fatalf("no %q after the clash\n%s", want, screen)
		}
	}
	if strings.Contains(screen, "Git did not do that") {
		t.Fatalf("a clash is not an error box\n%s", screen)
	}
	ax, ay := find(t, w, "abort merge")
	run(tea.MouseClickMsg{X: ax + 3, Y: ay, Button: tea.MouseLeft})
	if !strings.Contains(text(w), "Abort the merge?") {
		t.Fatalf("no question\n%s", text(w))
	}
	run(keyY)
	if strings.Contains(text(w), "abort merge") {
		t.Fatalf("the button stayed after the abort\n%s", text(w))
	}
	if got := git("status", "--porcelain"); got != "" {
		t.Fatalf("the abort left changes: %q", got)
	}
	if got := git("show", "HEAD:f.txt"); got != "from main" {
		t.Fatalf("f.txt on main = %q", got)
	}
}
