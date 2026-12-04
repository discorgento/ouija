// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestGitBranch(t *testing.T) {
	root := t.TempDir()
	put := func(path, content string) { write(t, filepath.Join(root, path), content) }
	put("repo/.git/HEAD", "ref: refs/heads/feat/panes\n")
	put("repo/web/index.html", "")
	put("detached/.git/HEAD", strings.Repeat("a1b2c3d4", 5)+"\n")
	put("main/.git/worktrees/side/HEAD", "ref: refs/heads/side\n")
	put("side/.git", "gitdir: ../main/.git/worktrees/side\n")
	put("broken/.git", "nonsense\n")
	put("odd/.git/HEAD", "nonsense\n")
	put("plain/file", "")

	for dir, want := range map[string]string{
		"repo": "feat/panes", "repo/web": "feat/panes", "detached": "a1b2c3d",
		"side": "side", "broken": "", "odd": "", "plain": "",
	} {
		if got := gitBranch(filepath.Join(root, dir)); got != want {
			t.Errorf("%s: branch %q, want %q", dir, got, want)
		}
	}
}
