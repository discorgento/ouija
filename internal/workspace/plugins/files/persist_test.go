// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// Changes not saved come back when ouija runs again, readable by the user only,
// and are gone once saved.
func TestDraftsOutliveOuija(t *testing.T) {
	c, path := editingFile(t, "one\n")
	kept := filepath.Join(t.TempDir(), "drafts")
	c.plugin.KeepIn(kept)
	keys(c, letter('x'))
	c.Closed()
	all, _ := filepath.Glob(filepath.Join(kept, "*.json"))
	if len(all) != 1 {
		t.Fatalf("kept %v", all)
	}
	if info, err := os.Stat(all[0]); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("readable by others: %v %v", info.Mode(), err)
	}
	again := New()
	again.KeepIn(kept)
	d := again.drafts[path]
	if d == nil || d.String() != "xone" || d.marks == nil {
		t.Fatalf("did not come back: %+v", d)
	}
	c.startEdit()
	keys(c, ctrl('s'))
	if all, _ = filepath.Glob(filepath.Join(kept, "*.json")); len(all) != 0 || read(t, path) != "xone\n" {
		t.Fatalf("left after saving: %v", all)
	}
}

// The file shown is read again when something else writes it, but not over
// changes not saved.
func TestFollowsTheFileOnDisk(t *testing.T) {
	c, path := editingFile(t, "one\n")
	write := func(s string) {
		if err := os.WriteFile(path, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
		c.Settle()
	}
	write("one\ntwo\n")
	if c.doc.String() != "one\ntwo" {
		t.Fatalf("editing: %q", c.doc.String())
	}
	keys(c, tea.KeyPressMsg{Code: tea.KeyEscape})
	write("three is here\n")
	if !strings.Contains(strings.Join(c.raw, "\n"), "three") {
		t.Fatalf("reading: %q", c.raw)
	}
	c.startEdit()
	keys(c, letter('!'))
	write("theirs, a longer line\n")
	if c.doc.String() != "!three is here" || !strings.Contains(c.said, "Changed on disk") {
		t.Fatalf("changes lost, or nothing said: %q %q", c.doc.String(), c.said)
	}
}

// Nothing is lost by a click: discarding can be taken back, and a file that
// changes again is warned of again.
func TestNothingIsLostByMistake(t *testing.T) {
	c, path := editingFile(t, "one\n")
	keys(c, letter('x'), tea.KeyPressMsg{Code: tea.KeyEscape})
	c.discard()
	c.discard()
	c.restore()
	if d := c.draft(); d == nil || d.String() != "xone" {
		t.Fatalf("not restored: %v", d)
	}
	c.startEdit()
	for _, theirs := range []string{"first of theirs\n", "and then another of theirs\n"} {
		if err := os.WriteFile(path, []byte(theirs), 0o600); err != nil {
			t.Fatal(err)
		}
		keys(c, ctrl('s'))
		if got := read(t, path); got != theirs {
			t.Fatalf("written over without warning: %q", got)
		}
	}
	keys(c, ctrl('s'))
	if got := read(t, path); got != "xone\n" {
		t.Fatalf("saved %q", got)
	}
}
