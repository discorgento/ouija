// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/ui"
)

// A Markdown file is seen in one of three ways: rendered, rendered beside the
// text being edited, or as text. The way is kept for each file while ouija runs.

// viewMode is the way a Markdown file is seen.
type viewMode int

const (
	modePreview viewMode = iota // the default of a file that has the card
	modeSplit
	modeSource
)

// minSplit is the columns the file needs to be seen in two: below it, one column
// of the editor is narrower than a line of prose reads well in, and a table of
// the preview would break in every row.
const minSplit = 80

// stored is the way the file asked for last, which it is seen in when it fits.
func (p *Card) stored() viewMode {
	if mode, ok := p.plugin.modes[p.path]; ok {
		return mode
	}
	if kindOf(p.path).data() {
		return modeSource
	}
	return modePreview
}

// splitFits reports whether the file, beside the list where it has room, has
// room for two columns.
func (p *Card) splitFits() bool {
	inner := p.host.Area().W - 2
	if inner >= ui.Split {
		inner -= p.listWidth(inner) + 1
	}
	return inner-1 >= minSplit
}

// view is the way the file is seen now. A file that is not Markdown is text, as
// it always was; and one asked to be seen in two columns, in a card too narrow
// for them, is text too, which does not change what was asked for.
func (p *Card) view() viewMode {
	switch {
	case !hasPreview(p.path), p.content != nil: // a line found is shown in the text
		return modeSource
	case p.stored() == modeSplit && !p.splitFits():
		return modeSource
	}
	return p.stored()
}

// showsPreview reports whether the rendered file is on the screen.
func (p *Card) showsPreview() bool { return p.view() != modeSource }

// previewing reports whether the file is only rendered.
func (p *Card) previewing() bool { return p.view() == modePreview }

// setMode has the file seen in a way. The two columns are the editor and the
// preview, so entering them starts the editor; going back to only the preview
// leaves it, and the changes not saved are kept as they are when it is left.
func (p *Card) setMode(mode viewMode) (cmd tea.Cmd) {
	if !hasPreview(p.path) || p.path == "" || p.content != nil {
		return nil
	}
	p.plugin.modes[p.path] = mode
	p.read = true
	switch p.view() {
	case modePreview:
		if p.find.open { // its matches are drawn in the text, which is not shown
			cmd = p.closeFind()
		}
		if p.editing {
			p.stopEdit()
		}
	case modeSplit:
		if !p.editing {
			p.startEdit()
		}
	}
	return cmd
}

// cycleMode goes to the next way: the preview, the two columns, the text.
func (p *Card) cycleMode() tea.Cmd {
	if !hasPreview(p.path) || p.path == "" {
		return nil
	}
	next := (p.view() + 1) % 3
	if next == modeSplit && !p.splitFits() {
		next = modeSource
	}
	return p.setMode(next)
}

// leavePreview has a file that is only rendered shown with its text too, for
// what needs the text: the two columns where they fit, the text where not.
func (p *Card) leavePreview() {
	if !p.previewing() {
		return
	}
	if p.splitFits() {
		p.setMode(modeSplit)
		return
	}
	p.setMode(modeSource)
}

// modeButtons are the buttons of the title that choose the way: the one in use
// is filled.
func (p *Card) modeButtons() (all []action) {
	if !hasPreview(p.path) || p.content != nil {
		return nil
	}
	nerd, now := p.host.Look().Icons.Nerd, p.view()
	for _, b := range []struct {
		mode        viewMode
		icon, label string
	}{
		{modePreview, "", " view "},
		{modeSplit, "", " split "},
		{modeSource, "", " src "},
	} {
		if b.mode == modeSplit && !p.splitFits() {
			continue
		}
		label := b.label
		if nerd {
			label = " " + b.icon + " "
		}
		all = append(all, action{label: label, key: "alt+m", main: now == b.mode, do: func() tea.Cmd {
			return p.setMode(b.mode)
		}})
	}
	if label := p.foldLabel(); label != "" {
		all = append(all, action{label: label, key: "alt+z", main: p.plugin.folds[p.path], do: p.toggleFold})
	}
	return all
}

// foldLabel is the button of the other way to draw the preview shown, or empty
// when it has none: JSON Lines folds its nested values, a patch folds to the list
// of its files, and a file that describes an API shows its tree instead of the
// summary.
func (p *Card) foldLabel() string {
	switch {
	case !p.showsPreview():
		return ""
	case kindOf(p.path).folds():
		return " fold "
	case p.pv.path == p.path && p.pv.doc != nil && p.pv.doc.api:
		return " tree "
	}
	return ""
}

// toggleFold changes the preview shown to its other way, or back. The choice is
// kept for each file while ouija runs, as the way it is seen is.
func (p *Card) toggleFold() tea.Cmd {
	if p.foldLabel() == "" {
		return nil
	}
	p.plugin.folds[p.path] = !p.plugin.folds[p.path]
	return p.previewAsk()
}
