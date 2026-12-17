// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package mermaid

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrSyntax      = errors.New("mermaid: invalid syntax")
	ErrUnsupported = errors.New("mermaid: unsupported syntax")
	messagePattern = regexp.MustCompile(`^("[^"]+"|[^"<>:~+]+?)\s*(--?>>?|--?[x)])\s*("[^"]+"|[^"<>:~]+)$`)
	notePattern    = regexp.MustCompile(`(?i)^(left of|right of|over)\s+(.+)$`)
)

type participant struct{ id, label string }
type kind string

const (
	critical    kind = "critical"
	option      kind = "option"
	interrupt   kind = "break"
	message     kind = "message"
	leftNote    kind = "note left of"
	rightNote   kind = "note right of"
	overNote    kind = "note over"
	loop        kind = "loop"
	alt         kind = "alt"
	opt         kind = "opt"
	par         kind = "par"
	alternative kind = "else"
	parallel    kind = "and"
	end         kind = "end"
)

type statement struct {
	before, active, after uint32
	kind                  kind
	label, arrow          string
	from, to, line        int
}
type diagram struct {
	initial     uint32
	title       string
	declaration int
	people      []participant
	statements  []statement
	ids         map[string]int
}
type parser struct {
	diagram
	depth    map[int]int
	active   uint32
	blocks   []statement
	numbered bool
	count    int
}

var entity = regexp.MustCompile(`#[0-9]+;|;`)

func entityValue(s string) (rune, bool) {
	if len(s) < 3 {
		return 0, false
	}
	n, err := strconv.ParseUint(s[1:len(s)-1], 10, 32)
	return rune(n), err == nil && utf8.ValidRune(rune(n))
}

