// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package testenv tells a test whether this machine can do what the test
// needs. Where it cannot, the test is skipped, except in CI: every system CI
// runs the tests on can, so there a missing ability fails the test instead of
// hiding it behind a skip.
package testenv

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Unavailable skips t, saying why, or fails it in CI.
func Unavailable(t testing.TB, format string, args ...any) {
	t.Helper()
	why := fmt.Sprintf(format, args...)
	if os.Getenv("CI") != "" {
		t.Fatalf("%s (in CI this must work)", why)
	}
	t.Skip(why)
}

// Symlinks makes sure this machine can create symbolic links. Windows lets
// only an administrator, or anyone with Developer Mode on, create them.
func Symlinks(t testing.TB) {
	t.Helper()
	if err := os.Symlink("target", filepath.Join(t.TempDir(), "link")); err != nil {
		Unavailable(t, "cannot create symlinks here: %v", err)
	}
}
