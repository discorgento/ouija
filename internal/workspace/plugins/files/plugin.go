// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package files is the plugin of the toolbar to look at a file and leave.
package files

import (
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/plugins"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// Plugin is the button of files, which opens Peek: a card to look at a file and
// leave.
type Plugin struct {
	side ui.Divider // where the user dragged the line between the list and the file; kept while ouija runs
	// The editors outlive the card.
	editors map[string]*editing // by file
	showing *editing            // the one the card is on
	drafts  map[string]*doc     // files changed and not saved, by path
	clip    string              // the last thing copied while editing
	older   string              // what the clipboard had when that could not reach it
	dir     string              // where the drafts are written, or "" for nowhere
	pending map[string]bool     // those still to be written, by path
	trash   map[string]*doc     // the changes discarded, to be brought back
	modes   map[string]viewMode // the way each Markdown file is seen, by path
	blocks  *blockCache         // the Markdown blocks rendered, for any card
	records *blockCache         // the JSON Lines records rendered, for any card
	folds   map[string]bool     // the JSON Lines files and patches folded and the APIs shown as a tree, by path
	opened  map[string]bool     // the folders open in the tree, by path
}

const namePlaceholder = "file name, or folder/ to browse"

// New is the plugin.
func New() *Plugin {
	return &Plugin{editors: map[string]*editing{}, drafts: map[string]*doc{}, pending: map[string]bool{}, trash: map[string]*doc{}, modes: map[string]viewMode{}, opened: map[string]bool{}, folds: map[string]bool{}, blocks: newBlockCache(maxCachedBlocks), records: newBlockCache(maxCachedRecords)}
}

// Info names it.
func (*Plugin) Info() plugins.Info {
	return plugins.Info{
		Name:   "files",
		Icon:   func(i ui.Icons) string { return i.Files },
		Letter: "e",
		Chord:  "alt+shift+e",
		Hint:   "Peek at a file",
		Help:   "peek at a file; ctrl+t inside searches their text",
	}
}

// Available is always so: any folder has files.
func (*Plugin) Available(plugins.Project) bool { return true }

// Open opens the card over the project.
func (t *Plugin) Open(host plugins.Host) (plugins.Card, tea.Cmd) {
	root := host.Dir()
	dir, output := host.Terminal(scanLines)
	input := textinput.New()
	input.Prompt = host.Look().Icons.Find + " "
	input.Placeholder = namePlaceholder
	styles := input.Styles()
	styles.Focused.Prompt = ui.Paint(theme.Lavender)
	styles.Focused.Text = ui.Paint(theme.Bright)
	styles.Focused.Placeholder = ui.Paint(theme.Muted)
	styles.Cursor.Color = theme.Lavender
	input.SetStyles(styles)
	p := &Card{plugin: t, host: host, input: input, root: root, dir: dir, output: output}
	p.fit()
	focus := p.input.Focus()
	p.list()
	return p, tea.Batch(focus, plugins.Reply(p, indexFiles(root)))
}
