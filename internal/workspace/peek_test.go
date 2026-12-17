// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/plugins/files"
)

// printed is a terminal whose screen can be read.
type printed struct{ *terminalFake }

func (p printed) Screen() []string { return strings.Split(p.screen, "\n") }

var (
	keyPeek  = tea.KeyPressMsg{Code: 'e', Mod: tea.ModAlt | tea.ModShift}
	keyEntry = tea.KeyPressMsg{Code: tea.KeyEnter}
	keyInto  = tea.KeyPressMsg{Code: tea.KeyRight}
	keyView  = tea.KeyPressMsg{Code: tea.KeyTab}
)

// peekProject is a workspace of width columns, typing into a project whose
// terminal shows screen.
func peekProject(t *testing.T, width int, screen string) (*workspace, *terminalFake) {
	t.Helper()
	dir := t.TempDir()
	lines := strings.Repeat("// filler\n", 100)
	for name, content := range map[string]string{
		"src/deep/main.go": "package main\n" + lines + "// the hundred and second\n" + lines,
		"readme.txt":       "hello from the readme\n",
		"blob.bin":         "a\x00b",
		"evil.txt":         "safe\x1b]52;c;aGk=\x07text\n",
		".git/HEAD":        "ref: refs/heads/main\n",
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	w, opened := testWorkspace()
	w.dir = dir
	w.Update(tea.WindowSizeMsg{Width: width, Height: 31})
	press(w, keyN)
	w.typing = true
	term := (*opened)[0]
	term.screen = screen
	w.focused().pane = printed{term}
	return w, term
}

// peeking opens the card and brings it the files of the project.
func peeking(w *workspace) {
	press(w, keyPeek)
	runCmd(w, w.openPlugin(w.openedBy)) // again, to have what it asks for
}

// fileCard is the one of files, open.
func fileCard(w *workspace) *files.Card { return w.openCard.(*files.Card) }

func typeText(w *workspace, s string) {
	for _, r := range s {
		press(w, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

// The files the terminal named come first, and the first of them shows at the
// line named, with nothing typed. The terminal keeps its size and gets no key.
func TestPeekOpensOnWhatTheTerminalNamed(t *testing.T) {
	w, term := peekProject(t, 150, "● Update(src/deep/main.go:102)\n  done, see readme.txt.")
	sizes, sent := len(term.sizes), len(term.keys)
	peeking(w)
	shows(t, w, "IN THE TERMINAL", "hello from the readme", "PROJECT")
	press(w, tea.KeyPressMsg{Code: tea.KeyDown})
	shows(t, w, "main.go:102", "src/deep/main.go", "// the hundred and second")
	press(w, tea.KeyPressMsg{Code: tea.KeyPgDown}, keyEsc)
	if w.openCard != nil || !w.typing || len(term.sizes) != sizes || len(term.keys) != sent {
		t.Fatalf("open %v, sizes %d → %d, keys %d → %d", w.openCard != nil, sizes, len(term.sizes), sent, len(term.keys))
	}
}

func TestPeekFindsAndBrowses(t *testing.T) {
	for _, width := range []int{150, 80} {
		w, _ := peekProject(t, width, "a shell")
		peeking(w)
		typeText(w, "mngo")
		shows(t, w, "main.go")
		press(w, keyView)
		shows(t, w, "package main")
		press(w, keyEsc, keyEsc)

		peeking(w)
		typeText(w, "src/")
		shows(t, w, "deep/")
		press(w, keyInto)
		shows(t, w, "main.go")
		press(w, tea.KeyPressMsg{Code: tea.KeyBackspace})
		if got := fileCard(w).Query(); got != "src/" {
			t.Fatalf("width %d: back from a folder to %q", width, got)
		}
		press(w, keyEsc)
	}
}

func TestPeekPrintsNoControlOfAFile(t *testing.T) {
	w, _ := peekProject(t, 150, "a shell")
	peeking(w)
	typeText(w, "evil")
	shows(t, w, "safe]52;c;aGk=text") // the payload shows, as plain text
	if strings.Contains(w.View().Content, "\x1b]52") {
		t.Fatalf("%q", w.View().Content)
	}
	press(w, keyEsc)
	peeking(w)
	typeText(w, "blob")
	shows(t, w, "A binary file")
}

func TestPeekClosesOnAClickAway(t *testing.T) {
	w, _ := peekProject(t, 150, "a shell")
	clickOn(t, w, w.icons.filesLabel(), 1)
	if w.openCard == nil {
		t.Fatal("the button did not open it")
	}
	click(w, 0, 0)
	if w.openCard != nil {
		t.Fatal("still open")
	}
}

func TestPeekFitsAnyScreen(t *testing.T) {
	w, _ := peekProject(t, 150, "readme.txt")
	peeking(w)
	for width := range 180 {
		for _, height := range []int{0, 3, 9, 10, 14, 50} {
			w.Update(tea.WindowSizeMsg{Width: width, Height: height})
			w.View()
		}
	}
}

// The folder listed says where it is and has the way back, by key or by click,
// to the one it was reached from.
func TestPeekGoesBackFromAFolder(t *testing.T) {
	w, _ := peekProject(t, 150, "a shell")
	peeking(w)
	// Tab goes into a folder of the tree, as a path typed; → opens it in place.
	press(w, tea.KeyPressMsg{Code: tea.KeyTab}) // src, the first
	press(w, keyInto)                           // deep, in the folder listed
	shows(t, w, "src/deep/", "‹ ..", "main.go")
	press(w, tea.KeyPressMsg{Code: tea.KeyLeft})
	if c := fileCard(w); c.Query() != "src/" || filepath.Base(c.Marked()) != "deep" {
		t.Fatalf("left: %q on %q", c.Query(), c.Marked())
	}
	clickOn(t, w, "‹ ..", 0)
	if c := fileCard(w); c.Query() != "" || filepath.Base(c.Marked()) != "src" {
		t.Fatalf("click: %q on %q", c.Query(), c.Marked())
	}
}

// The apps offered are the ones the system describes, its default first, and
// the choice is remembered: one with a window runs on its own, one of the
// terminal in a tab. Both open the file at its line.
func TestPeekOpensWithTheAppChosen(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	t.Setenv("XDG_DATA_DIRS", t.TempDir())
	for name, entry := range map[string]string{
		"code.desktop":   "Name=Code\nExec=code %F\nCategories=TextEditor;IDE;\n[Desktop Action new]\nExec=code --new\n",
		"note.desktop":   "Name=Notes\nExec=\"my notes\" --open %U\nMimeType=text/plain;\n",
		"vim.desktop":    "Name=Vim\nExec=vim %F\nTerminal=true\nCategories=TextEditor;\n",
		"hidden.desktop": "Name=Hidden\nExec=code %F\nNoDisplay=true\nCategories=TextEditor;\n",
		"gone.desktop":   "Name=Gone\nExec=gone %F\nCategories=TextEditor;\n",
		"paint.desktop":  "Name=Paint\nExec=paint %F\nMimeType=image/png;\n",
	} {
		path := filepath.Join(data, "applications", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("[Desktop Entry]\n"+entry), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	w, _ := peekProject(t, 150, "src/deep/main.go:102")
	w.goos = "linux"
	w.defaultApp = func(string) string { return "note.desktop" }
	w.lookPath = func(name string) (string, error) {
		if name == "gone" {
			return "", os.ErrNotExist
		}
		return name, nil
	}
	var launched [][]string
	w.launch = func(argv []string) error {
		launched = append(launched, argv)
		return nil
	}
	main := filepath.Join(w.dir, "src/deep/main.go")
	peeking(w)
	clickOn(t, w, "↗ open", 1)
	shows(t, w, "Open files with", "Notes (default)", "Code", "Vim")
	for _, not := range []string{"Hidden", "Gone", "Paint"} {
		if strings.Contains(text(w), not) {
			t.Errorf("%s is offered", not)
		}
	}
	press(w, keyEntry)
	if len(launched) != 1 || !slices.Equal(launched[0], []string{"my notes", "--open", main}) {
		t.Fatalf("%q", launched)
	}
	// It asks every time, the last one first: Enter takes it again.
	clickOn(t, w, "↗ open", 1)
	typeText(w, "code")
	press(w, keyEntry)
	clickOn(t, w, "↗ open", 1)
	press(w, keyEntry)
	want := []string{"code", "-g", main + ":102"}
	if len(launched) != 3 || !slices.Equal(launched[2], want) || w.dialog != nil || w.snapshot().Editor != "code.desktop" {
		t.Fatalf("%q, saved %q", launched, w.snapshot().Editor)
	}
	tabs := len(w.selected().tabs)
	clickOn(t, w, "↗ open", 1)
	typeText(w, "vim")
	press(w, keyEntry)
	// One of the terminal runs inside the card, and can go to a tab from there.
	if w.openCard == nil || len(w.selected().tabs) != tabs {
		t.Fatalf("open %v, tabs %d", w.openCard != nil, len(w.selected().tabs))
	}
	shows(t, w, "Files", "main.go", "to tab")
	press(w, keyCtrlQ)
	shows(t, w, "main.go:102", ">_")
	press(w, tea.KeyPressMsg{Code: 'o', Mod: tea.ModCtrl}) // back to it, with nothing asked
	if w.dialog != nil {
		t.Fatal("asked again")
	}
	clickOn(t, w, "to tab", 0)
	if w.openCard != nil || len(w.selected().tabs) != tabs+1 || !w.typing {
		t.Fatalf("open %v, tabs %d", w.openCard != nil, len(w.selected().tabs))
	}
}

// The system's app is never given a file it would run.
func TestPeekSystemAppRunsNothing(t *testing.T) {
	w, _ := peekProject(t, 150, "a shell")
	var opened []string
	w.openOutside = func(path string) error {
		opened = append(opened, path)
		return nil
	}
	w.editor, w.goos = "system", "darwin" // where the system's app is offered
	script := filepath.Join(w.dir, "run.desktop")
	if err := os.WriteFile(script, []byte("[Desktop Entry]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	peeking(w)
	typeText(w, "desktop")
	press(w, tea.KeyPressMsg{Code: 'o', Mod: tea.ModCtrl}, keyEntry)
	shows(t, w, "It could run")
	clickOn(t, w, "folder ", 1)
	if !slices.Equal(opened, []string{w.dir}) {
		t.Fatalf("opened %q", opened)
	}
}

// Enter types where the file or folder marked is into the terminal, with the
// line clicked, and sends nothing from there.
func TestPeekTellsTheAgent(t *testing.T) {
	w, term := peekProject(t, 150, "a shell")
	peeking(w)
	typeText(w, "readme")
	press(w, keyEntry)
	if w.openCard == nil || len(term.pastes) != 0 {
		t.Fatalf("with no agent: open %v, pasted %q", w.openCard != nil, term.pastes)
	}
	shows(t, w, "No agent in this tab")
	press(w, keyEsc)
	term.command = "claude"
	w.View()
	sent := func(want string) {
		t.Helper()
		if w.openCard != nil || !w.typing || len(term.pastes) == 0 || term.pastes[len(term.pastes)-1] != want {
			t.Fatalf("open %v, pasted %q, not %q", w.openCard != nil, term.pastes, want)
		}
	}
	readme := func() {
		peeking(w)
		typeText(w, "readme")
	}
	readme()
	shows(t, w, "send file")
	press(w, keyEntry)
	sent("readme.txt ")

	readme()
	clickOn(t, w, "hello from", -4)      // its number
	shows(t, w, "send line 1", "choose") // the list stays
	clickOn(t, w, "send line 1", 0)
	sent("readme.txt:1 ")

	readme()
	clickOn(t, w, "hello from", -4)
	clickOn(t, w, "hello from", -4) // again takes the mark off
	press(w, keyEntry)
	sent("readme.txt ")

	peeking(w)
	shows(t, w, "send folder")
	press(w, keyEntry)
	sent("src" + string(filepath.Separator) + " ")
}

// A folder is typed with the separator of the system.
func TestPeekTakesTheSystemsSeparator(t *testing.T) {
	w, _ := peekProject(t, 150, "a shell")
	w.home = filepath.Dir(w.dir)
	peeking(w)
	typeText(w, "src"+string(filepath.Separator))
	shows(t, w, "deep/")
}
