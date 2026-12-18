// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestParseWait(t *testing.T) {
	for _, tt := range []struct {
		in   string
		want time.Duration
	}{
		{"45m", 45 * time.Minute},
		{"1h30m", 90 * time.Minute},
		{"90", 90 * time.Minute},
		{" 2h ", 2 * time.Hour},
		{"1", time.Minute},
	} {
		if got, ok := parseWait(tt.in); !ok || got != tt.want {
			t.Errorf("parseWait(%q) = %v, %v; want %v", tt.in, got, ok, tt.want)
		}
	}
	for _, in := range []string{"", "0", "-5m", "abc", "1h30", "14:30", "99999h"} {
		if got, ok := parseWait(in); ok {
			t.Errorf("parseWait(%q) = %v, true; want it refused", in, got)
		}
	}
}

func TestLeftText(t *testing.T) {
	for _, tt := range []struct {
		d    time.Duration
		want string
	}{
		{0, "now"},
		{-time.Minute, "now"},
		{time.Second, "1m"},
		{12 * time.Minute, "12m"},
		{90 * time.Second, "2m"},
		{time.Hour, "1h"},
		{65 * time.Minute, "1h5m"},
	} {
		if got := leftText(tt.d); got != tt.want {
			t.Errorf("leftText(%v) = %q; want %q", tt.d, got, tt.want)
		}
	}
}

func TestReminderIsSaved(t *testing.T) {
	due := time.Now().Add(time.Hour).Round(0)
	tb := &tab{terms: []*terminal{{dir: startDir, pane: asleepPane{}}}, remind: &reminder{due: due, text: "check the deploy"}}
	back, _ := restoredTab(savedTabOf(tb))
	if back == nil || back.remind == nil {
		t.Fatal("the reminder did not come back")
	}
	if !back.remind.due.Equal(due) || back.remind.text != "check the deploy" {
		t.Errorf("came back as %v %q", back.remind.due, back.remind.text)
	}
	tb.remind = nil
	data, err := json.Marshal(savedTabOf(tb))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "remind") {
		t.Errorf("a tab with no reminder saves %s", data)
	}
}

func TestSavedReminderThatIsNotOneIsDropped(t *testing.T) {
	st := savedTab{Folders: []string{startDir}, Remind: &savedRemind{}}
	if back, _ := restoredTab(st); back == nil || back.remind != nil {
		t.Errorf("a reminder with no time came back as %v", back)
	}
	st.Remind = &savedRemind{Due: time.Now().Add(time.Hour), Note: "\x1b[31mhi\nthere"}
	back, _ := restoredTab(st)
	if back == nil || back.remind == nil {
		t.Fatal("the reminder did not come back")
	}
	if want := cleanTitle(st.Remind.Note); back.remind.text != want || strings.ContainsAny(back.remind.text, "\x1b\n") {
		t.Errorf("the note came back as %q, want %q", back.remind.text, want)
	}
}
