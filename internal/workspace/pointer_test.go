package workspace

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// shapeAsked is the pointer shape that the commands of an update ask of the
// terminal, or "" with none.
func shapeAsked(t *testing.T, cmd tea.Cmd) string {
	t.Helper()
	if cmd == nil {
		return ""
	}
	raw, ok := cmd().(tea.RawMsg)
	if !ok {
		t.Fatalf("not a raw message")
	}
	return raw.Msg.(string)
}

func TestPointerIsAHandOverAnIconOnly(t *testing.T) {
	w, opened := testWorkspace()
	withProjects(w, opened, "a", "b")
	side := w.layout().side.W
	flag, cross := pinButton(side, listRow), deleteButton(side, listRow)
	move := func(x, y int) string {
		return shapeAsked(t, w.pointer(tea.Mouse{X: x, Y: y}))
	}
	hand, normal := ansi.SetPointerShape(handPointer), ansi.SetPointerShape(defaultPointer)

	if got := move(3, listRow+1); got != "" { // already the terminal's own
		t.Errorf("off an icon: %q", got)
	}
	if got := move(flag.X, flag.Y); got != hand {
		t.Errorf("on the flag: %q", got)
	}
	if got := move(flag.X, flag.Y); got != "" { // no sequence for each move
		t.Errorf("still on it: %q", got)
	}
	if got := move(cross.X, cross.Y); got != "" { // from one icon to the next
		t.Errorf("on the ×: %q", got)
	}
	if got := move(flag.X-1, flag.Y); got != normal {
		t.Errorf("beside it: %q", got)
	}
	// A card's name and its row are not icons.
	if got := move(flag.X-6, flag.Y); got != "" {
		t.Errorf("on the name: %q", got)
	}
	// Under a dialog nothing is clicked on but its buttons.
	move(flag.X, flag.Y)
	press(w, keyD)
	if w.dialog == nil {
		t.Fatal("no dialog")
	}
	if got := move(flag.X, flag.Y); got != normal {
		t.Errorf("under a dialog: %q", got)
	}
}

func TestPointerIsAHandOverTheIconsOfTabs(t *testing.T) {
	w, opened := testWorkspace()
	withTabs(w, opened, "a", "b")
	l := labelAt(t, w, 1)
	end, y := l.x+l.width(), w.layout().tabs.Y
	hand := ansi.SetPointerShape(handPointer)
	for _, x := range []int{end - 4, end - 2} {
		w.shape = ""
		if got := shapeAsked(t, w.pointer(tea.Mouse{X: x, Y: y})); got != hand {
			t.Errorf("at %d of the tab ending at %d: %q", x, end, got)
		}
	}
	w.shape = ""
	if got := shapeAsked(t, w.pointer(tea.Mouse{X: end - 6, Y: y})); got != "" {
		t.Errorf("on the name: %q", got)
	}
}
