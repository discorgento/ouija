// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/sahilm/fuzzy"

	"github.com/discorgento/ouija/engine"
	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/theme"
)

// Peek is a card over the screen to look at a file and leave: a field that
// finds it, the files the terminal just named first, and the file beside them.
// The terminals under it keep their size, and esc gives the keys back.

const (
	maxIndexed  = 20000 // files of a project that are searched
	maxFound    = 200   // matches listed
	maxMentions = 8     // files of the terminal listed
	scanLines   = 1500  // of its output, looked in for them
	indexFor    = 3 * time.Second
)

// peek is the card, while it is open.
type peek struct {
	input textinput.Model
	root  string // the folder of the project
	dir   string // that of the terminal, which its paths may start from
	index []string
	ready bool // the index is in

	output []string  // what the terminal showed when it opened
	items  []peekRow // the list
	sel    int       // the one marked
	top    int       // the first row of the list in sight
	read   bool      // the file has the whole card
	said   string    // what opening it outside came to
	// shownSel is the one marked when the list was last drawn.
	shownSel int

	viewer                       // the file marked
	colors map[string]coloredMsg // of those seen, by path
}

// peekRow is a row of the list: a file or a folder, or the heading of those
// under it.
type peekRow struct {
	heading string
	path    string
	line    int // the line the terminal named, or the one asked for
	dir     bool
	up      bool  // the way back to the folder above
	marks   []int // the letters of the path that were found, by byte
}

// peekIndexMsg brings the files of a project.
type peekIndexMsg struct {
	root  string
	files []string
}

func indexFiles(root string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), indexFor)
		defer cancel()
		files, _ := engine.ProjectFiles(ctx, root, maxIndexed) // what it got in time
		return peekIndexMsg{root, files}
	}
}

// openPeek opens the card over the selected project, or over the folder ouija
// started in.
func (w *workspace) openPeek() tea.Cmd {
	root, dir := w.dir, w.dir
	var output []string
	if p := w.selected(); p != nil {
		t := w.focused()
		root, dir = p.dir(), t.dir
		if h, ok := t.pane.(historyPane); ok {
			output, _, _ = h.History()
		}
		if s, ok := t.pane.(screenPane); ok && output == nil {
			output = s.Screen() // a program with the whole screen keeps no history
		}
		output = slices.Clone(output[max(len(output)-scanLines, 0):])
	}
	input := textinput.New()
	input.Prompt = w.icons.find + " "
	input.Placeholder = "file name, or folder/ to browse"
	styles := input.Styles()
	styles.Focused.Prompt = paint(theme.Lavender)
	styles.Focused.Text = paint(theme.Bright)
	styles.Focused.Placeholder = paint(theme.Muted)
	styles.Cursor.Color = theme.Lavender
	input.SetStyles(styles)
	w.peek = &peek{input: input, root: root, dir: dir, output: output}
	w.fitPeek()
	focus := w.peek.input.Focus()
	w.listPeek()
	return tea.Batch(focus, indexFiles(root))
}

func (w *workspace) closePeek() { w.peek = nil }

// fitPeek gives the field the room the card has for it.
func (w *workspace) fitPeek() {
	a := w.peekAreas()
	w.peek.input.SetWidth(max(a.card.W-8-closeWidth, 1))
	w.peek.input.SetCursor(w.peek.input.Position())
}

func (w *workspace) indexPeek(msg peekIndexMsg) {
	if p := w.peek; p != nil && p.root == msg.root {
		p.index, p.ready = msg.files, true
		w.listPeek()
	}
}

// asked splits what was typed from the line asked for after a colon.
func asked(query string) (string, int) {
	if i := strings.LastIndexByte(query, ':'); i >= 0 {
		if n, err := strconv.Atoi(query[i+1:]); err == nil || i == len(query)-1 {
			return query[:i], n
		}
	}
	return query, 0
}

