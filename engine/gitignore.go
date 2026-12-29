// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package engine

import (
	"bufio"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// The .gitignore rules of a project, read without git: a search must work
// where there is none, and running it in a repository not trusted can run
// what its config names.

const (
	maxIgnoreFile  = 256 << 10 // bytes of a .gitignore that are read
	maxIgnoreRules = 5000      // of all of them together
)

type ignoreRule struct {
	re              *regexp.Regexp
	negate, dirOnly bool
}

// ignoreSet holds the rules by the folder they come from, relative to the top
// of the repository and with slashes: "" for the top.
type ignoreSet struct {
	top    string // the folder of the repository, or of the project without one
	prefix string // the project's folder from there, ending in a slash unless ""
	rules  map[string][]ignoreRule
	count  int
}

// newIgnoreSet reads the rules that apply to the whole project at rootAbs: the
// repository's own excludes and the .gitignore files above the project.
func newIgnoreSet(rootAbs string) *ignoreSet {
	s := &ignoreSet{top: rootAbs, rules: map[string][]ignoreRule{}}
	gitDir := ""
	for dir := rootAbs; ; dir = filepath.Dir(dir) {
		if found := ignoreGitDir(dir); found != "" {
			s.top, gitDir = dir, found
			break
		}
		if filepath.Dir(dir) == dir {
			break
		}
	}
	if rel, err := filepath.Rel(s.top, rootAbs); err == nil && rel != "." {
		s.prefix = filepath.ToSlash(rel) + "/"
	}
	if gitDir != "" {
		s.load("", filepath.Join(gitDir, "info", "exclude"))
	}
	// The folders from the top down to the project's parent: the project's own
	// file and those under it are read as the walk gets to them.
	base := ""
	for _, name := range strings.Split(strings.TrimSuffix(s.prefix, "/"), "/") {
		if name == "" {
			break
		}
		s.load(base, filepath.Join(s.top, filepath.FromSlash(base), ".gitignore"))
		base = path.Join(base, name)
	}
	return s
}

// ignoreGitDir is the git folder of the repository that starts at dir, or "".
func ignoreGitDir(dir string) string {
	at := filepath.Join(dir, ".git")
	info, err := os.Lstat(at)
	switch {
	case err != nil:
		return ""
	case info.IsDir():
		return at
	case !info.Mode().IsRegular():
		return ""
	}
	// A worktree or a submodule: the file says where the folder is, and that
	// one where the excludes shared by the worktrees are.
	line := firstLine(at)
	target, ok := strings.CutPrefix(line, "gitdir:")
	if !ok {
		return ""
	}
	gitDir := strings.TrimSpace(target)
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(dir, gitDir)
	}
	if common := firstLine(filepath.Join(gitDir, "commondir")); common != "" {
		if !filepath.IsAbs(common) {
			common = filepath.Join(gitDir, common)
		}
		return common
	}
	return gitDir
}

func firstLine(name string) string {
	data := readRegular(name, 4096)
	line, _, _ := strings.Cut(string(data), "\n")
	return strings.TrimSpace(line)
}

// readRegular is the start of a regular file, or nil: a link is not followed,
// as git does not for these files, and a pipe would be waited on for ever.
func readRegular(name string, limit int64) []byte {
	info, err := os.Lstat(name)
	if err != nil || !info.Mode().IsRegular() {
		return nil
	}
	f, err := os.OpenFile(name, os.O_RDONLY|openNonblock, 0)
	if err != nil {
		return nil
	}
	defer f.Close()
	if now, err := f.Stat(); err != nil || !os.SameFile(info, now) {
		return nil
	}
	data, _ := io.ReadAll(io.LimitReader(f, limit))
	return data
}

// load adds the rules of the file name to those of the folder base.
func (s *ignoreSet) load(base, name string) {
	data := readRegular(name, maxIgnoreFile)
	lines := bufio.NewScanner(strings.NewReader(strings.TrimPrefix(string(data), "\ufeff")))
	lines.Buffer(nil, maxIgnoreFile+1)
	for lines.Scan() && s.count < maxIgnoreRules {
		if rule, ok := parseIgnore(lines.Text()); ok {
			s.rules[base] = append(s.rules[base], rule)
			s.count++
		}
	}
}

// enter reads the .gitignore of the folder rel of the project, "" for its own,
// which is at dir.
func (s *ignoreSet) enter(rel, dir string) {
	s.load(strings.TrimSuffix(s.prefix+rel, "/"), filepath.Join(dir, ".gitignore"))
}

