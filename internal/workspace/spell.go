// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"math/rand/v2"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/art"
	"github.com/discorgento/ouija/internal/theme"
)

// On the welcome the planchette spells, as it spells ouija's name in the intro:
// the name of an agent its button starts, before it starts, and an answer of
// the board when the logo is clicked, which stays a moment before the slogan
// comes back. With motion turned off the agent starts at once, and the logo
// does not answer.

// spellFrames is how many turns of its clock the planchette takes to cross the
// logo (≈0.6s).
const spellFrames = 10

// answerHold is how many turns an answer stays once spelled (≈2s).
const answerHold = 33

// spellStep is a turn of the clock; a variable, so that the tests, which run
// the commands they are given, need not wait for it.
var spellStep = 60 * time.Millisecond

// boardAnswers are the board's.
var boardAnswers = []string{"YES", "NO", "GOODBYE", "MAYBE"}

// spelling is a word the planchette spells, then does.
type spelling struct {
	word  string
	frame int
	hold  int    // turns the word stays once spelled
	then  func() // what to do once it is, if anything
}

type spellMsg struct{ s *spelling }

func (s *spelling) tick() tea.Cmd {
	return tea.Tick(spellStep, func(time.Time) tea.Msg { return spellMsg{s} })
}

// spell has the planchette spell word, then do then. It reports whether it
// will: not with motion turned off, nor with the logo out of sight.
func (w *workspace) spell(word string, hold int, then func()) bool {
	if theme.NoMotion || w.logoAt.W == 0 || w.reveal() >= 0 {
		return false
	}
	w.spelling = &spelling{word: word, hold: hold, then: then}
	return true
}

// answerClick has the board answer a click on the logo.
func (w *workspace) answerClick() {
	w.spell(boardAnswers[rand.IntN(len(boardAnswers))], answerHold, nil)
}

// stepSpell moves the planchette on, does what the word was for once it is
// spelled, and lets the word go after its hold. A spelling the welcome went
// out of sight under is dropped, with what it was for.
func (w *workspace) stepSpell(s *spelling) tea.Cmd {
	if w.spelling != s {
		return nil
	}
	if w.selected() != nil {
		w.spelling = nil
		return nil
	}
	s.frame++
	if s.frame == spellFrames && s.then != nil {
		w.spelling = nil
		s.then()
		return nil
	}
	if s.frame >= spellFrames+s.hold {
		w.spelling = nil
		return nil
	}
	return s.tick()
}

// spelled draws the spelling over the welcome's lines: the planchette under the
// logo, on the line after its rows, and the letters it passed on the line after
// that, in the slogan's place. texts start at the logo's first row; indent is
// before it and center centers a line.
func (w *workspace) spelled(texts []string, indent string, center func(string) string) {
	s := w.spelling
	rows := len(art.OuijaArt)
	if s == nil || len(texts) < rows+2 {
		return
	}
	width := art.LogoWidth()
	at := min(s.frame*(width-1)/spellFrames, width-1)
	texts[rows] = indent + "  " + strings.Repeat(" ", at) + paint(theme.Pink).Bold(true).Render("◉")
	letters := strings.Split(s.word, "")
	n := min(len(letters), s.frame*len(letters)/spellFrames+1)
	texts[rows+1] = center(theme.GradientText(strings.Join(letters[:n], " · "), w.tick+s.frame))
	if s.frame >= spellFrames {
		texts[rows] = "" // the word is spelled: the planchette rests out of sight
	}
}
