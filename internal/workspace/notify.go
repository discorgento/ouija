// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/termsafe"
)

// soundTimeout bounds a sound that hangs.
const soundTimeout = 10 * time.Second

// notify tells the user, wherever they look, that an agent is done, failed or
// waits for them: with the terminal's bell, and with tones of its own, one kind
// for each news, played through the audio of the system.
func notify(news state) tea.Cmd {
	return tea.Batch(tea.Raw("\a"), playSound(news))
}

// Everything the user is told about the agents comes through here: announce
// decides how, and the pieces are in this file (the bell and the tones), in
// tones.go (the sound) and in inbox.go (the balloon and the inbox). Muting turns
// off the bell and the sound, and leaves the balloon and the inbox. A suggestion
// to rest a tab is not news from an agent: suggest tells it, in the balloon and
// the inbox alone.

// announce tells the user the news from the agent from, which is none while news
// is stateRunning. It returns the commands that ring the balloon's clock and play
// the sound.
func (w *workspace) announce(news state, from *terminal, at time.Time) tea.Cmd {
	if news == stateRunning {
		return nil
	}
	var cmds []tea.Cmd
	if from != nil {
		cmds = append(cmds, w.addNote(from, news, at))
		if w.blurred {
			w.noticed = notice{from, at}
		}
	}
	if !w.muted {
		cmds = append(cmds, notify(news))
	}
	return tea.Batch(cmds...)
}

// toggleMute silences the bell and the sound of the news, or brings them back.
func (w *workspace) toggleMute() {
	w.muted = !w.muted
	w.note = "Sound on."
	if w.muted {
		w.note = "Sound off: no bell or sound for the agents."
	}
}

// noticeFor is how long after a notice, coming back to the window takes the
// user to the agent that sent it.
const noticeFor = time.Minute

// notice is the last news that was told to a window out of sight, and when.
type notice struct {
	from *terminal
	at   time.Time
}

// goToNotice takes the user to the agent of the last notice, when the window
// comes back soon after it: the terminal tells that its window has the focus
// again, not what was clicked, and a click on a notification of the desktop is
// the usual way back. It goes only once, and not while a dialog, the help or
// the menu of a tab is open: the menu would be left with no place in sight.
func (w *workspace) goToNotice(now time.Time) {
	n := w.noticed
	w.noticed = notice{}
	if n.from == nil || now.Sub(n.at) > noticeFor || w.dialog != nil || w.help || w.tabMenu != nil {
		return
	}
	w.goTo(n.from)
}

// goTo takes the user to the agent t, if it still runs.
func (w *workspace) goTo(t *terminal) {
	if a, _, ok := w.agentOf(t); ok {
		w.show(a)
	}
}

// goToTab takes the user into the tab t of p, if it is still there.
func (w *workspace) goToTab(p *project, t *tab) {
	at, i := slices.Index(w.projects, p), slices.Index(p.tabs, t)
	if at >= 0 && i >= 0 {
		w.cursor, p.active, w.typing = at+1, i, true
	}
}

// uniqueName is the name of a project, with its place among those that have the
// same one when there are some: "demo #2".
func (w *workspace) uniqueName(p *project) string {
	name, n, at := w.name(p), 0, 0
	for _, o := range w.projects {
		if w.name(o) == name {
			n++
			if o == p {
				at = n
			}
		}
	}
	if n > 1 {
		return fmt.Sprintf("%s #%d", name, at)
	}
	return name
}

// wants says what news from an agent wants of the user.
func wants(news state) string {
	switch news {
	case stateDone:
		return "is done"
	case stateFailed:
		return "failed"
	}
	return "needs you" // waiting, the one that needs the user
}

// about is who news comes from, named as in the agents list: its tab ("#2"), the
// name the user knows it by, and its project. It is read each time it is shown,
// so that it follows the tab when it moves or is renamed; an agent that is no
// longer listed has only what runs in it. All of it comes from outside, so none
// can hold a control that the terminal would act on.
func (w *workspace) about(t *terminal) (tag, name, project string) {
	a, list, ok := w.agentOf(t)
	if !ok {
		return "", termsafe.Clean(t.command), ""
	}
	return tabTag(a, list), agentName(a), termsafe.Clean(w.uniqueName(a.project))
}

// aboutTab is the tab t of p that a suggestion is about, named as the tab bar
// names it, and its project, read each time as about does.
func (w *workspace) aboutTab(p *project, t *tab) (name, project string) {
	return termsafe.Clean(w.tabName(t)), termsafe.Clean(w.uniqueName(p))
}

// taskLine is the task an agent was given, on one line and without the prompt
// of the agent, with no control that the terminal would act on.
func taskLine(task string) string {
	return strings.TrimLeft(termsafe.Clean(strings.Join(strings.Fields(task), " ")), "❯›> ")
}

// playSound tells the news with its tones, where the system has audio.
func playSound(news state) tea.Cmd {
	return func() tea.Msg {
		playTones(news)
		return nil
	}
}
