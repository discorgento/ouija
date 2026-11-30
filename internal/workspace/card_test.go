package workspace

import (
	"image/color"
	"testing"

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
