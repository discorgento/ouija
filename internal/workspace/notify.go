package workspace

import (
	"context"
	"os/exec"
	"runtime"
	"time"

	tea "charm.land/bubbletea/v2"
)

// soundTimeout bounds a player that hangs; starting PowerShell takes a while.
const soundTimeout = 10 * time.Second

// notify tells the user, wherever they look, that an agent is done, failed or
// waits for them: with the terminal's bell, and with a sound of the system where
// there is a way to play it.
func notify(news state) tea.Cmd {
	return tea.Batch(tea.Raw("\a"), playFirst(soundCommands(runtime.GOOS, news)))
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
