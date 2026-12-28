// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import "strings"

// diffKind is what a line of a patch is.
type diffKind uint8

const (
	diffContext diffKind = iota
	diffAdded
	diffRemoved
	diffHunk    // the header of a block: text is its title, which may be empty
	diffNoEnd   // "\ No newline at end of file", which is about the line before it
	diffNote    // a warning
	diffSubject // the subject of a mail
	diffProse   // any other text around the files
)

// diffLine is a line of a patch to draw.
type diffLine struct {
	kind   diffKind
	src    int    // line of the patch, from 0
	number int    // line of the changed file: the new one, or the old one when removed
	text   string // as written, without its sign
}

// diffPart is a file of a patch, or the text before, between or after files.
type diffPart struct {
	file           bool
	src            int    // line of the patch it starts at, from 0
	path, from     string // from only when the file had another name
	tags           []string
	added, removed int
	lines          []diffLine
}

// diffPatch is a patch read, in the order it is written.
type diffPatch struct {
	parts                 []diffPart
	files, added, removed int
	last                  int // the highest number of a line, for the width of its column
}

// diffPlace is where in a patch the reader is, between two blocks.
type diffPlace uint8

const (
	diffOutside  diffPlace = iota // in no file
	diffGitHead                   // in a git section, before its "--- " and "+++ "
	diffInFile                    // in a file whose names were read
	diffLost                      // after a block header not valid, up to the next header
	diffPayload                   // in the content of a binary file
	diffSkipped                   // in a format that is not read
	diffMailHead                  // in the headers of a mail
	diffMailText                  // in the message of a mail
	diffMailStat                  // after the message of a mail: its table of files, and what was written over it
)

// diffReader reads a patch in one pass. The lines of every part are in one
// slice, in order, and starts says where those of each part begin.
type diffReader struct {
	src    string
	offset int // of the next line
	line   int // number of the next line, from 0

	patch  diffPatch
	lines  []diffLine
	starts []int

	place  diffPlace
	mail   bool      // in a mail, which ends with a signature
	resume bool      // the last part is text right after a file, which a block takes up again
	apart  bool      // the next text does not go on from the last part
	names  diffNames // of the file in course
	named  bool      // names went to its part, which is done once: they can be long
	blank  int       // line of the first of the empty lines not written yet, or -1
}

// readDiff reads the unified diffs of src.
func readDiff(src string) diffPatch {
	r := &diffReader{src: src, blank: -1, named: true}
	// Only an empty line takes less than two bytes, and few of those are drawn:
	// without the limit a file of 1 MiB of line breaks would ask for 40 MiB.
	r.lines = make([]diffLine, 0, min(strings.Count(src, "\n"), len(src)/2)+1)
	for r.offset < len(src) {
		r.step()
	}
	return r.finish()
}

// finish closes the last file, gives each part its lines and adds the totals up.
func (r *diffReader) finish() diffPatch {
	r.name()
	p := &r.patch
	end := len(r.lines)
	for i := len(p.parts) - 1; i >= 0; i-- {
		part := &p.parts[i]
		part.lines = r.lines[r.starts[i]:end:end]
		end = r.starts[i]
		p.added += part.added
		p.removed += part.removed
		if part.file {
			p.files++
		}
	}
	return *p
}

// lineAt is the line that starts at offset, without its line break, and the
// offset of the one after it.
func (r *diffReader) lineAt(offset int) (text string, next int) {
	text, next = r.src[offset:], len(r.src)
	if end := strings.IndexByte(text, '\n'); end >= 0 {
		text, next = text[:end], offset+end+1
	}
	return strings.TrimSuffix(text, "\r"), next
}

// take passes the line that ends at the offset next.
func (r *diffReader) take(next int) {
	r.offset = next
	r.line++
}

// step reads the next line outside a block, or a whole block.
func (r *diffReader) step() {
	text, next := r.lineAt(r.offset)
	if r.skips(text) || r.starter(text, next) {
		return
	}
	r.take(next)
	line := r.line - 1
	switch r.place {
	case diffGitHead:
		if r.names.gitLine(text) {
			return
		}
		if text == "GIT binary patch" {
			r.names.tags |= diffBinary
			r.place = diffPayload
			return
		}
		if r.remerge(text) {
			r.add(diffLine{kind: diffProse, src: line, text: text})
			return
		}
	case diffPayload:
		if diffPayloadLine(text) {
			return
		}
	case diffMailHead:
		if text == "---" { // the message was deleted by hand
			r.place = diffMailStat
			return
		}
		if text != "" {
			r.mailHeader(text, line)
			return
		}
		r.place = diffMailText
	case diffMailText:
		if text == "---" {
			r.place = diffMailStat
			return
		}
	case diffMailStat:
		if diffStatLine(text) {
			return
		}
	}
	r.prose(text, line)
}

