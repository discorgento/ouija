// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"os"
	"time"
)

// An agent writes the files while the user looks at them: the one shown is read
// again when it changes.

// stamp tells one writing of a file from another.
type stamp struct {
	at   time.Time
	size int64
}

func stampOf(path string) (s stamp) {
	if info, err := os.Stat(path); err == nil {
		s = stamp{info.ModTime(), info.Size()}
	}
	return s
}

// follow reads again the file shown, if it changed. One with changes not saved
// is left as it is, and the user told.
func (p *Card) followDisk() {
	if p.path == "" {
		return
	}
	now := stampOf(p.path)
	if now == p.seen {
		return
	}
	p.seen, p.drawn.still = now, false
	if d := p.draft(); d != nil {
		if !d.onDisk(p.path) {
			p.said = "Changed on disk! Saving will ask first."
		}
		return
	}
	if p.editing {
		if p.doc.onDisk(p.path) { // saved here
			return
		}
		p.pv.remember()
		d, why := loadDoc(p.path)
		if d == nil {
			p.editing, p.editor, p.path, p.said = false, editor{}, "", why
			p.markRow(p.sel, 1)
			return
		}
		d.move(p.doc.cur, false)
		p.pv.disk = true
		p.doc, p.colored, p.of, p.dyeing, p.said = d, nil, 0, false, "Updated from disk."
		return
	}
	p.pv.remember()
	p.pv.disk = true
	path, mark, at, seen := p.path, p.mark, p.at, p.seen
	p.viewer = viewer{}
	p.viewer.show(path, mark)
	p.at, p.place, p.seen = at, false, seen
}
