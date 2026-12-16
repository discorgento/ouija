// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package whisper

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
)

// What the agents run, in their own terminal of the workspace.

// listenEvery is how often `ouija listen --wait` looks at the veil.
const listenEvery = 500 * time.Millisecond

// Send is `ouija whisper <name> <text>`: work for another agent of the
// project. Its result comes back to pane as a whisper.
func (c Veil) Send(pane, to, text string) error {
	self, others, err := c.Self(pane)
	if err != nil {
		return err
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return fmt.Errorf("nothing to whisper")
	}
	below := slices.DeleteFunc(others, func(s Spirit) bool { return s.Above != self.Pane })
	i := slices.IndexFunc(below, func(s Spirit) bool { return strings.EqualFold(s.Name, to) })
	if i < 0 {
		return fmt.Errorf("no spirit %q under you; there are: %s", to, names(below))
	}
	return c.Add(Whisper{Kind: Task, From: self.Pane, FromName: self.Name, To: below[i].Pane, Text: text})
}

// Listen is `ouija listen [--wait d]`: prints the whispers for pane and marks
// them read. With wait, it waits up to that long for one.
func (c Veil) Listen(out io.Writer, pane string, wait time.Duration) error {
	self, _, err := c.Self(pane)
	if err != nil {
		return err
	}
	end := time.Now().Add(wait)
	mine := c.Unread()[self.Pane]
	for len(mine) == 0 && time.Now().Before(end) {
		time.Sleep(listenEvery)
		mine = c.Unread()[self.Pane]
	}
	if len(mine) == 0 {
		fmt.Fprintln(out, "No whispers.")
		return nil
	}
	for _, w := range mine {
		fmt.Fprintf(out, "── %s from %s (%s) ──\n%s\n\n", w.Kind, w.FromName, w.At.Format("15:04:05"), w.Text)
	}
	fmt.Fprintf(out, "You are %q. Answer as usual: when you finish, your last answer goes back by itself.\n", self.Name)
	return c.MarkRead(self.Pane, mine)
}

// Show is `ouija flow`: the spirits of pane's project.
func (c Veil) Show(out io.Writer, pane string) error {
	self, others, err := c.Self(pane)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s · you are %q (%s)\n", self.Project, self.Name, self.Agent)
	for _, s := range others {
		fmt.Fprintf(out, "  %-14s %-10s %s\n", s.Name, s.Agent, s.State)
	}
	if len(others) == 0 {
		fmt.Fprintln(out, "  no other agent open in this project")
	}
	return nil
}

func names(all []Spirit) string {
	if len(all) == 0 {
		return "none"
	}
	n := make([]string, len(all))
	for i, s := range all {
		n[i] = s.Name
	}
	return strings.Join(n, ", ")
}
