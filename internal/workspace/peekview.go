// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"bytes"
	"fmt"
	"image/color"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/theme"
)

// The sizes of the card: the widest and the tallest, and the narrowest that has
// the list and the file side by side.
const (
	peekSplit = 90

	maxRead    = 1 << 20   // bytes of a file that are shown
	maxColored = 256 << 10 // and highlighted
	maxEntries = 2000      // of a folder
)

// viewer is a file being read.
type viewer struct {
	path  string   // empty is none
	lines []string // safe to print and highlighted
	note  string   // why it shows none, or not all
	mark  int      // the line asked for, or 0
	at    int      // the first row in sight

	wrapped []codeRow // the lines as they fit in
	width   int       // that many columns
	place   bool      // the line asked for is still to be brought in sight
	dyed    bool      // its colors were asked for
}

// codeRow is a row of the file on screen: a line, or the rest of one too long.
type codeRow struct {
	line  int
	first bool // it starts the line
	text  string
}

// coloredMsg brings the colors of a file: those of text, which takes a while for
// a big one, so it is shown plain meanwhile.
type coloredMsg struct {
	path, text string
	lines      []string
}

// colorPeek asks for the colors of the file shown, once.
func (w *workspace) colorPeek() tea.Cmd {
	p := w.peek
	if p == nil || p.path == "" || p.dyed || len(p.lines) == 0 {
		return nil
	}
	p.dyed = true
	path, text := p.path, strings.Join(p.lines, "\n")
	if had, ok := p.colors[path]; ok && had.text == text {
		p.lines, p.width = had.lines, 0
		return nil
	}
	if len(text) > maxColored {
		return nil
	}
	return func() tea.Msg { return coloredMsg{path, text, highlightLines(path, text)} }
}

func (w *workspace) colored(msg coloredMsg) {
	p := w.peek
	if p == nil || msg.lines == nil {
		return
	}
	if p.colors == nil {
		p.colors = map[string]coloredMsg{}
	}
	p.colors[msg.path] = msg
	if p.path == msg.path && strings.Join(p.lines, "\n") == msg.text {
		p.lines, p.width = msg.lines, 0 // to be wrapped again, where it was
	}
}

// show reads the file at path, to be shown at a line.
func (v *viewer) show(path string, mark int) {
	if path == v.path && mark == v.mark {
		return
	}
	*v = viewer{path: path, mark: mark, place: mark > 0}
	if path != "" {
		v.lines, v.note = readLines(path)
	}
}

// wrap breaks the lines to fit in width columns.
func (v *viewer) wrap(width int) {
	if v.width == width {
		return
	}
	v.width, v.wrapped = width, v.wrapped[:0]
	for i, text := range v.lines {
		if ansi.StringWidth(text) > width {
			text = lipgloss.Wrap(text, width, "")
		}
		for n, part := range strings.Split(text, "\n") {
			v.wrapped = append(v.wrapped, codeRow{i + 1, n == 0, part})
		}
	}
}

// readLines is the start of a text file as lines to print, and why there are
// none or not all.
func readLines(path string) (lines []string, note string) {
	// Only a regular file is opened: reading a pipe would wait for ever.
	info, err := os.Stat(path)
	if err != nil {
		return nil, "It cannot be read."
	}
	if !info.Mode().IsRegular() {
		return nil, "Not a regular file."
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, "It cannot be read."
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxRead+1))
	if err != nil {
		return nil, "It cannot be read."
	}
	if bytes.IndexByte(data[:min(len(data), 8000)], 0) >= 0 {
		return nil, "A binary file: nothing to show."
	}
	if len(data) > maxRead {
		data, note = data[:maxRead], "Only the first 1 MB is shown."
	}
	if len(data) == 0 {
		return nil, "An empty file."
	}
	text := strings.ToValidUTF8(string(data), "�")
	text = strings.NewReplacer("\r\n", "\n", "\t", "    ").Replace(text)
	text = strings.TrimSuffix(termsafe.Clean(text), "\n")
	return strings.Split(text, "\n"), note
}

// viewStyle is the colors of a file being read: those of One Dark, which the
// editors made familiar.
var viewStyle = styles.Get("onedark")

// lexerFor is the highlighter of a file by its name, or nil. Files of settings
// that none knows are read as the language they look the most like.
func lexerFor(name string) chroma.Lexer {
	switch lower := strings.ToLower(name); {
	case lower == "go.mod" || lower == "go.work":
		return lexers.Get("go") // by its name it passes for another language
	case strings.HasSuffix(lower, ".less"):
		return lexers.Get("scss")
	case lower == ".gitignore" || lower == ".gitattributes" || lower == ".dockerignore" ||
		lower == ".npmignore" || strings.HasSuffix(lower, ".conf"):
		return lexers.Get("bash") // comments and quotes
	}
	return lexers.Match(name)
}

