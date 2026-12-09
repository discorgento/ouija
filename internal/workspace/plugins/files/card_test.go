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

func (r room) Area() ui.Rect                   { return ui.Rect{W: 140, H: 30} }
func (r room) Height() int                     { return 30 }
func (r room) Look() ui.Look                   { return ui.Look{} }
func (r room) Dir() string                     { return r.dir }
func (r room) Home() string                    { return r.dir }
func (r room) Short(path string) string        { return path }
func (r room) Terminal(int) (string, []string) { return r.dir, nil }
func (r room) CanSend() bool                   { return false }
func (r room) Send(string, bool, int) string   { return "no" }
func (r room) Edit(string, int, string) tea.Cmd {
	return nil
}
func (r room) OpenOutside(string) string { return "" }
func (r room) Start([]string, string, int, int) plugins.Program {
	return nil
}
func (r room) Keep(plugins.Program, string, string) {}
func (r room) Close()                               {}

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
