// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package gitrepo

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// repo makes a repository with one commit of a file with the lines 1 to 30.
func repo(t *testing.T) (root string, lines []string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Fatal(err)
	}
	// The settings of the machine are not for the tests to see.
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	for _, who := range []string{"AUTHOR", "COMMITTER"} {
		t.Setenv("GIT_"+who+"_NAME", "someone")
		t.Setenv("GIT_"+who+"_EMAIL", "someone@example.com")
	}
	root = t.TempDir()
	for i := range 30 {
		lines = append(lines, "line "+string(rune('A'+i)))
	}
	git(t, root, "init", "-q", "-b", "main")
	write(t, root, "a file.txt", lines)
	git(t, root, "add", ".")
	git(t, root, "commit", "-q", "-m", "first")
	return root, lines
}

func git(t *testing.T, root string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return string(out)
}

func write(t *testing.T, root, name string, lines []string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name), []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, root string) State {
	t.Helper()
	s, err := Read(root)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestOnePartOfAFileIsCommitted(t *testing.T) {
	root, lines := repo(t)
	lines[1], lines[25] = "changed at the top", "changed at the end"
	write(t, root, "a file.txt", lines)

	s := read(t, root)
	if s.Branch != "main" || len(s.Files) != 1 || len(s.Log) != 1 || s.Log[0].Subject != "first" {
		t.Fatalf("read %+v", s)
	}
	d := Change(s.Root, s.Files[0])
	if len(d.Hunks) != 2 || d.Hunks[0].Start != 2 || !d.Hunks[0].Alone() {
		t.Fatalf("diff %+v", d)
	}
	if err := MarkHunk(s.Root, s.Files[0], d.Hunks[1]); err != nil {
		t.Fatal(err)
	}
	s = read(t, root)
	if some, all := s.Files[0].Marked(); !some || all {
		t.Fatalf("marked %v %v", some, all)
	}
	d = Change(s.Root, s.Files[0])
	if len(d.Hunks) != 2 || d.Hunks[0].Staged || !d.Hunks[1].Staged {
		t.Fatalf("diff %+v", d)
	}
	if err := Record(s.Root, "the end only"); err != nil {
		t.Fatal(err)
	}
	if out := git(t, root, "show", "--format=%s"); !strings.Contains(out, "+changed at the end") || strings.Contains(out, "top") {
		t.Fatalf("committed %s", out)
	}
	s = read(t, root)
	commit, err := Show(s.Root, s.Log[0].Hash)
	if err != nil || len(commit) != 1 || commit[0].Path != "a file.txt" || len(commit[0].Hunks) != 1 {
		t.Fatalf("show %+v %v", commit, err)
	}
	// What was left out is still there to discard.
	if err := DiscardHunk(s.Root, s.Files[0], Change(s.Root, s.Files[0]).Hunks[0]); err != nil {
		t.Fatal(err)
	}
	if s = read(t, root); len(s.Files) != 0 {
		t.Fatalf("left %+v", s.Files)
	}
}

func TestNewDeletedAndRenamedFiles(t *testing.T) {
	root, _ := repo(t)
	write(t, root, "new [1].txt", []string{"hello"})
	s := read(t, root)
	d := Change(s.Root, s.Files[0])
	if !s.Files[0].Untracked() || len(d.Hunks) != 1 || d.Hunks[0].Rows[0].Text != "hello" {
		t.Fatalf("new %+v %+v", s.Files, d)
	}
	for _, on := range []bool{true, false} {
		if err := Mark(s.Root, read(t, root).Files[0], on); err != nil {
			t.Fatal(err)
		}
		if some, _ := read(t, root).Files[0].Marked(); some != on {
			t.Fatalf("marked %v, want %v", some, on)
		}
	}
	if err := Discard(s.Root, read(t, root).Files[0]); err != nil {
		t.Fatal(err)
	}
	git(t, root, "mv", "a file.txt", "b file.txt")
	s = read(t, root)
	if len(s.Files) != 1 || s.Files[0].From != "a file.txt" {
		t.Fatalf("renamed %+v", s.Files)
	}
	if err := Discard(s.Root, s.Files[0]); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, "a file.txt")); err != nil {
		t.Fatal(err)
	}
	s = read(t, root)
	if err := Discard(s.Root, s.Files[0]); err != nil {
		t.Fatal(err)
	}
	if s = read(t, root); len(s.Files) != 0 {
		t.Fatalf("left %+v", s.Files)
	}
}

func TestLookingRunsNothingTheRepositoryNames(t *testing.T) {
	root, lines := repo(t)
	ran := filepath.Join(t.TempDir(), "ran")
	for _, key := range []string{"core.fsmonitor", "diff.external"} {
		git(t, root, "config", key, "touch "+filepath.ToSlash(ran)+" #")
	}
	// The guard refuses such a repository (see guard_test.go); trusted, git still
	// must not run them while looking.
	Trust(root)
	lines[0] = "changed"
	write(t, root, "a file.txt", lines)
	s := read(t, root)
	Change(s.Root, s.Files[0])
	if _, err := Show(s.Root, s.Log[0].Hash); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(ran); err == nil {
		t.Fatal("a program of the settings ran")
	}
}

func TestForeignEnvDropsWhatPointsElsewhere(t *testing.T) {
	t.Setenv("GIT_DIR", "/elsewhere/.git")
	t.Setenv("GIT_WORK_TREE", "/elsewhere")
	t.Setenv("OUIJA_KEEP_ME", "1")
	got := strings.Join(foreignEnv(), "\n")
	if strings.Contains(got, "GIT_DIR=") || strings.Contains(got, "GIT_WORK_TREE=") {
		t.Error("a variable that points git elsewhere was kept")
	}
	if !strings.Contains(got, "OUIJA_KEEP_ME=1") {
		t.Error("an unrelated variable was dropped")
	}
}
