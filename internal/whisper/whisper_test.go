// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package whisper

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
)

func roster(t *testing.T, c Veil) {
	t.Helper()
	all := []Spirit{
		{Pane: "a", Project: "p", Name: "claude", Agent: "claude", Above: "you"},
		{Pane: "b", Project: "p", Name: "codex", Agent: "codex", Above: "a"},
		{Pane: "c", Project: "q", Name: "other", Agent: "claude", Above: "you"},
	}
	if _, err := c.WriteRoster(all, nil); err != nil {
		t.Fatal(err)
	}
}

func TestSendGoesOnlyDown(t *testing.T) {
	c := At(t.TempDir())
	roster(t, c)
	if err := c.Send("b", "claude", "x"); err == nil {
		t.Fatal("a spirit whispered to the one above it")
	}
}

func TestSendReachesOnlyTheProject(t *testing.T) {
	c := At(t.TempDir())
	roster(t, c)
	if err := c.Send("a", "CODEX", "do it"); err != nil {
		t.Fatal(err)
	}
	if err := c.Send("a", "other", "x"); err == nil {
		t.Fatal("a whisper reached another project")
	}
	got := c.Unread()["b"]
	if len(got) != 1 || got[0].Text != "do it" || got[0].FromName != "claude" || got[0].Kind != Task {
		t.Fatalf("unread = %+v", got)
	}
}

func TestOutOfTheFlow(t *testing.T) {
	c := At(t.TempDir())
	roster(t, c)
	if err := c.Send("", "codex", "x"); !errors.Is(err, ErrNoPane) {
		t.Fatalf("no pane: %v", err)
	}
	if err := c.Send("zzz", "codex", "x"); !errors.Is(err, ErrNotIn) {
		t.Fatalf("unknown pane: %v", err)
	}
}

func TestListenMarksRead(t *testing.T) {
	c := At(t.TempDir())
	roster(t, c)
	if err := c.Send("a", "codex", "first"); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := c.Listen(&out, "b", 0); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "first") {
		t.Fatalf("listen printed %q", out.String())
	}
	if n := len(c.Unread()["b"]); n != 0 {
		t.Fatalf("%d still unread", n)
	}
	out.Reset()
	_ = c.Listen(&out, "b", 0)
	if !strings.Contains(out.String(), "No whispers") {
		t.Fatalf("second listen printed %q", out.String())
	}
}

func TestConcurrentWritersLoseNothing(t *testing.T) {
	c := At(t.TempDir())
	const n = 40
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			if err := c.Add(Whisper{Kind: Task, From: "a", To: "b", Text: fmt.Sprint(i)}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	seen := map[string]bool{}
	for _, w := range c.Unread()["b"] {
		seen[w.Text] = true
	}
	if len(seen) != n {
		t.Fatalf("%d of %d whispers kept", len(seen), n)
	}
}

func TestWriteRosterSkipsTheSame(t *testing.T) {
	c := At(t.TempDir())
	all := []Spirit{{Pane: "a", Project: "p", Name: "x"}}
	first, err := c.WriteRoster(all, nil)
	if err != nil {
		t.Fatal(err)
	}
	again, err := c.WriteRoster(all, first)
	if err != nil || !bytes.Equal(first, again) {
		t.Fatalf("again = %s, %v", again, err)
	}
}
