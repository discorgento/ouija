// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build linux

package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/discorgento/ouija/internal/testenv"
)

// With XDG_CONFIG_HOME a symlink, the real path of ouija's own config is
// protected too: a project symlink reaches it by that path (#26).
func TestOuijaConfigBehindASymlinkedConfigDir(t *testing.T) {
	real := filepath.Join(t.TempDir(), "real-config")
	if err := os.MkdirAll(filepath.Join(real, "ouija"), 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "cfg")
	if err := os.Symlink(real, link); err != nil {
		testenv.Unavailable(t, "no symlinks here: %v", err)
	}
	t.Setenv("XDG_CONFIG_HOME", link)
	if !isProtectedPath(filepath.Join(real, "ouija", "config.json")) {
		t.Fatal("the real path of ouija's config is not protected")
	}
}
