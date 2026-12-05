// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows

package ouijaconfig

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSave_RestrictsPermissions(t *testing.T) {
	tempConfigDir(t)

	if err := Save(&Config{Defaults: &Defaults{Provider: "x", Model: "y"}}); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// Expected modes are literals, not the filePerm/dirPerm constants: comparing
	// against the constant would make this test vacuous, since loosening the
	// constant would loosen the expectation too.
	fi, err := os.Stat(Path())
	if err != nil {
		t.Fatalf("stat config: %v", err)
	}
	if perm := fi.Mode().Perm(); perm != 0o600 {
		t.Errorf("config file perm = %o, want 600 (the file can hold API keys)", perm)
	}

	di, err := os.Stat(filepath.Dir(Path()))
	if err != nil {
		t.Fatalf("stat config dir: %v", err)
	}
	if perm := di.Mode().Perm(); perm != 0o700 {
		t.Errorf("config dir perm = %o, want 700", perm)
	}
}

func TestLoad_TightensLoosePermissions(t *testing.T) {
	tempConfigDir(t)

	p := Path()
	if err := os.MkdirAll(filepath.Dir(p), dirPerm); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(p, []byte(`{"provider":"openai","model":"gpt-4o"}`), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	// os.WriteFile is subject to umask; force the loose mode under test.
	if err := os.Chmod(p, 0o644); err != nil {
		t.Fatalf("chmod: %v", err)
	}

	if _, err := Load(); err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	fi, err := os.Stat(p)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if perm := fi.Mode().Perm(); perm != 0o600 {
		t.Errorf("after Load, perm = %o, want 600 (Load must tighten loose configs)", perm)
	}
}