// remerge reports whether text, in the header of a file, is what git show
// --remerge-diff says there of a conflict. The lines that go on with it start
// with a space.
func (r *diffReader) remerge(text string) bool {
	return strings.HasPrefix(text, "remerge ") ||
		strings.HasPrefix(text, " ") && r.blank < 0 && len(r.lines) > r.starts[len(r.starts)-1]
}

// skips passes a line of a format that is not read, up to where it ends. Only a
// line of diff, a mail or a commit ends it: its own lines look like those of
// other files.
func (r *diffReader) skips(text string) bool {
	if r.place != diffSkipped {
		return false
	}
	if strings.HasPrefix(text, "diff ") || diffMailStart(text) || diffCommitStart(text) {
		r.place = diffOutside
		return false
	}
	_, next := r.lineAt(r.offset)
	r.take(next)
	return true
}

// starter reads a line that starts a file, a block or a mail, or that ends one.
func (r *diffReader) starter(text string, next int) bool {
	if text == "" {
		return false
	}
	switch text[0] {
	case 'd':
		return r.diffCommand(text, next)
	case 'F':
		if !diffMailStart(text) {
			return false
		}
		r.close()
		r.take(next)
		r.mail, r.place = true, diffMailHead
		return true
	case 'B':
		return r.binaryFiles(text, next)
	case '@':
		return r.header(text, next)
	case '*':
		return r.contextDiff(text, next)
	case '-':
		return r.filePair(text, next) || r.signature(text, next)
	}
	return false
}

// diffCommand reads the line that starts a section of git, or leaves out the
// command that diff -r writes before the names of each file, which say the same.
func (r *diffReader) diffCommand(text string, next int) bool {
	if names, ok := strings.CutPrefix(text, "diff --git "); ok {
		r.open(true)
		r.take(next)
		r.names = diffNames{git: true, command: names}
		r.place = diffGitHead
		return true
	}
	name, ok := strings.CutPrefix(text, "diff --cc ")
	if !ok {
		name, ok = strings.CutPrefix(text, "diff --combined ")
	}
	if !ok {
		if !strings.HasPrefix(text, "diff -") || !r.pairAt(next) {
			return false
		}
		r.take(next)
		r.place, r.resume, r.blank = diffOutside, false, -1
		return true
	}
	r.open(true)
	r.names.moved = name
	r.unread("combined", next)
	return true
}

// unread notes that the format of the file in course is not read, and skips it.
func (r *diffReader) unread(format string, next int) {
	r.add(diffLine{kind: diffNote, src: r.line, text: "! " + format + " diff not supported" + diffAtLine(r.line)})
	r.take(next)
	r.place = diffSkipped
}

// binaryFiles reads the line that diff writes for a binary file.
func (r *diffReader) binaryFiles(text string, next int) bool {
	names, ok := strings.CutPrefix(text, "Binary files ")
	if !ok {
		return false
	}
	if names, ok = strings.CutSuffix(names, " differ"); !ok {
		return false
	}
	before, after := diffBinaryNames(names)
	if before == "" || after == "" {
		return false // a sentence
	}
	if r.place != diffGitHead {
		r.open(true)
		r.names.before, r.names.after = before, after
	}
	r.names.tags |= diffBinary
	r.place = diffInFile // this line ends the header: names after it are of another file
	r.take(next)
	return true
}

// contextDiff reads the lines that start a file in the old format of diff: its two
// names and a row of stars.
func (r *diffReader) contextDiff(text string, next int) bool {
	before, ok := strings.CutPrefix(text, "*** ")
	if !ok {
		return false
	}
	following, end := r.lineAt(next)
	after, ok := strings.CutPrefix(following, "--- ")
	if !ok || !strings.HasPrefix(r.src[end:], "***************") {
		return false
	}
	if r.place != diffGitHead {
		r.open(true)
	}
	r.names.before, r.names.after = before, after
	r.unread("context", next)
	return true
}

// filePair reads the two lines with the names of a file, which start one unless
// the section of git in course still waits for them.
func (r *diffReader) filePair(text string, next int) bool {
	before, ok := strings.CutPrefix(text, "--- ")
	if !ok {
		return false
	}
	following, end := r.lineAt(next)
	after, ok := strings.CutPrefix(following, "+++ ")
	if !ok {
		return false
	}
	if r.place != diffGitHead {
		r.open(true)
	}
	r.names.before, r.names.after = before, after
	r.place = diffInFile
	r.take(next)
	r.take(end)
	return true
}

// pairAt reports whether the two lines from offset have the names of a file.
func (r *diffReader) pairAt(offset int) bool {
	if !strings.HasPrefix(r.src[offset:], "--- ") {
		return false
	}
	_, next := r.lineAt(offset)
	return strings.HasPrefix(r.src[next:], "+++ ")
}