// listPeek makes the list for what was typed and shows the first of it.
func (w *workspace) listPeek() {
	p := w.peek
	// The list is made of slashes: the ones of Windows count too.
	query, number := asked(filepath.ToSlash(strings.TrimSpace(p.input.Value())))
	p.items, p.sel, p.top, p.said = p.items[:0], 0, 0, ""
	switch dir, rest, browsing := w.browsed(query); {
	case query == "":
		if named := p.mentions(); len(named) > 0 {
			p.items = append(append(p.items, peekRow{heading: "IN THE TERMINAL"}), named...)
			p.items = append(p.items, peekRow{heading: "PROJECT"})
		}
		p.items = append(p.items, folderRows(p.root)...)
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
			p.items = append(p.items, peekRow{heading: w.rel(dir) + "/"},
				peekRow{path: filepath.Dir(dir), dir: true, up: true})
			first = len(p.items)
		}
		p.items = append(p.items, rows...)
		if number == 0 && len(rows) > 0 {
			p.markPeek(first, 1)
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
	p.markPeek(0, 1)
}

// browsed is the folder typed up to its last slash, if there is one, and what
// was typed after it.
func (w *workspace) browsed(query string) (dir, rest string, ok bool) {
	query = filepath.ToSlash(query)
	i := strings.LastIndexByte(query, '/')
	if i < 0 {
		return "", "", false
	}
	dir = w.peek.resolve(query[:i+1], w.home)
	info, err := os.Stat(dir)
	return dir, query[i+1:], err == nil && info.IsDir()
}

// resolve is a path typed or printed, from the project's folder.
func (p *peek) resolve(path, home string) string {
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
func (p *peek) search(query string) (rows []peekRow) {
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
		switch info, err := os.Stat(path); { // a link counts as what it leads to
		case err == nil && info.IsDir():
			rows = append(rows, peekRow{path: path, dir: true})
		default:
			files = append(files, peekRow{path: path})
		}
	}
	rows = append(rows, files...)
	return rows[:min(len(rows), maxEntries)]
}

// named matches what may be a path in a line of output, with the line after it.
var named = regexp.MustCompile(`(~?/?[\p{L}\p{N}_.@+\-]+(?:/[\p{L}\p{N}_.@+\-]+)*)(?::(\d+))?`)

// mentions are the files the terminal named, the latest first.
func (p *peek) mentions() (rows []peekRow) {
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
func (p *peek) current() (peekRow, bool) {
	if p.sel < len(p.items) && p.items[p.sel].heading == "" {
		return p.items[p.sel], true
	}
	return peekRow{}, false
}

// markPeek marks the row at i, or the next one by the step that is not a
// heading, and shows it.
func (p *peek) markPeek(i, by int) {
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
	p.show(r.path, r.line)
}

// listFolder lists a folder, as if it was typed.
func (w *workspace) listFolder(dir string) {
	p, typed := w.peek, ""
	if dir != p.root {
		typed = strings.TrimSuffix(w.rel(dir), "/") + "/"
	}
	p.input.SetValue(typed)
	p.input.CursorEnd()
	w.listPeek()
}

// upPeek goes to the folder above the one listed, with the one left marked.
func (w *workspace) upPeek() {
	p := w.peek
	dir, _, ok := w.browsed(p.input.Value())
	if !ok || dir == filepath.Dir(dir) {
		return
	}
	w.listFolder(filepath.Dir(dir))
	if i := slices.IndexFunc(p.items, func(r peekRow) bool { return r.path == dir && !r.up }); i >= 0 {
		p.markPeek(i, 1)
	}
}

// openPicked hands what is marked, or the folder it is in, to the system's app.
func (w *workspace) openPicked(folder bool) {
	p := w.peek
	r, ok := p.current()
	if !ok {
		return
	}
	path := r.path
	switch {
	case folder && !r.dir:
		path = filepath.Dir(path)
	case wouldRun(path, runtime.GOOS):
		p.said = "It could run: not opened. Try its folder."
		return
	}
	if err := w.openOutside(path); err != nil {
		p.said = "No app to open it with."
		return
	}
	p.said = "Opened outside ouija."
}

// enterPeek goes into the folder marked. A file shows beside the list, and only
// where there is no room for that does it take the card.
func (w *workspace) enterPeek() {
	p := w.peek
	r, ok := p.current()
	switch {
	case !ok:
	case r.up:
		w.upPeek()
	case r.dir:
		w.listFolder(r.path)
	case w.peekAreas().code.W == 0:
		p.read = true
	}
}

// peekKey takes the keys while the card is open.
func (w *workspace) peekKey(msg tea.KeyPressMsg) tea.Cmd {
	p := w.peek
	msg.Mod &^= lockMods
	page := max(w.peekAreas().code.H-1, 1)
	switch key := msg.String(); {
	case key == "esc" && p.read:
		p.read = false
	case key == "esc", key == "ctrl+q", key == "ctrl+c":
		w.closePeek()
	case key == "ctrl+o":
		return w.askEditor()
	case key == "enter": // what is marked goes to the agent
		if r, ok := p.current(); ok && r.up {
			w.upPeek()
		} else {
			w.tellAgent()
		}
	case key == "pgup":
		p.at -= page
	case key == "pgdown":
		p.at += page
	case p.read:
		switch key {
		case "up", "k":
			p.at--
		case "down", "j":
			p.at++
		case "space":
			p.at += page
		case "home", "g":
			p.at = 0
		case "end", "G":
			p.at = len(p.wrapped)
		case "q", "left", "backspace":
			p.read = false
		}
	case key == "up", key == "ctrl+p":
		p.markPeek(p.sel-1, -1)
	case key == "down", key == "ctrl+n":
		p.markPeek(p.sel+1, 1)
	case key == "tab", key == "right" && w.atFolder():
		w.enterPeek()
	case (key == "left" || key == "backspace" && strings.HasSuffix(filepath.ToSlash(p.input.Value()), "/")) && w.atFolder():
		w.upPeek()
	default:
		return w.editPeek(msg)
	}
	return nil
}

// atFolder reports whether the arrows move among folders: with nothing typed
// that they would move over.
func (w *workspace) atFolder() bool {
	value := filepath.ToSlash(w.peek.input.Value())
	return w.peek.input.Position() == len([]rune(value)) && (value == "" || strings.HasSuffix(value, "/"))
}

// editPeek hands a message to the field, and lists again for what it changed.
func (w *workspace) editPeek(msg tea.Msg) (cmd tea.Cmd) {
	p := w.peek
	before := p.input.Value()
	p.input, cmd = p.input.Update(msg)
	if p.input.Value() != before {
		p.read = false
		w.listPeek()
	}
	return cmd
}

// markLine marks the line clicked, on that row of the file in sight, or takes
// the mark off the one that has it.
func (w *workspace) markLine(row int) {
	p := w.peek
	r, ok := p.current()
	if n := p.at + row; ok && !r.dir && n < len(p.wrapped) {
		if line := p.wrapped[n].line; line != p.mark {
			p.mark = line
		} else {
			p.mark = 0
		}
	}
}

// tellAgent types where the file or folder marked is, with the line marked, into
// the agent of the tab, for the user to ask about it. Nothing is submitted: that
// Enter is theirs.
func (w *workspace) tellAgent() {
	p := w.peek
	r, ok := p.current()
	if !ok || r.up {
		return
	}
	t := w.agentHere()
	if t == nil {
		p.said = "No agent in this tab: start claude, codex or another."
		return
	}
	name := r.path
	if rel, err := filepath.Rel(t.dir, r.path); err == nil && filepath.IsLocal(rel) {
		name = rel
	}
	// A name is a file's to choose: one with a new line would submit by itself.
	if termsafe.Clean(name) != name || strings.ContainsAny(name, "\r\n\t") {
		p.said = "Its name cannot be typed safely."
		return
	}
	switch {
	case r.dir:
		name = filepath.Clean(name) + string(filepath.Separator)
	case p.mark > 0:
		name += ":" + strconv.Itoa(p.mark)
	}
	name += " "
	w.closePeek()
	w.typing = true
	t.write(name)
	t.pane.Paste(name)
}

// agentHere is the agent in focus, or else one beside it in the tab, which takes
// the focus; nil with none.
func (w *workspace) agentHere() *terminal {
	p := w.selected()
	if p == nil {
		return nil
	}
	tab := p.current()
	if t := tab.current(); isAgent(t) {
		return t
	}
	for i, t := range tab.terms {
		if isAgent(t) {
			tab.focus = i
			return t
		}
	}
	return nil
}

// peekMouse acts on the card; a click away from it closes it.
func (w *workspace) peekMouse(msg tea.MouseMsg) tea.Cmd {
	p, m, a := w.peek, msg.Mouse(), w.peekAreas()
	switch msg.(type) {
	case tea.MouseWheelMsg:
		by := 0
		switch m.Button {
		case tea.MouseWheelUp:
			by = -3
		case tea.MouseWheelDown:
			by = 3
		}
		switch {
		case a.list.has(m.X, m.Y):
			p.top = max(min(p.top+by, len(p.items)-a.list.H), 0)
		case a.code.has(m.X, m.Y):
			p.at += by
		}
	case tea.MouseClickMsg:
		if m.Button != tea.MouseLeft {
			return nil
		}
		switch {
		case !a.card.has(m.X, m.Y), a.close.has(m.X, m.Y):
			w.closePeek()
		case a.back.has(m.X, m.Y):
			p.read = false
		case a.send.has(m.X, m.Y):
			w.tellAgent()
		case a.open.has(m.X, m.Y):
			return w.askEditor()
		case a.folder.has(m.X, m.Y):
			w.openPicked(true)
		case a.code.has(m.X, m.Y):
			w.markLine(m.Y - a.code.Y)
		case a.list.has(m.X, m.Y):
			i := p.top + m.Y - a.list.Y
			if i >= len(p.items) || p.items[i].heading != "" {
				return nil
			}
			p.markPeek(i, 1)
			w.enterPeek() // a folder opens at once
		}
	}
	return nil
}

// peekHand reports whether the cell at x, y is clicked on while it is open.
func (w *workspace) peekHand(x, y int) bool {
	a, p := w.peekAreas(), w.peek
	i := p.top + y - a.list.Y
	return a.close.has(x, y) || a.back.has(x, y) || a.send.has(x, y) || a.open.has(x, y) || a.folder.has(x, y) ||
		a.list.has(x, y) && i < len(p.items) && p.items[i].heading == ""
}
