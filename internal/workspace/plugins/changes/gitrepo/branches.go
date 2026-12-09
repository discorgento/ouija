// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package gitrepo

import (
	"errors"
	"strconv"
	"strings"
)

// Branch is a branch of the repository, its own or one of a remote.
type Branch struct {
	Name    string // "feat/x", or "origin/feat/x" for a remote
	Remote  bool
	Current bool
	// Upstream is the branch a local one follows, and how far they are apart.
	Upstream      string
	Ahead, Behind int
	Gone          bool // the upstream is not there any more
	Hash          string
	Subject, When string // of its last commit, and how long ago
}

const branchFormat = "--format=%(refname)%00%(HEAD)%00%(upstream:short)%00%(upstream:track,nobracket)%00%(objectname:short)%00%(contents:subject)%00%(committerdate:relative)%1e"

// Branches lists the branches of the repository that holds dir: the local ones
// first, then those of the remotes, each by name.
func Branches(dir string) ([]Branch, error) {
	out, _, err := run(dir, "", false, "for-each-ref", "--sort=refname", branchFormat, "refs/heads", "refs/remotes")
	if err != nil {
		return nil, err
	}
	return parseBranches(out), nil
}

func parseBranches(out string) (local []Branch) {
	var remote []Branch
	for _, rec := range strings.Split(out, "\x1e") {
		f := strings.Split(strings.TrimLeft(rec, "\r\n"), "\x00")
		if len(f) < 7 {
			continue
		}
		b := Branch{Current: f[1] == "*", Upstream: clean(f[2]), Hash: clean(f[4]), Subject: clean(f[5]), When: clean(f[6])}
		switch {
		case strings.HasPrefix(f[0], "refs/heads/"):
			b.Name = clean(strings.TrimPrefix(f[0], "refs/heads/"))
		case strings.HasPrefix(f[0], "refs/remotes/"):
			b.Name, b.Remote = clean(strings.TrimPrefix(f[0], "refs/remotes/")), true
			if !strings.Contains(b.Name, "/") || strings.HasSuffix(b.Name, "/HEAD") {
				continue // what a remote points its HEAD at is not a branch to go to
			}
		default:
			continue
		}
		if strings.TrimSpace(b.Name) == "" {
			continue // a ref with no name is not one to go to
		}
		for _, part := range strings.Split(f[3], ",") {
			part = strings.TrimSpace(part)
			switch {
			case part == "gone":
				b.Gone = true
			case strings.HasPrefix(part, "ahead "):
				b.Ahead = count(strings.TrimPrefix(part, "ahead "))
			case strings.HasPrefix(part, "behind "):
				b.Behind = count(strings.TrimPrefix(part, "behind "))
			}
		}
		if b.Remote {
			remote = append(remote, b)
		} else {
			local = append(local, b)
		}
	}
	return append(local, remote...)
}

// count reads a number of commits; what is not one, or is below none, is none.
func count(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

// checkName refuses a name git could read as something else, or none git takes.
func checkName(root, name string) error {
	if name == "" || strings.HasPrefix(name, "-") || strings.ContainsAny(name, "\x00\r\n") {
		return errors.New("that is not a name for a branch")
	}
	if _, _, err := run(root, "", false, "check-ref-format", "--branch", name); err != nil {
		return errors.New("that is not a name for a branch")
	}
	return nil
}

func hasLocal(root, name string) bool {
	_, _, err := run(root, "", false, "show-ref", "--verify", "--quiet", "refs/heads/"+name)
	return err == nil
}

// Checkout goes to a branch. One of a remote becomes a local branch that follows
// it, the first time. What would be lost to the change is for git to refuse.
func Checkout(root string, b Branch) error {
	if b.Current {
		return nil
	}
	if !b.Remote {
		if err := checkName(root, b.Name); err != nil {
			return err
		}
		return act(root, "", "switch", b.Name)
	}
	_, local, ok := strings.Cut(b.Name, "/")
	if !ok {
		return errors.New("that is not a branch")
	}
	if err := checkName(root, local); err != nil {
		return err
	}
	if hasLocal(root, local) {
		return act(root, "", "switch", local)
	}
	if err := checkName(root, b.Name); err != nil {
		return err
	}
	return act(root, "", "switch", "-c", local, "--track", b.Name)
}

// NewBranch makes a branch of where the repository is, and goes to it.
func NewBranch(root, name string) error { return NewBranchFrom(root, name, "") }

// NewBranchFrom makes a branch of another one, or of where the repository is
// when start is empty, and goes to it.
func NewBranchFrom(root, name, start string) error {
	name = strings.TrimSpace(name)
	if err := checkName(root, name); err != nil {
		return err
	}
	if hasLocal(root, name) {
		return errors.New("there is a branch with that name")
	}
	if start == "" {
		return act(root, "", "switch", "-c", name)
	}
	if err := checkName(root, start); err != nil {
		return err
	}
	return act(root, "", "switch", "-c", name, start)
}

// DeleteBranch takes a local branch away, if what it holds is in another one:
// git refuses one with commits that are nowhere else, and it is not forced.
func DeleteBranch(root string, b Branch) error {
	switch {
	case b.Remote:
		return errors.New("only the branches of this repository can be deleted here")
	case b.Current:
		return errors.New("go to another branch to delete this one")
	}
	if err := checkName(root, b.Name); err != nil {
		return err
	}
	return act(root, "", "branch", "-d", b.Name)
}

// Fetch brings what the remotes have, and forgets the branches they dropped. It
// changes no branch of yours.
func Fetch(root string) error { return act(root, "", "fetch", "--all", "--prune", "--quiet") }
