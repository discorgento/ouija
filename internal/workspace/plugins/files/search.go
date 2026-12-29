// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/sahilm/fuzzy"
)

// asked splits what was typed from the line asked for after a colon.
func asked(query string) (string, int) {
	if i := strings.LastIndexByte(query, ':'); i >= 0 {
		if n, err := strconv.Atoi(query[i+1:]); err == nil || i == len(query)-1 {
			return query[:i], n
		}
	}
	return query, 0
}

// list makes the list for what was typed and shows the first of it.
func (p *Card) list() {
	if p.content != nil {
		p.contentList()
		return
	}
	// The list is made of slashes: the ones of Windows count too.
	query, number := asked(filepath.ToSlash(strings.TrimSpace(p.input.Value())))
	p.items, p.sel, p.top, p.said = p.items[:0], 0, 0, ""
	switch dir, rest, browsing := p.browsed(query); {
	case query == "":
		if named := p.mentions(); len(named) > 0 {
			p.items = append(append(p.items, peekRow{heading: "IN THE TERMINAL"}), named...)
			p.items = append(p.items, peekRow{heading: "PROJECT"})
		}
		budget := maxEntries
		p.items = append(p.items, p.treeRows(p.root, 0, &budget)...)
	case browsing:
		rows := folderRows(dir)
		if rest != "" {
			names := make([]string, len(rows))
			for i, r := range rows {
				names[i] = filepath.Base(r.path)
			}
			var found []peekRow
			for _, m := range fuzzy.Find(rest, names) {
				found = append(found, rows[m.Index])
			}
			rows = found
		}
		first := 0
		// The folder typed, and the way out of it.
		if dir != p.root {
			p.items = append(p.items, peekRow{heading: p.rel(dir) + "/"},
				peekRow{path: filepath.Dir(dir), dir: true, up: true})
			first = len(p.items)
		}
		p.items = append(p.items, rows...)
		if number == 0 && len(rows) > 0 {
			p.markRow(first, 1)
			return
		}
	default:
		p.items = p.search(query)
	}
	if number > 0 {
		for i := range p.items {
			p.items[i].line = number
		}
	}
	p.markRow(0, 1)
}

// browsed is the folder typed up to its last slash, if there is one, and what
// was typed after it.
func (p *Card) browsed(query string) (dir, rest string, ok bool) {
	query = filepath.ToSlash(query)
	i := strings.LastIndexByte(query, '/')
	if i < 0 {
		return "", "", false
	}
	dir = p.resolve(query[:i+1], p.host.Home())
	info, err := os.Stat(dir)
	return dir, query[i+1:], err == nil && info.IsDir()
}

// resolve is a path typed or printed, from the project's folder.
func (p *Card) resolve(path, home string) string {
	switch {
	case path == "~" || strings.HasPrefix(path, "~/"):
		return filepath.Join(home, strings.TrimPrefix(path, "~"))
	case filepath.IsAbs(path):
		return filepath.Clean(path)
	}
	return filepath.Join(p.root, path)
}

// search finds query among the files of the project, by name first and then by
// the whole path, the letters in order but not side by side.
func (p *Card) search(query string) (rows []peekRow) {
	seen := map[string]bool{}
	add := func(rel string, line int, marks []int) {
		path := filepath.Join(p.root, rel)
		if !seen[path] && len(rows) < maxFound {
			seen[path] = true
			rows = append(rows, peekRow{path: path, line: line, marks: marks})
		}
	}
	names := make([]string, len(p.index))
	for i, f := range p.index {
		names[i] = f[strings.LastIndexByte(f, '/')+1:]
	}
	for _, m := range fuzzy.Find(query, names) {
		rel := p.index[m.Index]
		marks := slices.Clone(m.MatchedIndexes)
		for i := range marks {
			marks[i] += len(rel) - len(m.Str)
		}
		add(rel, 0, marks)
		if len(rows) == maxFound {
			break
		}
	}
	for _, m := range fuzzy.Find(query, p.index) {
		add(m.Str, 0, m.MatchedIndexes)
	}
	return rows
}

