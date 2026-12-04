// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"io"
	"os"
	"path/filepath"
	"strings"
)

// gitRead bounds what is read of a repository's pointer files.
const gitRead = 4096

// gitBranch is the branch of the repository that holds dir, the short commit
// when no branch is checked out, or "" outside a repository. It only reads
// files: no git command runs.
func gitBranch(dir string) string {
	for {
		dot := filepath.Join(dir, ".git")
		if info, err := os.Stat(dot); err == nil {
			if !info.IsDir() { // a worktree or a submodule points elsewhere
				target, ok := strings.CutPrefix(readSmall(dot), "gitdir: ")
				if !ok {
					return ""
				}
				if !filepath.IsAbs(target) {
					target = filepath.Join(dir, target)
				}
				dot = target
			}
			head := readSmall(filepath.Join(dot, "HEAD"))
			if branch, ok := strings.CutPrefix(head, "ref: refs/heads/"); ok {
				return branch
			}
			if len(head) >= 40 && !strings.Contains(head, " ") {
				return head[:7]
			}
			return ""
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// readSmall returns the first line of a regular file, or "".
func readSmall(path string) string {
	// Anything else, a pipe for one, could block the screen.
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		return ""
	}
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, gitRead))
	if err != nil {
		return ""
	}
	line, _, _ := strings.Cut(string(b), "\n")
	return strings.TrimSpace(line)
}
