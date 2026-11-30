package workspace

import (
	"context"
	"os/exec"
	"time"

	tea "charm.land/bubbletea/v2"
)

const (
	// soundDir holds the desktop's own sounds.
	soundDir = "/usr/share/sounds/freedesktop/stereo/"
	// soundTimeout bounds a player that hangs.
	soundTimeout = 5 * time.Second
)

// notify tells the user, wherever they look, that an agent is done, failed or
// waits for them: with the terminal's bell, and with a sound of the desktop where there is
// a player for it.
func notify(news state) tea.Cmd {
	file := "complete.oga"
	if news != stateDone { // it needs the user
		file = "message-new-instant.oga"
	}
	return tea.Batch(tea.Raw("\a"), playFile(soundDir+file))
}

// playFile plays a sound file with the first player that can.
func playFile(file string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), soundTimeout)
		defer cancel()
		for _, player := range []string{"pw-play", "paplay"} {
			if exec.CommandContext(ctx, player, file).Run() == nil {
				break
			}
		}
		return nil
	}
}
