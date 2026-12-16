// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// TestLiveFlowBetweenTwoClaudes runs two real Claude Code agents in real
// terminals of the workspace, draws a flow from the first to the second, sends
// the first a message and waits for its answer to reach the second, and for
// the second to answer in turn. It spends a little of the user's Claude usage,
// so it runs only with OUIJA_LIVE_FLOW=1, from a folder Claude Code trusts:
//
//	OUIJA_LIVE_FLOW=1 go test -run LiveFlow -timeout 6m -v ./internal/workspace
func TestLiveFlowBetweenTwoClaudes(t *testing.T) {
	if os.Getenv("OUIJA_LIVE_FLOW") != "1" {
		t.Skip("set OUIJA_LIVE_FLOW=1 to run real agents")
	}
	if _, err := exec.LookPath("claude"); err != nil {
		t.Skip("claude is not on the PATH")
	}
	t.Setenv(flowEnv, "1")
	dir, _ := os.Getwd() // the package's folder, inside the project
	w := newWorkspace(userShell(), dir, startTerminal)
	w.muted = true
	w.Update(tea.WindowSizeMsg{Width: 200, Height: 50})
	w.newProject()
	h := host{w}
	defer func() {
		for _, x := range w.terms() {
			x.pane.Close()
		}
	}()

	tick := func() {
		now := time.Now()
		w.readNews(now)
		w.typeQueued(now)
		w.flowTick()
	}
	// waitFor ticks as the workspace does until ok, or fails after limit.
	waitFor := func(what string, limit time.Duration, ok func() bool) {
		t.Helper()
		for end := time.Now().Add(limit); !ok(); {
			if time.Now().After(end) {
				t.Fatalf("no %s in %s", what, limit)
			}
			tick()
			time.Sleep(readEvery)
		}
		t.Logf("%s", what)
	}

	if why := h.Summon("claude", ""); why != "" {
		t.Fatal(why)
	}
	a := w.focused()
	if why := h.Summon("claude", paneOf(a)); why != "" {
		t.Fatal(why)
	}
	b := w.focused()
	ready := func(x *terminal) bool { return isAgent(x) && x.shown() == stateIdle }
	waitFor("both agents ready", 60*time.Second, func() bool { return ready(a) && ready(b) })
	h.SetAutonomous(true)

	// The user writes to the first, as at its prompt.
	a.pane.Paste("Reply with exactly the word PING-42 and nothing else.")
	a.pane.SendKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	a.asked, a.wrote = true, true

	waitFor("the first at work", 60*time.Second, func() bool { return a.state == stateWorking })
	waitFor("its answer on the way to the second", 120*time.Second, func() bool {
		return len(b.flowIn) > 0 || screenHas(b, "The answer of")
	})
	waitFor("its answer typed into the second", 60*time.Second, func() bool { return screenHas(b, "PING-42") })
	waitFor("the second at work", 60*time.Second, func() bool { return b.state == stateWorking })
	waitFor("the second done", 120*time.Second, func() bool { return b.shown() == stateDone || b.shown() == stateIdle && !b.asked })
	if why := h.Stopped(); why != "" {
		t.Errorf("the flow stopped: %s", why)
	}
	t.Logf("the first's screen:\n%s", screenText(a))
	t.Logf("the second's screen:\n%s", screenText(b))
}

func screenText(t *terminal) string {
	if p, ok := t.pane.(screenPane); ok {
		return strings.Join(p.Screen(), "\n")
	}
	return ""
}

func screenHas(t *terminal, s string) bool { return strings.Contains(screenText(t), s) }
