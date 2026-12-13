// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// ctrl+f finds, enter goes to the next and around, esc gives the keys back.
func TestFindsInTheFile(t *testing.T) {
	c, _ := editingFile(t, strings.Repeat("nothing\n", 100)+"Needle one\n"+strings.Repeat("nothing\n", 100)+"a needle two\n")
	for _, mode := range []string{"editing", "reading"} {
		if mode == "reading" {
			c.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		}
		keys(c, ctrl('f'))
		for _, r := range "needle" {
			keys(c, letter(r))
		}
		screen := strings.Join(c.Draw(), "\n")
		if len(c.find.found) != 2 || c.find.at != 0 || !strings.Contains(screen, "1/2") {
			t.Fatalf("%s: found %v at %d", mode, c.find.found, c.find.at)
		}
		keys(c, tea.KeyPressMsg{Code: tea.KeyEnter})
		if c.find.at != 1 || !strings.Contains(strings.Join(c.Draw(), "\n"), "two") {
			t.Fatalf("%s: the second is not in sight", mode)
		}
		keys(c, tea.KeyPressMsg{Code: tea.KeyEnter})
		if c.find.at != 0 {
			t.Fatalf("%s: did not go around", mode)
		}
		keys(c, tea.KeyPressMsg{Code: tea.KeyEscape})
		if c.find.open || c.plugin.drafts[c.path] != nil {
			t.Fatalf("%s: open %v, or the file was typed on", mode, c.find.open)
		}
	}
}