// guided draws a line down each level of the indentation of a row of code.
func guided(text string) string {
	plain := ansi.Strip(text)
	indent := len(plain) - len(strings.TrimLeft(plain, " "))
	if indent < 4 {
		return text
	}
	guides := strings.Repeat("│   ", indent/4) + strings.Repeat(" ", indent%4)
	return paint(border).Render(guides) + ansi.TruncateLeft(text, indent, "")
}

// highlightLines colors text by the language of path, or returns nil when none
// is known.
func highlightLines(path, text string) (lines []string) {
	lexer := lexerFor(filepath.Base(path))
	if lexer == nil {
		return nil
	}
	tokens, err := chroma.Coalesce(lexer).Tokenise(nil, text)
	if err != nil {
		return nil
	}
	for _, line := range chroma.SplitTokensIntoLines(tokens.Tokens()) {
		for i := range line {
			line[i].Value = strings.TrimSuffix(line[i].Value, "\n")
		}
		var b strings.Builder
		if formatters.TTY16m.Format(&b, viewStyle, chroma.Literator(line...)) != nil {
			return nil
		}
		lines = append(lines, b.String())
	}
	return lines
}

// diskName is a name from the disk, safe to print on one line.
func diskName(s string) string {
	return strings.NewReplacer("\n", " ", "\t", " ").Replace(termsafe.Clean(s))
}

// peekAreas are the places of the card's parts; one it does not show is empty.
type peekAreas struct {
	card, close, back Rect
	list, title, code Rect
	// send types where it is into the agent, open asks what to open the file
	// with, and folder shows where it is.
	send, open, folder Rect
}

func (w *workspace) peekAreas() (a peekAreas) {
	width, height := max(w.width, 0), max(w.height, 0)
	// It fills the room beside the sidebar, or else the whole width: stopping
	// anywhere else leaves pieces of words in sight around it.
	left := w.layout().tabs.X
	if width-left-2 < peekSplit {
		left = 0
	}
	cw, top, ch := width-left, 2, height-4
	if height < 20 {
		top, ch = 0, height
	}
	a.card = Rect{left, top, cw, ch}
	if cw < 24 || ch < 10 {
		return a
	}
	x, inner := a.card.X+1, cw-2
	a.close = Rect{x + inner - closeWidth, a.card.Y + 1, closeWidth, 1}
	// Under the field and its rule, over the rule and the line of keys.
	y, h := a.card.Y+3, ch-6
	list := 0
	switch {
	case w.peek.read:
		a.back = Rect{x, y, closeWidth, 1}
	case inner >= peekSplit:
		list = min(max(inner*34/100, 30), 48)
		a.list = Rect{x, y, list, h}
		list++
	default:
		a.list = Rect{x, y, inner, h}
		return a
	}
	a.title = Rect{x + list, y, inner - list, 1}
	if r, ok := w.peek.current(); ok && a.title.W >= 40 {
		right := a.title.X + a.title.W - 1
		place := func(label string) Rect {
			n := ansi.StringWidth(label)
			right -= n
			return Rect{right, y, n, 1}
		}
		if a.title.W >= 56 {
			a.folder = place(w.folderButton())
			right--
		}
		if !r.dir {
			a.open = place(openButton)
			right--
		}
		if !r.up {
			a.send = place(w.sendButton())
		}
	}
	a.code = Rect{x + list, y + 1, inner - list, h - 1}
	return a
}

const openButton = " ↗ open "

// sendButton says what Enter types into the agent.
func (w *workspace) sendButton() string {
	r, _ := w.peek.current()
	switch {
	case r.dir:
		return " ↵ send folder "
	case w.peek.mark > 0:
		return fmt.Sprintf(" ↵ send line %d ", w.peek.mark)
	}
	return " ↵ send file "
}

func (w *workspace) folderButton() string { return " " + w.icons.files + " folder " }

