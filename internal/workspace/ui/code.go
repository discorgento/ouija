// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package ui

import (
	"image/color"
	"path/filepath"
	"strings"
	"sync"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"

	"github.com/discorgento/ouija/internal/theme"
)

// viewStyle is the colors of a file being read: those of One Dark, which the
// editors made familiar.
var viewStyle = styles.Get("onedark")

// lexers found, by name: looking for one tests the name against the patterns of
// every language, which is slow, and a name comes again and again.
var found = struct {
	sync.Mutex
	by map[string]chroma.Lexer
}{by: map[string]chroma.Lexer{}}

const maxFound = 1024

// lexerFor is the highlighter of a file by its name, or nil. Files of settings
// that none knows are read as the language they look the most like.
func lexerFor(name string) chroma.Lexer {
	found.Lock()
	lexer, ok := found.by[name]
	found.Unlock()
	if ok {
		return lexer
	}
	lexer = lookLexer(name)
	found.Lock()
	if len(found.by) >= maxFound {
		clear(found.by)
	}
	found.by[name] = lexer
	found.Unlock()
	return lexer
}

func lookLexer(name string) chroma.Lexer {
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

// Colorize colors text by the language of path, or returns nil when none
// is known.
func Colorize(path, text string) (lines []string) {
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

// KindColor is the color of a file's mark, by what it holds.
func KindColor(path string) color.Color {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".go", ".ts", ".tsx", ".js", ".jsx", ".py", ".rs", ".php", ".rb", ".java", ".c", ".cpp", ".h", ".sh":
		return theme.Pink
	case ".json", ".yaml", ".yml", ".toml", ".xml", ".ini", ".env", ".mod", ".sum":
		return theme.Amber
	case ".md", ".txt", ".rst":
		return Green
	}
	return theme.Muted
}
