// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/atomicfile"
)

// stateVersion is the format of the saved workspace.
const stateVersion = 1

// savedState is what is remembered between runs: the projects, their tabs, the
// names the user gave them, the folders of their terminals and the agents that
// ran in them. Other programs are not.
type savedState struct {
	Version   int  `json:"version"`
	Collapsed bool `json:"collapsed,omitempty"`
	Muted     bool `json:"muted,omitempty"`
	// AgentRows is the height given to the agents' list; absent is automatic.
	AgentRows int `json:"agentRows,omitempty"`
	// Volume is the level of the tones, 0 to volumeMax; absent is volumeDefault.
	// A pointer, so that 0 (silent) is told from never set.
	Volume    *int   `json:"volume,omitempty"`
	RestAfter string `json:"restAfter,omitempty"` // as restLabel says it; absent is 2h
	Selected  int    `json:"selected,omitempty"`  // as the cursor
	Editor    string `json:"editor,omitempty"`    // the one files are opened with
	// IconsAsked says the icon font was offered, so that it is not again.
	IconsAsked bool `json:"iconsAsked,omitempty"`
	// PluginsOff are the names of the plugins the user turned off.
	PluginsOff []string       `json:"pluginsOff,omitempty"`
	Projects   []savedProject `json:"projects"`
	Limbo      []savedRest    `json:"limbo,omitempty"`
}

type savedProject struct {
	Name   string     `json:"name,omitempty"`
	Pinned bool       `json:"pinned,omitempty"`
	Active int        `json:"active,omitempty"`
	Tabs   []savedTab `json:"tabs"`
}

type savedTab struct {
	Name   string `json:"name,omitempty"`
	Pinned bool   `json:"pinned,omitempty"`
	Focus  int    `json:"focus,omitempty"`
	// Col and Row are where the dividers stand, as Split says; absent is half.
	Col     float64  `json:"col,omitempty"`
	Row     float64  `json:"row,omitempty"`
	Low     float64  `json:"low,omitempty"` // the bottom row's Col; absent follows Col
	Folders []string `json:"folders"`       // one for each terminal
	// Titles are what the user called the terminals, in the order of the
	// folders; absent when none has a name.
	Titles []string `json:"titles,omitempty"`
	// Names says that the first folder names the project, though its tab is no
	// longer the first.
	Names bool `json:"names,omitempty"`
	// Agents are the ones to start again, in the order of the folders.
	Agents []savedAgent `json:"agents,omitempty"`
	// Note is the tab's page of liber.
	Note string `json:"note,omitempty"`
	// Remind is when to tell the user to come back to the tab.
	Remind *savedRemind `json:"remind,omitempty"`
	// Unread is a reminder that came and was not read, to be told again.
	Unread *savedRemind `json:"unread,omitempty"`
}

// savedRemind is the reminder of a tab, as it is saved.
type savedRemind struct {
	Due  time.Time `json:"due"`
	Note string    `json:"note,omitempty"`
}

// savedRest is a tab at rest in Limbo, and the project it goes back to.
type savedRest struct {
	// Project is the place of that project in Projects, plus one, or 0 when it
	// went with its last tab. Then Name and Pinned make it again, once for all
	// the tabs of the same Group.
	Project int       `json:"project,omitempty"`
	Name    string    `json:"name,omitempty"`
	Pinned  bool      `json:"pinned,omitempty"`
	Group   int       `json:"group,omitempty"`
	At      int       `json:"at,omitempty"`
	Since   time.Time `json:"since"`
	Tab     savedTab  `json:"tab"`
}

