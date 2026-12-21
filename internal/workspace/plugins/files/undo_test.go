// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"strings"
	"testing"
)

// held is the memory of the lines that only the undo history still has.
func held(b *buffer) (bytes int) {
	seen := map[*rune]bool{}
	for _, line := range b.lines {
		if len(line) > 0 {
			seen[&line[0]] = true
		}
	}
	for _, s := range b.undos {
		for _, line := range s.lines {
			if len(line) > 0 && !seen[&line[0]] {
				seen[&line[0]] = true
				bytes += 4 * len(line)
			}
		}
	}
	return bytes
}

// A minified file is one line, and every change to it keeps a copy of it: the
// history is bounded by what it holds, and still undoes a fair number of them.
func TestUndoOfALongLineIsBoundedInMemory(t *testing.T) {
	b := newBuffer(strings.Repeat("x", maxRead))
	b.move(b.end(), false)
	for range maxUndos {
		b.erase(b.left(b.cur))
	}
	if got := held(&b); got > 100<<20 {
		t.Errorf("the history holds %d MiB", got>>20)
	}
	if len(b.undos) < minUndos {
		t.Fatalf("only %d changes can be undone", len(b.undos))
	}
	n := len(b.lines[0])
	b.undo()
	b.undo()
	b.redo()
	if len(b.lines[0]) != n+1 {
		t.Errorf("after two undos and a redo the line has %d runes, want %d", len(b.lines[0]), n+1)
	}
}

// Small changes to a file of short lines keep the whole history.
func TestUndoOfShortLinesKeepsEveryStep(t *testing.T) {
	b := newBuffer(strings.Repeat("a line\n", 1000))
	for range maxUndos + 10 {
		b.erase(b.right(b.cur))
	}
	if len(b.undos) != maxUndos {
		t.Errorf("%d changes can be undone, want %d", len(b.undos), maxUndos)
	}
}
