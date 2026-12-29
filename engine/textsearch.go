// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package engine

import (
	"bytes"
	"context"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/discorgento/ouija/internal/termsafe"
)

// TextLimits bounds a search of the text of a project.
type TextLimits struct {
	Lines   int   // lines found, of all the files
	PerFile int   // and of one
	Files   int   // files looked into
	Size    int64 // bytes of a file looked into
	Snippet int   // runes of a line that are returned
}

// TextLine is a line with what was searched for.
type TextLine struct {
	Line  int    // from 1
	Count int    // how many times it is in the line
	Text  string // the part of the line around the first, safe to print
	Col   int    // the rune of Text where the first starts
	Len   int    // and its runes
}

// TextFile is a file with lines found.
type TextFile struct {
	Path  string // from the project's folder, with slashes
	Lines []TextLine
	More  bool // it has more lines than PerFile
}

// TextReport is what a search left out.
type TextReport struct {
	Full     bool // it stopped at TextLimits.Lines
	TooMany  bool // it stopped at TextLimits.Files
	TimedOut bool // the context's deadline ended it
	Large    int  // files over TextLimits.Size, not looked into
	Failed   int  // files that the search could not go through
}

// readText is what a file is searched as; a variable so a test can make it
// fail.
var readText = searchable

// SearchText looks for term, whatever the case, in the files under root, and
// hands each file that has it to found, in the order of the walk. It leaves
// out what .gitignore names, .git, node_modules, vendor, binaries, protected
// files and every symlink, so nothing outside the project is read. Lines are numbered as
// a reader of the file that drops unsafe characters sees them.
func SearchText(ctx context.Context, root, term string, lim TextLimits, found func(TextFile)) (report TextReport, err error) {
	want := fold(term)
	if want == "" || strings.ContainsRune(want, '\n') {
		return report, nil
	}
	rootAbs, err := canonRoot(root)
	if err != nil {
		return report, err
	}
	r, err := os.OpenRoot(rootAbs)
	if err != nil {
		return report, err
	}
	defer r.Close()
	ignores, links := newIgnoreSet(rootAbs), &linkCheck{}
	files, lines := 0, 0
	var buf bytes.Buffer // of the file being read, one for all of them
	err = filepath.WalkDir(rootAbs, func(p string, d fs.DirEntry, err error) error {
		if cerr := ctx.Err(); cerr != nil {
			return cerr
		}
		if err != nil {
			return nil // unreadable: the rest goes on
		}
		rel := ""
		if p != rootAbs {
			rel, _ = filepath.Rel(rootAbs, p)
			rel = filepath.ToSlash(rel)
		}
		if d.IsDir() {
			if rel != "" && (skipDirs[d.Name()] || d.Name() == "vendor" || isProtectedPath(p) || ignores.ignored(rel, true)) {
				return fs.SkipDir
			}
			ignores.enter(rel, p)
			return nil
		}
		if !d.Type().IsRegular() || d.Name() == ".git" || ignores.ignored(rel, false) {
			return nil
		}
		if files >= lim.Files {
			report.TooMany = true
			return filepath.SkipAll
		}
		files++
		if info, err := d.Info(); err != nil {
			return nil
		} else if info.Size() > lim.Size {
			report.Large++
			return nil
		}
		file := TextFile{Path: rel}
		func() {
			// One file that trips the search does not take the others, nor the
			// program.
			defer func() {
				if recover() != nil {
					report.Failed++
					file.Lines = nil
				}
			}()
			// Through the os.Root, which refuses a link that leads out, and
			// without waiting on a pipe swapped in for the file.
			f, err := r.OpenFile(filepath.FromSlash(rel), os.O_RDONLY|openNonblock, 0)
			if err != nil {
				return
			}
			defer f.Close()
			if info, err := f.Stat(); err != nil || !info.Mode().IsRegular() {
				return
			}
			buf.Reset()
			if _, err := buf.ReadFrom(io.LimitReader(f, lim.Size+1)); err != nil {
				return
			}
			data := buf.Bytes()
			if isBinary(data[:min(len(data), 8000)]) {
				return
			}
			if int64(len(data)) > lim.Size { // it grew
				report.Large++
				return
			}
			file.Lines, file.More = findLines(readText(data), want, min(lim.PerFile, lim.Lines-lines)+1, lim.Snippet)
			// The policy of the file tools, asked only of a file with something
			// to show: it costs more than the search.
			if len(file.Lines) > 0 && verifyOpened(f, rootAbs, p, false, links) != nil {
				file.Lines = nil
			}
		}()
		if len(file.Lines) == 0 {
			return nil
		}
		room := lim.Lines - lines
		if len(file.Lines) > min(lim.PerFile, room) {
			file.Lines = file.Lines[:min(lim.PerFile, room)]
			file.More = true
			report.Full = room <= lim.PerFile
		}
		lines += len(file.Lines)
		if len(file.Lines) > 0 {
			found(file)
		}
		if report.Full {
			return filepath.SkipAll
		}
		return nil
	})
	if err == context.DeadlineExceeded {
		report.TimedOut, err = true, nil
	}
	return report, err
}

