// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// saving returns a workspace that saves to path, with what it already holds.
func saving(path string) (*workspace, *[]*terminalFake) {
	w, opened := testWorkspace()
	w.statePath = path
	w.restore()
	w.resize()
	return w, opened
}

func TestWorkspaceComesBack(t *testing.T) {
	root := t.TempDir()
	dir := func(name string) string {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatal(err)
		}
		return p
	}
	shop, web, site := dir("shop"), dir("web"), dir("site")
	path := filepath.Join(root, "state", "ouija", "workspace.json")

	w, opened := saving(path)
	press(w, keyEnter, keyCtrlQ, keyS, keyCtrlQ, keyT, keyCtrlQ, keyN, keyCtrlQ)
	for i, d := range []string{shop, web, web, site} {
		(*opened)[i].dir, (*opened)[i].command = d, "vim" // not an agent
	}
	w.View() // notes where they are
	w.projects[0].active = 0
	if !press(w, keyQ, keyY) {
		t.Fatal("did not quit")
	}
	if info, err := os.Stat(path); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("the saved file: %v, %v", info, err)
	}
	if data, _ := os.ReadFile(path); strings.Contains(string(data), "vim") {
		t.Errorf("what ran is saved:\n%s", data)
	}

	w, opened = saving(path)
	if len(*opened) != 0 || w.cursor != 2 || w.typing {
		t.Fatalf("%d terminals started, cursor %d", len(*opened), w.cursor)
	}
	w.cursor = 0
	shows(t, w, "○ shop", "○ site", "the board is listening", "none running")
	// Looking at a project starts nothing.
	press(w, keyDown)
	if len(*opened) != 0 {
		t.Fatal("started by a look")
	}
	shows(t, w, "Press enter, or click here", "○ sh  ", filepath.Join("001", "shop"))
	// Going in opens the terminals of that tab, where they were.
	press(w, keyEnter)
	var dirs []string
	for _, p := range *opened {
		dirs = append(dirs, p.startDir)
	}
	if !slices.Equal(dirs, []string{shop, web}) || !w.typing || len((*opened)[0].keys)+len((*opened)[1].keys) != 0 {
		t.Fatalf("started in %q", dirs)
	}
	press(w, keyA)
	if !slices.Equal((*opened)[1].keys, []string{"a"}) { // the focus came back too
		t.Errorf("keys %q and %q", (*opened)[0].keys, (*opened)[1].keys)
	}
}

func TestWorkspaceForgetsWhatIsDeleted(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workspace.json")
	w, _ := saving(path)
	press(w, keyEnter, keyCtrlQ, keyN, keyCtrlQ, keyD, keyY, keyB)
	w, _ = saving(path)
	if len(w.projects) != 1 || !w.collapsed {
		t.Fatalf("%d projects, collapsed %v", len(w.projects), w.collapsed)
	}
	press(w, keyDown, keyD) // asleep: nothing to ask about
	w, _ = saving(path)
	if len(w.projects) != 0 {
		t.Errorf("%d projects", len(w.projects))
	}
}

func TestWorkspaceFolderGone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workspace.json")
	gone := filepath.Join(t.TempDir(), "gone")
	write(t, path, `{"version":1,"projects":[{"tabs":[{"folders":["`+filepath.ToSlash(gone)+`"]}]}]}`)
	w, opened := saving(path)
	press(w, keyDown, keyEnter)
	if len(*opened) != 1 || (*opened)[0].startDir != startDir {
		t.Errorf("%d terminals", len(*opened))
	}
}

// What a file holds is not trusted.
func TestWorkspaceReadsAnOddFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workspace.json")
	abs := filepath.ToSlash(t.TempDir())
	many := strings.Repeat(`"`+abs+`",`, 9) + `"` + abs + `"`
	write(t, path, `{"version":1,"projects":[
		{"tabs":[]}, {"tabs":[{"folders":["relative"]}]},
		{"active":7,"tabs":[{"focus":-3,"folders":[`+many+`]},{"focus":9,"folders":["`+abs+`"]}]}]}`)
	w, _ := saving(path)
	if len(w.projects) != 1 {
		t.Fatalf("%d projects", len(w.projects))
	}
	p := w.projects[0]
	if p.active != 1 || len(p.tabs[0].terms) != maxPanes || p.tabs[0].focus != 0 || p.tabs[1].focus != 0 {
		t.Errorf("active %d, %d terminals, focus %d and %d", p.active, len(p.tabs[0].terms), p.tabs[0].focus, p.tabs[1].focus)
	}
}