// overlayPeek draws the card over the screen.
func (w *workspace) overlayPeek(rows []string) {
	p, a := w.peek, w.peekAreas()
	if a.card.W < 24 || a.card.H < 10 {
		return
	}
	inner := a.card.W - 2
	split := a.list.W > 0 && a.code.W > 0
	edge := paint(border)
	rule := func(mid string) string {
		bar := strings.Repeat("─", inner)
		if split {
			bar = strings.Repeat("─", a.list.W) + mid + strings.Repeat("─", inner-a.list.W-1)
		}
		return bar
	}
	keys := [][2]string{{"↑↓", "choose"}, {"enter", "send to agent"}, {"→←", "folders"}, {"click", "mark a line"}, {"ctrl+o", "open"}, {"esc", "close"}}
	if p.read {
		keys = [][2]string{{"↑↓", "scroll"}, {"enter", "send to agent"}, {"ctrl+o", "open"}, {"esc", "back"}}
	}
	foot := " "
	for i, k := range keys {
		if i > 0 {
			foot += paint(theme.Muted).Render("  ·  ")
		}
		foot += paint(theme.Lavender).Bold(true).Render(k[0]) + paint(theme.Gray).Render(" "+k[1])
	}

	if p.said != "" {
		foot = " " + paint(theme.Amber).Render(p.said) + "  " + foot
	}

	var list, code []string
	if a.list.W > 0 {
		list = w.drawList(a.list)
	}
	if a.code.W > 0 {
		code = append([]string{w.peekTitle(a)}, w.drawCode(a.code)...)
	}
	lines := []string{
		line(" "+p.input.View(), inner-closeWidth, nil) + w.cross(a.close, nil),
		edge.Render(rule("┬")),
	}
	for i := range a.card.H - 6 {
		s := ""
		if list != nil {
			s += list[i]
		}
		if split {
			s += edge.Render("│")
		}
		if code != nil {
			s += code[i]
		}
		lines = append(lines, s)
	}
	lines = append(lines, edge.Render(rule("┴")), line(foot, inner, nil))
	w.overlay(rows, a.card, lines)
	// The rules reach the frame.
	for _, y := range []int{a.card.Y + 2, a.card.Y + a.card.H - 3} {
		w.put(rows, y, a.card.X, paint(theme.Lavender).Render("├"))
		w.put(rows, y, a.card.X+a.card.W-1, paint(theme.Lavender).Render("┤"))
	}
}

// rel is a path as the card shows it: from the project's folder, if in it.
func (w *workspace) rel(path string) string {
	if rel, err := filepath.Rel(w.peek.root, path); err == nil && filepath.IsLocal(rel) {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(w.path(path))
}

// peekTitle is the line over the file: where it is, and the button back to the
// list.
func (w *workspace) peekTitle(a peekAreas) string {
	p := w.peek
	s, room := " ", a.title.W-2
	if a.back.W > 0 {
		s = paint(theme.Lavender).Bold(true).Render(" "+w.icons.back+" ") + " "
		room -= closeWidth
	}
	r, ok := p.current()
	if !ok {
		return line(s, a.title.W, nil)
	}
	button := func(at Rect, label string) string {
		if w.hovered(at) {
			return w.pill(label, theme.Bright, theme.Purple)
		}
		return w.pill(label, theme.Lavender, highlight)
	}
	right := ""
	if a.send.W > 0 { // the main one, filled to stand out
		fill := color.Color(theme.Purple)
		if w.hovered(a.send) {
			fill = theme.Pink
		}
		right = w.pill(w.sendButton(), theme.Bright, fill) + " "
	}
	if a.open.W > 0 {
		right += button(a.open, openButton) + " "
	}
	if a.folder.W > 0 {
		right += button(a.folder, w.folderButton()) + " "
	}
	room -= ansi.StringWidth(right)
	if r.up {
		r.path = filepath.Clean(r.path)
	}
	dir, name := "", w.rel(r.path)
	if i := strings.LastIndexByte(name, '/'); i >= 0 {
		dir, name = name[:i+1], name[i+1:]
	}
	name = ansi.Truncate(diskName(name), room, "…")
	if left := room - ansi.StringWidth(name); dir != "" && left >= 4 {
		s += paint(theme.Muted).Render(tail(diskName(dir), left))
	}
	s += paint(theme.Bright).Bold(true).Render(name)
	return line(s, a.title.W-ansi.StringWidth(right), nil) + right
}

// drawList draws the rows of the list in sight, keeping the one marked there.
func (w *workspace) drawList(at Rect) (lines []string) {
	p := w.peek
	if p.sel != p.shownSel { // it moved: the list follows
		p.top = min(p.top, max(p.sel-1, 0))
		p.top = max(p.top, p.sel-at.H+1)
		p.shownSel = p.sel
	}
	p.top = max(min(p.top, len(p.items)-at.H), 0)
	_, _, browsing := w.browsed(p.input.Value())
	for i := range at.H {
		n := p.top + i
		if n >= len(p.items) {
			s := ""
			if len(p.items) == 0 && i == 0 {
				s = paint(theme.Muted).Render("  " + map[bool]string{true: "No file by that name.", false: "Reading the project…"}[p.ready])
			}
			lines = append(lines, line(s, at.W, nil))
			continue
		}
		r := p.items[n]
		if r.heading != "" {
			lines = append(lines, line(paint(theme.Muted).Bold(true).Render(" "+tail(diskName(r.heading), at.W-2)), at.W, nil))
			continue
		}
		var bg = highlight
		mark := ink(theme.Pink, bg).Render("▌")
		if n != p.sel {
			mark = " "
			if !w.hovered(Rect{at.X, at.Y + i, at.W, 1}) {
				bg = nil
			} else {
				mark = ink(theme.Text, bg).Render(" ")
			}
		}
		lines = append(lines, line(mark+w.listRow(r, at.W-2, browsing, bg), at.W, bg))
	}
	return lines
}

// listRow is a file or folder in the list: its name, the letters found lit, and
// after it, dimmed, the folder it is in.
func (w *workspace) listRow(r peekRow, width int, browsing bool, bg color.Color) string {
	if r.up {
		return ink(theme.Lavender, bg).Bold(true).Render(" "+w.icons.back+" ..") + ink(theme.Muted, bg).Render("  back")
	}
	rel := filepath.ToSlash(w.rel(r.path))
	start := strings.LastIndexByte(rel, '/') + 1
	icon, iconInk := w.icons.doc, ink(kindInk(r.path), bg)
	if r.dir {
		icon, iconInk = w.icons.dir, ink(theme.Lavender, bg)
	}
	s := ink(theme.Text, bg).Render(" ") + iconInk.Render(icon) + ink(theme.Text, bg).Render(" ")
	for i, c := range rel[start:] {
		style := ink(theme.Silver, bg)
		if slices.Contains(r.marks, start+i) {
			style = ink(theme.Pink, bg).Bold(true)
		}
		s += style.Render(diskName(string(c)))
	}
	if r.dir {
		s += ink(theme.Muted, bg).Render("/")
	}
	if r.line > 0 {
		s += ink(theme.Amber, bg).Render(":" + strconv.Itoa(r.line))
	}
	// The folder shows where the list is not that of one folder.
	if left := width - ansi.StringWidth(s) - 2; start > 0 && !browsing && left >= 4 {
		s += ink(theme.Muted, bg).Render("  " + tail(diskName(rel[:start-1]), left))
	}
	return ansi.Truncate(s, width+1, "…")
}

// kindInk is the color of a file's mark, by what it holds.
func kindInk(path string) color.Color {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".go", ".ts", ".tsx", ".js", ".jsx", ".py", ".rs", ".php", ".rb", ".java", ".c", ".cpp", ".h", ".sh":
		return theme.Pink
	case ".json", ".yaml", ".yml", ".toml", ".xml", ".ini", ".env", ".mod", ".sum":
		return theme.Amber
	case ".md", ".txt", ".rst":
		return softGreen
	}
	return theme.Muted
}

