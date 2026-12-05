// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/discorgento/ouija/internal/atomicfile"
)

// An agent can say what it does itself: a hook of the agent runs
// `ouija status <word>`, which finds its terminal by paneEnv and writes the
// word to a file of that terminal, read with its screen. It is the surest
// signal there is, for any agent with hooks, on every system; the screen is
// read for the others, and for an agent whose hooks are not set.

// paneEnv names the terminal a program runs in, for `ouija status`.
const paneEnv = "OUIJA_PANE"

// signalWords are what `ouija status` takes, and the state each says.
var signalWords = map[string]state{
	"working": stateWorking,
	"waiting": stateWaiting,
	"done":    stateIdle,
	"idle":    stateIdle,
}

// paneID is what paneEnv may hold: it names a file.
var paneID = regexp.MustCompile(`^[0-9a-f]{32}$`)

// ErrSignalWord is returned by Signal for a word it does not know.
var ErrSignalWord = errors.New("the state is working, waiting, done or idle")

// newPaneID names a new terminal.
func newPaneID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// signalFile is where the word for the terminal id is kept, "" if there is no
// place for it.
func signalFile(id string) string {
	base := statePath()
	if base == "" || !paneID.MatchString(id) {
		return ""
	}
	return filepath.Join(filepath.Dir(base), "signals", id)
}

// Signal is `ouija status <word>`: it tells the workspace what the agent in
// this terminal does. Out of a terminal of the workspace it does nothing, so
// that a hook set for every run of an agent never fails it.
func Signal(word string) error {
	word = strings.ToLower(strings.TrimSpace(word))
	if _, ok := signalWords[word]; !ok {
		return fmt.Errorf("%w, not %q", ErrSignalWord, word)
	}
	file := signalFile(os.Getenv(paneEnv))
	if file == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	return atomicfile.Write(file, []byte(word), 0o600, false)
}

// readSignal is the state the agent in the terminal id has said, if it has.
func readSignal(id string) (state, bool) {
	file := signalFile(id)
	if file == "" {
		return 0, false
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return 0, false
	}
	s, ok := signalWords[strings.TrimSpace(string(b))]
	return s, ok
}

// dropSignal forgets what the agent in the terminal id has said.
func dropSignal(id string) {
	if file := signalFile(id); file != "" {
		_ = os.Remove(file)
	}
}

// SignalReady is for `ouija doctor`: whether this process runs in a terminal of
// the workspace, and if so whether `ouija status` can write there. It writes a
// file of its own, never the terminal's, so the state shown does not change.
func SignalReady() (inPane bool, err error) {
	id := os.Getenv(paneEnv)
	if id == "" {
		return false, nil
	}
	file := signalFile(id)
	if file == "" {
		return true, fmt.Errorf("%s=%q is not a name the workspace gives", paneEnv, id)
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return true, err
	}
	probe := file + ".doctor"
	if err := atomicfile.Write(probe, []byte("idle"), 0o600, false); err != nil {
		return true, err
	}
	return true, os.Remove(probe)
}
