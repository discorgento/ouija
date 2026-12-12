// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"errors"
	"net/url"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

var keyShiftF = tea.KeyPressMsg{Code: 'f', Text: "F", ShiftedCode: 'F', Mod: tea.ModShift}

// F on the board says what a report carries, and Open takes it to GitHub with the
// facts already in it.
func TestFeedbackOpensANewIssueAfterAsking(t *testing.T) {
	w, _ := testWorkspace()
	var opened []string
	w.openOutside = func(u string) error { opened = append(opened, u); return nil }
	w.Update(tea.WindowSizeMsg{Width: 140, Height: 40})

	press(w, keyShiftF)
	if w.dialog == nil || !strings.Contains(w.dialog.title, "feedback") {
		t.Fatalf("no box that asks\n%s", text(w))
	}
	if len(opened) != 0 {
		t.Fatalf("opened before the answer: %v", opened)
	}

	w.Update(w.answer(true)()) // the answer of the browser
	if len(opened) != 1 || !strings.HasPrefix(opened[0], newIssueURL+"?") {
		t.Fatalf("not the new issue: %v", opened)
	}
	u, err := url.Parse(opened[0])
	if err != nil {
		t.Fatal(err)
	}
	if body := u.Query().Get("body"); !strings.Contains(body, "ouija ") {
		t.Fatalf("no facts in the body: %q", body)
	}
}

// Saying no opens nothing.
func TestFeedbackCancelOpensNothing(t *testing.T) {
	w, _ := testWorkspace()
	opened := false
	w.openOutside = func(string) error { opened = true; return nil }
	w.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	press(w, keyShiftF)
	w.answer(false)
	if opened {
		t.Fatal("opened after Cancel")
	}
}

// With no browser the link is not lost: it is shown.
func TestFeedbackWithNoBrowserShowsTheLink(t *testing.T) {
	w, _ := testWorkspace()
	w.openOutside = func(string) error { return errors.ErrUnsupported }
	w.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	press(w, keyShiftF)
	w.Update(w.answer(true)()) // the answer of the browser
	// Either the clipboard took it or a box shows it.
	if w.dialog == nil && !strings.HasPrefix(w.note, "copied ") {
		t.Fatal("the link went nowhere")
	}
}

// A long body never makes a link GitHub refuses.
func TestFeedbackURLStaysShort(t *testing.T) {
	w, _ := testWorkspace()
	w.program = strings.Repeat("x", maxIssueURL)
	if got := w.feedbackURL(); len(got) > maxIssueURL {
		t.Fatalf("%d long", len(got))
	}
}

// The foot of the sidebar has a button for it, which a click opens.
func TestFeedbackButtonOfTheSidebar(t *testing.T) {
	w, _ := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	x, y := find(t, w, "feedback")
	if r := w.feedbackRect(); !r.Has(x, y) {
		t.Fatalf("drawn at %d,%d, rect %+v", x, y, r)
	}
	w.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	if w.dialog == nil || !strings.Contains(w.dialog.title, "feedback") {
		t.Fatalf("the click asked nothing\n%s", text(w))
	}
}

// An agent the user added is not named: its name may tell of their work.
func TestFeedbackNamesOnlyKnownAgents(t *testing.T) {
	old := userAgents
	t.Cleanup(func() { userAgents = old })
	userAgents = []string{"claude-acme"}
	w, opened := testWorkspace()
	w.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	press(w, keyEnter)
	(*opened)[0].command = "claude-acme"
	read := strings.Join(w.feedbackFacts(), " ")
	if strings.Contains(read, "acme") {
		t.Fatalf("named: %q", read)
	}
}