func clean(s string) string {
	if strings.Contains(s, ";") {
		s = entity.ReplaceAllStringFunc(s, func(token string) string { r, _ := entityValue(token); return string(r) })
	}
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '\t' {
			return ' '
		}
		if unicode.IsControl(r) || r >= 0x200b && r <= 0x200f || r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069 || r == 0xfeff {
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
	p := parser{depth: make(map[int]int), diagram: diagram{ids: make(map[string]int)}}
	declared := false
	statements := 0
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
			p.declaration = n
			declared = true
			continue
		}
		statements++
		if statements > 200 {
			return diagram{}, fmt.Errorf("line %d: %w", n, ErrUnsupported)
		}
		if statements > 1 && strings.Fields(s)[0] == "title" {
			return diagram{}, fmt.Errorf("line %d: %w", n, ErrUnsupported)
		}
		if err := p.parseLine(s, n); err != nil {
			return diagram{}, fmt.Errorf("line %d: %w", n, err)
		}
		if len(p.people) > 30 {
			return diagram{}, fmt.Errorf("line %d: %w", n, ErrUnsupported)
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
	if strings.Contains(s, ";") {
		for _, token := range entity.FindAllString(s, -1) {
			if _, ok := entityValue(token); !ok {
				return ErrUnsupported
			}
		}
	}
	key := strings.Fields(s)[0]
	rest := strings.TrimSpace(s[len(key):])
	st := statement{kind: kind(key), label: clean(rest), line: n, active: p.active}
	switch key {
	case "title":
		if st.label == "" {
			return ErrSyntax
		}
		p.title = st.label
		return nil
	case "activate", "deactivate":
		if rest == "" {
			return ErrSyntax
		}
		id := p.person(clean(rest))
		if err := p.activation(id, key == "activate"); err != nil {
			return err
		}
		if len(p.statements) == 0 {
			p.initial = p.active
		} else {
			last := &p.statements[len(p.statements)-1]
			if last.kind == message {
				last.active |= p.active
				last.after = p.active
			}
		}
		return nil
	case "participant", "actor":
		return p.declare(rest)
	case "autonumber":
		if rest != "" {
			return ErrUnsupported
		}
		p.numbered = true
		return nil
	case string(critical), string(interrupt), string(alt), string(loop), string(par), string(opt):
		p.blocks = append(p.blocks, st)
	case string(option), string(alternative), string(parallel), string(end):
		if len(p.blocks) == 0 {
			return ErrSyntax
		}
		top := p.blocks[len(p.blocks)-1]
		if key == "end" {
			if rest != "" {
				return ErrSyntax
			}
			p.blocks = p.blocks[:len(p.blocks)-1]
		} else if key == "option" && top.kind != critical || key == "else" && top.kind != "alt" || key == "and" && top.kind != "par" {
			return ErrSyntax
		}
	case "rect", "box", "create", "destroy", "link", "links", "title:", "accTitle", "accDescr", "accTitle:", "accDescr:", "---":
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
	position := map[string]kind{"left of": leftNote, "right of": rightNote, "over": overNote}[strings.ToLower(m[1])]
	if a == "" || pair && (position != overNote || b == "" || strings.Contains(b, ",")) {
		return ErrSyntax
	}
	if !pair {
		b = a
	}
	p.statements = append(p.statements, statement{active: p.active, kind: position, label: clean(label), from: p.person(a), to: p.person(b), line: n})
	return nil
}

func (p *parser) message(s string, n int) error {
	path, label, colon := strings.Cut(s, ":")
	if strings.Contains(path, "<<->>") || strings.Contains(path, "<<-->>") {
		return ErrUnsupported
	}
	if strings.Contains(path, "()") {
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
	if strings.ContainsAny(b[:1], "+-") && strings.ContainsAny(b[len(b)-1:], "+-") {
		return ErrSyntax
	}
	var sign byte
	if strings.ContainsAny(b[:1], "+-") {
		sign = b[0]
		b = strings.TrimSpace(b[1:])
	} else if strings.ContainsAny(b[len(b)-1:], "+-") {
		sign = b[len(b)-1]
		b = strings.TrimSpace(b[:len(b)-1])
	}
	if b == "" || strings.ContainsAny(b, "+,") || strings.Contains(a, ",") {
		return ErrSyntax
	}
	from, to := p.person(a), p.person(b)
	before := p.active
	if sign == '+' {
		if err := p.activation(to, true); err != nil {
			return err
		}
	}
	if sign == '-' {
		if err := p.activation(from, false); err != nil {
			return err
		}
	}
	if !colon {
		return ErrSyntax
	}
	label = clean(label)
	if p.numbered {
		p.count++
		label = strings.TrimSpace(fmt.Sprintf("%d. %s", p.count, label))
	}
	p.statements = append(p.statements, statement{before: before, active: before | p.active, after: p.active, kind: message, arrow: m[2], label: label, from: from, to: to, line: n})
	return nil
}

var aliasSeparator = regexp.MustCompile(`(?i)\s+as(?:\s+|$)`)

func (p *parser) declare(rest string) error {
	if strings.Contains(rest, "@{") {
		return ErrUnsupported
	}
	id, label := rest, rest
	if sep := aliasSeparator.FindStringIndex(rest); sep != nil {
		if strings.HasPrefix(rest, `"`) {
			return ErrUnsupported
		}
		id, label = rest[:sep[0]], rest[sep[1]:]
	}
	id, label = clean(id), clean(label)
	if id == "" || label == "" || strings.ContainsAny(id, ",:") || strings.Contains(id, `"`) && !(strings.HasPrefix(id, `"`) && strings.HasSuffix(id, `"`) && strings.Count(id, `"`) == 2) {
		return ErrSyntax
	}
	index := p.person(id)
	p.people[index].label = label
	return nil
}

// Nested activations share a single stroke until the outermost call returns.
func (p *parser) activation(id int, open bool) error {
	if open {
		p.depth[id]++
		p.active |= 1 << id
		return nil
	}
	if p.depth[id] == 0 {
		return ErrSyntax
	}
	p.depth[id]--
	if p.depth[id] == 0 {
		p.active &^= 1 << id
	}
	return nil
}
