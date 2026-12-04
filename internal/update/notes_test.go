// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package update

import (
	"slices"
	"strings"
	"testing"
)

func TestHighlights(t *testing.T) {
	notes := "## [0.9.0](https://example.com/compare) (2026-12-01)\r\n\r\n\r\n### Features\r\n\r\n" +
		"* open a workspace ([#40](https://example.com/40)) ([daadc1a](https://example.com/c))\r\n" +
		"* **chat:** keep the [log](https://example.com/log) private ([09ff234](https://example.com/c)), closes [#7](https://example.com/7)\r\n" +
		"* clear \x1b[2Jthe screen\r\n\r\nSome prose.\r\n"
	want := []string{"open a workspace", "chat: keep the log private", "clear [2Jthe screen"}
	if got := highlights(notes); !slices.Equal(got, want) {
		t.Fatalf("highlights = %q; want %q", got, want)
	}
}

// What is new is what every release after the running one brought.
func TestCheckTellsWhatIsNewSinceTheRunningVersion(t *testing.T) {
	r := newRelease(t, "linux", "1.2.0")
	r.notes = "* the latest"
	r.others = []map[string]any{
		{"tag_name": "v1.1.0", "body": "* the one before"},
		{"tag_name": "v1.0.0", "body": "* already here"},
		{"tag_name": "v1.3.0", "body": "* not ready"},
		{"tag_name": "v1.1.5", "body": "* a draft", "draft": true},
	}
	s, _ := r.Check(t.Context(), Notify)
	if want := "the latest\nthe one before"; s.Version != "1.2.0" || s.Notes != want {
		t.Fatalf("status = %q notes %q; want 1.2.0 with %q", s.Version, s.Notes, want)
	}
	// Installed by then, they are told all the same.
	s, _ = r.Check(t.Context(), Auto)
	if !s.Installed || !strings.Contains(s.Notes, "the latest") {
		t.Fatalf("status = %+v; want installed, with its notes", s)
	}
}

// An installed version that a later one has passed tells its own news only.
func TestCheckTellsWhatIsNewInTheInstalledVersion(t *testing.T) {
	r := newRelease(t, "linux", "1.2.0")
	r.notes = "* the latest"
	r.others = []map[string]any{{"tag_name": "v1.1.0", "body": "* the installed one"}}
	r.put("ouija", "ouija 1.1.0")
	s, err := r.Check(t.Context(), Notify)
	if err != nil || s.Version != "1.1.0" || s.Notes != "the installed one" {
		t.Fatalf("Check = %+v, %v; want 1.1.0 with its notes", s, err)
	}
}
