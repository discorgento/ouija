// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// answer is a line of a conversation in which Claude Code answers.
func answer(effort string) string {
	return `{"type":"assistant","effort":"` + effort + `","message":{"model":"claude-opus-5-5"}}` + "\n"
}

func TestClaudeAnswer(t *testing.T) {
	const (
		said      = `{"type":"user","effort":"max","message":{"content":"\"effort\":\"low\""}}` + "\n"
		request   = `{"type":"api-request","params":{"output_config":{"effort":"low"}}}` + "\n"
		apiError  = `{"type":"assistant","isApiErrorMessage":true,"message":{"model":"<synthetic>"}}` + "\n"
		noEffort  = `{"type":"assistant","message":{"model":"claude-haiku-4-5"}}` + "\n"
		sidechain = `{"type":"assistant","isSidechain":true,"effort":"low","message":{"model":"claude-opus-5-5"}}` + "\n"
	)
	long := `{"type":"user","text":"` + strings.Repeat("x", answerTail) + `"}` + "\n"
	for _, c := range []struct {
		name, log string
		want      string
		ok        bool
	}{
		{"one answer", said + answer("high"), "opus 5.5 · high", true},
		{"the last one", answer("high") + said + answer("xhigh"), "opus 5.5 · xhigh", true},
		{"only answers count", answer("high") + said + request, "opus 5.5 · high", true},
		{"not a subagent's", answer("high") + sidechain, "opus 5.5 · high", true},
		{"not an error's", answer("high") + apiError, "opus 5.5 · high", true},
		{"a model with none", answer("high") + noEffort, "haiku 4.5", true},
		{"a line being written", answer("high") + `{"type":"assistant","eff`, "opus 5.5 · high", true},
		{"a long conversation", long + answer("max"), "opus 5.5 · max", true},
		{"a longer end than is read", answer("max") + long, "", false},
		{"not a word", answer("high") + answer(`\u001b[31mred`), "opus 5.5", true},
		{"not text", `{"type":"assistant","effort":5}` + "\n", "", false},
		{"no model", `{"type":"assistant","effort":"high"}` + "\n", "high", true},
		{"nothing said", "", "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "a.jsonl")
			write(t, path, c.log)
			if got, ok := claudeAnswer(path); got != c.want || ok != c.ok {
				t.Errorf("got %q, %v; want %q, %v", got, ok, c.want, c.ok)
			}
		})
	}
	if got, ok := claudeAnswer(filepath.Join(t.TempDir(), "gone.jsonl")); got != "" || ok {
		t.Errorf("a file that is not there: %q, %v", got, ok)
	}
}

// Each terminal of a tab shows the model and effort of its own agent, in its header and
// nowhere else, for as long as that agent runs.
func TestHeadersShowTheModelAndEffort(t *testing.T) {
	claude, path := t.TempDir(), filepath.Join(t.TempDir(), "workspace.json")
	first := filepath.Join(claude, "projects", "-x", "aaaa-1111.jsonl")
	write(t, filepath.Join(claude, "sessions", "100.json"), `{"sessionId":"aaaa-1111","cwd":"/x"}`)
	write(t, filepath.Join(claude, "sessions", "101.json"), `{"sessionId":"bbbb-2222","cwd":"/x"}`)
	write(t, first, answer("high"))
	write(t, filepath.Join(claude, "projects", "-x", "bbbb-2222.jsonl"), answer("max"))

	w, opened := savedWorkspace(path, claude)
	w.dir = t.TempDir()
	w.Update(tea.WindowSizeMsg{Width: 160, Height: 36})
	press(w, keyEnter, keyCtrlQ, keyS)
	(*opened)[0].command, (*opened)[1].command = "claude", "claude"
	look := func() {
		w.View()
		w.locate()
		w.noteSessions(true)
	}
	look()
	shows(t, w, "claude (opus 5.5 · high)", "claude (opus 5.5 · max)")
	for _, effort := range []string{"(opus 5.5 · high)", "(opus 5.5 · max)"} {
		if n := strings.Count(text(w), effort); n != 1 {
			t.Errorf("%s shows %d times, want 1:\n%s", effort, n, text(w))
		}
	}
	if name := w.tabName(w.projects[0].tabs[0]); name != "claude +1" {
		t.Errorf("the tab is called %q", name)
	}

	write(t, first, answer("high")+answer("low")) // after a /effort
	look()
	shows(t, w, "claude (opus 5.5 · low)")

	// With no answer near its end, the conversation keeps the last one known.
	write(t, first, answer("low")+`{"text":"`+strings.Repeat("x", answerTail)+`"}`+"\n")
	look()
	shows(t, w, "claude (opus 5.5 · low)")

	// Another conversation has none until something is answered in it.
	write(t, filepath.Join(claude, "sessions", "100.json"), `{"sessionId":"cccc-3333","cwd":"/x"}`)
	look()
	if strings.Contains(text(w), "(opus 5.5 · low)") {
		t.Errorf("a new conversation shows the effort of the last:\n%s", text(w))
	}

	// Another program does not take it.
	(*opened)[1].command = "vim"
	look()
	if strings.Contains(text(w), "(opus 5.5 · max)") {
		t.Errorf("another program shows the effort:\n%s", text(w))
	}
}

