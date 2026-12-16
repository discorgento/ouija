// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package workspace

import (
	"slices"
	"strings"

	"github.com/discorgento/ouija/internal/termsafe"
)

// savedDrawing is a project's drawing as it is saved. Terminals are told by
// their place among all the project's terminals, tab after tab: their ids
// are new at each run.
type savedDrawing struct {
	On    bool        `json:"on,omitempty"`
	Flows []savedFlow `json:"flows,omitempty"`
	Roles []savedRole `json:"roles,omitempty"`
}

type savedFlow struct {
	From int   `json:"from"`
	To   []int `json:"to"`
}

type savedRole struct {
	At   int    `json:"at"`
	Role string `json:"role"`
}

// laterFlow is an arrow of a restored drawing whose ends are not open yet.
type laterFlow struct{ from, to *terminal }

// savedDrawingOf is p's drawing as it is saved, nil with nothing drawn.
func savedDrawingOf(p *project) *savedDrawing {
	terms := p.terms()
	place := func(t *terminal) int { return slices.Index(terms, t) }
	byID := map[string]int{}
	for i, t := range terms {
		if id := paneOf(t); id != "" {
			byID[id] = i
		}
	}
	at := func(id string) int {
		if i, ok := byID[id]; ok {
			return i
		}
		return -1
	}
	s := &savedDrawing{On: p.flow.on}
	to := map[int][]int{}
	add := func(from, next int) {
		if from >= 0 && next >= 0 && from != next && !slices.Contains(to[from], next) {
			to[from] = append(to[from], next)
		}
	}
	for from, all := range p.flow.flows {
		for _, next := range all {
			add(at(from), at(next))
		}
	}
	for _, l := range p.flow.later {
		add(place(l.from), place(l.to))
	}
	for i := range terms {
		if len(to[i]) > 0 {
			s.Flows = append(s.Flows, savedFlow{From: i, To: to[i]})
		}
	}
	for id, role := range p.flow.roles {
		if i := at(id); i >= 0 {
			s.Roles = append(s.Roles, savedRole{At: i, Role: role})
		}
	}
	for t, role := range p.flow.laterRoles {
		if i := place(t); i >= 0 {
			s.Roles = append(s.Roles, savedRole{At: i, Role: role})
		}
	}
	slices.SortFunc(s.Roles, func(a, b savedRole) int { return a.At - b.At })
	if !s.On && len(s.Flows) == 0 && len(s.Roles) == 0 {
		return nil
	}
	return s
}

// restoreDrawing gives p back its drawing: each arrow comes back once both its
// ends are open again.
func restoreDrawing(p *project, s *savedDrawing) {
	if s == nil {
		return
	}
	terms := p.terms()
	term := func(i int) *terminal {
		if i < 0 || i >= len(terms) {
			return nil
		}
		return terms[i]
	}
	p.flow.on = s.On
	for _, f := range s.Flows {
		from := term(f.From)
		for _, i := range f.To {
			if to := term(i); from != nil && to != nil && from != to {
				p.flow.later = append(p.flow.later, laterFlow{from, to})
			}
		}
	}
	for _, r := range s.Roles {
		role := strings.Join(strings.Fields(termsafe.Clean(r.Role)), " ")
		if t := term(r.At); t != nil && role != "" {
			if p.flow.laterRoles == nil {
				p.flow.laterRoles = map[*terminal]string{}
			}
			p.flow.laterRoles[t] = string([]rune(role)[:min(len([]rune(role)), maxRole)])
		}
	}
}

// openLater draws the arrows and roles of a restored drawing whose terminals
// are open now, and forgets those whose terminals are gone.
func openLater(p *project) {
	terms := p.terms()
	there := func(t *terminal) bool { return slices.Contains(terms, t) }
	p.flow.later = slices.DeleteFunc(p.flow.later, func(l laterFlow) bool {
		if !there(l.from) || !there(l.to) {
			return true
		}
		from, to := paneOf(l.from), paneOf(l.to)
		if from == "" || to == "" {
			return false
		}
		if p.flow.flows == nil {
			p.flow.flows = map[string][]string{}
		}
		if !slices.Contains(p.flow.flows[from], to) {
			p.flow.flows[from] = append(p.flow.flows[from], to)
		}
		return true
	})
	for t, role := range p.flow.laterRoles {
		id := paneOf(t)
		switch {
		case !there(t):
			delete(p.flow.laterRoles, t)
		case id != "":
			if p.flow.roles == nil {
				p.flow.roles = map[string]string{}
			}
			p.flow.roles[id] = role
			delete(p.flow.laterRoles, t)
		}
	}
}
