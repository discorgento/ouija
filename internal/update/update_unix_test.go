// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows

package update

import (
	"os"
	"strings"
	"testing"

	"github.com/discorgento/ouija/internal/testenv"
)

func TestInstalledBinaryIsExecutable(t *testing.T) {
	r := newRelease(t, "linux", "1.1.0")
	if s, err := r.Check(t.Context(), Auto); err != nil || !s.Installed {
		t.Fatalf("Check = %+v, %v", s, err)
	}
	info, err := os.Stat(r.executable)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o755 {
		t.Fatalf("mode = %v; want 0755", info.Mode().Perm())
	}
}

func TestCheckOnlyTellsWhereItCannotWrite(t *testing.T) {
	if os.Geteuid() == 0 {
		testenv.Unavailable(t, "root can write in any folder: the test needs a folder this user cannot write in")
	}
	r := newRelease(t, "linux", "1.1.0")
	if err := os.Chmod(r.Dir(), 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(r.Dir(), 0o700) })
	s, err := r.Check(t.Context(), Auto)
	if err != nil || s.Version != "1.1.0" || s.Installed || !strings.Contains(s.Problem, r.Dir()) || r.downloaded() {
		t.Fatalf("Check = %+v, %v; want only the notice, saying why", s, err)
	}
}
