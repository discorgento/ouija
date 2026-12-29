// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package engine

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

var roomy = TextLimits{Lines: 500, PerFile: 50, Files: 20000, Size: 1 << 20, Snippet: 200}

// project writes files, by their path with slashes, in a new folder.
func project(t testing.TB, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// searched is what a search found, a "path:line:count" for each line.
func searched(t *testing.T, root, term string, lim TextLimits) ([]string, TextReport) {
	t.Helper()
	var out []string
	report, err := SearchText(context.Background(), root, term, lim, func(f TextFile) {
		for _, l := range f.Lines {
			out = append(out, fmt.Sprintf("%s:%d:%d", f.Path, l.Line, l.Count))
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	return out, report
}

func TestSearchTextFindsWhateverTheCase(t *testing.T) {
	root := project(t, map[string]string{
		"a.txt":     "no\nOuija and OUIJA\r\nno\n",
		"b/c.go":    "// ouija",
		"other.txt": "nothing",
	})
	got, _ := searched(t, root, "ouiJA", roomy)
	if want := []string{"a.txt:2:2", "b/c.go:1:1"}; !slices.Equal(got, want) {
		t.Fatalf("found %q, want %q", got, want)
	}
}

func TestSearchTextLeavesOutWhatGitIgnores(t *testing.T) {
	root := project(t, map[string]string{
		".git/config":           "needle",
		".git/info/exclude":     "excluded.txt\n",
		".gitignore":            "# c\n*.log\n!keep.log\n/top.txt\nbuild/\ndocs/**/draft?.md\nfile[0-9].txt\n\\#hash\n",
		"sub/.gitignore":        "local.txt\n!again.log\n",
		"excluded.txt":          "needle",
		"a.log":                 "needle",
		"keep.log":              "needle",
		"top.txt":               "needle",
		"sub/top.txt":           "needle",
		"build/out.txt":         "needle",
		"sub/build":             "needle", // a file is not what "build/" names
		"docs/draft1.md":        "needle",
		"docs/x/y/draft2.md":    "needle",
		"docs/x/draft10.md":     "needle",
		"file7.txt":             "needle",
		"filex.txt":             "needle",
		"#hash":                 "needle",
		"sub/local.txt":         "needle",
		"local.txt":             "needle",
		"sub/again.log":         "needle",
		"node_modules/x/y.js":   "needle",
		"vendor/x/y.php":        "needle",
		"sub/vendor/z.go":       "needle",
		".env":                  "needle",
		"sub/deeper/normal.txt": "needle",
	})
	got, _ := searched(t, root, "needle", roomy)
	for i := range got {
		got[i], _, _ = strings.Cut(got[i], ":")
	}
	want := []string{"docs/x/draft10.md", "filex.txt", "keep.log", "local.txt", "sub/again.log", "sub/build", "sub/deeper/normal.txt", "sub/top.txt"}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}

	// git itself, where there is one, leaves out the same ones.
	if _, err := exec.LookPath("git"); err != nil {
		return
	}
	repo := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", repo).CombinedOutput(); err != nil {
		t.Skipf("git init: %v %s", err, out)
	}
	ignores := newIgnoreSet(root)
	for _, name := range []string{".gitignore", "sub/.gitignore"} {
		data, _ := os.ReadFile(filepath.Join(root, name))
		os.MkdirAll(filepath.Join(repo, filepath.Dir(name)), 0o700)
		os.WriteFile(filepath.Join(repo, name), data, 0o600)
	}
	ignores.enter("", root)
	ignores.enter("sub/", filepath.Join(root, "sub"))
	for _, name := range []string{"a.log", "keep.log", "top.txt", "sub/top.txt", "build/out.txt", "sub/build", "docs/draft1.md", "docs/x/y/draft2.md", "docs/x/draft10.md", "file7.txt", "filex.txt", "#hash", "sub/local.txt", "local.txt", "sub/again.log"} {
		cmd := exec.Command("git", "-C", repo, "-c", "core.excludesFile="+os.DevNull, "check-ignore", "-q", "--no-index", name)
		theirs := cmd.Run() == nil
		ours := ignores.ignored(name, false)
		if first, _, deep := strings.Cut(name, "/"); deep {
			ours = ours || ignores.ignored(first, true)
		}
		if ours != theirs {
			t.Errorf("%s: ignored %v, git says %v", name, ours, theirs)
		}
	}
}

// A project that is a folder of a repository keeps the rules above it.
func TestSearchTextReadsTheRulesAboveTheProject(t *testing.T) {
	top := project(t, map[string]string{
		".git/HEAD":          "ref: refs/heads/main\n",
		".gitignore":         "*.tmp\n/app/api/secret.txt\n",
		"app/.gitignore":     "cache/\n",
		"app/api/a.tmp":      "needle",
		"app/api/secret.txt": "needle",
		"app/api/cache/x":    "needle",
		"app/api/ok.txt":     "needle",
	})
	got, _ := searched(t, filepath.Join(top, "app", "api"), "needle", roomy)
	if want := []string{"ok.txt:1:1"}; !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
}

func TestSearchTextSkipsBinariesAndBigFiles(t *testing.T) {
	root := project(t, map[string]string{
		"bin":   "needle\x00",
		"big":   "needle" + strings.Repeat("x", 100),
		"small": "needle",
	})
	lim := roomy
	lim.Size = 50
	got, report := searched(t, root, "needle", lim)
	if want := []string{"small:1:1"}; !slices.Equal(got, want) || report.Large != 1 {
		t.Errorf("found %q with %d large, want %q with 1", got, report.Large, want)
	}
}

func TestSearchTextDoesNotFollowLinks(t *testing.T) {
	outside := project(t, map[string]string{"secret.txt": "needle", "dir/more.txt": "needle"})
	root := project(t, map[string]string{"in.txt": "needle"})
	for link, target := range map[string]string{"file": "secret.txt", "folder": "dir"} {
		if err := os.Symlink(filepath.Join(outside, target), filepath.Join(root, link)); err != nil {
			t.Skipf("no symlinks here: %v", err)
		}
	}
	// An ignore file that leads outside is not read either.
	if err := os.Symlink(filepath.Join(outside, "secret.txt"), filepath.Join(root, ".gitignore")); err != nil {
		t.Fatal(err)
	}
	got, _ := searched(t, root, "needle", roomy)
	if want := []string{"in.txt:1:1"}; !slices.Equal(got, want) {
		t.Errorf("found %q, want %q", got, want)
	}
}

func TestSearchTextStopsAtItsLimits(t *testing.T) {
	files := map[string]string{}
	for i := range 5 {
		files[fmt.Sprintf("f%d", i)] = strings.Repeat("needle\n", 4)
	}
	root := project(t, files)
	for _, c := range []struct {
		lines, perFile, files, found int
		full, tooMany                bool
	}{
		{lines: 100, perFile: 100, files: 100, found: 20},
		{lines: 100, perFile: 3, files: 100, found: 15},
		{lines: 6, perFile: 4, files: 100, found: 6, full: true},
		{lines: 8, perFile: 4, files: 100, found: 8, full: true},
		{lines: 20, perFile: 4, files: 100, found: 20},
		{lines: 100, perFile: 100, files: 2, found: 8, tooMany: true},
	} {
		lim := roomy
		lim.Lines, lim.PerFile, lim.Files = c.lines, c.perFile, c.files
		got, report := searched(t, root, "needle", lim)
		if len(got) != c.found || report.Full != c.full || report.TooMany != c.tooMany {
			t.Errorf("%+v: %d lines, %+v", c, len(got), report)
		}
	}
}

func TestSearchTextStopsWhenCanceled(t *testing.T) {
	root := project(t, map[string]string{"a": "needle", "b": "needle", "c": "needle"})
	ctx, cancel := context.WithCancel(context.Background())
	found := 0
	_, err := SearchText(ctx, root, "needle", roomy, func(TextFile) { found++; cancel() })
	if found != 1 || err != context.Canceled {
		t.Errorf("%d found, %v", found, err)
	}
}

func TestSearchTextOutlivesAPanic(t *testing.T) {
	real := readText
	t.Cleanup(func() { readText = real })
	readText = func(data []byte) string {
		if string(data) == "boom" {
			panic("boom")
		}
		return real(data)
	}
	root := project(t, map[string]string{"a": "boom", "b": "needle"})
	got, report := searched(t, root, "needle", roomy)
	if len(got) != 1 || report.Failed != 1 {
		t.Errorf("found %q, %d failed", got, report.Failed)
	}
}

// The line shown has the term where it says, is short and has nothing a
// terminal would act on.
func FuzzFindLines(f *testing.F) {
	f.Add("say OUIJA and ouija", "ouija", 10)
	f.Add("\t\x1b[31m👩‍💻 漢字 needle\u202e", "needle", 4)
	f.Add(strings.Repeat("é", 300)+"İstanbul", "istanbul", 20)
	f.Add("a\u200db\uFE0F\x00\x9b", "b", 1)
	f.Fuzz(func(t *testing.T, raw, term string, most int) {
		most = 1 + abs(most)%300
		text := searchable([]byte(raw))
		want := fold(searchable([]byte(term)))
		if want == "" || strings.ContainsRune(want, '\n') {
			return
		}
		lines, _ := findLines(text, want, 10, most)
		all := strings.Split(text, "\n")
		for _, l := range lines {
			runes := []rune(l.Text)
			if l.Line < 1 || l.Line > len(all) || !strings.Contains(fold(all[l.Line-1]), want) || l.Count < 1 {
				t.Fatalf("line %d of %q", l.Line, text)
			}
			if l.Col < 0 || l.Len < 0 || l.Col+l.Len > len(runes) {
				t.Fatalf("%d+%d of %d runes", l.Col, l.Len, len(runes))
			}
			if got := fold(string(runes[l.Col : l.Col+l.Len])); !strings.HasPrefix(fold(strings.ReplaceAll(want, "\t", " ")), got) && !strings.Contains(want, "\t") {
				t.Fatalf("marked %q for %q in %q", got, want, l.Text)
			}
			if len(runes) > most+2 {
				t.Fatalf("%d runes, at most %d", len(runes), most)
			}
			if !utf8.ValidString(l.Text) || strings.ContainsAny(l.Text, "\x1b\n\t\r\x00\u202e\u009b") {
				t.Fatalf("unsafe text %q", l.Text)
			}
		}
	})
}

func abs(n int) int { return max(n, -n) }
