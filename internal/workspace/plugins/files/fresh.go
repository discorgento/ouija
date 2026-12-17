// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"sort"
	"strconv"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// An agent writes the file while the user reads it rendered. Each block that a
// write changed gets a bar at its left, lit when it comes and fading to a quiet
// green that stays: what changed is seen at a glance and gone through with
// alt+n and alt+p. A block the user changes, or a file left, loses its bar.

const (
	fadeFor    = 1500 * time.Millisecond // from lit to quiet
	fadeStep   = 100 * time.Millisecond
	fadeShades = 12
	maxMatched = 1 << 20 // cells of the table that matches two texts block by block
)

// fadeMsg draws the bars a shade quieter.
type fadeMsg struct{}

// freshMarks are when each block of a document rendered was changed on disk,
// zero for one that was not: those of the document before, carried to the one
// after by the blocks the two share, with those of a write on disk new.
func freshMarks(before *previewDoc, marks []time.Time, after *previewDoc, disk bool, now time.Time) []time.Time {
	if before == nil {
		return nil
	}
	match := matchBlocks(before.texts, after.texts)
	out := make([]time.Time, len(after.texts))
	marked := false
	last := -1 // the block before that the one before matched
	for i, j := range match {
		switch {
		case j >= 0:
			if j < len(marks) {
				out[i] = marks[j]
			}
			// Blocks taken out with nothing in their place: the one now where
			// they were shows it.
			if disk && j > last+1 && (i == 0 || match[i-1] >= 0) {
				out[i] = now
			}
			last = j
		case disk:
			out[i] = now
		}
		marked = marked || !out[i].IsZero()
	}
	if n := len(out); disk && n > 0 && last < len(before.texts)-1 && match[n-1] >= 0 { // taken out at the end
		out[n-1], marked = now, true
	}
	if !marked {
		return nil
	}
	return out
}

// matchBlocks is, for each text of after, the index of the same one in before
// that the longest run of texts the two share in order takes, or -1.
func matchBlocks(before, after []string) []int {
	match := make([]int, len(after))
	for i := range match {
		match[i] = -1
	}
	head := 0
	for head < len(before) && head < len(after) && before[head] == after[head] {
		match[head] = head
		head++
	}
	tail := 0
	for tail < len(before)-head && tail < len(after)-head &&
		before[len(before)-1-tail] == after[len(after)-1-tail] {
		match[len(after)-1-tail] = len(before) - 1 - tail
		tail++
	}
	b, a := before[head:len(before)-tail], after[head:len(after)-tail]
	if len(a) == 0 || len(b) == 0 || len(a)*len(b) > maxMatched {
		return match // too long to match within: what is between is all new
	}
	// lcs[i][j] is the longest run shared by b[i:] and a[j:].
	lcs := make([][]int, len(b)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(a)+1)
	}
	for i := len(b) - 1; i >= 0; i-- {
		for j := len(a) - 1; j >= 0; j-- {
			if b[i] == a[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	for i, j := 0, 0; i < len(b) && j < len(a); {
		switch {
		case b[i] == a[j]:
			match[head+j] = head + i
			i++
			j++
		case lcs[i+1][j] >= lcs[i][j+1]:
			i++
		default:
			j++
		}
	}
	return match
}

// freshShade is the color of the bar of a block changed at: lit at first, then
// quieter until fadeFor has gone.
func freshShade(at, now time.Time) lipgloss.Style {
	shades := lipgloss.Blend1D(fadeShades, theme.Bright, theme.Green, theme.GreenDeep)
	i := int(now.Sub(at) * time.Duration(fadeShades-1) / fadeFor)
	return ui.Paint(shades[max(min(i, fadeShades-1), 0)])
}

// freshAt is when the block drawn at a row of the preview was changed on disk,
// or zero.
func (pv *previewPane) freshAt(row int) time.Time {
	if pv.doc == nil || len(pv.fresh) == 0 {
		return time.Time{}
	}
	spans := pv.doc.spans
	i := sort.Search(len(spans), func(i int) bool { return spans[i].rowTo > row })
	if i == len(spans) || i >= len(pv.fresh) || spans[i].rowFrom > row {
		return time.Time{}
	}
	return pv.fresh[i]
}

// changes are the first blocks of each run of blocks changed, in order.
func (pv *previewPane) changes() []int {
	var starts []int
	for i, at := range pv.fresh {
		if !at.IsZero() && (i == 0 || pv.fresh[i-1].IsZero()) {
			starts = append(starts, i)
		}
	}
	return starts
}

// fading reports whether a bar is still on its way to quiet.
func (pv *previewPane) fading(now time.Time) bool {
	for _, at := range pv.fresh {
		if !at.IsZero() && now.Sub(at) < fadeFor {
			return true
		}
	}
	return false
}

// fade asks for the next shade of the bars, while one is fading and none was
// asked for yet.
func (p *Card) fade() tea.Cmd {
	if p.pv.ticking || !p.pv.fading(time.Now()) {
		return nil
	}
	p.pv.ticking = true
	return tea.Tick(fadeStep, func(time.Time) tea.Msg { return plugins.Msg{To: p, Body: fadeMsg{}} })
}

// faded takes a shade drawn.
func (p *Card) faded() tea.Cmd {
	p.pv.ticking = false
	return p.fade()
}

// goChange brings the next run of blocks changed to the top of the preview, or
// the one before, going round at the ends.
func (p *Card) goChange(step int) {
	pv := &p.pv
	starts := pv.changes()
	if len(starts) == 0 || pv.doc == nil {
		return
	}
	rowOf := func(k int) int { return max(pv.doc.spans[starts[k]].rowFrom-1, 0) } // a row of what is over it
	k := sort.Search(len(starts), func(k int) bool { return rowOf(k) > pv.top })
	if step < 0 {
		k = sort.Search(len(starts), func(k int) bool { return rowOf(k) >= pv.top }) - 1
	}
	pv.top = rowOf((k + len(starts)) % len(starts))
}

// changeAt is which run of blocks changed is at the top of the preview, from 1,
// or 0 when none is.
func (pv *previewPane) changeAt() int {
	for k, i := range pv.changes() {
		if max(pv.doc.spans[i].rowFrom-1, 0) == pv.top {
			return k + 1
		}
	}
	return 0
}

// changesSaid is what the line under the file says of the changes, if any.
func (p *Card) changesSaid() string {
	n := len(p.pv.changes())
	switch {
	case n == 0:
		return ""
	case p.pv.changeAt() > 0:
		return "change " + strconv.Itoa(p.pv.changeAt()) + " of " + strconv.Itoa(n) + "  ·  alt+n next  ·  alt+p previous"
	case n == 1:
		return "1 change on disk  ·  alt+n to go to it"
	}
	return strconv.Itoa(n) + " changes on disk  ·  alt+n next  ·  alt+p previous"
}

// markBar puts on the bar of the preview, where it is not the part that is
// held, where the blocks changed are.
func (p *Card) markBar(cells []string, s scrolled) {
	pv := &p.pv
	if pv.doc == nil || len(pv.fresh) == 0 || s.rows <= len(cells) {
		return
	}
	now := time.Now()
	for i, at := range pv.fresh {
		if at.IsZero() || i >= len(pv.doc.spans) {
			continue
		}
		y := pv.doc.spans[i].rowFrom * len(cells) / s.rows
		if y < len(cells) && cells[y] == " " {
			cells[y] = freshShade(at, now).Render("▪")
		}
	}
}
