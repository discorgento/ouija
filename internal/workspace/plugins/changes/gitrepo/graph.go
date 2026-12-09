// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package gitrepo

// Cell is a cell of the graph that stands left of a commit: a character of the
// box-drawing set, and the lane it belongs to, which tells its color.
type Cell struct {
	R    rune
	Lane int // 0 or more; the color is that of the lane, so a branch keeps its own
}

// Graph draws the lines that join the commits of a history, newest first, one row
// for each, the way a tool with a picture of the history does. Each lane takes two
// cells: the mark and the space after it, where a line to the next lane passes.
// The rows are as wide as the most lanes in use, but for maxLanes.
//
// It follows the parents of each commit; the history must come with a child before
// its parents (git log --topo-order does that).
func Graph(log []Commit, maxLanes int) (rows [][]Cell, width int) {
	type lane struct {
		hash  string // of the commit it waits for; "" is a free place
		color int
	}
	var lanes []lane
	next := 0
	freshLane := func(hash string, avoid []int) int {
		for i := range lanes {
			if lanes[i].hash == "" && !contains(avoid, i) {
				lanes[i] = lane{hash, next}
				next++
				return i
			}
		}
		lanes = append(lanes, lane{hash, next})
		next++
		return len(lanes) - 1
	}

	for _, c := range log {
		incoming := make([]string, len(lanes))
		for i := range lanes {
			incoming[i] = lanes[i].hash
		}
		var cols []int // the lanes that wait for this commit
		for i := range lanes {
			if lanes[i].hash == c.Full {
				cols = append(cols, i)
			}
		}
		if len(cols) == 0 {
			cols = []int{freshLane(c.Full, nil)}
			incoming = append(incoming, "")
		}
		at, ends := cols[0], cols[1:]

		// The lane goes on with the first parent, or ends with the last commit.
		first := ""
		if len(c.Parents) > 0 {
			first = c.Parents[0]
		}
		lanes[at].hash = first
		endColor := make([]int, len(ends))
		for k, i := range ends {
			endColor[k] = lanes[i].color
		}

		// The other parents: one that has a lane already is joined; the rest start one.
		type join struct{ to, color int }
		var joins []join
		var starts []join
		for _, p := range c.Parents[min(1, len(c.Parents)):] {
			if j := indexOf(lanes, p, func(l lane) string { return l.hash }); j >= 0 && j != at {
				joins = append(joins, join{j, lanes[j].color})
				continue
			}
			s := freshLane(p, ends)
			starts = append(starts, join{s, lanes[s].color})
		}

		w := len(lanes)
		grid := make([]Cell, 2*w)
		for i := range grid {
			grid[i] = Cell{R: ' ', Lane: -1}
		}
		for i := range w {
			if i < len(incoming) && incoming[i] != "" && i != at && !contains(ends, i) {
				grid[2*i] = Cell{'│', lanes[i].color}
			}
		}
		// A line from the commit to a lane: dashes between, and the corner at its end.
		reach := func(to, color int, corner rune) {
			lo, hi := min(at, to), max(at, to)
			for x := 2*lo + 1; x < 2*hi; x++ {
				switch grid[x].R {
				case '│':
					grid[x] = Cell{'┼', grid[x].Lane}
				case ' ':
					grid[x] = Cell{'─', color}
				}
			}
			grid[2*to] = Cell{corner, color}
		}
		for k, i := range ends {
			corner := '╯'
			if i < at {
				corner = '╰'
			}
			reach(i, endColor[k], corner)
		}
		for _, s := range starts {
			corner := '╮'
			if s.to < at {
				corner = '╭'
			}
			reach(s.to, s.color, corner)
		}
		for _, j := range joins {
			corner := '┤'
			if j.to < at {
				corner = '├'
			}
			reach(j.to, j.color, corner)
		}
		grid[2*at] = Cell{'●', lanes[at].color}

		for _, i := range ends {
			lanes[i].hash = ""
		}
		for len(lanes) > 0 && lanes[len(lanes)-1].hash == "" {
			lanes = lanes[:len(lanes)-1]
		}
		width = max(width, w)
		rows = append(rows, grid)
	}

	width = min(width, max(maxLanes, 1))
	for i, grid := range rows {
		row := make([]Cell, 2*width)
		for k := range row {
			row[k] = Cell{R: ' ', Lane: -1}
			if k < len(grid) {
				row[k] = grid[k]
			}
		}
		// A commit past the last lane still shows.
		for k := 2 * width; k < len(grid); k++ {
			if grid[k].R == '●' {
				row[2*width-2] = grid[k]
			}
		}
		rows[i] = row
	}
	return rows, width
}

func contains(s []int, v int) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func indexOf[T any](s []T, hash string, of func(T) string) int {
	for i, x := range s {
		if of(x) == hash {
			return i
		}
	}
	return -1
}
