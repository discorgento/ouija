// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
)

var (
	keyVolumeDown = tea.KeyPressMsg{Code: '[', Text: "["}
	keyVolumeUp   = tea.KeyPressMsg{Code: ']', Text: "]"}
)

func TestVolumeKeysStopAtTheEnds(t *testing.T) {
	w, _ := agentsWithNews(t, "a")
	if w.volume != volumeDefault {
		t.Fatalf("starts at %d, want %d", w.volume, volumeDefault)
	}
	for range volumeMax + 2 {
		press(w, keyVolumeUp)
	}
	if w.volume != volumeMax {
		t.Errorf("up: %d, want %d", w.volume, volumeMax)
	}
	for range volumeMax + 2 {
		press(w, keyVolumeDown)
	}
	if w.volume != 0 {
		t.Errorf("down: %d, want 0", w.volume)
	}
}

func TestVolumeGainRisesAndStaysUnderTheCeiling(t *testing.T) {
	if toneGain(0) != 0 {
		t.Error("level 0 is not silent")
	}
	last := 0.0
	for level := 1; level <= volumeMax; level++ {
		g := toneGain(level)
		if g <= last {
			t.Errorf("level %d (%v) is not louder than %v", level, g, last)
		}
		last = g
	}
	if last != toneVolume {
		t.Errorf("loudest level is %v, want %v", last, toneVolume)
	}
	peak := func(b []byte) (m int) {
		for i := 0; i+1 < len(b); i += 2 {
			v := int(int16(uint16(b[i]) | uint16(b[i+1])<<8))
			m = max(m, v, -v)
		}
		return m
	}
	soft, loud := peak(pcm(tonesOf(stateDone), toneGain(1))), peak(pcm(tonesOf(stateDone), toneGain(volumeMax)))
	if soft >= loud {
		t.Errorf("level 1 peaks at %d, level %d at %d", soft, volumeMax, loud)
	}
}

func TestNotifyAlwaysRingsAndPlaysOnlyWithVolume(t *testing.T) {
	sounds := func(level int) int {
		cmd := notify(stateDone, level)
		if cmd == nil {
			t.Fatalf("level %d: nothing at all, not even the bell", level)
		}
		if batch, ok := cmd().(tea.BatchMsg); ok {
			return len(batch)
		}
		return 1
	}
	if silent, loud := sounds(0), sounds(2); silent != 1 || loud != 2 {
		t.Errorf("commands at level 0 and 2: %d and %d, want 1 (the bell) and 2 (bell and tones)", silent, loud)
	}
}

func TestVolumeChangeBringsBackFromMute(t *testing.T) {
	w, _ := agentsWithNews(t, "a")
	w.muted = true
	if cmd := w.stepVolume(1); cmd == nil || w.muted {
		t.Fatal("turning the volume up did not unmute and preview")
	}
	w.muted = true
	if cmd := w.setVolume(0); cmd != nil || !w.muted {
		t.Error("volume 0 must not preview or unmute")
	}
}

func TestVolumeByButtonsAndStepsAndItIsSaved(t *testing.T) {
	w, _ := agentsWithNews(t, "a")
	w.View()
	row, ok := w.soundRow(w.layout().side.W)
	if !ok {
		t.Fatal("no sound row in a 30 column sidebar with agents")
	}
	click(w, row.steps[0].X, row.y)
	if w.volume != 1 {
		t.Errorf("first step sets %d, want 1", w.volume)
	}
	click(w, row.up.X, row.y)   // the space before the glyph counts too
	click(w, row.down.X, row.y) // the column before the glyph counts too
	click(w, row.down.X+1, row.y)
	if w.volume != 0 {
		t.Errorf("after + - -: %d, want 0", w.volume)
	}
	for _, r := range []Rect{row.down, row.up, row.steps[2]} {
		if !w.onIcon(r.X, r.Y) {
			t.Errorf("no hand over %v", r)
		}
	}
	if s := w.snapshot(); s.Volume == nil || *s.Volume != 0 {
		t.Errorf("not saved: %v", s.Volume)
	}
}

func TestSoundSettingsComeBackAndOldFilesKeepTheDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workspace.json")
	w, _ := saving(path)
	w.volume = 0
	w.save()
	again, _ := saving(path)
	if again.volume != 0 {
		t.Errorf("came back as %d", again.volume)
	}
	fresh, _ := saving(filepath.Join(t.TempDir(), "none.json"))
	if fresh.volume != volumeDefault {
		t.Errorf("default is %d", fresh.volume)
	}
}

func TestVolumeIsLeftOutWhereTheTitleNeedsTheRoom(t *testing.T) {
	w, agents := agentsWithNews(t, "a")
	w.View()
	width := w.layout().side.W
	if _, ok := w.soundRow(width); !ok {
		t.Fatal("no volume next to a bare AGENTS title")
	}
	if _, ok := w.soundRow(20); ok {
		t.Error("drawn in a sidebar that is too narrow")
	}
	if w.soundHit(20, 10, 5) {
		t.Error("a hit in a row that is not drawn")
	}
	agents[0].state = stateWaiting
	w.View()
	if _, ok := w.soundRow(width); ok {
		t.Error("the volume takes the room of \"1 waiting\"")
	}
	press(w, keyVolumeUp)
	if w.volume != volumeDefault+1 {
		t.Error("the keys stop working with the volume out of sight")
	}
}

func TestRestoreClampsAndOldFilesKeepTheDefaults(t *testing.T) {
	for name, tc := range map[string]struct {
		json   string
		volume int
	}{
		"old file":     {`{"version":1,"projects":[]}`, volumeDefault},
		"silent":       {`{"version":1,"projects":[],"volume":0}`, 0},
		"too loud":     {`{"version":1,"projects":[],"volume":99}`, volumeMax},
		"below silent": {`{"version":1,"projects":[],"volume":-4}`, 0},
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "workspace.json")
			if err := os.WriteFile(path, []byte(tc.json), 0o600); err != nil {
				t.Fatal(err)
			}
			w, _ := saving(path)
			if w.volume != tc.volume {
				t.Errorf("volume %d; want %d", w.volume, tc.volume)
			}
		})
	}
}

func TestVolumePlaysAgainAtTheEndsAndWhenMutedAtTheSameLevel(t *testing.T) {
	w, _ := agentsWithNews(t, "a")
	w.volume = volumeMax
	if w.stepVolume(1) == nil {
		t.Error("no sample at the loudest level")
	}
	w.volume, w.muted = 2, true
	if w.setVolume(2) == nil || w.muted {
		t.Error("the same level while muted must unmute and play")
	}
}

func TestSoundControlsDoNothingUnderADialogOrOnARightClick(t *testing.T) {
	w, _ := agentsWithNews(t, "a")
	w.View()
	row, _ := w.soundRow(w.layout().side.W)
	w.Update(tea.MouseClickMsg{X: row.up.X + 1, Y: row.y, Button: tea.MouseRight})
	if w.volume != volumeDefault {
		t.Fatal("a right click changed the volume")
	}
	w.askDelete(w.projects[0])
	if w.dialog == nil {
		t.Fatal("no dialog opened")
	}
	click(w, row.up.X, row.y)
	if w.volume != volumeDefault {
		t.Error("a click under a dialog changed the volume")
	}
}

// A workspace that never set the volume starts at 3, one below the loudest.
func TestAFreshWorkspaceStartsAtThree(t *testing.T) {
	w, _ := testWorkspace()
	if w.volume != 3 {
		t.Errorf("starts at %d, want 3", w.volume)
	}
}
