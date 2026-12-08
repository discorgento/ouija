// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package chat

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"

	"github.com/discorgento/ouija/internal/theme"
)

// ─── Syntax highlighting of diff lines ────────────────────────────────

// lexerFor is the highlighter for a file, by its name (nil: none known).
func lexerFor(path string) chroma.Lexer {
	if path == "" {
		return nil
	}
	l := lexers.Match(path)
	if l == nil {
		return nil
	}
	return chroma.Coalesce(l)
}

// highlightCode highlights one line of code ("" when there is no lexer or it
// fails: the caller shows it plain). A line is lexed alone, so a construct
// spanning lines (a block comment) may color off — a diff shows fragments.
func highlightCode(lexer chroma.Lexer, code string) string {
	if lexer == nil || strings.TrimSpace(code) == "" {
		return ""
	}
	it, err := lexer.Tokenise(nil, code)
	if err != nil {
		return ""
	}
	var b strings.Builder
	if err := formatters.TTY16m.Format(&b, theme.Code, it); err != nil {
		return ""
	}
	return strings.TrimRight(b.String(), "\n")
}
