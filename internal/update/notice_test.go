// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package update

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNotice(t *testing.T) {
	t.Setenv("OUIJA_UPDATE", "auto")
	t.Setenv("CI", "")
	r := newRelease(t, "linux", "1.1.0")
	r.cache = filepath.Join(t.TempDir(), "ouija", "update.json")
	for range 2 {
		if n := r.Notice(t.Context()); !strings.Contains(n, "1.1.0 is out (running 1.0.0)") {
			t.Fatalf("notice = %q", n)
		}
	}
	if len(r.requests) != 1 || r.downloaded() {
		t.Fatalf("requests = %v; want one look a day, and nothing installed", r.requests)
	}
	// A day later it looks again, and offline keeps what it knew.
	old := []byte(`{"at":"` + time.Now().Add(-2*noticeEvery).Format(time.RFC3339) + `","version":"1.1.0"}`)
	if err := os.WriteFile(r.cache, old, 0o600); err != nil {
		t.Fatal(err)
	}
	api := r.api
	r.api = "https://127.0.0.1:1"
	if n := r.Notice(t.Context()); !strings.Contains(n, "1.1.0") {
		t.Fatalf("offline: %q", n)
	}
	r.api, r.requests = api, nil
	if r.Notice(t.Context()); len(r.requests) != 0 {
		t.Fatalf("looked again right after failing: %v", r.requests)
	}
	// A version rolled back from is not announced.
	if err := os.WriteFile(r.beside(skipFile), []byte("1.1.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if n := r.Notice(t.Context()); n != "" {
		t.Errorf("skipped: %q", n)
	}
}

func TestNoticeKeepsQuiet(t *testing.T) {
	tests := []struct {
		name, mode, ci string
		setup          func(*release)
	}{
		{name: "off", mode: "off"},
		{name: "in CI", mode: "auto", ci: "true"},
		{name: "build from source", mode: "auto", setup: func(r *release) { r.release = false }},
		{name: "no cache folder", mode: "auto", setup: func(r *release) { r.cache = "" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("OUIJA_UPDATE", tt.mode)
			t.Setenv("CI", tt.ci)
			r := newRelease(t, "linux", "1.1.0")
			r.cache = filepath.Join(t.TempDir(), "update.json")
			if tt.setup != nil {
				tt.setup(r)
			}
			if n := r.Notice(t.Context()); n != "" || len(r.requests) != 0 {
				t.Fatalf("notice = %q, requests %v", n, r.requests)
			}
		})
	}
}
