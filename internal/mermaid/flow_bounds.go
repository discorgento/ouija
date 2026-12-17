// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package mermaid

// Bound both the sparse strokes and the rectangular text they can expand into.
// A single very long label can otherwise stretch every edge in the graph.
func (l *flowLayout) bounds() flowBox {
	left, right, bottom := l.boxes[0].x, 0, 0
	for v, b := range l.boxes {
		left = min(left, b.x)
		right = max(right, b.right()+l.loopWidth(v))
		bottom = max(bottom, b.bottom())
	}
	for _, b := range l.frames {
		left = min(left, b.x)
		right = max(right, b.right())
		bottom = max(bottom, b.bottom())
	}
	for _, r := range l.routes {
		right = max(right, r.lane)
	}
	return l.screen(flowBox{left, 0, right - left + 1, bottom + 1})
}

func (l *flowLayout) withinBudget() bool {
	b := l.bounds()
	if b.w > 4_000_000/b.h {
		return false
	}
	strokes := 0
	for _, box := range l.boxes {
		strokes += 2 * (box.w + box.h)
	}
	for _, box := range l.frames {
		strokes += 2 * (box.w + box.h)
	}
	for _, r := range l.routes {
		if r.upper == r.lower {
			continue
		}
		strokes += l.boxes[r.lower].y - l.boxes[r.upper].bottom()
		if r.lane != 0 {
			strokes += 2*r.lane - r.start - r.finish
		} else {
			strokes += max(r.start, r.finish) - min(r.start, r.finish)
		}
	}
	return strokes <= 150_000
}
