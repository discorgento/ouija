// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package mermaid

import (
	"regexp"
	"strings"
)

var edgeToken = regexp.MustCompile(`^(-->|---|-\.->|-\.-|==>|===)`)
var labelledEdge = regexp.MustCompile(`^(--|==|-\.)\s+(.+?)\s+(-->|---|==>|===|\.->|\.-)`)

func readEdge(s string) (flowEdge, string, error) {
	var e flowEdge
	if strings.HasPrefix(s, "<") || strings.HasPrefix(s, "~~~") || strings.HasPrefix(s, "--o") || strings.HasPrefix(s, "--x") || strings.HasPrefix(s, "o--") || strings.HasPrefix(s, "x--") {
		return e, "", ErrUnsupported
	}
	op := edgeToken.FindString(s)
	if op != "" {
		s = s[len(op):]
		if strings.HasPrefix(s, "|") {
			label, tail, ok := strings.Cut(s[1:], "|")
			if !ok || strings.TrimSpace(label) == "" {
				return e, "", ErrSyntax
			}
			e.label = clean(strings.Trim(label, "\""))
			s = tail
		} else if strings.HasPrefix(strings.TrimSpace(s), "|") {
			return e, "", ErrUnsupported
		}
	} else {
		m := labelledEdge.FindStringSubmatch(s)
		if m == nil {
			return e, "", ErrSyntax
		}
		op = m[3]
		if m[1][1] != op[0] {
			return e, "", ErrSyntax
		}
		e.label = clean(strings.Trim(m[2], "\""))
		s = s[len(m[0]):]
	}
	e.arrow = strings.HasSuffix(op, ">")
	e.style = "solid"
	if strings.Contains(op, ".") {
		e.style = "dotted"
	} else if op[0] == '=' {
		e.style = "thick"
	}
	return e, strings.TrimSpace(s), nil
}
