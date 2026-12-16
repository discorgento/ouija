// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package whisper

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"slices"

	"github.com/discorgento/ouija/internal/atomicfile"
)

// Spirit is an agent open in the workspace, as the commands see it.
type Spirit struct {
	Pane    string `json:"pane"` // the id of its terminal
	Project string `json:"project"`
	Name    string `json:"name"` // unique in its project
	Agent   string `json:"agent"`
	State   string `json:"state"`
	Above   string `json:"above,omitempty"` // the pane it is under, or "you"
}

// ErrNoPane is returned out of a terminal of the workspace.
var ErrNoPane = errors.New("not in a terminal of the ouija workspace")

// ErrNotIn is returned in a terminal the roster does not have.
var ErrNotIn = errors.New("this terminal is in no flow: start the workspace with OUIJA_FLOW=1, and run an agent here")

// WriteRoster replaces the roster, unless it is what was last written, and
// returns what is written now.
func (c Veil) WriteRoster(all []Spirit, last []byte) ([]byte, error) {
	b, err := json.Marshal(all)
	if err != nil || bytes.Equal(b, last) {
		return last, err
	}
	if err := os.MkdirAll(c.dir, 0o700); err != nil {
		return last, err
	}
	if err := atomicfile.Write(c.roster(), b, 0o600, false); err != nil {
		return last, err
	}
	return b, nil
}

// Roster is every agent open in the workspace.
func (c Veil) Roster() []Spirit {
	b, err := os.ReadFile(c.roster())
	if err != nil {
		return nil
	}
	var all []Spirit
	_ = json.Unmarshal(b, &all)
	return all
}

// Self is the spirit in the terminal pane, and the others of its project.
func (c Veil) Self(pane string) (self Spirit, others []Spirit, err error) {
	if pane == "" {
		return self, nil, ErrNoPane
	}
	all := c.Roster()
	i := slices.IndexFunc(all, func(s Spirit) bool { return s.Pane == pane })
	if i < 0 {
		return self, nil, ErrNotIn
	}
	self = all[i]
	for _, s := range all {
		if s.Project == self.Project && s.Pane != pane {
			others = append(others, s)
		}
	}
	return self, others, nil
}
