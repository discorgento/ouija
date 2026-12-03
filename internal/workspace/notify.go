package workspace

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/termsafe"
)

// soundTimeout bounds a player that hangs; starting PowerShell takes a while.
const soundTimeout = 10 * time.Second

// notify tells the user, wherever they look, that an agent is done, failed or
// waits for them: with the terminal's bell, and with a sound of the system where
// there is a way to play it.
func notify(news state) tea.Cmd {
	return tea.Batch(tea.Raw("\a"), playFirst(soundCommands(runtime.GOOS, news)))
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
// the usual way back. It goes only once.
func (w *workspace) goToNotice(now time.Time) {
	n := w.noticed
	w.noticed = notice{}
	if n.from == nil || now.Sub(n.at) > noticeFor || w.dialog != nil || w.help {
		return
	}
	w.goTo(n.from)
}

// goTo takes the user to the agent t, if it still runs.
func (w *workspace) goTo(t *terminal) {
	list := w.agents()
	if i := slices.IndexFunc(list, func(a agent) bool { return a.project.tabs[a.tab].terms[a.term] == t }); i >= 0 {
		w.show(list[i])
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

// parts is what to tell of news from the agent t: the project it is in, which
// agent, and in which tab when there are others of its name, with what it wants;
// and the task it was given. All of it comes from outside, so none can hold a
// control that the terminal would act on.
func (w *workspace) parts(t *terminal, news state) (project, headline, task string) {
	var what string
	switch news {
	case stateDone:
		what = "is done"
	case stateFailed:
		what = "failed"
	default: // waiting, the one that needs the user
		what = "needs you"
	}
	task = strings.TrimLeft(termsafe.Clean(strings.Join(strings.Fields(t.task), " ")), "❯›> ")
	list := w.agents()
	i := slices.IndexFunc(list, func(a agent) bool { return a.project.tabs[a.tab].terms[a.term] == t })
	if i < 0 {
		return "", termsafe.Clean(t.command) + " " + what, task
	}
	a := list[i]
	return termsafe.Clean(w.uniqueName(a.project)),
		termsafe.Clean(strings.TrimSpace(a.name+" "+whereIs(a, list))) + " " + what, task
}

// soundCommands are the ways to play the sound of some news on a system: one for
// what is done, another for what needs the user.
func soundCommands(system string, news state) [][]string {
	pick := func(done, needed string) string {
		if news == stateDone {
			return done
		}
		return needed
	}
	switch system {
	case "darwin":
		return [][]string{{"afplay", "/System/Library/Sounds/" + pick("Glass.aiff", "Ping.aiff")}}
	case "windows":
		file := `"$env:SystemRoot\Media\` + pick("chimes.wav", "notify.wav") + `"`
		return [][]string{{"powershell", "-NoProfile", "-NonInteractive", "-Command",
			"(New-Object Media.SoundPlayer " + file + ").PlaySync()"}}
	}
	file := "/usr/share/sounds/freedesktop/stereo/" + pick("complete.oga", "message-new-instant.oga")
	return [][]string{{"pw-play", file}, {"paplay", file}}
}

// playFirst runs the first of the commands that works.
func playFirst(commands [][]string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), soundTimeout)
		defer cancel()
		for _, c := range commands {
			if exec.CommandContext(ctx, c[0], c[1:]...).Run() == nil {
				break
			}
		}
		return nil
	}
}
