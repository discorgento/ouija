// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package gitrepo

import (
	"errors"
	"strings"
	"testing"
)

func names(bs []Branch) (out []string) {
	for _, b := range bs {
		n := b.Name
		if b.Current {
			n = "*" + n
		}
		out = append(out, n)
	}
	return out
}

func TestBranchesGoNewAndAway(t *testing.T) {
	root, _ := repo(t)
	got, err := Branches(root)
	if err != nil || len(got) != 1 || !got[0].Current || got[0].Name != "main" {
		t.Fatalf("branches = %v, %v", got, err)
	}
	if err := NewBranch(root, "feat/x"); err != nil {
		t.Fatal(err)
	}
	if s := read(t, root); s.Branch != "feat/x" {
		t.Fatalf("on %q after making feat/x", s.Branch)
	}
	if err := NewBranch(root, "feat/x"); err == nil {
		t.Fatal("made the same branch twice")
	}
	bs, _ := Branches(root)
	if strings.Join(names(bs), " ") != "*feat/x main" {
		t.Fatalf("branches = %v", names(bs))
	}
	if err := Checkout(root, bs[1]); err != nil {
		t.Fatal(err)
	}
	if s := read(t, root); s.Branch != "main" {
		t.Fatalf("on %q after going to main", s.Branch)
	}
	bs, _ = Branches(root)
	if err := DeleteBranch(root, bs[1]); err == nil { // main is where we are
		t.Fatal("deleted the branch it is on")
	}
	if err := DeleteBranch(root, bs[0]); err != nil {
		t.Fatalf("deleting a merged branch: %v", err)
	}
	if bs, _ = Branches(root); len(bs) != 1 {
		t.Fatalf("branches after delete = %v", names(bs))
	}
}

func TestDeleteRefusesWhatIsNotMergedAndNeverForces(t *testing.T) {
	root, lines := repo(t)
	if err := NewBranch(root, "work"); err != nil {
		t.Fatal(err)
	}
	write(t, root, "new.txt", lines[:2])
	git(t, root, "add", ".")
	git(t, root, "commit", "-q", "-m", "only on work")
	if err := Checkout(root, Branch{Name: "main"}); err != nil {
		t.Fatal(err)
	}
	bs, _ := Branches(root)
	var work Branch
	for _, b := range bs {
		if b.Name == "work" {
			work = b
		}
	}
	if err := DeleteBranch(root, work); err == nil {
		t.Fatal("deleted a branch with commits that are nowhere else")
	}
	if bs, _ = Branches(root); len(bs) != 2 {
		t.Fatalf("the branch is gone: %v", names(bs))
	}
}

func TestBranchNamesThatLookLikeOptionsAreRefused(t *testing.T) {
	root, _ := repo(t)
	for _, name := range []string{"", "-x", "--detach", "a b", "a..b", "x\ny", "~x", "a:b"} {
		if err := NewBranch(root, name); err == nil {
			t.Errorf("made a branch named %q", name)
		}
	}
	if err := Checkout(root, Branch{Name: "--detach"}); err == nil {
		t.Error("went to a branch named --detach")
	}
	if bs, _ := Branches(root); len(bs) != 1 {
		t.Fatalf("branches = %v", names(bs))
	}
}

func TestACheckoutThatWouldLoseWorkIsGitsToRefuse(t *testing.T) {
	root, lines := repo(t)
	if err := NewBranch(root, "other"); err != nil {
		t.Fatal(err)
	}
	write(t, root, "a file.txt", append([]string{"changed on other"}, lines[1:]...))
	git(t, root, "commit", "-qam", "other changes the file")
	if err := Checkout(root, Branch{Name: "main"}); err != nil {
		t.Fatal(err)
	}
	write(t, root, "a file.txt", append([]string{"mine, not committed"}, lines[1:]...))
	err := Checkout(root, Branch{Name: "other"})
	if err == nil {
		t.Fatal("went over work that was not saved")
	}
	if got := read(t, root).Branch; got != "main" {
		t.Fatalf("on %q after a refused checkout", got)
	}
}

