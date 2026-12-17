// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package mermaid

import (
	"fmt"
	"regexp"
	"strings"
)

type flowNode struct {
	id, label, shape string
	group            int
}
type flowEdge struct {
	from, to, line int
	style, label   string
	arrow          bool
}
type flowGroup struct {
	id, title string
	parent    int
}
type flow struct {
	header    int
	direction string
	nodes     []flowNode
	edges     []flowEdge
	groups    []flowGroup
}
type flowParser struct {
	flow
	ids   map[string]int
	group int
}

// BenchmarkRender/limits took 5.5 ms and 4.1 MB at 50 nodes and 100 edges on a Ryzen 5 5600.
const (
	maxNodes  = 50
	maxEdges  = 100
	maxGroups = 10
	maxDepth  = 5
)

var flowID = regexp.MustCompile(`^[\pL\pN_]+`)
var groupTitle = regexp.MustCompile(`^([\pL\pN_]+)\s*\[(.*)\]$`)

func parseFlow(source string) (flow, error) {
	p := flowParser{ids: make(map[string]int), group: -1}
	line := 0
	for raw := range strings.SplitSeq(source, "\n") {
		line++
		s := strings.TrimSpace(raw)
		if s == "" || strings.HasPrefix(s, "%%") {
			continue
		}
		s = strings.TrimSpace(strings.TrimSuffix(s, ";"))
		if s == "" {
			return flow{}, fmt.Errorf("line %d: %w", line, ErrSyntax)
		}
		if err := p.statement(s, line); err != nil {
			return flow{}, fmt.Errorf("line %d: %w", line, err)
		}
	}
	if p.group != -1 || len(p.nodes) == 0 {
		return flow{}, fmt.Errorf("line %d: %w", line, ErrSyntax)
	}
	// A group may be declared after an edge that references it.
	for _, group := range p.groups {
		for _, edge := range p.edges {
			if p.nodes[edge.from].id == group.id || p.nodes[edge.to].id == group.id {
				return flow{}, fmt.Errorf("line %d: %w", edge.line, ErrUnsupported)
			}
		}
	}
	return p.flow, nil
}

func (p *flowParser) statement(s string, line int) error {
	fields := strings.Fields(s)
	if p.direction == "" {
		if fields[0] != "flowchart" && fields[0] != "graph" {
			return ErrUnsupported
		}
		if strings.Contains(s, ";") {
			return ErrUnsupported
		}
		if len(fields) != 2 {
			return ErrSyntax
		}
		p.header = line
		switch fields[1] {
		case "TD", "TB":
			p.direction = "TD"
		case "LR":
			p.direction = "LR"
		case "RL", "BT":
			return ErrUnsupported
		default:
			return ErrSyntax
		}
		return nil
	}
	if strings.Contains(s, "fa:") || strings.Contains(s, "fab:") || strings.Contains(s, "`") || strings.Contains(s, "@{") {
		return ErrUnsupported
	}
	quoted := false
	for _, r := range s {
		if r == '"' {
			quoted = !quoted
		}
		if r == ';' && !quoted {
			return ErrUnsupported
		}
	}
	switch fields[0] {
	case "style", "linkStyle", "classDef", "class":
		if len(fields) < 3 {
			return ErrSyntax
		}
		return nil
	case "direction", "click":
		return ErrUnsupported
	case "subgraph":
		return p.openGroup(strings.TrimSpace(s[len(fields[0]):]))
	case "end":
		if len(fields) != 1 || p.group < 0 {
			return ErrSyntax
		}
		if !p.hasMembers() {
			return ErrUnsupported
		}
		p.group = p.groups[p.group].parent
		return nil
	}
	return p.chain(s, line)
}

