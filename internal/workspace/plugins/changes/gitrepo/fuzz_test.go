// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package gitrepo

import (
	"strings"
	"testing"
)

// What git says of its branches is read as it comes, whatever a name or a
// subject holds: odd records give fewer or empty branches and never a panic, and
// the ones kept are all named.
func FuzzParseBranches(f *testing.F) {
	for _, seed := range []string{
		"",
		"\x1e",
		"refs/heads/main\x00*\x00origin/main\x00[ahead 1, behind 2]\x00abc\x00subject\x002026-01-01\x1e",
		"refs/remotes/origin/HEAD\x00\x00\x00\x00\x00\x00\x00",
		"\r\n\x00\x00\x00",
		"refs/heads/\xff\xfe\x00*\x00[gone]\x00",
		"refs/heads/x\x00\x00\x00[ahead , behind ]\x00",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, out string) {
		for _, b := range parseBranches(out) {
			if strings.TrimSpace(b.Name) == "" {
				t.Fatalf("a branch with no name from %q", out)
			}
			if b.Ahead < 0 || b.Behind < 0 {
				t.Fatalf("%q counts %d and %d", b.Name, b.Ahead, b.Behind)
			}
		}
	})
}

// A name git could read as an option, or that holds a line break or a NUL, is
// refused before git is asked anything.
func FuzzCheckNameRefusesWhatGitCouldReadAsSomethingElse(f *testing.F) {
	for _, seed := range []string{"", "-d", "--force", "a\nb", "a\x00b", "feature/x", "main"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, name string) {
		if err := checkName(t.TempDir(), name); err == nil {
			if name == "" || strings.HasPrefix(name, "-") || strings.ContainsAny(name, "\x00\r\n") {
				t.Fatalf("%q was taken for a name", name)
			}
		}
	})
}
