// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/discorgento/ouija/internal/atomicfile"
	"github.com/discorgento/ouija/internal/termsafe"
	"github.com/discorgento/ouija/internal/workspace/ui"
)

// doc is the text of a file being edited. One with changes not saved is kept by
// the plugin, so that closing the card loses nothing.
type doc struct {
	buffer
	disk      string   // the file as read or last saved
	was       [][]rune // and its lines
	version   int      // counts the changes of the text
	bom, crlf bool
	final     bool // it ends in a line break
	dirty     bool
	marks     []change // of its margin, by line
	warned    string   // what saving warned of: asked again of the same, it does it
}

const bom = string(rune(0xfeff))

// loadDoc reads the file at path to be edited, or says why it cannot be: only
// what can be written back exactly as it was is.
func loadDoc(path string) (d *doc, why string) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, "It cannot be edited."
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, "It cannot be read."
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxRead+1))
	switch {
	case err != nil:
		return nil, "It cannot be read."
	case len(data) > maxRead:
		return nil, "Too big to edit here: use open with…"
	}
	return parseDoc(data)
}

// parseDoc is the text of a file holding data, or why it cannot be edited.
func parseDoc(data []byte) (d *doc, why string) {
	if !utf8.Valid(data) {
		return nil, "Not text: it cannot be edited here."
	}
	d = &doc{disk: string(data)}
	text, hasBOM := strings.CutPrefix(string(data), bom)
	d.bom = hasBOM
	// Line breaks of Windows are kept, when all of them are.
	if n := strings.Count(text, "\r\n"); n > 0 && n == strings.Count(text, "\n") {
		d.crlf, text = true, strings.ReplaceAll(text, "\r\n", "\n")
	}
	// What is not printed could not be seen while editing.
	if termsafe.Clean(text) != text {
		return nil, "It has hidden characters or mixed line breaks: use open with…"
	}
	d.final = text == "" || strings.HasSuffix(text, "\n")
	d.buffer = newBuffer(strings.TrimSuffix(text, "\n"))
	d.was = slices.Clone(d.lines) // a line is never changed in place
	return d, ""
}

// emptyNote distinguishes an untouched empty file from an empty edit or a restored draft.
func (d *doc) emptyNote() string {
	if d.disk == "" && d.version == 0 && !d.dirty {
		return emptyFileNote
	}
	return ""
}

// encode is the text as the file is to have it.
func (d *doc) encode() string {
	s := d.String()
	if d.final && s != "" {
		s += "\n"
	}
	if d.crlf {
		s = strings.ReplaceAll(s, "\n", "\r\n")
	}
	if d.bom {
		s = bom + s
	}
	return s
}

// save writes the file. One that changed since it was read, or a link that
// leads out of the project, takes asking twice. It returns what to say.
func (d *doc) save(path, root string) string {
	info, err := os.Stat(path)
	switch {
	case err == nil && !info.Mode().IsRegular(): // reading a pipe would wait for ever
		return "Not a regular file anymore."
	case err == nil && info.Mode().Perm()&0o200 == 0: // replacing it would get around that
		return "The file is read-only."
	}
	why := outside(path, root)
	if err != nil || !d.onDisk(path) {
		why = "Changed on disk! Save again to overwrite it."
	}
	if asked := why + fmt.Sprint(stampOf(path)); why != "" && d.warned != asked {
		d.warned = asked // one that changes again is warned of again
		return why
	}
	data := d.encode()
	if err := atomicfile.Write(path, []byte(data), 0o644, true); err != nil {
		return "It could not be saved."
	}
	d.disk, d.was, d.dirty, d.warned = data, slices.Clone(d.lines), false, ""
	return "Saved."
}

// onDisk reports whether the file is still as it was read.
func (d *doc) onDisk(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	now, err := io.ReadAll(io.LimitReader(file, int64(len(d.disk))+1))
	return err == nil && string(now) == d.disk
}

// outside warns of a link in the project that leads out of it, which a
// repository may hold to have another file written.
func outside(path, root string) string {
	to, err := filepath.EvalSymlinks(path)
	base, errBase := filepath.EvalSymlinks(root)
	if err != nil || errBase != nil || !within(root, path) || within(base, to) {
		return ""
	}
	return "A link to " + ui.OneLine(to) + ": save again to write it."
}

func within(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && filepath.IsLocal(rel)
}