// ignored reports whether the entry rel of the project is left out. The rules
// of the deepest folder decide, and of one file the last that matches.
func (s *ignoreSet) ignored(rel string, dir bool) bool {
	full := s.prefix + rel
	base := full
	for base != "" {
		if i := strings.LastIndexByte(base, '/'); i >= 0 {
			base = base[:i]
		} else {
			base = ""
		}
		rules := s.rules[base]
		if len(rules) == 0 {
			continue
		}
		name := full
		if base != "" {
			name = full[len(base)+1:]
		}
		for i := len(rules) - 1; i >= 0; i-- {
			if r := rules[i]; (dir || !r.dirOnly) && r.re.MatchString(name) {
				return !r.negate
			}
		}
	}
	return false
}

// parseIgnore reads a line of a .gitignore.
func parseIgnore(line string) (rule ignoreRule, ok bool) {
	line = strings.TrimSuffix(line, "\r")
	// Spaces at the end count only when escaped.
	for strings.HasSuffix(line, " ") && !strings.HasSuffix(line, `\ `) {
		line = line[:len(line)-1]
	}
	if line == "" || line[0] == '#' {
		return rule, false
	}
	if line[0] == '!' {
		rule.negate, line = true, line[1:]
	}
	if strings.HasSuffix(line, "/") {
		rule.dirOnly, line = true, strings.TrimRight(line, "/")
	}
	// A slash anywhere ties the pattern to its folder.
	anchored := strings.Contains(line, "/")
	line = strings.TrimPrefix(line, "/")
	if line == "" {
		return rule, false
	}
	var re strings.Builder
	if foldCase {
		re.WriteString("(?i)")
	}
	re.WriteString("^")
	if !anchored {
		re.WriteString("(?:.*/)?")
	}
	globRegexp(&re, line)
	re.WriteString("$")
	compiled, err := regexp.Compile(re.String())
	if err != nil {
		return rule, false
	}
	rule.re = compiled
	return rule, true
}

// globRegexp writes the regular expression of a pattern of git: "*" and "?"
// stop at a slash, and "**" as a whole part of the path goes through folders.
func globRegexp(re *strings.Builder, glob string) {
	runes := []rune(glob)
	for i := 0; i < len(runes); i++ {
		switch c := runes[i]; c {
		case '*':
			end := i
			for end+1 < len(runes) && runes[end+1] == '*' {
				end++
			}
			whole := end > i && (i == 0 || runes[i-1] == '/') && (end+1 == len(runes) || runes[end+1] == '/')
			switch {
			case whole && end+1 == len(runes):
				re.WriteString(".*")
			case whole:
				re.WriteString("(?:.*/)?")
				end++ // the slash is in it
			default:
				re.WriteString("[^/]*")
			}
			i = end
		case '?':
			re.WriteString("[^/]")
		case '[':
			if n := classRegexp(re, runes[i:]); n > 0 {
				i += n - 1
			} else {
				re.WriteString(`\[`)
			}
		case '\\':
			if i+1 < len(runes) {
				i++
				re.WriteString(regexp.QuoteMeta(string(runes[i])))
			}
		default:
			re.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
}

// classRegexp writes the class of characters that starts p, and returns how
// many runes it takes, or 0 when it is not closed.
func classRegexp(re *strings.Builder, p []rune) int {
	i, negate := 1, false
	if i < len(p) && (p[i] == '!' || p[i] == '^') {
		i, negate = i+1, true
	}
	var body strings.Builder
	for first := true; i < len(p); first = false {
		switch c := p[i]; {
		case c == ']' && !first:
			re.WriteString("[")
			if negate {
				re.WriteString("^/")
			}
			re.WriteString(body.String() + "]")
			return i + 1
		case c == '[' && i+1 < len(p) && p[i+1] == ':':
			end := strings.Index(string(p[i:]), ":]")
			if end < 0 {
				body.WriteString(`\[`)
				i++
				continue
			}
			name := string(p[i:])[:end+2]
			body.WriteString(name)
			i += len([]rune(name))
		case c == '\\' && i+1 < len(p):
			body.WriteString(regexp.QuoteMeta(string(p[i+1])))
			i += 2
		case c == '-':
			body.WriteString("-")
			i++
		default:
			body.WriteString(regexp.QuoteMeta(string(c)))
			i++
		}
	}
	return 0
}
