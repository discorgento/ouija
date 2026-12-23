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
	yamlFormat
	jsonlFormat
)

// kindOf selects the preview format by file extension.
func kindOf(path string) previewKind {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown":
		return markdownPreview
	case ".json":
		return jsonFormat
	case ".yaml", ".yml":
		return yamlFormat
	case ".jsonl", ".ndjson":
		return jsonlFormat
	}
	return noPreview
}

// hasPreview reports whether the file offers preview modes.
func hasPreview(path string) bool { return kindOf(path) != noPreview }

// data reports whether the format is structured data, shown by its own reader.
func (k previewKind) data() bool { return k == jsonFormat || k == yamlFormat || k == jsonlFormat }

// sizeNote is what the preview says of a file past the size it reads.
func (k previewKind) sizeNote() string {
	switch k {
	case jsonFormat:
		return jsonSizeNote
	case yamlFormat:
		return yamlSizeNote
	case jsonlFormat:
		return jsonlSizeNote
	}
	return truncatedNote
}

// render draws the selected format, using the block cache only for Markdown and
// the record cache only for JSON Lines; folded folds the nested values of JSON
// Lines.
func (k previewKind) render(src string, width int, folded bool, blocks, records *blockCache) previewDoc {
	switch k {
	case jsonFormat:
		return renderJSON(src, width)
	case yamlFormat:
		return renderYAML(src, width)
	case jsonlFormat:
		return renderJSONL(src, width, folded, records)
	}
	return renderPreview(src, width, blocks)
}