// searchable is the text of a file as it is shown: valid, with LF line breaks
// and without what a terminal would act on or not show.
func searchable(data []byte) string {
	if plain(data) { // most source files: nothing to change
		return string(data)
	}
	text := strings.ToValidUTF8(string(data), "�")
	return termsafe.Clean(strings.ReplaceAll(text, "\r\n", "\n"))
}

// plain reports whether data is only printable ASCII, tabs and line breaks.
func plain(data []byte) bool {
	for _, c := range data {
		if (c < 0x20 && c != '\n' && c != '\t') || c >= 0x7f {
			return false
		}
	}
	return true
}

// fold is s in lower case, rune by rune, so that its runes stay in place.
func fold(s string) string { return strings.Map(unicode.ToLower, s) }

// findLines are the first most lines of text that have want, and whether it
// stopped there.
func findLines(text, want string, most, snippet int) (found []TextLine, more bool) {
	low := fold(text)
	if !strings.Contains(low, want) {
		return nil, false
	}
	size := utf8.RuneCountInString(want)
	for n := 1; ; n++ {
		lowLine, lowRest, next := strings.Cut(low, "\n")
		line, rest, _ := strings.Cut(text, "\n")
		if at := strings.Index(lowLine, want); at >= 0 {
			if len(found) == most {
				return found, true
			}
			l := TextLine{Line: n, Count: strings.Count(lowLine, want)}
			l.Text, l.Col, l.Len = clipLine(line, utf8.RuneCountInString(lowLine[:at]), size, snippet)
			found = append(found, l)
		}
		if !next {
			return found, false
		}
		low, text = lowRest, rest
	}
}

// clipLine cuts a line to at most most runes, plus the marks of the cuts, with
// the size runes found at col in sight, and returns where they ended up.
func clipLine(line string, col, size, most int) (string, int, int) {
	runes := []rune(strings.ReplaceAll(line, "\t", " "))
	start := 0
	for start < col && unicode.IsSpace(runes[start]) {
		start++
	}
	if len(runes)-start > most {
		start = max(start, min(col-most/4, len(runes)-most))
	}
	end := min(len(runes), start+most)
	// What is cut through a sequence of characters leaves no loose ones.
	before := termsafe.Clean(string(runes[start:col]))
	match := string(runes[col:min(col+size, end)])
	after := termsafe.Clean(string(runes[min(col+size, end):end]))
	if start > 0 && strings.TrimSpace(string(runes[:start])) != "" {
		before = "…" + before
	}
	if end < len(runes) {
		after += "…"
	}
	return before + match + after, utf8.RuneCountInString(before), utf8.RuneCountInString(match)
}
