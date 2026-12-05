// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

// signalsEnv makes TestSignalsStandIn act as an agent: this test binary, run in
// a pane, sends what agents send their terminal. With no shell in between, the
// same test runs on every system, through ConPTY on Windows.
const signalsEnv = "OUIJA_TEST_SIGNALS"

func TestSignalsStandIn(t *testing.T) {
	if os.Getenv(signalsEnv) != "1" {
		t.Skip("only run in a pane, by TestPaneHearsTheAgentOnEverySystem")
	}
	fmt.Print("\x1b]0;⠋ agent\x07")       // a spinner in the title
	fmt.Print("\x1b]9;4;3\x07")           // in progress
	fmt.Print("\x1b]9;agent is done\x07") // a notification
	fmt.Print("\x07")                     // the bell
	fmt.Printf("pane=%s.\r\n", os.Getenv(paneEnv))
	time.Sleep(30 * time.Second)
	os.Exit(0)
}

// What an agent sends its terminal reaches ouija on every system.
func TestPaneHearsTheAgentOnEverySystem(t *testing.T) {
	t.Setenv(signalsEnv, "1")
	p, err := StartPane([]string{os.Args[0], "-test.run=^TestSignalsStandIn$"}, t.TempDir(), 80, 24, make(chan struct{}, 1))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	waitScreenFor(t, p, 10*time.Second, contains("pane="+p.id+"."))

	if !titleSpins(p.ProgramTitle()) {
		t.Errorf("title = %q", p.ProgramTitle())
	}
	// Some ConPTY versions keep sequences they do not know: there it is told,
	// not failed, to learn what Windows lets through.
	check := func(what string, ok bool) {
		switch {
		case ok:
		case runtime.GOOS == "windows":
			t.Logf("%s does not pass through ConPTY here", what)
		default:
			t.Errorf("%s is not heard", what)
		}
	}
	check("the progress (OSC 9;4)", p.InProgress())
	calls := p.Calls()
	check("the notification (OSC 9)", calls >= 2)
	if calls == 0 {
		t.Error("the bell is not heard")
	}
	if strings.Contains(screen(p), "agent is done") {
		t.Error("the notification is drawn on the screen")
	}
}
