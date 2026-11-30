package workspace

import (
	"image/color"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/theme"
)

// Each agent takes its color from its name. The best known ones must not share
// it.
func TestAgentColors(t *testing.T) {
	seen := map[color.Color]string{}
	for _, name := range []string{"claude", "codex", "opencode", "gemini"} {
		c := kindColor(name)
		if other, taken := seen[c]; taken {
			t.Errorf("%s and %s share a color", name, other)
		}
		if c == theme.Lavender || c != kindColor(name) {
			t.Errorf("%s: color %v", name, c)
		}
		seen[c] = name
	}
	if got := kindColor("vim"); got != theme.Lavender {
		t.Errorf("vim: color %v", got)
	}
}

// edgeOf is the top of a selected card's border in that color.
func edgeOf(c color.Color, width int) string {
	return paint(c).Render("╭" + strings.Repeat("─", width-4) + "╮")
}

func TestCardBorderFollowsTheFocusedAgent(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyS, keyCtrlQ)
	(*opened)[0].command, (*opened)[1].command = "claude", "opencode"
	width := w.layout().side.W
	check := func(c color.Color) {
		t.Helper()
		w.View()
		if top := w.card(0, listRow, width)[0]; !strings.Contains(top, edgeOf(c, width)) {
			t.Errorf("border %q", top)
		}
	}
	check(kindColor("opencode"))
	press(w, keyTab)
	check(kindColor("claude"))
	(*opened)[0].command = "vim"
	check(theme.Lavender)
	(*opened)[0].command, (*opened)[0].exited = "claude", true
	check(theme.Lavender)
}

func TestCardShowsADotForEachAgent(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter)
	for range 4 {
		press(w, keyCtrlQ, keyT)
	}
	branch := strings.Repeat("long-", 10)
	repo := t.TempDir()
	write(t, filepath.Join(repo, ".git", "HEAD"), "ref: refs/heads/"+branch+"\n")
	for _, p := range *opened {
		p.dir = repo
	}
	about := func() string {
		w.View()
		return ansi.Strip(w.card(0, listRow, 30)[2])
	}
	if got := about(); strings.Contains(got, "●") {
		t.Errorf("dots with no agent: %q", got)
	}
	(*opened)[0].command, (*opened)[1].command = "claude", "codex"
	if got := about(); !strings.Contains(got, "… ● ● ") {
		t.Errorf("two agents: %q", got)
	}
	if name := ansi.Strip(w.card(0, listRow, 30)[1]); !strings.Contains(name, "5 tabs × ") {
		t.Errorf("name line: %q", name)
	}
	row := w.card(0, listRow, 30)[2]
	if want := paint(kindColor("claude")).Render("●") + " " + paint(kindColor("codex")).Render("●"); !strings.Contains(row, want) {
		t.Errorf("colors: %q", row)
	}
	for _, p := range *opened {
		p.command = "claude"
	}
	if got := about(); !strings.Contains(got, " ● ● ● ● +1 ") {
		t.Errorf("five agents: %q", got)
	}
	w.cursor, w.typing = 0, false
	if got := about(); !strings.Contains(got, "● ● ● ● +1") {
		t.Errorf("unselected: %q", got)
	}
}

// The cards sit close together, and the border of the selected one goes over
// the rows it shares with its neighbors.
func TestCardsShareTheRowsBetweenThem(t *testing.T) {
	w, _ := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyN, keyCtrlQ, keyN, keyCtrlQ, keyUp)
	rows := strings.Split(text(w), "\n")
	for row, want := range map[int]string{
		listRow + 1:              "● start",
		listRow + cardRows:       "╭", // the second one is selected
		listRow + cardRows + 1:   "│ ● start",
		listRow + 2*cardRows:     "╰",
		listRow + 2*cardRows + 1: "● start",
	} {
		if !strings.Contains(rows[row], want) {
			t.Errorf("row %d misses %q:\n%s", row, want, text(w))
		}
	}
	// The mouse over the next one does not take the shared row.
	w.mouseAt = Rect{3, listRow + 2*cardRows + 1, 1, 1}
	if got := strings.Split(text(w), "\n")[listRow+2*cardRows]; !strings.Contains(got, "╰") {
		t.Errorf("shared row %q", got)
	}
	click(w, 6, listRow+2*cardRows+1)
	if w.cursor != 3 {
		t.Errorf("cursor %d", w.cursor)
	}
}

func TestHomeCardSaysItOnce(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter, keyCtrlQ)
	(*opened)[0].dir = w.home
	w.View()
	if got := ansi.Strip(w.card(0, listRow, 30)[2]); strings.Contains(got, "~") || !strings.Contains(got, "home folder") {
		t.Errorf("detail %q", got)
	}
}

// The mouse over a card lights its two rows whole, and draws no border, which
// the selected neighbor's would cut.
func TestHoveredCardIsLit(t *testing.T) {
	w, opened := testWorkspace()
	press(w, keyEnter, keyCtrlQ, keyN, keyCtrlQ, keyUp) // the first is selected
	(*opened)[1].command = "claude"
	w.View()
	const width = 30
	y := listRow + cardRows
	plain := w.card(1, y, width)
	w.mouseAt = Rect{3, y + 1, 1, 1}
	lit := w.card(1, y, width)
	if lit[0] != "" || lit[3] != "" {
		t.Errorf("a border: %q, %q", lit[0], lit[3])
	}
	for _, i := range []int{1, 2} {
		if got, want := ansi.Strip(lit[i]), ansi.Strip(plain[i]); got != want {
			t.Errorf("row %d moved: %q, was %q", i, got, want)
		}
		// Every cell inside the margin has the background.
		cells := ansi.Cut(lit[i], 1, width-1)
		for x := range ansi.StringWidth(cells) {
			if cell := ansi.Cut(lit[i], 1+x, 2+x); !strings.Contains(cell, "48;2;44;38;72") {
				t.Errorf("row %d, cell %d is not lit: %q", i, x+1, cell)
				break
			}
		}
	}
	// The selected card keeps its border under the mouse.
	w.mouseAt = Rect{3, listRow + 1, 1, 1}
	if got := w.card(0, listRow, width); got[0] == "" || strings.Contains(got[1], "48;2;44;38;72") {
		t.Errorf("selected: %q", got)
	}
}
