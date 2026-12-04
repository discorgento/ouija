// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"encoding/binary"
	"slices"
	"testing"
)

func TestCommandName(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
		want string
	}{
		{"sleep", []string{"sleep", "30"}, "sleep"},
		{"claude", nil, "claude"},
		{"2.1.332", []string{"claude", "--resume"}, "claude"},
		{"2.1.332", []string{"/usr/local/bin/claude"}, "claude"},
		{"node", []string{"node", "/lib/codex/bin/codex.js"}, "codex"},
		{"zsh", []string{"-zsh"}, "zsh"},
	} {
		if got := commandName(c.name, c.args); got != c.want {
			t.Errorf("commandName(%q, %q) = %q, want %q", c.name, c.args, got, c.want)
		}
	}
}

func TestProcArgs(t *testing.T) {
	raw := binary.LittleEndian.AppendUint32(nil, 2)
	raw = append(raw, "/bin/claude\x00\x00\x00claude\x00--resume\x00HOME=/x\x00"...)
	if got := procArgs(raw); !slices.Equal(got, []string{"claude", "--resume"}) {
		t.Errorf("args %q", got)
	}
	for _, short := range [][]byte{nil, {1}, {9, 0, 0, 0}} {
		if got := procArgs(short); got != nil {
			t.Errorf("procArgs(%v) = %q", short, got)
		}
	}
}

func TestUnderShell(t *testing.T) {
	all := []process{
		{pid: 10, parent: 1, name: "pwsh"},
		{pid: 11, parent: 10, name: "cmd"},
		{pid: 12, parent: 11, name: "node"},
		{pid: 20, parent: 1, name: "pwsh"},
		{pid: 21, parent: 20, name: "vim"},
		{pid: 30, parent: 1, name: "pwsh"},
		{pid: 40, parent: 41, name: "a"},
		{pid: 41, parent: 40, name: "b"}, // numbers that close a circle
		{pid: 50, parent: 1, name: "claude"},
	}
	args := func(p process) []string {
		if p.name == "node" {
			return []string{"node", "/npm/codex.js"}
		}
		return nil
	}
	for shell, want := range map[uint32]process{
		10: {pid: 12, name: "codex"}, 20: {pid: 21, name: "vim"}, 30: {}, 40: {pid: 41, name: "b"},
	} {
		if pid, got := underShell(all, shell, args); got != want.name || pid != want.pid {
			t.Errorf("under %d: %d %q, want %d %q", shell, pid, got, want.pid, want.name)
		}
	}
}