func (p *flowParser) openGroup(text string) error {
	if len(p.groups) >= maxGroups {
		return ErrUnsupported
	}
	depth := 1
	for i := p.group; i >= 0; i = p.groups[i].parent {
		depth++
	}
	if depth > maxDepth {
		return ErrUnsupported
	}
	id, title := text, text
	if match := groupTitle.FindStringSubmatch(text); match != nil {
		id, title = match[1], match[2]
	} else if strings.ContainsAny(text, "[]") {
		return ErrSyntax
	}
	title = clean(strings.Trim(title, "\""))
	if title == "" {
		return ErrSyntax
	}
	p.groups = append(p.groups, flowGroup{id, title, p.group})
	p.group = len(p.groups) - 1
	return nil
}

func (p *flowParser) chain(s string, line int) error {
	sources, rest, err := p.nodesAt(s)
	if err != nil {
		return err
	}
	for rest != "" {
		edge, next, err := readEdge(rest)
		if err != nil {
			return err
		}
		targets, tail, err := p.nodesAt(next)
		if err != nil {
			return err
		}
		for _, a := range sources {
			for _, b := range targets {
				if len(p.edges) >= maxEdges {
					return ErrUnsupported
				}
				edge.from, edge.to, edge.line = a, b, line
				p.edges = append(p.edges, edge)
			}
		}
		sources, rest = targets, tail
	}
	return nil
}

func (p *flowParser) nodesAt(s string) ([]int, string, error) {
	var nodes []int
	for {
		id := flowID.FindString(s)
		if id == "" {
			return nil, "", ErrSyntax
		}
		s = s[len(id):]
		shape, label, tail, err := readShape(s)
		if err != nil {
			return nil, "", err
		}
		i, ok := p.ids[id]
		if !ok {
			if len(p.nodes) >= maxNodes {
				return nil, "", ErrUnsupported
			}
			i = len(p.nodes)
			p.ids[id] = i
			p.nodes = append(p.nodes, flowNode{id, id, "", p.group})
		}
		n := &p.nodes[i]
		if n.group < 0 {
			n.group = p.group
		}
		if shape != "" {
			if n.shape != "" && (n.label != label || n.shape != shape) {
				return nil, "", ErrSyntax
			}
			n.label, n.shape = label, shape
		}
		nodes = append(nodes, i)
		s = strings.TrimSpace(tail)
		for strings.HasPrefix(s, ":::") {
			class := flowID.FindString(s[3:])
			if class == "" {
				return nil, "", ErrSyntax
			}
			s = strings.TrimSpace(s[3+len(class):])
		}
		if !strings.HasPrefix(s, "&") {
			return nodes, s, nil
		}
		s = strings.TrimSpace(s[1:])
	}
}

func readShape(s string) (string, string, string, error) {
	for _, open := range []string{"[[", "{{", "(((", "[/", "[\\", ">"} {
		if strings.HasPrefix(s, open) {
			return "", "", "", ErrUnsupported
		}
	}
	for _, pair := range [][2]string{{"([", "])"}, {"[(", ")]"}, {"((", "))"}, {"[", "]"}, {"(", ")"}, {"{", "}"}} {
		open, close := pair[0], pair[1]
		if !strings.HasPrefix(s, open) {
			continue
		}
		rest := s[len(open):]
		var label, tail string
		var ok bool
		if strings.HasPrefix(rest, "\"") {
			label, tail, ok = strings.Cut(rest[1:], "\"")
			if !ok || !strings.HasPrefix(tail, close) {
				return "", "", "", ErrSyntax
			}
			tail = tail[len(close):]
		} else {
			label, tail, ok = strings.Cut(rest, close)
			if !ok || strings.ContainsAny(label, "[](){}\"") {
				return "", "", "", ErrSyntax
			}
		}

		label = clean(label)
		if label == "" {
			return "", "", "", ErrSyntax
		}
		return open, label, tail, nil
	}
	return "", "", s, nil
}

func (p *flowParser) hasMembers() bool {
	for _, n := range p.nodes {
		for i := n.group; i >= 0; i = p.groups[i].parent {
			if i == p.group {
				return true
			}
		}
	}
	return false
}
