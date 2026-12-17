// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package mermaid

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

var (
	ErrSyntax      = errors.New("mermaid: invalid syntax")
	ErrUnsupported = errors.New("mermaid: unsupported syntax")
	messagePattern = regexp.MustCompile(`^([^<>:=~+]+?)\s*(--?>>?|--?[x)])\s*([^<>:=~]+)$`)
	notePattern    = regexp.MustCompile(`(?i)^(left of|right of|over)\s+(.+)$`)
)

type participant struct{ id, label string }
type statement struct {
	kind, label, arrow string
	from, to, line     int
}
type diagram struct {
	people     []participant
	statements []statement
	ids        map[string]int
}
type parser struct {
	diagram
	blocks   []statement
	numbered bool
	count    int
}

func clean(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s))
}

func (p *parser) person(id string) int {
	if i, ok := p.ids[id]; ok {
		return i
	}
	i := len(p.people)
	p.ids[id] = i
	p.people = append(p.people, participant{id, id})
	return i
}

func parse(source string) (diagram, error) {
	p := parser{diagram: diagram{ids: make(map[string]int)}}
	declared := false
	n := 0
	for raw := range strings.SplitSeq(source, "\n") {
		n++
		s := strings.TrimSpace(raw)
		if s == "" || strings.HasPrefix(s, "%%") {
			continue
		}
		if !declared {
			if s != "sequenceDiagram" {
				return diagram{}, fmt.Errorf("line %d: %w", n, ErrUnsupported)
			}
			declared = true
			continue
		}
		if err := p.parseLine(s, n); err != nil {
			return diagram{}, fmt.Errorf("line %d: %w", n, err)
		}
	}
	if !declared {
		return diagram{}, fmt.Errorf("line 1: %w", ErrSyntax)
	}
	if len(p.blocks) > 0 {
		return diagram{}, fmt.Errorf("line %d: %w", p.blocks[len(p.blocks)-1].line, ErrSyntax)
	}
	return p.diagram, nil
}

func (p *parser) parseLine(s string, n int) error {
	key := strings.Fields(s)[0]
	rest := strings.TrimSpace(s[len(key):])
	st := statement{kind: key, label: clean(rest), line: n}
	switch key {
	case "participant", "actor":
		fields := strings.Fields(rest)
		if len(fields) == 0 {
			return ErrSyntax
		}
		id := clean(fields[0])
		label := id
		if len(fields) > 1 {
			if fields[1] != "as" || len(fields) < 3 {
				return ErrSyntax
			}
			label = clean(strings.TrimSpace(strings.TrimSpace(rest[len(fields[0]):])[2:]))
		}
		if id == "" || label == "" {
			return ErrSyntax
		}
		p.people[p.person(id)].label = label
		return nil
	case "autonumber":
		if rest != "" {
			return ErrUnsupported
		}
		p.numbered = true
		return nil
	case "alt", "loop", "par", "opt":
		p.blocks = append(p.blocks, st)
	case "else", "and", "end":
		if len(p.blocks) == 0 {
			return ErrSyntax
		}
		top := p.blocks[len(p.blocks)-1]
		if key == "end" {
			if rest != "" {
				return ErrSyntax
			}
			p.blocks = p.blocks[:len(p.blocks)-1]
		} else if key == "else" && top.kind != "alt" || key == "and" && top.kind != "par" {
			return ErrSyntax
		}
	case "activate", "deactivate", "critical", "option", "break", "rect", "box", "create", "destroy", "link", "links", "title", "accTitle", "accDescr", "accTitle:", "accDescr:", "---":
		return ErrUnsupported
	default:
		if strings.EqualFold(key, "note") {
			return p.note(rest, n)
		}
		return p.message(s, n)
	}
	p.statements = append(p.statements, st)
	return nil
}

func (p *parser) note(rest string, n int) error {
	pos, label, ok := strings.Cut(rest, ":")
	m := notePattern.FindStringSubmatch(strings.TrimSpace(pos))
	if !ok || m == nil {
		return ErrSyntax
	}
	a, b, pair := strings.Cut(m[2], ",")
	a = clean(a)
	b = clean(b)
	kind := strings.ToLower(m[1])
	if a == "" || pair && (kind != "over" || b == "" || strings.Contains(b, ",")) {
		return ErrSyntax
	}
	if !pair {
		b = a
	}
	p.statements = append(p.statements, statement{kind: "note " + kind, label: clean(label), from: p.person(a), to: p.person(b), line: n})
	return nil
}

func (p *parser) message(s string, n int) error {
	path, label, colon := strings.Cut(s, ":")
	if strings.Contains(path, "<<->>") || strings.Contains(path, "<<-->>") {
		return ErrUnsupported
	}
	m := messagePattern.FindStringSubmatch(path)
	if m == nil {
		if strings.ContainsAny(path, "<>-=~") {
			return ErrSyntax
		}
		return ErrUnsupported
	}
	a, b := clean(m[1]), clean(m[3])
	if a == "" || b == "" || strings.HasSuffix(a, "-") {
		return ErrSyntax
	}
	if strings.ContainsAny(b[:1], "+-") || strings.HasSuffix(b, "+") || strings.HasSuffix(b, "-") {
		return ErrUnsupported
	}
	if !colon {
		return ErrSyntax
	}
	label = clean(label)
	if p.numbered {
		p.count++
		label = strings.TrimSpace(fmt.Sprintf("%d. %s", p.count, label))
	}
	p.statements = append(p.statements, statement{kind: "message", arrow: m[2], label: label, from: p.person(a), to: p.person(b), line: n})
	return nil
}
