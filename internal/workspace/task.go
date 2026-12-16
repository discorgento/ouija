// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/termsafe"
)

const (
	// maxDraft bounds what is kept of a message to an agent.
	maxDraft = 200
	// unread stands for a message that was pasted and cannot be read.
	unread = "[pasted]"
)

// answers are what is typed to a question the agent asked, besides a letter or
// the number of a choice.
var answers = []string{"yes", "no", "sim", "não"}

// typed follows the message the user is writing to t's agent, which is its task
// once sent. shown is what its screen has of it when it is sent, if it tells.
func (t *terminal) typed(k tea.KeyPressMsg, shown string) {
	switch k.Keystroke() {
	case "enter":
		t.asked = true
		// A new message of the user's starts a stopped flow again; an
		// approval along the way does not.
		if t.state != stateWaiting {
			t.wrote = true
		}
		// What answers a question of the agent is not a task.
		if line := t.sent(shown); t.state != stateWaiting && isTask(line) {
			t.task = line
		}
		t.draft, t.unseen = nil, false
	case "backspace":
		t.draft = t.draft[:max(len(t.draft)-1, 0)]
	case "esc", "ctrl+c", "ctrl+u":
		t.draft, t.unseen = nil, false
	case "ctrl+v": // agents paste on it by themselves
		t.unseen = true
	case "shift+enter", "alt+enter", "ctrl+j": // a new line of the same message
		t.write(" ")
	default:
		t.write(k.Text)
	}
}

// sent is the message being sent: what the keys and the terminal's pastes gave,
// or what the screen shows where that has more, as when the agent pasted by
// itself, whichever way it did.
func (t *terminal) sent(shown string) string {
	keys, shown := oneLine(string(t.draft)), oneLine(shown)
	switch {
	case shown != "" && (t.unseen || strings.Contains(shown, keys)):
		return shown
	case keys == "" && t.unseen:
		return unread
	}
	return keys
}

// oneLine is s cleaned, on one line, as far as there is room.
func oneLine(s string) string {
	r := []rune(strings.Join(strings.Fields(termsafe.Clean(s)), " "))
	return string(r[:min(len(r), maxDraft)])
}

// isTask reports whether a line sent to an agent is something asked of it.
func isTask(line string) bool {
	_, notANumber := strconv.Atoi(line) // an error unless it is one
	first, _, _ := strings.Cut(line, " ")
	// A command has one slash; a pasted path, which is asked about, has more.
	command := strings.HasPrefix(first, "/") && strings.Count(first, "/") == 1
	return len([]rune(line)) > 1 && notANumber != nil && !command &&
		!slices.Contains(answers, strings.ToLower(line))
}

// write adds to the line being typed, as far as there is room.
func (t *terminal) write(s string) {
	r := []rune(s)
	t.draft = append(t.draft, r[:min(len(r), max(maxDraft-len(t.draft), 0))]...)
}
