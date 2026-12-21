// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows

package engine

import (
	"os"
	"path/filepath"
	"testing"
)

// The restore runs outside the sandbox: a folder the command turned into a
// link must not lead it out of the project.
func TestGitRestoreDoesNotFollowALinkedFolder(t *testing.T) {
	for _, tc := range []struct{ folder, file, inside string }{
		{".git/info", "attributes", ""},
		{".git/info", "attributes", "from-project\n"},
		{".git/worktrees", "w/commondir", ""},
		{".git/worktrees/w", "commondir", "../..\n"},
		{".git/modules/m", "attributes", ""},
		{".git/hooks", "pre-commit", "#!/bin/sh\n"},
		{".husky", "pre-commit", "#!/bin/sh\n"},
	} {
		t.Run(tc.folder+" "+tc.inside, func(t *testing.T) {
			root, outside := t.TempDir(), t.TempDir()
			write := func(path, data string) {
				t.Helper()
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			write(filepath.Join(root, ".git", "HEAD"), "ref: refs/heads/main\n")
			write(filepath.Join(root, ".git", "config"), "[core]\n\thooksPath = .husky\n")
			folder := filepath.Join(root, filepath.FromSlash(tc.folder))
			if err := os.MkdirAll(folder, 0o755); err != nil {
				t.Fatal(err)
			}
			own := filepath.Join(folder, filepath.FromSlash(tc.file))
			if tc.inside != "" {
				write(own, tc.inside)
			}
			victim := filepath.Join(outside, filepath.FromSlash(tc.file))
			write(victim, "outside the project\n")

			before := captureGitState(root)
			if err := os.RemoveAll(folder); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Dir(folder), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(outside, folder); err != nil {
				t.Fatal(err)
			}
			undone := restoreGitState(root, before)

			if b, err := os.ReadFile(victim); err != nil || string(b) != "outside the project\n" {
				t.Errorf("the file outside the project became %q (%v)", b, err)
			}
			if len(undone) == 0 {
				t.Error("nothing was reported")
			}
			if fi, err := os.Lstat(folder); err == nil && fi.Mode()&os.ModeSymlink != 0 {
				t.Error("the link is still there")
			}
			if tc.inside != "" {
				if b, err := os.ReadFile(own); err != nil || string(b) != tc.inside {
					t.Errorf("the project's file came back as %q (%v)", b, err)
				}
			}
		})
	}
}
