// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package gitrepo

import (
	"strings"
	"testing"
)

func draw(rows [][]Cell) string {
	var out []string
	for _, row := range rows {
		var b strings.Builder
		for _, c := range row {
			b.WriteRune(c.R)
		}
		out = append(out, strings.TrimRight(b.String(), " "))
	}
	return strings.Join(out, "\n")
}

func commit(hash string, parents ...string) Commit { return Commit{Full: hash, Parents: parents} }

func TestGraphOfALineIsOneLane(t *testing.T) {
	rows, w := Graph([]Commit{commit("c", "b"), commit("b", "a"), commit("a")}, 8)
	if w != 1 || draw(rows) != "●\n●\n●" {
		t.Fatalf("width %d\n%s", w, draw(rows))
	}
}

func TestGraphOfABranchAndItsMerge(t *testing.T) {
	// m merges b1 (a branch) into a1; both come from r.
	log := []Commit{commit("m", "a1", "b1"), commit("b1", "r"), commit("a1", "r"), commit("r")}
	rows, w := Graph(log, 8)
	want := "●─╮\n│ ●\n● │\n●─╯"
	if w != 2 || draw(rows) != want {
		t.Fatalf("width %d\n%s\nwant\n%s", w, draw(rows), want)
	}
	// The branch has a color of its own, which the lane keeps down to where it ends.
	if rows[0][2].Lane != rows[1][2].Lane || rows[0][2].Lane == rows[0][0].Lane {
		t.Fatalf("the colors of the lanes: %+v %+v", rows[0], rows[1])
	}
}

func TestGraphJoinsALaneThatIsThereAlready(t *testing.T) {
	// m has the parents x and y, and y is already waited for by the lane of z.
	log := []Commit{commit("z", "y"), commit("m", "x", "y"), commit("y", "x"), commit("x")}
	rows, _ := Graph(log, 8)
	if got, want := draw(rows), "●\n├─●\n● │\n●─╯"; got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestGraphIsCutAtTheMostLanes(t *testing.T) {
	var log []Commit
	// Five lanes at once: a merge of five parents.
	log = append(log, commit("m", "p1", "p2", "p3", "p4", "p5"))
	for _, p := range []string{"p1", "p2", "p3", "p4", "p5"} {
		log = append(log, commit(p))
	}
	rows, w := Graph(log, 3)
	if w != 3 {
		t.Fatalf("width %d, want 3", w)
	}
	for i, row := range rows {
		if len(row) != 2*w {
			t.Fatalf("row %d has %d cells, want %d", i, len(row), 2*w)
		}
	}
	for i, row := range rows[1:] {
		if !strings.ContainsRune(draw([][]Cell{row}), '●') {
			t.Fatalf("the commit %d has no mark:\n%s", i+1, draw(rows))
		}
	}
}

func TestParseLogReadsLabelsAndParents(t *testing.T) {
	out := "abc1234\x00feat: x\x00Someone\x001700000000\x00HEAD -> refs/heads/main, refs/remotes/origin/main, refs/remotes/origin/HEAD, tag: refs/tags/v1, refs/heads/side\x00" +
		strings.Repeat("a", 40) + "\x00" + strings.Repeat("b", 40) + " " + strings.Repeat("c", 40) + "\x1e"
	got := parseLog(out)
	if len(got) != 1 || len(got[0].Parents) != 2 || got[0].Full != strings.Repeat("a", 40) {
		t.Fatalf("%+v", got)
	}
	var names []string
	for _, l := range got[0].Labels {
		names = append(names, l.Name)
	}
	// The branch checked out first, then the others, the remotes and the tags; origin/HEAD is no name.
	if want := "main side origin/main v1"; strings.Join(names, " ") != want {
		t.Fatalf("labels %q, want %q", strings.Join(names, " "), want)
	}
}
