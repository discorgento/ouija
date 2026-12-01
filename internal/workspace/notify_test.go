package workspace

import (
	"slices"
	"strings"
	"testing"
)

func TestEachSystemHasItsSounds(t *testing.T) {
	for system, player := range map[string]string{"linux": "pw-play", "darwin": "afplay", "windows": "powershell"} {
		done, needed := soundCommands(system, stateDone), soundCommands(system, stateWaiting)
		if done[0][0] != player || needed[0][0] != player {
			t.Errorf("%s: %q, %q", system, done, needed)
		}
		if slices.Equal(done[0], needed[0]) {
			t.Errorf("%s: the same sound for both", system)
		}
		if got := strings.Join(soundCommands(system, stateFailed)[0], " "); got != strings.Join(needed[0], " ") {
			t.Errorf("%s: a failure plays %q", system, got)
		}
	}
}
