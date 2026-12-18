// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"path/filepath"
	"strings"
)

type previewKind int

const (
	noPreview previewKind = iota
	markdownPreview
	jsonFormat
)

func kindOf(path string) previewKind {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown":
		return markdownPreview
	case ".json":
		return jsonFormat
	}
	return noPreview
}

func hasPreview(path string) bool { return kindOf(path) != noPreview }

func (k previewKind) render(src string, width int, blocks *blockCache) previewDoc {
	if k == jsonFormat {
		return renderJSON(src, width)
	}
	return renderPreview(src, width, blocks)
}
