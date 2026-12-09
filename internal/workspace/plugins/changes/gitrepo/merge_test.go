// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package gitrepo

import (
	"errors"
	"strings"
	"testing"
)

func TestMergeBringsABranchInAndRefusesTheOneItIsOn(t *testing.T) {
	root, lines := repo(t)
	if err := NewBranch(root, "side"); err != nil {
		t.Fatal(err)
	}
	write(t, root, "side.txt", lines[:2])
	git(t, root, "add", ".")
	git(t, root, "commit", "-q", "-m", "on side")
	if err := Checkout(root, Branch{Name: "main"}); err != nil {
		t.Fatal(err)
	}
	if err := Merge(root, Branch{Name: "main", Current: true}); err == nil {
		t.Fatal("merged a branch into itself")
	}
	if err := Merge(root, Branch{Name: "side"}); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(git(t, root, "log", "-1", "--format=%s")); got != "on side" {
		t.Fatalf("after the merge main is at %q", got)
	}
	if err := Merge(root, Branch{Name: "--abort"}); err == nil {
		t.Fatal("merged something that looks like an option")
	}
}

func TestAMergeThatClashesStopsAndCanBeAborted(t *testing.T) {
	root, lines := repo(t)
	if err := NewBranch(root, "side"); err != nil {
		t.Fatal(err)
	}
	write(t, root, "a file.txt", append([]string{"from side"}, lines[1:]...))
	git(t, root, "commit", "-qam", "side changes line one")
	if err := Checkout(root, Branch{Name: "main"}); err != nil {
		t.Fatal(err)
	}
	write(t, root, "a file.txt", append([]string{"from main"}, lines[1:]...))
	git(t, root, "commit", "-qam", "main changes line one")

	err := Merge(root, Branch{Name: "side"})
	if !errors.Is(err, ErrConflicts) {
		t.Fatalf("merge = %v, want the conflicts", err)
	}
	s := read(t, root)
	if !s.Merging || len(s.Files) != 1 || !s.Files[0].Conflicted() {
		t.Fatalf("state after the clash: merging %v, files %+v", s.Merging, s.Files)
	}
	// Another merge waits for this one, and the file cannot go in with its marks.
	if err := Merge(root, Branch{Name: "side"}); err == nil {
		t.Fatal("started a merge over a merge")
	}
	if err := Mark(root, s.Files[0], true); err == nil || !strings.Contains(err.Error(), "marks") {
		t.Fatalf("marked a file with conflict marks: %v", err)
	}
	if err := AbortMerge(root); err != nil {
		t.Fatal(err)
	}
	s = read(t, root)
	if s.Merging || len(s.Files) != 0 {
		t.Fatalf("after the abort: merging %v, files %+v", s.Merging, s.Files)
	}
	if err := AbortMerge(root); err == nil {
		t.Fatal("aborted with nothing to abort")
	}
}

func TestASolvedFileGoesIntoTheMergeCommit(t *testing.T) {
	root, lines := repo(t)
	if err := NewBranch(root, "side"); err != nil {
		t.Fatal(err)
	}
	write(t, root, "a file.txt", append([]string{"from side"}, lines[1:]...))
	git(t, root, "commit", "-qam", "side")
	if err := Checkout(root, Branch{Name: "main"}); err != nil {
		t.Fatal(err)
	}
	write(t, root, "a file.txt", append([]string{"from main"}, lines[1:]...))
	git(t, root, "commit", "-qam", "main")
	if err := Merge(root, Branch{Name: "side"}); !errors.Is(err, ErrConflicts) {
		t.Fatal(err)
	}
	write(t, root, "a file.txt", append([]string{"solved"}, lines[1:]...))
	f := read(t, root).Files[0]
	if err := Mark(root, f, true); err != nil {
		t.Fatalf("a file with no marks was refused: %v", err)
	}
	s := read(t, root)
	if len(s.Files) != 1 || s.Files[0].Conflicted() {
		t.Fatalf("still conflicted: %+v", s.Files)
	}
	if err := Record(root, "merge side"); err != nil {
		t.Fatal(err)
	}
	if s = read(t, root); s.Merging || len(s.Files) != 0 {
		t.Fatalf("after the commit: merging %v, files %+v", s.Merging, s.Files)
	}
	if parents := strings.Fields(git(t, root, "log", "-1", "--format=%P")); len(parents) != 2 {
		t.Fatalf("not a merge commit: %v", parents)
	}
}
