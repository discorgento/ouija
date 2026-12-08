// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package theme

import "github.com/alecthomas/chroma/v2"

// Code is the palette of highlighted code — the one the reply's code blocks use,
// with no background of its own.
var Code = chroma.MustNewStyle("ouija", chroma.StyleEntries{
	chroma.Comment:             "italic #6c6c8a",
	chroma.CommentPreproc:      "#ff87d7",
	chroma.Keyword:             "bold #af87ff",
	chroma.KeywordNamespace:    "#ff5fd7",
	chroma.KeywordType:         "#87afff",
	chroma.Operator:            "#d7afff",
	chroma.Punctuation:         "#9e9e9e",
	chroma.NameBuiltin:         "#ff87d7",
	chroma.NameTag:             "#af87ff",
	chroma.NameAttribute:       "#87d7ff",
	chroma.NameClass:           "bold #ffd787",
	chroma.NameDecorator:       "#ffd787",
	chroma.NameFunction:        "#87d7ff",
	chroma.LiteralNumber:       "#ffaf5f",
	chroma.LiteralString:       "#afd787",
	chroma.LiteralStringEscape: "#87ffd7",
})