// A header with no room for all of it still fits its terminal.
func TestAnswerFitsANarrowHeader(t *testing.T) {
	claude := t.TempDir()
	write(t, filepath.Join(claude, "sessions", "100.json"), `{"sessionId":"aaaa-1111","cwd":"/x"}`)
	write(t, filepath.Join(claude, "projects", "-x", "aaaa-1111.jsonl"), answer("high"))
	w, opened := savedWorkspace(filepath.Join(t.TempDir(), "workspace.json"), claude)
	w.dir = t.TempDir()
	w.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	press(w, keyEnter)
	(*opened)[0].command = "claude"
	w.View()
	w.noteSessions(true)
	row := func(width int) string {
		return ansi.Strip(w.paneBox(w.projects[0].tabs[0], 0, Rect{W: width, H: 10})[1])
	}
	if got := row(35); !strings.Contains(got, "claude (opus 5.5 · high)") {
		t.Errorf("narrow header %q", got)
	}
	for width := 6; width < 60; width++ {
		if got := ansi.StringWidth(row(width)); got != width {
			t.Errorf("a header of %d cells in %d", got, width)
		}
	}
}

// A name too long for the header gives way to what comes after it, such as the
// effort, down to a few letters.
func TestHeadName(t *testing.T) {
	for _, c := range []struct {
		name, note string
		room       int
		want       string
	}{
		{"claude", " (high)", 40, "claude (high)"},
		{"claude", "", 40, "claude"},
		{"fix the login of the api", " (high)", 18, "fix the lo… (high)"},
		{"fix the login of the api", " (high)", 10, "fix t… (h…"},
		{"claude", " (high)", 3, "cl…"},
		{"claude", " (high)", 0, ""},
	} {
		if got := headName(c.name, c.note, c.room); got != c.want {
			t.Errorf("%q%q in %d: %q, want %q", c.name, c.note, c.room, got, c.want)
		}
	}
}

func TestModelName(t *testing.T) {
	for id, want := range map[string]string{
		"claude-opus-5-5":                            "opus 5.5",
		"claude-fable-5-2":                           "fable 5.2",
		"claude-opus-4-20250514":                     "opus 4",
		"claude-haiku-4-5-20251001":                  "haiku 4.5",
		"claude-sonnet-5-5[1m]":                      "sonnet 5.5",
		"us.anthropic.claude-opus-5-5-20260101-v1:0": "opus 5.5",
		"claude-opus-5-5@20260101":                   "opus 5.5",
		"claude-3-5-sonnet-20241022":                 "claude-3-5-sonnet-20241022",
		"z-ai/glm-4.6":                               "z-ai/glm-4.6",
		"\x1b[31mred":                                "",
		"two words":                                  "",
		strings.Repeat("x", 60):                      "",
		"":                                           "",
	} {
		if got := modelName(id); got != want {
			t.Errorf("%q: %q, want %q", id, got, want)
		}
	}
}
