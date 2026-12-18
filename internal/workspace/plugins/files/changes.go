// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/theme"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// What was changed and not saved is marked beside its line, as editors do, to
// be found again.

// change is how a line differs from the file on disk.
type change byte

const (
	same change = iota
	added
	edited
	removed // lines were taken out from before it
)

// maxDistance bounds the lines that may differ for them to be told apart; the
// time and memory of comparing grow with how many differ, not with the file.
const maxDistance = 2000

// sameLine avoids scanning unchanged lines shared by the buffer and its snapshot.
func sameLine(a, b []rune) bool {
	if len(a) != len(b) {
		return false
	}
	return len(a) == 0 || &a[0] == &b[0] || slices.Equal(a, b)
}

// compare says, for each line of now, how it differs from was.
func compare(was, now [][]rune) []change {
	marks := make([]change, len(now))
	head := 0
	for head < len(was) && head < len(now) && sameLine(was[head], now[head]) {
		head++
	}
	tail := 0
	for tail < len(was)-head && tail < len(now)-head && sameLine(was[len(was)-1-tail], now[len(now)-1-tail]) {
		tail++
	}
	old, new := was[head:len(was)-tail], now[head:len(now)-tail]
	// A run of lines gone and one of lines come: those in the same places were
	// edited, the rest of the new ones added.
	gone, come := 0, []int(nil)
	flush := func(next int) {
		for i, n := range come {
			if i < gone {
				marks[n] = edited
			} else {
				marks[n] = added
			}
		}
		if gone > len(come) && len(marks) > 0 {
			if n := min(next, len(marks)-1); marks[n] == same {
				marks[n] = removed
			}
		}
		gone, come = 0, come[:0]
	}
	kept, ok := common(old, new)
	if !ok { // too much differs to tell line by line
		gone = len(old)
		for i := range new {
			come = append(come, head+i)
		}
		flush(head + len(new))
		return marks
	}
	i, j := 0, 0
	for _, k := range append(kept, pair{len(old), len(new)}) {
		gone += k.old - i
		for ; j < k.new; j++ {
			come = append(come, head+j)
		}
		flush(head + j)
		i, j = k.old+1, k.new+1
	}
	return marks
}

// pair is a line that both texts have: its place in each.
type pair struct{ old, new int }

// common is the longest run of lines that both have, in order, by the method of
// Myers; ok is false with more than maxDistance lines apart.
func common(old, new [][]rune) (kept []pair, ok bool) {
	n, m := len(old), len(new)
	limit := min(n+m, maxDistance)
	// far[limit+k] is how far in old the diagonal k got; trail keeps it as it
	// was before each distance, to walk back.
	far := make([]int32, 2*limit+3)
	var trail [][]int32
	at := func(v []int32, d, k int) (x int, down bool) {
		down = k == -d || k != d && v[d+k-1] < v[d+k+1]
		if down {
			return int(v[d+k+1]), true
		}
		return int(v[d+k-1]) + 1, false
	}
	for d := 0; d <= limit; d++ {
		// The diagonals from -d to d, and one more at each side.
		trail = append(trail, slices.Clone(far[limit+1-d-1+0:limit+1+d+2-0]))
		for k := -d; k <= d; k += 2 {
			x := 0
			if d > 0 {
				x, _ = at(far[limit+1-d:], d, k)
			}
			for x < n && x-k < m && slices.Equal(old[x], new[x-k]) {
				x++
			}
			far[limit+1+k] = int32(x)
			if x >= n && x-k >= m {
				return walkBack(trail, d, n, m), true
			}
		}
	}
	return nil, false
}

// walkBack follows the trail of common from the end, taking the lines kept.
func walkBack(trail [][]int32, d, x, y int) (kept []pair) {
	for ; d >= 0; d-- {
		v, k := trail[d][1:], x-y // v[d+k] is the diagonal k
		start, from := 0, k
		if d > 0 {
			down := k == -d || k != d && v[d+k-1] < v[d+k+1]
			if down {
				from = k + 1
				start = int(v[d+from])
			} else {
				from = k - 1
				start = int(v[d+from]) + 1
			}
		}
		for x > start && y > start-k {
			x, y = x-1, y-1
			kept = append(kept, pair{x, y})
		}
		if d > 0 {
			x = int(v[d+from])
			y = x - from
		}
	}
	slices.Reverse(kept)
	return kept
}

