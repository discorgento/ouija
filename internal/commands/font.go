// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package commands

import (
	"fmt"
	"os"
	"time"

	"charm.land/bubbles/v2/progress"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/term"

	"github.com/discorgento/ouija/internal/theme"
)

// fontBar draws a download as one line that redraws in place: a bar and the
// megabytes. Without a terminal (or with NO_COLOR-like plainness) it draws
// nothing until the end, so a log stays clean.
type fontBar struct {
	out   *colorprofile.Writer
	live  bool
	last  time.Time
	label string
	bar   progress.Model
	done  int64
	total int64
}

// size is what was downloaded, in megabytes.
func (b *fontBar) size() string { return fmt.Sprintf("%.1f MB", float64(max(b.done, b.total))/1e6) }

func newFontBar(out *colorprofile.Writer, label string) *fontBar {
	// A blend from pink to lavender, filled with the half blocks the bar draws.
	bar := progress.New(progress.WithColors(theme.Pink, theme.Lavender), progress.WithWidth(30))
	return &fontBar{out: out, live: term.IsTerminal(os.Stdout.Fd()), label: label, bar: bar}
}

// update is the progress callback.
func (b *fontBar) update(done, total int64) {
	b.done, b.total = done, total
	if !b.live || time.Since(b.last) < 50*time.Millisecond && (total <= 0 || done < total) {
		return
	}
	b.last = time.Now()
	pct, size := 0.0, fmt.Sprintf("%.1f MB", float64(done)/1e6)
	if total > 0 {
		pct = float64(done) / float64(total)
		size = fmt.Sprintf("%.1f / %.1f MB", float64(done)/1e6, float64(total)/1e6)
	}
	fmt.Fprintf(b.out, "\r  %s  %s  %s\x1b[K", docDim.Render(b.label), b.bar.ViewAs(pct), docDim.Render(size))
}

// full is the finished bar, to leave on screen after the download.
func (b *fontBar) full() string { return b.bar.ViewAs(1) }

// finish clears the bar's line.
func (b *fontBar) finish() {
	if b.live {
		fmt.Fprint(b.out, "\r\x1b[K")
	}
}
