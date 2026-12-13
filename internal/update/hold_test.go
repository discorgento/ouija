// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package update

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// updated is a release that went from 1.0.0 to 1.1.0 on its own.
func updated(t *testing.T, system string) *release {
	t.Helper()
	r := newRelease(t, system, "1.1.0")
	if s, err := r.Check(t.Context(), Auto); err != nil || !s.Installed {
		t.Fatalf("Check = %+v, %v", s, err)
	}
	return r
}

func TestRollbackPutsThePreviousVersionBack(t *testing.T) {
	for _, system := range []string{"linux", "darwin", "windows"} {
		t.Run(system, func(t *testing.T) {
			r := updated(t, system)
			from, to, err := r.Rollback(t.Context())
			if err != nil || from != "1.1.0" || to != "1.0.0" {
				t.Fatalf("Rollback = %q, %q, %v", from, to, err)
			}
			got := r.installed()
			if got[r.binary("ouija")] != "ouija 1.0.0" || got[r.binary("ouija-mcp")] != "mcp 1.0.0" {
				t.Fatalf("installed = %v; want both back at 1.0.0", got)
			}
			if _, _, err := r.Rollback(t.Context()); err == nil || !strings.Contains(err.Error(), "is the one installed") {
				t.Errorf("a second rollback: %v", err)
			}
		})
	}
}

func TestARolledBackVersionStaysOutUntilALaterOne(t *testing.T) {
	r := updated(t, "linux")
	if _, _, err := r.Rollback(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.Restraint(), "rolled back from 1.1.0") {
		t.Errorf("restraint = %q", r.Restraint())
	}
	r.requests = nil
	if s, err := r.Check(t.Context(), Auto); err != nil || s != (Status{}) || r.downloaded() {
		t.Fatalf("Check = %+v, %v; want the version left alone", s, err)
	}
	// Asked for by name, it goes in, and the rollback is forgotten.
	latest, err := r.Latest(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Install(t.Context(), latest); err != nil {
		t.Fatal(err)
	}
	r.holds("1.1.0")
	if r.Restraint() != "" {
		t.Errorf("restraint = %q after installing", r.Restraint())
	}
}

func TestALaterReleaseFollowsARollback(t *testing.T) {
	r := updated(t, "linux")
	if _, _, err := r.Rollback(t.Context()); err != nil {
		t.Fatal(err)
	}
	r.publish("1.2.0", "ouija 1.2.0", "mcp 1.2.0")
	r.latest = "1.2.0"
	if s, err := r.Check(t.Context(), Auto); err != nil || s.Version != "1.2.0" || !s.Installed {
		t.Fatalf("Check = %+v, %v; want 1.2.0 installed", s, err)
	}
	r.holds("1.2.0")
}

func TestRollbackNeedsAKeptVersion(t *testing.T) {
	r := newRelease(t, "linux", "1.1.0")
	if _, _, err := r.Rollback(t.Context()); err == nil || !strings.Contains(err.Error(), "no earlier version") {
		t.Fatalf("err = %v", err)
	}
	r.release = false
	if _, _, err := r.Rollback(t.Context()); err == nil || !strings.Contains(err.Error(), "not a release build") {
		t.Fatalf("err = %v", err)
	}
}

func TestAChosenVersionIsOnlyToldAbout(t *testing.T) {
	r := newRelease(t, "linux", "1.1.0")
	if err := os.WriteFile(r.beside(pinFile), []byte("v1.0.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if s, err := r.Check(t.Context(), Auto); err != nil || s != (Status{Version: "1.1.0"}) || r.downloaded() {
		t.Fatalf("Check = %+v, %v; want only the notice", s, err)
	}
	latest, err := r.Latest(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Install(t.Context(), latest); err != nil {
		t.Fatal(err)
	}
	r.holds("1.1.0")
	if r.pinned() {
		t.Error("`ouija update` left the pin")
	}
}

// The scripts and the updater agree on the names of the files.
func TestInstallScriptsWriteTheFilesTheUpdaterReads(t *testing.T) {
	for _, script := range []string{"install.sh", "install.ps1"} {
		b, err := os.ReadFile(filepath.Join("..", "..", "scripts", script))
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{pinFile, skipFile} {
			if !strings.Contains(string(b), name) {
				t.Errorf("%s does not know %s", script, name)
			}
		}
	}
}

// `ouija update` by hand and an open ouija can both install the same release.
func TestInstallingTheSameVersionAgainKeepsThePreviousOne(t *testing.T) {
	r := updated(t, "linux")
	latest, err := r.Latest(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Install(t.Context(), latest); err != nil {
		t.Fatal(err)
	}
	if _, to, err := r.Rollback(t.Context()); err != nil || to != "1.0.0" {
		t.Fatalf("Rollback to %q, %v; want 1.0.0", to, err)
	}
}

// While another is changing the binaries, neither an installation nor a
// rollback touches them.
func TestOneAtATimeChangesTheBinaries(t *testing.T) {
	r := updated(t, "linux")
	r.cache = filepath.Join(t.TempDir(), "update.json")
	latest, err := r.Latest(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	release, err := r.lockBinaries(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	busy := func() context.Context {
		ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
		t.Cleanup(cancel)
		return ctx
	}
	if _, _, err := r.Rollback(busy()); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Rollback while held: %v", err)
	}
	if _, err := r.Install(busy(), latest); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Install while held: %v", err)
	}
	r.holds("1.1.0")
	if r.Restraint() != "" {
		t.Errorf("restraint = %q; want nothing written", r.Restraint())
	}
	release()
	if _, to, err := r.Rollback(t.Context()); err != nil || to != "1.0.0" {
		t.Errorf("Rollback once free: %q, %v", to, err)
	}
}
