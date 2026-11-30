package workspace

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	tea "charm.land/bubbletea/v2"

	"github.com/discorgento/ouija/internal/atomicfile"
)

// stateVersion is the format of the saved workspace.
const stateVersion = 1

// savedState is what is remembered between runs: the projects, their tabs, the
// names the user gave them and the folders of their terminals. What ran in them
// is not.
type savedState struct {
	Version   int            `json:"version"`
	Collapsed bool           `json:"collapsed,omitempty"`
	Projects  []savedProject `json:"projects"`
}

type savedProject struct {
	Name   string     `json:"name,omitempty"`
	Active int        `json:"active,omitempty"`
	Tabs   []savedTab `json:"tabs"`
}

type savedTab struct {
	Name    string   `json:"name,omitempty"`
	Focus   int      `json:"focus,omitempty"`
	Folders []string `json:"folders"` // one for each terminal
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

// asleepPane stands for a restored terminal: nothing runs in it until the user
// goes in.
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

// wake opens a terminal for each asleep one of the tab the user went into.
func (w *workspace) wake() {
	p := w.selected()
	if p == nil {
		return
	}
	t := p.current()
	boxes := w.paneBoxes(len(t.terms))
	for i, term := range t.terms {
		if !asleep(term) {
			continue
		}
		// The folder may be gone since.
		if info, err := os.Stat(term.dir); err != nil || !info.IsDir() {
			term.dir = w.dir
		}
		width, height := inside(boxes[i]).size()
		term.pane = w.start(w.shell, term.dir, width, height, w.changed)
	}
}

// snapshot is the workspace as it is saved.
func (w *workspace) snapshot() savedState {
	s := savedState{Version: stateVersion, Collapsed: w.collapsed, Projects: []savedProject{}}
	for _, p := range w.projects {
		saved := savedProject{Name: p.title, Active: p.active}
		for _, t := range p.tabs {
			tab := savedTab{Name: t.title, Focus: t.focus}
			for _, term := range t.terms {
				tab.Folders = append(tab.Folders, term.dir)
			}
			saved.Tabs = append(saved.Tabs, tab)
		}
		s.Projects = append(s.Projects, saved)
	}
	return s
}

// save writes the workspace if it changed since it was last written or read.
func (w *workspace) save() {
	if w.statePath == "" {
		return
	}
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
	w.saved, w.collapsed = data, s.Collapsed
	for _, saved := range s.Projects {
		p := &project{title: cleanTitle(saved.Name)}
		for _, st := range saved.Tabs {
			t := &tab{title: cleanTitle(st.Name)}
			for _, dir := range st.Folders {
				if filepath.IsAbs(dir) && len(t.terms) < maxPanes {
					t.terms = append(t.terms, &terminal{dir: dir, pane: asleepPane{}})
				}
			}
			if len(t.terms) > 0 {
				t.focus = max(min(st.Focus, len(t.terms)-1), 0)
				p.tabs = append(p.tabs, t)
			}
		}
		if len(p.tabs) > 0 {
			p.active = max(min(saved.Active, len(p.tabs)-1), 0)
			w.projects = append(w.projects, p)
		}
	}
}