// signature leaves out the end that git writes in a mail: a line with "-- " and
// one with its version.
func (r *diffReader) signature(text string, next int) bool {
	if !r.mail && !r.inFile() || !r.signs(text, next, true) {
		return false
	}
	versioned := r.versionAt(next)
	r.close()
	r.take(next)
	if versioned {
		_, end := r.lineAt(next)
		r.take(end)
	}
	return true
}

// signs reports whether text starts the signature of a mail. A removed "- " is
// written the same, so the line after it tells: a version of git always makes a
// signature, since no line of a block starts with a digit. Any other text, which
// the user can choose, makes one only in a mail, after a complete block, and when
// it is not a line that goes on with the patch.
func (r *diffReader) signs(text string, next int, complete bool) bool {
	if text != "-- " {
		return false
	}
	if r.versionAt(next) {
		return true
	}
	if !complete || !r.mail || !r.inFile() {
		return false
	}
	rest := r.src[next:]
	return rest == "" || strings.IndexByte(` +-\@`, rest[0]) < 0 && !strings.HasPrefix(rest, "diff ")
}

// versionAt reports whether the line at offset is the version of git that ends a
// mail.
func (r *diffReader) versionAt(offset int) bool {
	return offset < len(r.src) && r.src[offset] >= '0' && r.src[offset] <= '9'
}

// inFile reports whether a file is in course.
func (r *diffReader) inFile() bool {
	switch r.place {
	case diffGitHead, diffInFile, diffLost, diffPayload:
		return true
	}
	return false
}

// close ends the file or the text in course.
func (r *diffReader) close() {
	r.name()
	r.place, r.mail, r.resume, r.apart, r.blank = diffOutside, false, false, true, -1
}

// name gives the file in course what its header says of it.
func (r *diffReader) name() {
	if r.named {
		return
	}
	part := &r.patch.parts[len(r.patch.parts)-1]
	part.path, part.from, part.tags = r.names.resolve()
	r.named = true
}

// open starts a part at the next line, a file or text.
func (r *diffReader) open(file bool) {
	r.name()
	r.patch.parts = append(r.patch.parts, diffPart{file: file, src: r.line})
	r.starts = append(r.starts, len(r.lines))
	r.resume, r.apart, r.blank = false, false, -1
	if file {
		r.names, r.named = diffNames{}, false
	}
}

// add writes a line in the part in course.
func (r *diffReader) add(line diffLine) { r.lines = append(r.lines, line) }

// prose writes a line of text. Empty lines wait for one that is not, so that
// they make one line and none at the ends of a part.
func (r *diffReader) prose(text string, line int) {
	if strings.TrimLeft(text, " \t") == "" {
		if r.blank < 0 {
			r.blank = line
		}
		return
	}
	r.text(diffLine{kind: diffProse, src: line, text: text})
}

// text writes a line of text, in a part of its own when a file is in course.
func (r *diffReader) text(line diffLine) {
	parts := r.patch.parts
	if r.place != diffLost && (r.apart || len(parts) == 0 || parts[len(parts)-1].file) {
		resume := r.inFile()
		r.open(false)
		r.patch.parts[len(parts)].src = line.src // the reader is already past it
		r.resume = resume
		if resume {
			r.place = diffOutside
		}
	}
	if r.blank >= 0 && len(r.lines) > r.starts[len(r.starts)-1] {
		r.add(diffLine{kind: diffProse, src: r.blank})
	}
	r.blank = -1
	r.add(line)
}

// mailHeader writes a header of a mail. Those that only say how the mail is
// encoded, which git adds when a name or the message has an accent, are left out.
func (r *diffReader) mailHeader(text string, line int) {
	name, value, ok := strings.Cut(text, ":")
	if !ok {
		r.prose(text, line)
		return
	}
	switch strings.ToLower(name) {
	case "mime-version", "content-type", "content-transfer-encoding":
		r.unfold("")
	case "subject":
		if subject := strings.TrimSpace(diffDecoded(r.unfold(value))); subject != "" {
			r.text(diffLine{kind: diffSubject, src: line, text: subject})
		}
	case "from":
		r.prose(diffDecoded(r.unfold(text)), line)
	default:
		r.prose(text, line)
	}
}

// unfold joins text with the lines after it that go on with the same header,
// which start with a space.
func (r *diffReader) unfold(text string) string {
	words := []string{text}
	for r.offset < len(r.src) {
		more, next := r.lineAt(r.offset)
		if more == "" || more[0] != ' ' && more[0] != '\t' {
			break
		}
		words = append(words, strings.TrimSpace(more))
		r.take(next)
	}
	return strings.Join(words, " ")
}