// statePath is where the workspace is saved, or "" with no home folder.
func statePath() string {
	base := os.Getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(base) {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		base = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(base, "ouija", "workspace.json")
}

// asleepPane stands for a restored terminal with no agent to start again:
// nothing runs in it until the user goes in.
type asleepPane struct{}

func (asleepPane) Resize(int, int)         {}
func (asleepPane) SendKey(tea.KeyPressMsg) {}
func (asleepPane) Paste(string)            {}
func (asleepPane) Exited() bool            { return true }
func (asleepPane) Close()                  {}
func (asleepPane) Render() string          { return asleepText }

const asleepText = "\n Press enter, or click here, to open a terminal in this folder."

func asleep(t *terminal) bool {
	_, ok := t.pane.(asleepPane)
	return ok
}

// open starts a shell for a terminal that was asleep, to fill box.
func (w *workspace) open(t *terminal, box Rect) {
	// The folder may be gone since. What ran there is not for another one.
	if !isDir(t.dir) {
		t.dir, t.reopen = w.dir, nil
	}
	width, height := inside(box).Size()
	t.pane = w.start(w.shell, t.dir, width, height, w.changed)
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// wake opens a terminal for each asleep one of the tab the user went into.
func (w *workspace) wake() {
	p := w.selected()
	if p == nil {
		return
	}
	t := p.current()
	boxes := w.boxes(t)
	for i, term := range t.terms {
		if asleep(term) {
			w.open(term, boxes[i])
		}
	}
}

// savedTabOf is t as it is saved: its folders and the agents to start again.
func savedTabOf(t *tab) savedTab {
	tab := savedTab{Name: t.title, Pinned: t.pinned, Focus: t.focus, Col: t.split.Col, Row: t.split.Row, Low: t.split.Low, Note: t.note}
	if r := t.remind; r != nil {
		tab.Remind = &savedRemind{Due: r.due, Note: r.text}
	}
	if r := t.unread; r != nil {
		tab.Unread = &savedRemind{Due: r.due, Note: r.text}
	}
	var agents []savedAgent
	var named bool
	for _, term := range t.terms {
		tab.Folders = append(tab.Folders, term.dir)
		tab.Titles = append(tab.Titles, term.name)
		named = named || term.name != ""
		agents = append(agents, agentOf(term))
	}
	if !named {
		tab.Titles = nil
	}
	if slices.ContainsFunc(agents, func(a savedAgent) bool { return a.Name != "" }) {
		tab.Agents = agents
	}
	return tab
}

// restoredTab is the tab that st saved, asleep, or nil with no terminal to give
// it. first is its first terminal, if it has one at the first folder.
func restoredTab(st savedTab) (t *tab, first *terminal) {
	t = &tab{title: cleanTitle(st.Name), pinned: st.Pinned, split: sane(Split{st.Col, st.Row, st.Low}), note: cleanNote(st.Note)}
	if r := st.Remind; r != nil && !r.Due.IsZero() {
		t.remind = &reminder{due: r.Due, text: cleanTitle(r.Note)}
	}
	if r := st.Unread; r != nil {
		t.unread = &reminder{due: r.Due, text: cleanTitle(r.Note)}
	}
	for i, dir := range st.Folders {
		if !filepath.IsAbs(dir) || len(t.terms) >= maxPanes {
			continue
		}
		term := &terminal{dir: dir, pane: asleepPane{}}
		if i < len(st.Titles) {
			term.name = cleanTitle(st.Titles[i])
		}
		if i < len(st.Agents) && st.Agents[i].command() != "" {
			term.reopen = &st.Agents[i]
		}
		if i == 0 {
			first = term
		}
		t.terms = append(t.terms, term)
	}
	if len(t.terms) == 0 {
		return nil, nil
	}
	t.focus = max(min(st.Focus, len(t.terms)-1), 0)
	return t, first
}

// snapshot is the workspace as it is saved.
func (w *workspace) snapshot() savedState {
	s := savedState{Version: stateVersion, Collapsed: w.collapsed, Muted: w.muted, Selected: w.cursor,
		AgentRows: w.agentRows,
		Editor:    w.editor, IconsAsked: w.iconsAsked, PluginsOff: w.offNames(), Projects: []savedProject{}}
	if w.volume != volumeDefault {
		level := w.volume
		s.Volume = &level
	}
	if w.restAfter != restDefault {
		s.RestAfter = restLabel(w.restAfter)
	}
	for _, p := range w.projects {
		saved := savedProject{Name: p.title, Pinned: p.pinned, Active: p.active}
		for _, t := range p.tabs {
			tab := savedTabOf(t)
			tab.Names = t != p.tabs[0] && t.terms[0] == p.named
			saved.Tabs = append(saved.Tabs, tab)
		}
		s.Projects = append(s.Projects, saved)
	}
	gone := map[*project]int{} // the group of each project that went
	for _, r := range w.limbo {
		saved := savedRest{Project: slices.Index(w.projects, r.project) + 1, Name: r.project.title,
			Pinned: r.project.pinned, At: r.at, Since: r.since, Tab: r.tab}
		if saved.Project == 0 {
			if gone[r.project] == 0 {
				gone[r.project] = len(gone) + 1
			}
			saved.Group = gone[r.project]
		}
		s.Limbo = append(s.Limbo, saved)
	}
	return s
}

// save writes the workspace if it changed since it was last written or read.
func (w *workspace) save() {
	if w.statePath == "" {
		return
	}
	w.noteSessions(false)
	data, err := json.MarshalIndent(w.snapshot(), "", "  ")
	if err != nil || bytes.Equal(data, w.saved) {
		return
	}
	if err = os.MkdirAll(filepath.Dir(w.statePath), 0o700); err == nil {
		// The folders tell what the user works on: private.
		err = atomicfile.Write(w.statePath, data, 0o600, false)
	}
	if w.saveErr = err; err == nil {
		w.saved = data
	}
}

// restore brings back the saved projects, asleep. A file that cannot be read
// as one is set aside, not overwritten.
func (w *workspace) restore() {
	if w.statePath == "" {
		return
	}
	data, err := os.ReadFile(w.statePath)
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	var s savedState
	if err != nil || json.Unmarshal(data, &s) != nil || s.Version != stateVersion {
		if err := os.Rename(w.statePath, w.statePath+".bad"); err != nil {
			w.statePath = "" // better to save nothing than to lose it
		}
		return
	}
	w.saved, w.collapsed, w.muted, w.restAfter = data, s.Collapsed, s.Muted, restStep(s.RestAfter)
	w.iconsAsked = s.IconsAsked
	w.agentRows = max(s.AgentRows, 0)
	w.volume = volumeDefault
	if s.Volume != nil {
		w.volume = min(max(*s.Volume, 0), volumeMax)
	}
	w.editor = s.Editor
	w.pluginsOff = map[string]bool{}
	for _, name := range s.PluginsOff {
		w.pluginsOff[name] = true
	}
	places := make([]*project, len(s.Projects)) // by their place in the file, as Limbo points to them
	for k, saved := range s.Projects {
		p := &project{title: cleanTitle(saved.Name), pinned: saved.Pinned}
		places[k] = p
		for _, st := range saved.Tabs {
			if t, first := restoredTab(st); t != nil {
				if st.Names {
					p.named = first
				}
				p.tabs = append(p.tabs, t)
			}
		}
		if len(p.tabs) > 0 {
			p.active = max(min(saved.Active, len(p.tabs)-1), 0)
			// A file edited by hand may not have the pinned ones first.
			active := p.current()
			slices.SortStableFunc(p.tabs, func(a, b *tab) int { return b2i(b.pinned) - b2i(a.pinned) })
			p.active = slices.Index(p.tabs, active)
			w.projects = append(w.projects, p)
		}
	}
	w.restoreLimbo(s.Limbo, places)
	w.cursor = max(min(s.Selected, len(w.projects)), 0)
	selected := w.selected()
	slices.SortStableFunc(w.projects, func(a, b *project) int { return b2i(b.pinned) - b2i(a.pinned) })
	if selected != nil {
		w.cursor = slices.Index(w.projects, selected) + 1
	}
}

// restoreLimbo brings back the tabs at rest, each with its project: the one at
// its place in the file, or else one made again for each Group of those that
// went. Nothing starts until they are invoked.
func (w *workspace) restoreLimbo(saved []savedRest, places []*project) {
	gone := map[int]*project{}
	for _, sr := range saved {
		if !slices.ContainsFunc(sr.Tab.Folders, filepath.IsAbs) {
			continue // with no folder to open, it could never come back
		}
		var p *project
		switch {
		case sr.Project > 0 && sr.Project <= len(places):
			p = places[sr.Project-1]
		case sr.Group > 0 && gone[sr.Group] != nil:
			p = gone[sr.Group]
		default:
			p = &project{title: cleanTitle(sr.Name), pinned: sr.Pinned}
			if sr.Group > 0 {
				gone[sr.Group] = p
			}
		}
		sr.Tab.Pinned = false // a pinned tab does not rest, whatever the file says
		if sr.Tab.Remind != nil && sr.Tab.Remind.Due.IsZero() {
			sr.Tab.Remind = nil // a reminder with no time is none
		}
		w.limbo = append(w.limbo, resting{project: p, at: sr.At, since: sr.Since, tab: sr.Tab})
	}
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