func TestARemoteBranchBecomesALocalOneThatFollowsIt(t *testing.T) {
	root, _ := repo(t)
	remote := t.TempDir()
	git(t, remote, "init", "-q", "--bare", "-b", "main")
	git(t, root, "remote", "add", "origin", remote)
	git(t, root, "push", "-q", "origin", "main")
	if err := NewBranch(root, "feat"); err != nil {
		t.Fatal(err)
	}
	git(t, root, "push", "-q", "origin", "feat")
	git(t, root, "switch", "-q", "main")
	git(t, root, "branch", "-q", "-D", "feat")
	if err := Fetch(root); err != nil {
		t.Fatal(err)
	}
	bs, _ := Branches(root)
	if strings.Join(names(bs), " ") != "*main origin/feat origin/main" {
		t.Fatalf("branches = %v", names(bs))
	}
	if err := Checkout(root, bs[1]); err != nil {
		t.Fatal(err)
	}
	bs, _ = Branches(root)
	if got := strings.Join(names(bs), " "); got != "*feat main origin/feat origin/main" {
		t.Fatalf("branches after = %v", got)
	}
	if bs[0].Upstream != "origin/feat" {
		t.Fatalf("upstream = %q", bs[0].Upstream)
	}
	if err := DeleteBranch(root, bs[2]); err == nil {
		t.Fatal("deleted a branch of the remote")
	}
}

func TestBranchesAreReadWithTheirDistanceFromTheUpstream(t *testing.T) {
	out := "refs/heads/a\x00*\x00origin/a\x00ahead 2, behind 1\x00abc1234\x00fix the thing\x002 hours ago\x1e" +
		"refs/heads/b\x00 \x00origin/b\x00gone\x00abc1234\x00\x00\x1e" +
		"refs/remotes/origin/HEAD\x00 \x00\x00\x00abc1234\x00\x00\x1e" +
		"refs/remotes/origin/a\x00 \x00\x00\x00abc1234\x00\x00\x1e"
	got := parseBranches(out)
	if len(got) == 3 && (got[0].Subject != "fix the thing" || got[0].When != "2 hours ago") {
		t.Fatalf("subject and time: %+v", got[0])
	}
	if len(got) != 3 || got[0].Ahead != 2 || got[0].Behind != 1 || !got[0].Current || !got[1].Gone || got[2].Name != "origin/a" || !got[2].Remote {
		t.Fatalf("parsed %+v", got)
	}
}

func TestANewBranchStartsWhereYouSay(t *testing.T) {
	root, lines := repo(t)
	if err := NewBranch(root, "side"); err != nil {
		t.Fatal(err)
	}
	write(t, root, "more.txt", lines[:2])
	git(t, root, "add", ".")
	git(t, root, "commit", "-q", "-m", "only on side")
	if err := Checkout(root, Branch{Name: "main"}); err != nil {
		t.Fatal(err)
	}
	if err := NewBranchFrom(root, "from-side", "side"); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(git(t, root, "log", "-1", "--format=%s")); got != "only on side" {
		t.Fatalf("the new branch starts at %q", got)
	}
	if err := NewBranchFrom(root, "x", "--detach"); err == nil {
		t.Fatal("started from something that looks like an option")
	}
	bs, _ := Branches(root)
	for _, b := range bs {
		if b.Name == "main" && (b.Subject != "first" || b.When == "") {
			t.Fatalf("main: %+v", b)
		}
	}
}

func TestWhatGitRefusedIsKeptWholeAndSafe(t *testing.T) {
	root, lines := repo(t)
	if err := NewBranch(root, "other"); err != nil {
		t.Fatal(err)
	}
	write(t, root, "a file.txt", append([]string{"changed on other"}, lines[1:]...))
	git(t, root, "commit", "-qam", "other changes the file")
	if err := Checkout(root, Branch{Name: "main"}); err != nil {
		t.Fatal(err)
	}
	write(t, root, "a file.txt", append([]string{"mine"}, lines[1:]...))
	err := Checkout(root, Branch{Name: "other"})
	var refused *Refused
	if !errors.As(err, &refused) {
		t.Fatalf("not a Refused: %T %v", err, err)
	}
	if strings.Contains(err.Error(), "\n") || !strings.Contains(refused.Full(), "a file.txt") || !strings.Contains(refused.Full(), "\n") {
		t.Fatalf("line %q, full %q", err.Error(), refused.Full())
	}
	// Control characters never reach the screen, and a long answer is cut.
	if got := fullText("error: \x1b[31mred\x1b[0m\a\n" + strings.Repeat("line\n", 40)); strings.ContainsAny(got, "\x1b\a") || strings.Count(got, "\n") > fullLines {
		t.Fatalf("full text = %q", got)
	}
}
