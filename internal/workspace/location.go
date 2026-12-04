// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"bytes"
	"encoding/binary"
	"path/filepath"
	"slices"
	"strings"
)

// Each system tells in its own way what a terminal runs; see Pane.Location in
// location_<system>.go. These are the parts of it that need no system call.

// commandName is what to call a process by its name and arguments. Where the
// name is not an agent's, the one it was started with may be: an agent's file
// can be named after its version.
func commandName(name string, args []string) string {
	command := programName(name, strings.Join(args, "\x00")+"\x00")
	if slices.Contains(agentNames, command) || len(args) == 0 {
		return command
	}
	started := strings.TrimPrefix(filepath.Base(args[0]), "-")
	if slices.Contains(agentNames, started) {
		return started
	}
	return command
}

// procArgs reads the arguments of a process as macOS gives them: their count,
// the path of the program, some zero bytes, and each ended by one.
func procArgs(raw []byte) (args []string) {
	if len(raw) < 4 {
		return nil
	}
	count := binary.LittleEndian.Uint32(raw)
	_, rest, _ := bytes.Cut(raw[4:], []byte{0})
	rest = bytes.TrimLeft(rest, "\x00")
	for uint32(len(args)) < count && len(rest) > 0 {
		var arg []byte
		arg, rest, _ = bytes.Cut(rest, []byte{0})
		args = append(args, string(arg))
	}
	return args
}

// process is one of the system's, where finding what a terminal runs takes
// looking through them all.
type process struct {
	pid, parent uint32
	name        string
}

// underShell finds what runs under a shell: the nearest process below it that is
// an agent, or else the first one the shell started. It is 0 and "" for a shell
// that runs nothing.
func underShell(all []process, shell uint32, args func(process) []string) (pid uint32, command string) {
	seen := map[uint32]bool{shell: true} // a reused number may close a circle
	for next := []uint32{shell}; len(next) > 0; next = next[1:] {
		for _, p := range all {
			if p.parent != next[0] || seen[p.pid] {
				continue
			}
			seen[p.pid] = true
			next = append(next, p.pid)
			name := commandName(p.name, args(p))
			if slices.Contains(agentNames, name) {
				return p.pid, name
			}
			if command == "" {
				pid, command = p.pid, name
			}
		}
	}
	return pid, command
}
