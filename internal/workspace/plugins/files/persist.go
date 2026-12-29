// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/atomicfile"
	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/workspace/plugins"
)

// Changes not saved are written aside a moment after they are typed, to come
// back when ouija runs again. They hold the text of the user's files, so only
// the user reads them.

// stored is a draft as it is written.
type stored struct {
	Path string `json:"path"`
	Disk string `json:"disk"` // the file as it was read
	Text string `json:"text"`
}

const (
	maxStored  = 32 << 20 // bytes of a draft written and read back
	writeAfter = 500 * time.Millisecond
)

// flushMsg says that it is time to write the drafts changed.
type flushMsg struct{}

// KeepIn has the drafts written in the folder dir, and takes back those there.
func (t *Plugin) KeepIn(dir string) {
	t.dir = dir
	all, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	for _, name := range all {
		if path, d := readDraft(name); d != nil {
			t.drafts[path] = d
		}
	}
}

func readDraft(name string) (string, *doc) {
	file, err := os.Open(name)
	if err != nil {
		return "", nil
	}
	defer file.Close()
	var s stored
	if json.NewDecoder(io.LimitReader(file, maxStored)).Decode(&s) != nil || !filepath.IsAbs(s.Path) || termsafe.Clean(s.Text) != s.Text {
		return "", nil
	}
	d, _ := parseDoc([]byte(s.Disk))
	if d == nil {
		return "", nil
	}
	d.lines = newBuffer(s.Text).lines
	if d.dirty = !slices.EqualFunc(d.was, d.lines, slices.Equal); !d.dirty {
		return "", nil
	}
	d.mark()
	return s.Path, d
}

// keep writes the draft of path, or takes it away if there is none anymore. It
// returns why it could not.
func (t *Plugin) keep(path string) (why string) {
	delete(t.pending, path)
	if t.dir == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(path))
	name := filepath.Join(t.dir, hex.EncodeToString(sum[:])+".json")
	d := t.drafts[path]
	if d == nil {
		os.Remove(name)
		return ""
	}
	var data bytes.Buffer
	out := json.NewEncoder(&data)
	out.SetEscapeHTML(false)
	err := out.Encode(stored{path, d.disk, d.String()})
	if err == nil && data.Len() > maxStored {
		err = errors.New("too big")
	}
	if err == nil {
		if err = os.MkdirAll(t.dir, 0o700); err == nil {
			err = atomicfile.Write(name, data.Bytes(), 0o600, false)
		}
	}
	if err != nil {
		t.pending[path] = true
		return "Your changes could not be kept aside: save them."
	}
	return ""
}

// flush writes the drafts that changed.
func (p *Card) flush() {
	p.flushing = false
	for _, path := range slices.Collect(maps.Keys(p.plugin.pending)) { // keep changes it
		if why := p.plugin.keep(path); why != "" {
			p.said = why
		}
	}
}

// later asks to write them in a moment, once.
func (p *Card) later() tea.Cmd {
	if p.flushing || len(p.plugin.pending) == 0 || p.plugin.dir == "" {
		return nil
	}
	p.flushing = true
	return tea.Tick(writeAfter, func(time.Time) tea.Msg { return plugins.Msg{To: p, Body: flushMsg{}} })
}

// Closed writes what was still to be, and ends the search running.
func (p *Card) Closed() {
	p.stopContent()
	p.flush()
}
