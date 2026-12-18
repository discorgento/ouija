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

// kindOf selects the preview format by file extension.
func kindOf(path string) previewKind {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown":
		return markdownPreview
	case ".json":
		return jsonFormat
	}
	return noPreview
}

// hasPreview reports whether the file offers preview modes.
func hasPreview(path string) bool { return kindOf(path) != noPreview }

// data reports whether the format is structured data, shown by its own reader.
func (k previewKind) data() bool { return k == jsonFormat }

// sizeNote is what the preview says of a file past the size it reads.
func (k previewKind) sizeNote() string {
	if k == jsonFormat {
		return jsonSizeNote
	}
	return truncatedNote
}

// render draws the selected format, using the block cache only for Markdown.
func (k previewKind) render(src string, width int, blocks *blockCache) previewDoc {
	if k == jsonFormat {
		return renderJSON(src, width)
	}
	return renderPreview(src, width, blocks)
}
