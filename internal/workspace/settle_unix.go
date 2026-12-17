// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows

package workspace

import (
	"bytes"
	"os"
	"regexp"
	"time"

	"github.com/charmbracelet/x/term"
	"golang.org/x/sys/unix"
)

// settleWait is how long settleTerminal waits for the terminal to answer.
const settleWait = 300 * time.Millisecond

// askAttributes asks the terminal who it is (DA1); every terminal answers.
const askAttributes = "\x1b[c"

// attributesReply is the answer to askAttributes.
var attributesReply = regexp.MustCompile(`\x1b\[\?[0-9;]*c`)

// settleTerminal reads, unseen, what the terminal still sent for ouija once it
// closed, so the shell after it does not get it as typed text. The mouse is
// followed on every move, and turning that off is among the last things said
// to the terminal, after input stopped being read: a move in between left its
// report waiting for the shell, which printed it as "35;82;26M35;80;26M…".
// The terminal answers in order, so what it sent before it heard the mouse was
// off comes before its answer to a question asked after: all of it is read up
// to that answer, or for at most wait when none comes.
func settleTerminal(in, out *os.File, wait time.Duration) {
	fd := in.Fd()
	if !term.IsTerminal(fd) || !term.IsTerminal(out.Fd()) {
		return
	}
	state, err := term.MakeRaw(fd) // not echoed, and read without a newline
	if err != nil {
		return
	}
	defer term.Restore(fd, state) //nolint:errcheck // nothing better to do
	if _, err := out.WriteString(askAttributes); err != nil {
		return
	}
	var seen []byte
	buf := make([]byte, 4096)
	deadline := time.Now().Add(wait)
	for {
		left := time.Until(deadline)
		if left <= 0 {
			return
		}
		fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		n, err := unix.Poll(fds, int(left.Milliseconds())+1)
		if err == unix.EINTR {
			continue
		}
		if err != nil || n == 0 || fds[0].Revents&unix.POLLIN == 0 {
			return
		}
		r, err := unix.Read(int(fd), buf)
		if err == unix.EINTR || err == unix.EAGAIN {
			continue
		}
		if err != nil || r <= 0 {
			return
		}
		// Only the tail can hold the start of an answer cut in two.
		seen = append(seen, buf[:r]...)
		if attributesReply.Match(seen) {
			return
		}
		if i := bytes.LastIndexByte(seen, 0x1b); i > 0 {
			seen = seen[i:]
		} else if i < 0 {
			seen = seen[:0]
		}
	}
}