// drawCode draws the file marked, its long lines broken to be read whole, or
// what a folder holds.
func (w *workspace) drawCode(at Rect) (lines []string) {
	p := w.peek
	if r, ok := p.current(); ok && r.dir {
		inside := folderRows(r.path)
		for i := range at.H {
			s := ""
			if i < len(inside) {
				name := diskName(filepath.Base(inside[i].path))
				if inside[i].dir {
					name += "/"
				}
				s = paint(theme.Muted).Render("  " + name)
			}
			lines = append(lines, line(s, at.W, nil))
		}
		return lines
	}
	digits := max(len(strconv.Itoa(len(p.lines))), 2)
	p.wrap(max(at.W-digits-5, 1)) // the mark, the number, the rule and a margin
	if p.place {
		first := slices.IndexFunc(p.wrapped, func(r codeRow) bool { return r.line == p.mark })
		p.at, p.place = first-at.H/3, false
	}
	total := len(p.wrapped)
	if p.note != "" {
		total++
	}
	p.at = max(min(p.at, total-at.H), 0)
	for i := range at.H {
		n, s := p.at+i, ""
		switch {
		case n < len(p.wrapped):
			r := p.wrapped[n]
			number, bar, ink := strings.Repeat(" ", digits), " ", paint(theme.Muted)
			if r.line == p.mark {
				bar, ink = paint(theme.Amber).Render("▌"), paint(theme.Amber).Bold(true)
			}
			if r.first {
				number = fmt.Sprintf("%*d", digits, r.line)
			}
			text := r.text
			if r.first {
				text = guided(text)
			}
			s = bar + ink.Render(number) + paint(border).Render(" │ ") + text + ansi.ResetStyle
		case n == len(p.wrapped) && p.note != "":
			s = paint(theme.Amber).Render("  " + p.note)
		}
		lines = append(lines, line(s, at.W, nil))
	}
	return lines
}
