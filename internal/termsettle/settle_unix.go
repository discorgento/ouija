// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows

package termsettle

import (
	"bytes"
	"os"
	"regexp"
	"time"

	"github.com/charmbracelet/x/term"
	"golang.org/x/sys/unix"
)

// askAttributes asks the terminal who it is (DA1); every terminal answers.
const askAttributes = "\x1b[c"

// attributesReply is the answer to askAttributes.
var attributesReply = regexp.MustCompile(`\x1b\[\?[0-9;]*c`)

// Settle reads, unseen, what the terminal at in and out still sent for the
// program that closed there. The terminal answers in order, so what it sent
// before it heard the mouse was off comes before its answer to a question
// asked after: all of it is read up to that answer, or for at most wait when
// none comes. It does nothing where in or out is not a terminal.
func Settle(in, out *os.File, wait time.Duration) {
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
		ready, err := readable(int(fd), left)
		if err == unix.EINTR {
			continue
		}
		if err != nil || !ready {
			return
		}
		n, err := unix.Read(int(fd), buf)
		if err == unix.EINTR || err == unix.EAGAIN {
			continue
		}
		if err != nil || n <= 0 {
			return
		}
		seen = append(seen, buf[:n]...)
		if attributesReply.Match(seen) {
			return
		}
		// Only the tail can hold the start of an answer cut in two.
		if i := bytes.LastIndexByte(seen, 0x1b); i > 0 {
			seen = seen[i:]
		} else if i < 0 {
			seen = seen[:0]
		}
	}
}

// readable waits up to wait for fd to have input. It uses select, not poll:
// macOS's poll does not take terminals, and Bubble Tea selects there too.
func readable(fd int, wait time.Duration) (bool, error) {
	var set unix.FdSet
	set.Set(fd)
	tv := unix.NsecToTimeval(wait.Nanoseconds())
	n, err := unix.Select(fd+1, &set, nil, nil, &tv)
	return n > 0 && set.IsSet(fd), err
}
