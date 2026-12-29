// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows

package engine

import (
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
)

// A pipe would be waited on for ever.
func TestSearchTextSkipsPipes(t *testing.T) {
	root := project(t, map[string]string{"a": "needle"})
	for _, name := range []string{"pipe", ".gitignore"} {
		if err := syscall.Mkfifo(filepath.Join(root, name), 0o600); err != nil {
			t.Skipf("no pipes here: %v", err)
		}
	}
	got, _ := searched(t, root, "needle", roomy)
	if want := []string{"a:1:1"}; !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
}

// A credential is not shown, by its name or by another one linked to it.
func TestSearchTextHidesProtectedFiles(t *testing.T) {
	root := project(t, map[string]string{"a": "needle", ".env": "needle", "certs/id_rsa": "needle"})
	if err := os.Link(filepath.Join(root, ".env"), filepath.Join(root, "notes.txt")); err != nil {
		t.Skipf("no hard links here: %v", err)
	}
	got, _ := searched(t, root, "needle", roomy)
	if want := []string{"a:1:1"}; !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
}
