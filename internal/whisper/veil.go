// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package whisper is how the agents of a project pass work to each other: the
// veil, a file the whispers are added to, and the roster, the agents the
// workspace has open. The workspace writes the roster and carries the
// whispers; the agents read and write the veil with `ouija whisper` and
// `ouija listen`. Both sides share only these files.
//
// This is a POC: flat (any agent of a project may whisper to any other), with
// the result going back to the one that whispered.
package whisper

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/discorgento/ouija/internal/filelock"
)

// Kinds of whisper.
const (
	Task   = "task"
	Result = "result"
	Error  = "error"
	read   = "read" // marks Ref as read
)

// lockTries and lockPause bound how long a writer waits for another.
const (
	lockTries = 50
	lockPause = 20 * time.Millisecond
)

// Whisper is a line of the veil. From and To are the ids of terminals.
type Whisper struct {
	ID       string    `json:"id"`
	Kind     string    `json:"kind"`
	From     string    `json:"from"`
	To       string    `json:"to,omitempty"`
	FromName string    `json:"fromName,omitempty"`
	Text     string    `json:"text,omitempty"`
	Ref      string    `json:"ref,omitempty"`
	At       time.Time `json:"at"`
}

// Veil is the files of the whispers, in a folder of the workspace's state.
type Veil struct{ dir string }

// At is the whispers kept in dir; "" is none, and every write fails.
func At(dir string) Veil { return Veil{dir} }

func (c Veil) veil() string   { return filepath.Join(c.dir, "veil.jsonl") }
func (c Veil) lock() string   { return filepath.Join(c.dir, "veil.lock") }
func (c Veil) roster() string { return filepath.Join(c.dir, "roster.json") }

func newID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Add appends whispers to the veil, holding its lock against other processes.
func (c Veil) Add(ws ...Whisper) error {
	if c.dir == "" {
		return errors.New("no place for the whispers")
	}
	if err := os.MkdirAll(c.dir, 0o700); err != nil {
		return err
	}
	lock, err := os.OpenFile(c.lock(), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer lock.Close()
	for tries := 1; ; tries++ {
		if err = filelock.Try(lock); err == nil {
			break
		}
		if tries == lockTries {
			return err
		}
		time.Sleep(lockPause)
	}
	var buf bytes.Buffer
	for _, w := range ws {
		if w.ID == "" {
			w.ID = newID()
		}
		if w.At.IsZero() {
			w.At = time.Now()
		}
		b, err := json.Marshal(w)
		if err != nil {
			return err
		}
		buf.Write(b)
		buf.WriteByte('\n')
	}
	f, err := os.OpenFile(c.veil(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(buf.Bytes())
	return errors.Join(err, f.Close())
}

// MarkRead notes that the terminal by has read the whispers.
func (c Veil) MarkRead(by string, ws []Whisper) error {
	marks := make([]Whisper, len(ws))
	for i, w := range ws {
		marks[i] = Whisper{Kind: read, From: by, Ref: w.ID}
	}
	return c.Add(marks...)
}

// Unread is what waits for each terminal, oldest first.
func (c Veil) Unread() map[string][]Whisper {
	f, err := os.Open(c.veil())
	if err != nil {
		return nil
	}
	defer f.Close()
	var all []Whisper
	done := map[string]bool{}
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 4<<20)
	for sc.Scan() {
		var w Whisper
		if json.Unmarshal(sc.Bytes(), &w) != nil {
			continue
		}
		if w.Kind == read {
			done[w.Ref] = true
			continue
		}
		all = append(all, w)
	}
	waiting := map[string][]Whisper{}
	for _, w := range all {
		if !done[w.ID] && w.To != "" {
			waiting[w.To] = append(waiting[w.To], w)
		}
	}
	return waiting
}
