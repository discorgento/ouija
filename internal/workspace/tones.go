// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"bytes"
	"encoding/binary"
	"math"
	"sync"
	"time"

	"github.com/ebitengine/oto/v3"
)

// The news is told with tones that ouija makes itself, through the audio of the
// system: the same on every system, with no file to ship and no cgo.
//
// They are soft on purpose: they come while the user is on something else, and
// must not startle. A triangle wave is round where a square one buzzes, each tone
// fades in and dies away, and the pitches stay low.
const (
	toneRate = 44100
	// toneVolume is the gain of the loudest level: the tones were this loud before
	// they had a volume, and the user turns them down from here (see toneGain).
	toneVolume = 0.5
	toneFade   = 8 * toneRate / 1000 // samples to fade in and out, so it does not click
	toneDecay  = 1.5                 // how much a tone dies away along its length
)

// beep is one tone of a sound: its pitch in hertz, which is zero for a rest, and
// how long it lasts.
type beep struct {
	hz float64
	ms int
}

// tonesOf is the sound of some news: three notes rising for what is done, two
// falling for what failed, and a double knock on one note for what needs the
// user, which has no tune so that it is not taken for the others.
func tonesOf(news state) []beep {
	switch news {
	case stateDone:
		return []beep{{392, 80}, {494, 80}, {659, 200}}
	case stateFailed:
		return []beep{{392, 120}, {294, 300}}
	}
	return []beep{{523, 70}, {0, 70}, {523, 70}}
}

// triangle is a triangle wave at a phase of cycles.
func triangle(phase float64) float64 {
	p := phase - math.Floor(phase)
	if p < 0.5 {
		return 4*p - 1
	}
	return 3 - 4*p
}

// toneGain is the gain of a volume level, from 0 (silent) to volumeMax. The ear
// hears amplitude on a curve, so the steps follow one too: a straight line would
// leave the lowest levels no softer than the middle ones.
func toneGain(level int) float64 {
	if level <= 0 {
		return 0
	}
	return toneVolume * math.Pow(float64(min(level, volumeMax))/volumeMax, 1.5)
}

// pcm renders the tones as 16 bit stereo samples, at the given gain.
func pcm(tones []beep, gain float64) []byte {
	var buf bytes.Buffer
	phase := 0.0
	for _, b := range tones {
		n := toneRate * b.ms / 1000
		fade := min(toneFade, n/2)
		for i := range n {
			v := 0.0
			if b.hz > 0 {
				phase += b.hz / toneRate
				v = triangle(phase) * gain * math.Exp(-toneDecay*float64(i)/float64(n))
				if i < fade {
					v *= float64(i) / float64(fade)
				} else if n-i < fade {
					v *= float64(n-i) / float64(fade)
				}
			}
			s := int16(v * math.MaxInt16)
			_ = binary.Write(&buf, binary.LittleEndian, [2]int16{s, s})
		}
	}
	return buf.Bytes()
}

var (
	audioOnce sync.Once
	audio     *oto.Context
)

// audioContext is the audio of the system, opened once for the life of the process, or
// nil when there is none.
func audioContext() *oto.Context {
	audioOnce.Do(func() {
		c, ready, err := oto.NewContext(&oto.NewContextOptions{
			SampleRate: toneRate, ChannelCount: 2, Format: oto.FormatSignedInt16LE,
		})
		if err != nil {
			return
		}
		select {
		case <-ready:
			audio = c
		case <-time.After(2 * time.Second):
		}
	})
	return audio
}

// playTones tells the news with tones at a volume level. It does nothing where
// there is no audio, or at level 0.
func playTones(news state, level int) {
	c := audioContext()
	if c == nil || level <= 0 {
		return
	}
	p := c.NewPlayer(bytes.NewReader(pcm(tonesOf(news), toneGain(level))))
	p.Play()
	deadline := time.Now().Add(soundTimeout)
	for p.IsPlaying() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
}
