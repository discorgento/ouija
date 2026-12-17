// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import "path/filepath"

// With nothing typed, the project is a tree, as editors show it: a folder opens
// in place, under itself, and closes again, and the list never leaves the root.
// The folders open are kept while ouija runs. Typing a folder with its slash
// still lists only that folder, and typing a name still searches.

// treeRows are the rows of a folder at a depth, with those of its folders open
// under each.
func (p *Card) treeRows(dir string, depth int, budget *int) (out []peekRow) {
	for _, r := range folderRows(dir) {
		if *budget <= 0 {
			return out
		}
		*budget--
		r.depth, r.tree = depth, true
		r.open = r.dir && p.plugin.opened[r.path]
		out = append(out, r)
		if r.open {
			out = append(out, p.treeRows(r.path, depth+1, budget)...)
		}
	}
	return out
}

// toggle opens the folder marked in the tree, or closes it, with the mark kept on it.
func (p *Card) toggle() {
	r, ok := p.current()
	if !ok || !r.tree || !r.dir {
		return
	}
	if p.plugin.opened[r.path] {
		delete(p.plugin.opened, r.path)
	} else {
		p.plugin.opened[r.path] = true
	}
	p.relist(r.path)
}

// relist makes the list again, with the mark on path and the list where it was.
func (p *Card) relist(path string) {
	top := p.top
	p.list()
	for i, r := range p.items {
		if r.path == path && r.heading == "" && !r.up {
			p.markRow(i, 1)
			break
		}
	}
	p.top, p.shownSel = top, p.sel
}

// treeKey moves in the tree by the arrows at its sides: → opens a folder, or
// goes into one open; ← closes one open, or goes to the folder it is in. It
// reports whether the key was one of them.
func (p *Card) treeKey(key string) bool {
	r, ok := p.current()
	if !ok || !r.tree || !p.atFolder() {
		return false
	}
	switch {
	case key == "right" && r.dir && !r.open:
		p.toggle()
	case key == "right" && r.dir:
		p.markRow(p.sel+1, 1)
	case key == "left" && r.open:
		p.toggle()
	case key == "left" && r.depth > 0:
		parent := filepath.Dir(r.path)
		for i := p.sel - 1; i >= 0; i-- {
			if p.items[i].path == parent && p.items[i].tree {
				p.markRow(i, 1)
				break
			}
		}
	default: // ← at the root goes up out of the project, as it did
		return false
	}
	return true
}
