// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package theme_test

import (
	"encoding/json"
	"strings"
	"testing"

	"charm.land/glamour/v2"

	"github.com/discorgento/ouija/internal/theme"
)

// The style is valid JSON, glamour accepts it, and it paints what it renders.
func TestMarkdownStyleLoads(t *testing.T) {
	if !json.Valid(theme.Markdown()) {
		t.Fatal("the style is not JSON")
	}
	r, err := glamour.NewTermRenderer(glamour.WithStylesFromJSONBytes(theme.Markdown()), glamour.WithWordWrap(40))
	if err != nil {
		t.Fatal(err)
	}
	out, err := r.Render("# a\n\n**b**")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "a") || !strings.Contains(out, "\x1b[") {
		t.Fatalf("not painted: %q", out)
	}
}

// A page has its headings with no # in front, still painted, and the chat keeps it.
func TestMarkdownDocumentHasNoHeadingMark(t *testing.T) {
	render := func(style []byte) string {
		t.Helper()
		r, err := glamour.NewTermRenderer(glamour.WithStylesFromJSONBytes(style), glamour.WithWordWrap(40))
		if err != nil {
			t.Fatal(err)
		}
		out, err := r.Render("# One\n\n## Two\n\n### Three\n\n#### Four\n\nbody")
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	page, chat := render(theme.MarkdownDocument()), render(theme.Markdown())
	if strings.Contains(page, "#") || !strings.Contains(page, "One") || !strings.Contains(page, "\x1b[") {
		t.Fatalf("page: %q", page)
	}
	if !strings.Contains(chat, "# ") {
		t.Fatalf("the chat lost its mark: %q", chat)
	}
}
