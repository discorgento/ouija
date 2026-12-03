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
const (
	toneRate   = 44100
	toneVolume = 0.3 // a square wave carries more than a sine at the same level
)

// beep is one tone of a sound: its pitch in hertz at the start and at the end,
// which slides between them, and how long it lasts. A pitch of zero is a rest.
type beep struct {
	from, to float64
	ms       int
}

// tonesOf is the sound of some news, in the manner of an arcade game: a coin for
// what is done, a game over for what failed and a siren for what needs the user.
func tonesOf(news state) []beep {
	switch news {
	case stateDone:
		return []beep{{988, 988, 70}, {1319, 1319, 300}}
	case stateFailed:
		return []beep{{392, 392, 150}, {330, 330, 150}, {262, 262, 150}, {196, 98, 450}}
	}
	return []beep{{880, 880, 70}, {660, 660, 70}, {880, 880, 70}, {660, 660, 70}, {880, 880, 70}, {660, 660, 70}}
}

// pcm renders the tones as 16 bit stereo samples of a square wave, each tone with
// a short fade at both ends so that it does not click.
func pcm(tones []beep) []byte {
	var buf bytes.Buffer
	phase := 0.0
	for _, b := range tones {
		n := toneRate * b.ms / 1000
		fade := min(toneRate/300, n/2)
		for i := range n {
			v := 0.0
			if b.from > 0 {
				phase += (b.from + (b.to-b.from)*float64(i)/float64(n)) / toneRate
				v = toneVolume
				if phase-math.Floor(phase) >= 0.5 {
					v = -v
				}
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

// playTones tells the news with tones. It does nothing where there is no audio.
func playTones(news state) {
	c := audioContext()
	if c == nil {
		return
	}
	p := c.NewPlayer(bytes.NewReader(pcm(tonesOf(news))))
	p.Play()
	deadline := time.Now().Add(soundTimeout)
	for p.IsPlaying() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	_ = p.Close()
}
