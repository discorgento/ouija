package flow

import (
	"maps"
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/workspace/ui"

	"github.com/discorgento/ouija/internal/workspace/plugins"
)

// flowFake is a flow whose agents come up when the test says.
type flowFake struct {
	plugins.Board
	spirits []plugins.Spirit
}

func (f *flowFake) Spirits() []plugins.Spirit    { return f.spirits }
func (f *flowFake) Agents() []string             { return []string{"claude"} }
func (f *flowFake) History() []plugins.Happening { return nil }
func (f *flowFake) Autonomous() bool             { return false }
func (f *flowFake) Team(string) (string, string) {
	return "lider-id", ""
}

func TestATeamsLiderIsChosenOnceItsBoxIsThere(t *testing.T) {
	f := &flowFake{}
	c := &card{board: f}
	c.build()
	c.team()
	c.build() // the agents are still coming up
	if c.chosen != "" {
		t.Fatalf("chose %q before any box was there", c.chosen)
	}
	f.spirits = []plugins.Spirit{{ID: "lider-id", Name: "lider"}, {ID: "pm-id", Name: "pm"}}
	c.build()
	if c.chosen != "lider-id" {
		t.Errorf("chosen %q, not the lider", c.chosen)
	}
}

// flowing keeps the arrows the card draws, as the workspace would.
type flowing struct {
	flowFake
}

func (f *flowing) Flow(from, to string) string {
	for i := range f.spirits {
		if f.spirits[i].ID != from {
			continue
		}
		if j := slices.Index(f.spirits[i].Flows, to); j >= 0 {
			f.spirits[i].Flows = slices.Delete(f.spirits[i].Flows, j, j+1)
		} else {
			f.spirits[i].Flows = append(f.spirits[i].Flows, to)
		}
	}
	return ""
}

func (f *flowing) Unflow(id string) {
	for i := range f.spirits {
		f.spirits[i].Flows = slices.DeleteFunc(f.spirits[i].Flows, func(to string) bool { return to == id })
		if f.spirits[i].ID == id {
			f.spirits[i].Flows = nil
		}
	}
}

func arrows(f *flowing) map[string][]string {
	m := map[string][]string{}
	for _, s := range f.spirits {
		if len(s.Flows) > 0 {
			m[s.ID] = slices.Clone(s.Flows)
		}
	}
	return m
}

func TestEveryChangeToTheDrawingCanBeUndone(t *testing.T) {
	f := &flowing{flowFake{spirits: []plugins.Spirit{{ID: "a", Name: "a"}, {ID: "b", Name: "b"}, {ID: "c", Name: "c"}}}}
	c := &card{board: f}
	c.build()
	c.flow("a", "b")
	c.build()
	c.flow("b", "c")
	c.build()
	before := arrows(f)
	c.unflow("b")
	c.build()
	if len(arrows(f)) != 0 {
		t.Fatalf("b still has arrows: %v", arrows(f))
	}
	c.undo()
	c.build()
	if got := arrows(f); !maps.EqualFunc(got, before, slices.Equal) {
		t.Fatalf("undoing no flows gave %v, not %v", got, before)
	}
	c.undo()
	c.undo()
	c.build()
	if len(arrows(f)) != 0 {
		t.Errorf("undoing both arrows left %v", arrows(f))
	}
	c.undo()
	if c.said != "Nothing to undo." {
		t.Errorf("said %q", c.said)
	}
}

// hostFake is a screen of 120 by 40.
type hostFake struct{ plugins.Host }

func (hostFake) Area() ui.Rect { return ui.Rect{W: 120, H: 40} }

func TestAShakingClickDrawsNoArrow(t *testing.T) {
	f := &flowing{flowFake{spirits: []plugins.Spirit{{ID: "a", Name: "a"}, {ID: "b", Name: "b"}}}}
	c := &card{board: f, host: hostFake{}}
	c.build()
	c.drag, c.pressX, c.pressY = "a", 10, 10
	c.Update(tea.MouseMotionMsg{X: 11, Y: 10, Button: tea.MouseLeft})
	if c.dragged {
		t.Error("a one-cell shake started a drag")
	}
	c.Update(tea.MouseMotionMsg{X: 14, Y: 10, Button: tea.MouseLeft})
	if !c.dragged {
		t.Error("moving away did not start a drag")
	}
	f.spirits = append(f.spirits, plugins.Spirit{ID: "new", Name: "new"})
	c.build()
	if c.find("new") != nil {
		t.Error("the boxes moved under a drag")
	}
}

// pointing is a screen with the mouse at a cell of it.
type pointing struct {
	hostFake
	x, y int
}

func (p pointing) Look() ui.Look { return ui.Look{Mouse: ui.Rect{X: p.x, Y: p.y, W: 1, H: 1}} }

func TestADraggedLineGoesUnderTheBoxesAndSnapsToTheOne(t *testing.T) {
	// a above b, z above c: from a to c, the line goes by the boxes.
	f := &flowing{flowFake{spirits: []plugins.Spirit{
		{ID: "a", Name: "a", Flows: []string{"b"}}, {ID: "z", Name: "z", Flows: []string{"c"}}, {ID: "b", Name: "b"}, {ID: "c", Name: "c"},
	}}}
	c := &card{board: f, host: hostFake{}}
	c.build()
	to := c.find("c")
	ox, oy := c.origin()
	c.host = pointing{x: ox + to.x + 3, y: oy + to.y + 1} // inside c, not on its center
	c.drag, c.dragged = "a", true
	clean := c.chart.paint("", "a", to)
	cv := c.chart.paint("", "a", to)
	c.arrow(cv)
	if got := cv.cells[to.y-1][to.center()]; got != "▼" {
		t.Errorf("the head over c is %q, not ▼ on its edge", got)
	}
	for _, n := range c.chart.nodes {
		for y := n.y; y < n.y+boxH; y++ {
			for x := n.x; x < n.x+boxW; x++ {
				if cv.cells[y][x] != clean.cells[y][x] {
					t.Fatalf("the line crossed box %s at %d,%d", n.spirit.Name, x, y)
				}
			}
		}
	}
	drawn := 0
	for y := range cv.cells {
		for x := range cv.cells[y] {
			if cv.cells[y][x] != clean.cells[y][x] {
				drawn++
			}
		}
	}
	if drawn < 3 {
		t.Errorf("the line is %d cells: not drawn", drawn)
	}
}