// folderRows lists a folder, its folders first.
func folderRows(dir string) (rows []peekRow) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var files []peekRow
	for _, e := range entries {
		if e.Name() == ".git" {
			continue
		}
		path := filepath.Join(dir, e.Name())
		isDir := e.IsDir()
		if e.Type()&os.ModeSymlink != 0 { // a link counts as what it leads to
			info, err := os.Stat(path)
			isDir = err == nil && info.IsDir()
		}
		if isDir {
			rows = append(rows, peekRow{path: path, dir: true})
		} else {
			files = append(files, peekRow{path: path})
		}
		if len(rows)+len(files) >= maxEntries {
			break
		}
	}
	rows = append(rows, files...)
	return rows[:min(len(rows), maxEntries)]
}

// named matches what may be a path in a line of output, with the line after it.
var named = regexp.MustCompile(`(~?/?[\p{L}\p{N}_.@+\-]+(?:/[\p{L}\p{N}_.@+\-]+)*)(?::(\d+))?`)

// mentions are the files the terminal named, the latest first.
func (p *Card) mentions() (rows []peekRow) {
	home, _ := os.UserHomeDir()
	byName := map[string]string{} // the files of a name only one has
	for _, f := range p.index {
		name := f[strings.LastIndexByte(f, '/')+1:]
		if _, twice := byName[name]; twice {
			byName[name] = ""
		} else {
			byName[name] = f
		}
	}
	seen, tried := map[string]bool{}, map[string]bool{}
	for i := len(p.output) - 1; i >= 0 && len(rows) < maxMentions; i-- {
		found := named.FindAllStringSubmatch(p.output[i], -1)
		for j := len(found) - 1; j >= 0 && len(rows) < maxMentions; j-- {
			token, number := strings.TrimRight(found[j][1], "."), found[j][2]
			if !strings.ContainsAny(token, "./") || tried[token+":"+number] {
				continue
			}
			if len(tried) >= maxTried {
				return rows
			}
			tried[token+":"+number] = true
			places := []string{p.resolve(token, home)}
			if !filepath.IsAbs(token) && !strings.HasPrefix(token, "~") {
				places = []string{filepath.Join(p.dir, token), places[0]}
				if rel := byName[token]; rel != "" {
					places = append(places, filepath.Join(p.root, rel))
				}
			}
			for _, path := range places {
				if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
					if !seen[path] {
						seen[path] = true
						line, _ := strconv.Atoi(number)
						rows = append(rows, peekRow{path: path, line: line})
					}
					break
				}
			}
		}
	}
	return rows
}

// current is the row marked.
func (p *Card) current() (peekRow, bool) {
	if p.sel < len(p.items) && p.items[p.sel].heading == "" {
		return p.items[p.sel], true
	}
	return peekRow{}, false
}

// markRow marks the row at i, or the next one by the step that is not a
// heading, and shows it.
func (p *Card) markRow(i, by int) {
	for ; i >= 0 && i < len(p.items); i += by {
		if p.items[i].heading == "" {
			p.sel = i
			break
		}
	}
	r, ok := p.current()
	if !ok || r.dir {
		p.show("", 0)
		return
	}
	// Another line found in the file shown: it is not read again.
	if r.hit != nil && r.path == p.path && !p.editing {
		p.mark, p.place, p.pick = r.line, true, selection{}
		return
	}
	p.show(r.path, r.line)
}

// listFolder lists a folder, as if it was typed.
func (p *Card) listFolder(dir string) {
	typed := ""
	if dir != p.root {
		typed = strings.TrimSuffix(p.rel(dir), "/") + "/"
	}
	p.input.SetValue(typed)
	p.input.CursorEnd()
	p.list()
}

// up goes to the folder above the one listed, with the one left marked.
func (p *Card) up() {
	dir, _, ok := p.browsed(p.input.Value())
	if !ok || dir == filepath.Dir(dir) {
		return
	}
	p.listFolder(filepath.Dir(dir))
	if i := slices.IndexFunc(p.items, func(r peekRow) bool { return r.path == dir && !r.up }); i >= 0 {
		p.markRow(i, 1)
	}
}
