// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package iconfont

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDropLinesTouchesOnlyOurs(t *testing.T) {
	rc := filepath.Join(t.TempDir(), ".zshrc")
	_ = os.WriteFile(rc, []byte("alias a=b\n\n# ouija\nexport OUIJA_ICONS=nerd\nexport PATH=x\n"), 0o644)
	n, err := DropLines(rc, "export OUIJA_ICONS=nerd", "export OUIJA_ICONS=plain")
	data, _ := os.ReadFile(rc)
	if err != nil || n != 1 || string(data) != "alias a=b\n\nexport PATH=x\n" {
		t.Errorf("%d %v %q", n, err, data)
	}
	if n, err := DropLines(rc, "export OUIJA_ICONS=nerd"); n != 0 || err != nil {
		t.Errorf("a second time: %d %v", n, err)
	}
	if n, err := DropLines(filepath.Join(t.TempDir(), "none"), "x"); n != 0 || err != nil {
		t.Errorf("no file: %d %v", n, err)
	}
}

func TestRemoveUndoesTheLinuxSetup(t *testing.T) {
	home := t.TempDir()
	folder := Folder("linux", home, "")
	conf := filepath.Join(confDir(home), ouijaConf)
	older := filepath.Join(confDir(home), confEntry) // what an older ouija wrote
	for _, f := range []string{filepath.Join(folder, hackFiles[0]), filepath.Join(folder, symbolsFile), conf, older} {
		_ = os.MkdirAll(filepath.Dir(f), 0o755)
		_ = os.WriteFile(f, []byte("x"), 0o644)
	}
	rc := filepath.Join(home, ".zshrc")
	_ = os.WriteFile(rc, []byte("export OUIJA_ICONS=plain\nkeep\n"), 0o644)
	done, err := Remove("linux", home, "/bin/zsh")
	if err != nil || len(done) != 5 {
		t.Fatalf("%v %v", done, err)
	}
	for _, f := range []string{filepath.Join(folder, hackFiles[0]), filepath.Join(folder, symbolsFile), conf, older, folder} {
		if _, err := os.Stat(f); err == nil {
			t.Errorf("%s is still there", f)
		}
	}
	if data, _ := os.ReadFile(rc); !strings.Contains(string(data), "keep") || strings.Contains(string(data), "OUIJA_ICONS") {
		t.Errorf("rc: %q", data)
	}
	// With nothing there it says so and is not an error.
	if done, err := Remove("linux", t.TempDir(), "/bin/zsh"); err != nil || len(done) != 0 {
		t.Errorf("empty: %v %v", done, err)
	}
}

// The font folder of a Mac is the user's: a Hack font that came from elsewhere
// must survive the undo, and the one ouija wrote must go.
func TestRemoveKeepsAFontThatWasNotOurs(t *testing.T) {
	home := t.TempDir()
	folder := Folder("darwin", home, "")
	_ = os.MkdirAll(folder, 0o755)
	theirs, ours := filepath.Join(folder, hackFiles[0]), filepath.Join(folder, hackFiles[1])
	for _, f := range []string{theirs, ours, filepath.Join(folder, "Other.ttf")} {
		_ = os.WriteFile(f, []byte("x"), 0o644)
	}
	// Setup found the first one there, and wrote the second.
	if err := claim(folder, hackFiles[0], true); err != nil {
		t.Fatal(err)
	}
	if err := claim(folder, hackFiles[1], false); err != nil {
		t.Fatal(err)
	}
	done, err := Remove("darwin", home, "/bin/zsh")
	if err != nil || len(done) != 1 {
		t.Fatalf("%v %v", done, err)
	}
	if _, err := os.Stat(ours); err == nil {
		t.Error("kept the font ouija wrote")
	}
	for _, f := range []string{theirs, filepath.Join(folder, "Other.ttf")} {
		if _, err := os.Stat(f); err != nil {
			t.Errorf("removed %s, which is not ouija's", f)
		}
	}
	if _, err := os.Stat(filepath.Join(folder, manifest)); err == nil {
		t.Error("the list stays after the undo")
	}
}
