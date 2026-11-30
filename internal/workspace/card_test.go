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
	if got := about(); !strings.Contains(got, "… · 5 tabs ● ● ") {
		t.Errorf("two agents: %q", got)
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
