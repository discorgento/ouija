// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import "sort"

// knot is a point of the line between the file and the preview: a line of the
// file, which may be a fraction, and the row of the preview it is at.
type knot struct{ line, row float64 }

// knots are the points the map goes through, in order. A block takes the lines
// from its first to the one after its last, and the rows it renders to; what is
// between two blocks, in the file and in the preview, is mapped one to the other
// straight.
func (d previewDoc) knots() []knot {
	points := make([]knot, 0, 2*len(d.spans)+1)
	points = append(points, knot{})
	for _, s := range d.spans {
		points = append(points,
			knot{float64(s.srcFrom), float64(s.rowFrom)},
			knot{float64(s.srcTo + 1), float64(s.rowTo)})
	}
	return points
}

// rowOf is the row of the preview that a line of the file, with its fraction, is
// at. Going the other way is lineOf.
func (d previewDoc) rowOf(line float64) float64 {
	// Data spans mark discrete token starts, so gaps cannot be interpolated.
	if d.discrete {
		i := sort.Search(len(d.spans), func(i int) bool { return float64(d.spans[i].srcFrom) > line })
		if i == 0 {
			return 0
		}
		return float64(d.spans[i-1].rowFrom)
	}
	points := d.knots()
	i := sort.Search(len(points), func(i int) bool { return points[i].line > line })
	switch {
	case i == 0:
		return 0
	case i == len(points):
		return max(points[i-1].row, float64(len(d.lines)))
	}
	from, to := points[i-1], points[i]
	return from.row + (line-from.line)/(to.line-from.line)*(to.row-from.row)
}

// lineOf is the line of the file that a row of the preview is at.
func (d previewDoc) lineOf(row float64) float64 {
	// All rows up to the next data span share the same source line.
	if d.discrete {
		i := sort.Search(len(d.spans), func(i int) bool { return float64(d.spans[i].rowFrom) > row })
		if i == 0 {
			return 0
		}
		return float64(d.spans[i-1].srcFrom)
	}
	points := d.knots()
	i := sort.Search(len(points), func(i int) bool { return points[i].row > row })
	switch {
	case i == 0:
		return 0
	case i == len(points):
		return points[i-1].line
	}
	from, to := points[i-1], points[i]
	return from.line + (row-from.row)/(to.row-from.row)*(to.line-from.line)
}

// linesOf are the lines of the file, from 1, of the blocks rendered on the rows
// from first to last, or 0, 0 when no block is on them.
func (d previewDoc) linesOf(first, last int) (from, to int) {
	from, to = -1, -1
	for _, s := range d.spans {
		if from < 0 && s.rowTo > first {
			from = s.srcFrom
		}
		if s.rowFrom <= last {
			to = s.srcTo
		}
	}
	if from < 0 || to < from {
		return 0, 0
	}
	return from + 1, to + 1
}

// blockAt is the block that takes a line of the file, if one does.
func (d previewDoc) blockAt(line int) (span, bool) {
	i := sort.Search(len(d.spans), func(i int) bool { return d.spans[i].srcTo >= line })
	if i == len(d.spans) || d.spans[i].srcFrom > line {
		return span{}, false
	}
	return d.spans[i], true
}
