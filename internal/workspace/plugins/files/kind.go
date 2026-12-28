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
	csvFormat
	tsvFormat
	logFormat
	tomlFormat
)

// kindOf selects the preview format by file extension, and by the whole name for
// the lock files known to be TOML: the extension .lock says nothing, since those
// of other tools are JSON, YAML or a format of their own.
func kindOf(path string) previewKind {
	switch strings.ToLower(filepath.Base(path)) {
	case "cargo.lock", "poetry.lock", "uv.lock":
		return tomlFormat
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown":
		return markdownPreview
	case ".json":
		return jsonFormat
	case ".yaml", ".yml":
		return yamlFormat
	case ".jsonl", ".ndjson":
		return jsonlFormat
	case ".csv":
		return csvFormat
	case ".tsv":
		return tsvFormat
	case ".log":
		return logFormat
	case ".toml":
		return tomlFormat
	}
	return noPreview
}

// mayBeAPI reports whether a file of the format can describe an API. Only its
// root says whether it does, which previewDoc.api tells once it is read.
func (k previewKind) mayBeAPI() bool { return k == jsonFormat || k == yamlFormat }

// hasPreview reports whether the file offers preview modes.
func hasPreview(path string) bool { return kindOf(path) != noPreview }

// data reports whether the format is structured data, shown by its own reader.
func (k previewKind) data() bool {
	switch k {
	case jsonFormat, yamlFormat, jsonlFormat, csvFormat, tsvFormat, logFormat, tomlFormat:
		return true
	}
	return false
}

// sizeNote is what the preview says of a file past the size it reads.
func (k previewKind) sizeNote() string {
	switch k {
	case jsonFormat:
		return jsonSizeNote
	case yamlFormat:
		return yamlSizeNote
	case jsonlFormat:
		return jsonlSizeNote
	case csvFormat:
		return csvSizeNote
	case tsvFormat:
		return tsvSizeNote
	case logFormat:
		return logSizeNote
	case tomlFormat:
		return tomlSizeNote
	}
	return truncatedNote
}

// render draws the selected format, using the block cache only for Markdown and
// the record cache only for JSON Lines; folded folds the nested values of JSON
// Lines, and shows a JSON or YAML file that describes an API as a tree instead of
// a summary.
func (k previewKind) render(src string, width int, folded bool, blocks, records *blockCache) previewDoc {
	switch k {
	case jsonFormat:
		return renderJSONFile(src, width, folded)
	case yamlFormat:
		return renderYAMLFile(src, width, folded)
	case jsonlFormat:
		return renderJSONL(src, width, folded, records)
	case csvFormat, tsvFormat:
		return renderCSV(src, width, k)
	case logFormat:
		return renderLog(src, width, false)
	case tomlFormat:
		return renderTOML(src, width)
	}
	return renderPreview(src, width, blocks)
}
