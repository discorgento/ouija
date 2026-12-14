// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package theme

import (
	"encoding/json"
	"fmt"
)

// markdownStyle is a custom glamour style matching the ouija color scheme.
// Base text is the terminal's own color; headings keep their # prefix in the palette's pink and
// violets, list items keep their bullets, inline code is pink on dark, and code
// blocks are syntax-highlighted in the same palette. Code blocks get no
// background of their own: the card's would be restored after every token.
var markdownStyle = fmt.Sprintf(`{
    "strong": {"bold": true},
    "emph": {"italic": true},
    "code": {"prefix": "\u00a0", "suffix": "\u00a0", "color": "%[1]s", "background_color": "#303030"},
    "code_block": {"margin": 1, "chroma": {
        "error": {"color": "#ffffff", "background_color": "#d7005f"},
        "comment": {"color": "#6c6c8a", "italic": true},
        "comment_preproc": {"color": "#ff87d7"},
        "keyword": {"color": "#af87ff", "bold": true},
        "keyword_reserved": {"color": "#af87ff", "bold": true},
        "keyword_namespace": {"color": "#ff5fd7"},
        "keyword_type": {"color": "#87afff"},
        "operator": {"color": "#d7afff"},
        "punctuation": {"color": "#9e9e9e"},
        "name_builtin": {"color": "#ff87d7"},
        "name_tag": {"color": "#af87ff"},
        "name_attribute": {"color": "#87d7ff"},
        "name_class": {"color": "#ffd787", "bold": true},
        "name_decorator": {"color": "#ffd787"},
        "name_function": {"color": "#87d7ff"},
        "literal_number": {"color": "#ffaf5f"},
        "literal_string": {"color": "#afd787"},
        "literal_string_escape": {"color": "#87ffd7"},
        "generic_deleted": {"color": "#ff5f5f"},
        "generic_inserted": {"color": "#87ff87"},
        "generic_emph": {"italic": true},
        "generic_strong": {"bold": true},
        "generic_subheading": {"color": "#8a8a8a"}
    }},
    "heading": {"bold": true},
    "h1": {"prefix": "# ", "color": "%[1]s", "bold": true},
    "h2": {"prefix": "## ", "color": "%[2]s", "bold": true},
    "h3": {"prefix": "### ", "color": "%[3]s", "bold": true},
    "h4": {"prefix": "#### ", "bold": true},
    "h5": {"prefix": "##### ", "bold": true},
    "h6": {"prefix": "###### ", "bold": true},
    "list": {"level_indent": 2},
    "item": {"block_prefix": "• "},
    "enumeration": {"block_prefix": ". "},
    "task": {"ticked": "☑ ", "unticked": "☐ "},
    "block_quote": {"color": "245", "italic": true},
    "link": {"color": "%[2]s", "underline": true},
    "hr": {"color": "#5f5f5f"}
}`, Hex(Pink), Hex(Lavender), Hex(Violet))

// Markdown is the glamour style of the chat and of the files card, as JSON.
func Markdown() []byte { return []byte(markdownStyle) }

// MarkdownDocument is Markdown for reading as a page: the style of the chat
// without the # of the headings, which are told apart by their color and, the
// first of them, by an underline.
func MarkdownDocument() []byte {
	var style map[string]map[string]any
	if err := json.Unmarshal(Markdown(), &style); err != nil {
		return Markdown()
	}
	for _, level := range []string{"h1", "h2", "h3", "h4", "h5", "h6"} {
		delete(style[level], "prefix")
	}
	for _, level := range []string{"h2", "h3", "h4", "h5", "h6"} {
		style[level]["underline"] = false
	}
	style["h1"]["underline"] = true
	out, err := json.Marshal(style)
	if err != nil {
		return Markdown()
	}
	return out
}
