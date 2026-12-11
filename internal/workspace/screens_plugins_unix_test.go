// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build !windows

// The made-up docker of these scenes is a shell script.

package workspace

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// TestPluginScreens writes the stills of the plugins, each open over the same
// work, and of Limbo.
func TestPluginScreens(t *testing.T) {
	dir := scenesDir(t)
	for _, scene := range []struct {
		name, want string
		play       func(s *stage)
	}{
		{"workspace-plugins", "Review and commit", func(s *stage) { s.key("w") }},
		{"workspace-files", "FREE_SHIPPING", func(s *stage) {
			s.key("e")
			s.write("total.ts")
		}},
		{"workspace-changes", "Commit 1 file", func(s *stage) { s.key("g", "j", " ") }},
		{"workspace-docker", "card declined", func(s *stage) { s.key("D") }},
		{"workspace-liber", "coupon", func(s *stage) {
			s.key("B")
			s.write("- ask codex about the 50\n- coupon code next\n- token expires on friday")
		}},
		{"workspace-limbo", "website", func(s *stage) {
			press(s.w, keyDown)
			s.key("o", "O")
		}},
	} {
		t.Run(scene.name, func(t *testing.T) {
			s := atWork(t)
			press(s.w, keyCtrlQ)
			scene.play(s)
			content := s.shot()
			if !strings.Contains(ansi.Strip(content), scene.want) {
				t.Errorf("no %q in\n%s", scene.want, ansi.Strip(content))
			}
			writeScene(t, filepath.Join(dir, scene.name+".ans"), content)
		})
	}
}