func TestWorkspaceSetsABadFileAside(t *testing.T) {
	for _, content := range []string{"not json", `{"version":99,"projects":[]}`} {
		path := filepath.Join(t.TempDir(), "workspace.json")
		write(t, path, content)
		w, _ := saving(path)
		press(w, keyEnter)
		if kept, err := os.ReadFile(path + ".bad"); err != nil || string(kept) != content {
			t.Errorf("%q: kept %q, %v", content, kept, err)
		}
		if w, _ := saving(path); len(w.projects) != 1 {
			t.Errorf("%q: %d projects after", content, len(w.projects))
		}
	}
}

func TestWorkspaceSaysWhenItCannotSave(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	write(t, file, "")
	w, _ := saving("")
	w.statePath = filepath.Join(file, "workspace.json") // under a file
	press(w, keyEnter)
	shows(t, w, "NOT SAVED")
}

func TestWorkspaceWithoutAPathSavesNothing(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter)
	if w.saved != nil || w.saveErr != nil {
		t.Errorf("saved %q, %v", w.saved, w.saveErr)
	}
}

func TestStatePath(t *testing.T) {
	base := t.TempDir()
	t.Setenv("XDG_STATE_HOME", base)
	if got, want := statePath(), filepath.Join(base, "ouija", "workspace.json"); got != want {
		t.Errorf("statePath = %q, want %q", got, want)
	}
	t.Setenv("XDG_STATE_HOME", "relative")
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip(errors.Unwrap(err))
	}
	if got, want := statePath(), filepath.Join(home, ".local", "state", "ouija", "workspace.json"); got != want {
		t.Errorf("statePath = %q, want %q", got, want)
	}
}

func TestWorkspaceNamesComeBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workspace.json")
	w, _ := saving(path)
	press(w, keyEnter, keyCtrlQ)
	if data, _ := os.ReadFile(path); strings.Contains(string(data), `"name"`) {
		t.Errorf("automatic names are saved:\n%s", data)
	}
	press(w, keyShiftR)
	typed(w, "shop")
	press(w, keyEnter, keyR)
	typed(w, "server")
	press(w, keyEnter)
	if !press(w, keyQ, keyY) {
		t.Fatal("did not quit")
	}
	w, opened := saving(path)
	shows(t, w, "○ shop")
	press(w, keyDown)
	shows(t, w, "1 ○ server ⚑ ×")
	// Renaming an asleep project starts nothing.
	press(w, keyR)
	typed(w, "!")
	press(w, keyEnter, keyShiftR)
	typed(w, "!")
	press(w, keyEnter)
	rightClickOn(t, w, "shop!", 0)
	press(w, keyEnter)
	if len(*opened) != 0 {
		t.Fatalf("started %d terminals", len(*opened))
	}
	w, _ = saving(path)
	press(w, keyDown)
	shows(t, w, "○ shop!", "1 ○ server! ⚑ ×")
}

// A file from before the names still opens, and a name in one is not trusted.
func TestWorkspaceReadsNames(t *testing.T) {
	long := strings.Repeat("é", 50)
	for _, tt := range []struct{ saved, want string }{
		{"", ""},
		{`"name":"shop",`, "shop"},
		{`"name":"  \u001b]0;own\u0007a\nb\tc \u202ed  ",`, "]0;owna b c d"},
		{`"name":"` + long + `",`, strings.Repeat("é", 40)},
		{`"name":"` + strings.Repeat("a", 39) + ` b",`, strings.Repeat("a", 39)},
		// Cutting must not leave a joiner with nothing to join.
		{`"name":"` + strings.Repeat("é", 39) + `\u200dé",`, strings.Repeat("é", 39)},
		{`"name":" \u001b\n ",`, ""},
	} {
		path := filepath.Join(t.TempDir(), "workspace.json")
		abs := filepath.ToSlash(startDir)
		write(t, path, `{"version":1,"projects":[{`+tt.saved+`"tabs":[{`+tt.saved+`"folders":["`+abs+`"]}]}]}`)
		w, _ := saving(path)
		if len(w.projects) != 1 {
			t.Fatalf("%q: %d projects", tt.saved, len(w.projects))
		}
		project, tab := tt.want, tt.want
		if tt.want == "" {
			project, tab = "start", "sh"
		}
		if p := w.projects[0]; w.name(p) != project || w.tabName(p.tabs[0]) != tab {
			t.Errorf("%q: names %q and %q", tt.saved, w.name(p), w.tabName(p.tabs[0]))
		}
	}
}
