// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// room is a host with a folder and room for the card, and nothing else.
type room struct{ dir string }

func (r room) Area() ui.Rect                      { return ui.Rect{W: 140, H: 30} }
func (r room) Height() int                        { return 30 }
func (r room) Look() ui.Look                      { return ui.Look{} }
func (r room) Dir() string                        { return r.dir }
func (r room) Home() string                       { return r.dir }
func (r room) Short(path string) string           { return path }
func (r room) Terminal(int) (string, []string)    { return r.dir, nil }
func (r room) CanSend() bool                      { return false }
func (r room) Send(string, bool, int, int) string { return "no" }
func (r room) SendText(string) string             { return "no" }
func (r room) TextTarget() string                 { return "" }
func (r room) Edit(string, int, string) tea.Cmd {
	return nil
}
func (r room) OpenOutside(string) string { return "" }
func (r room) Start([]string, string, int, int) plugins.Program {
	return nil
}
func (r room) Keep(plugins.Program, string, string) {}
func (r room) Close()                               {}
func (r room) Tab() plugins.Tab                     { return nil }

var _ plugins.Host = room{}

func open(t *testing.T) (*Card, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "src", "deep"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	card, _ := New().Open(room{dir})
	return card.(*Card), dir
}

// A file shows at once, plain, and takes its colors when they are ready.
func TestColorsAfterShowing(t *testing.T) {
	c, dir := open(t)
	c.show(filepath.Join(dir, "main.go"), 0)
	if strings.Contains(c.lines[0], "\x1b[") {
		t.Fatalf("colored before showing: %q", c.lines[0])
	}
	ask := c.Settle()
	if ask == nil {
		t.Fatal("no colors asked for")
	}
	c.Update(ask().(plugins.Msg).Body)
	if !strings.Contains(c.lines[0], "\x1b[") {
		t.Fatalf("no color: %q", c.lines[0])
	}
}

// A folder above the project can be walked into.
func TestListsAFolderOutsideTheProject(t *testing.T) {
	c, dir := open(t)
	c.root = filepath.Join(dir, "other") // src is now outside the project
	c.listFolder(filepath.Join(dir, "src"))
	if !strings.Contains(strings.Join(c.Draw(), "\n"), "deep") {
		t.Fatalf("%q", c.Draw())
	}
}

// The line between the list and the file is taken by the mouse and moved.
func TestListMovesWithItsDivider(t *testing.T) {
	c, _ := open(t)
	c.Draw()
	a := c.areas()
	if a.list.W == 0 || a.title.W == 0 {
		t.Fatalf("no list and file side by side: %+v", a)
	}
	x := a.list.X + a.list.W
	if !c.Hand(x, a.list.Y) {
		t.Fatal("the divider shows no hand")
	}
	c.Update(tea.MouseClickMsg{X: x, Y: a.list.Y, Button: tea.MouseLeft})
	c.Update(tea.MouseMotionMsg{X: x + 9, Y: a.list.Y, Button: tea.MouseLeft})
	c.Update(tea.MouseReleaseMsg{X: x + 9, Y: a.list.Y, Button: tea.MouseLeft})
	if got := c.areas().list.W; got != a.list.W+9 {
		t.Fatalf("list is %d wide after the drag, want %d", got, a.list.W+9)
	}
	c.Update(tea.MouseMotionMsg{X: x, Y: a.list.Y, Button: tea.MouseLeft})
	if got := c.areas().list.W; got != a.list.W+9 {
		t.Fatalf("list moved after release: %d", got)
	}
	// A card opened again is as wide as the user left it.
	again, _ := c.plugin.Open(c.host)
	if got := again.(*Card).areas().list.W; got != a.list.W+9 {
		t.Fatalf("a new card has the list %d wide, want %d", got, a.list.W+9)
	}
}

func (r room) Copy(string) tea.Cmd { return nil }