// mark compares the text with the file, to mark its margin.
func (d *doc) mark() {
	d.marks = nil
	if d.dirty {
		d.marks = compare(d.was, d.lines)
	}
}

// bar is the mark of the margin beside the line n of d, or a blank.
func (d *doc) bar(n int) string {
	if d == nil || n >= len(d.marks) {
		return " "
	}
	switch d.marks[n] {
	case added:
		return ui.Paint(ui.Green).Render("▌")
	case edited:
		return ui.Paint(theme.Amber).Render("▌")
	case removed:
		return ui.Paint(theme.Red).Render("▌")
	}
	return " "
}

// places are the first lines of each run of changes.
func (d *doc) places() (lines []int) {
	for i, c := range d.marks {
		if c != same && (i == 0 || d.marks[i-1] == same) {
			lines = append(lines, i)
		}
	}
	return lines
}

// summary says how much is not saved.
func (d *doc) summary() string {
	n := 0
	for _, c := range d.marks {
		if c != same {
			n++
		}
	}
	if n == 1 {
		return "1 line changed, not saved"
	}
	return fmt.Sprintf("%d lines changed, not saved", n)
}

// draft is the changes not saved of the file shown, or nil.
func (p *Card) draft() *doc {
	if p.path == "" {
		return nil
	}
	return p.plugin.drafts[p.path]
}

// nextChange brings the following run of changes in sight, and the first one
// after the last.
func (p *Card) nextChange() {
	d := p.draft()
	if d == nil {
		return
	}
	places := d.places()
	if len(places) == 0 {
		return
	}
	i := slices.IndexFunc(places, func(line int) bool { return line > d.cur.line })
	line := places[max(i, 0)]
	d.move(pos{line, 0}, false)
	if p.editing { // the editor scrolls by lines, not rows
		p.skip = 0
		p.at, p.follow = max(line-p.areas().code.H/3, 0), true
	} else {
		p.goTo, p.above = line+1, -1
	}
	p.said = fmt.Sprintf("change %d of %d", max(i, 0)+1, len(places))
}

// discard drops the changes not saved, which takes asking twice.
func (p *Card) discard() {
	d := p.draft()
	if d == nil {
		return
	}
	if !p.discarding {
		p.discarding = true
		p.said = "Discard your changes? Click discard again."
		return
	}
	path, line := p.path, d.cur.line
	p.plugin.trash[path] = d
	delete(p.plugin.drafts, path)
	p.plugin.keep(path)
	p.path, p.discarding = "", false
	p.show(path, 0)
	p.goTo, p.above, p.said = line+1, -1, "Changes discarded. Click restore to have them back."
}

// restore brings back the changes discarded.
func (p *Card) restore() {
	d := p.plugin.trash[p.path]
	if d == nil || p.draft() != nil {
		return
	}
	path, line := p.path, d.cur.line
	delete(p.plugin.trash, path)
	p.plugin.drafts[path], p.plugin.pending[path] = d, true
	p.path = ""
	p.show(path, 0)
	p.goTo, p.above, p.said = line+1, -1, "Changes restored."
}

// draftActions are the buttons for a file read with changes not saved.
func (p *Card) draftActions() []action {
	quietly := func(do func()) func() tea.Cmd {
		return func() tea.Cmd { do(); return nil }
	}
	switch {
	case p.draft() != nil:
	case p.plugin.trash[p.path] != nil:
		return []action{{label: " restore ", main: true, do: quietly(p.restore)}}
	default:
		return nil
	}
	return []action{
		{label: " save ", key: "ctrl+s", main: true, do: quietly(p.saveDraft)},
		{label: " discard ", do: quietly(p.discard)},
	}
}

// saveDraft saves the changes of the file shown, without going to edit it.
func (p *Card) saveDraft() {
	d := p.draft()
	if d == nil {
		return
	}
	p.said = d.save(p.path, p.root)
	if !d.dirty {
		d.mark()
		delete(p.plugin.drafts, p.path)
		p.plugin.keep(p.path)
		p.seen = stampOf(p.path)
	}
}
