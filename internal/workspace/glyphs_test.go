// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// Every symbol written in the source of the workspace has a plainer one, as wide, so
// that a new one cannot be a box on the screen of somebody whose fonts lack it.
func TestEverySymbolHasAPlainerOne(t *testing.T) {
	for r, signs := range plainer {
		for _, s := range signs {
			if ansi.StringWidth(s) != ansi.StringWidth(string(r)) {
				t.Errorf("%q is not as wide as %q", s, r)
			}
		}
		if last := signs[len(signs)-1]; strings.ContainsFunc(last, func(r rune) bool { return r > 0xff }) {
			t.Errorf("%q ends in %q, which a font may lack too", r, last)
		}
	}
	seen := 0
	for _, dir := range []string{".", "../theme"} {
		err := filepath.WalkDir(dir, func(path string, _ fs.DirEntry, err error) error {
			// chords.go reads what a Mac types with Option held: nothing of it is drawn.
			if err != nil || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") ||
				filepath.Base(path) == "chords.go" || filepath.Base(path) == "glyphs.go" {
				return err
			}
			f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(f, func(n ast.Node) bool {
				l, ok := n.(*ast.BasicLit)
				if !ok || l.Kind != token.STRING && l.Kind != token.CHAR {
					return true
				}
				s, err := strconv.Unquote(l.Value)
				if err != nil {
					s = strings.Trim(l.Value, "'")
				}
				for _, r := range s {
					if basicGlyphs(r) || r >= 0xe000 && r <= 0xf8ff { // the icons are only drawn where they show
						continue
					}
					seen++
					if plainer[r] == nil {
						t.Errorf("%s: %q (%U) has no plainer symbol in glyphs.go", path, r, r)
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if seen < 30 {
		t.Fatalf("only %d symbols read from the source", seen)
	}
}

func TestOnlyDrawn(t *testing.T) {
	all := func(rune) bool { return true }
	if onlyDrawn(all) != nil || onlyDrawn(nil) != nil {
		t.Error("the screen is changed where nothing is known to be missing")
	}
	fonts := "/old.ttf\t20-7e 2580-259f 25c6\n/new.ttf\t2800-28ff\n"
	old := func(f string) bool { return f == "/old.ttf" }
	for _, c := range []struct {
		name    string
		covered func(rune) bool
		want    string
	}{
		// The fonts that came after the terminal do not count.
		{"blocks and no braille", parseCharsets(charsetsLoaded(fonts, old)), "◆  ouija ▂█ |"},
		{"braille too", parseCharsets(charsetsLoaded(fonts, func(string) bool { return true })), "◆  ouija ⣀⣿ ⠋"},
		{"letters only", parseCharsets("20-7e"), "*  ouija .# |"},
		{"a terminal that draws only its font", basicGlyphs, "*  ouija .█ |"},
	} {
		got := onlyDrawn(c.covered).Replace("🔮 ouija ⣀⣿ ⠋")
		if got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// The screen goes through it, whatever draws it.
func TestScreenHasOnlyWhatIsDrawn(t *testing.T) {
	w := newWorkspace(nil, t.TempDir(), nil)
	w.width, w.height = 100, 30
	w.drawable = onlyDrawn(parseCharsets("20-7e a0-ff"))
	for _, r := range ansi.Strip(w.View().Content) {
		if r > 0xff && plainer[r] != nil {
			t.Errorf("%q is on the screen and in no font", r)
		}
	}
}
