// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"math"
	"mime"
	"slices"
	"strconv"
	"strings"
)

// diffRange is the lines of one side of a block.
type diffRange struct{ start, count int }

// header reads the header of a block and the lines of the block.
func (r *diffReader) header(text string, next int) bool {
	switch r.place {
	case diffMailHead, diffMailText, diffMailStat:
		return false // someone writes about a block, which git never has before a file
	}
	if strings.HasPrefix(strings.TrimLeft(text, "@"), " -") && strings.HasPrefix(text, "@@@") {
		r.enterFile()
		r.unread("combined", next)
		return true
	}
	if !strings.HasPrefix(text, "@@ -") {
		return false
	}
	r.enterFile()
	header := r.line
	r.take(next)
	before, after, title, ok := diffHeader(text)
	// The numbers count up from the header, one for each line at most, and must
	// not overflow on the way.
	if limit := math.MaxInt - len(r.src); !ok || before.start > limit || after.start > limit {
		r.add(diffLine{kind: diffNote, src: header, text: "! block header not valid" + diffAtLine(header)})
		r.place = diffLost
		return true
	}
	r.add(diffLine{kind: diffHunk, src: header, text: title})
	r.block(header, before, after)
	return true
}

// enterFile makes a file the part in course: the one that was, the one before
// the text in course, or one without a name.
func (r *diffReader) enterFile() {
	switch {
	case r.inFile():
	case r.resume:
		last := len(r.patch.parts) - 1
		r.patch.parts, r.starts = r.patch.parts[:last], r.starts[:last]
	default:
		r.open(true)
	}
	r.place, r.resume, r.blank = diffInFile, false, -1
}

// block reads the lines of a block as far as they look like its own, and notes
// when they are not as many as its header says.
func (r *diffReader) block(header int, before, after diffRange) {
	first := len(r.lines)
	old, now, added, removed := 0, 0, 0, 0
lines:
	for r.offset < len(r.src) {
		text, next := r.lineAt(r.offset)
		complete := old >= before.count && now >= after.count
		line := diffLine{src: r.line}
		switch {
		case text == "":
			if complete {
				break lines
			}
			line.number = after.start + now
			old++
			now++
		case text[0] == ' ':
			line.number, line.text = after.start+now, text[1:]
			old++
			now++
		case text[0] == '+':
			line.kind, line.number, line.text = diffAdded, after.start+now, text[1:]
			now++
			added++
		case text[0] == '-':
			exact := old+1 == before.count && now+1 == after.count
			if r.endsBlock(text, next, complete, exact) {
				break lines
			}
			line.kind, line.number, line.text = diffRemoved, before.start+old, text[1:]
			old++
			removed++
		case text[0] == '\\':
			line.kind, line.text = diffNoEnd, strings.TrimPrefix(text[1:], " ")
		default:
			break lines
		}
		r.add(line)
		r.take(next)
	}
	// An editor leaves empty lines at the end, which are not of the block.
	for (old > before.count || now > after.count) && len(r.lines) > first {
		last := r.lines[len(r.lines)-1]
		if last.kind != diffContext || last.text != "" {
			break
		}
		r.lines = r.lines[:len(r.lines)-1]
		old--
		now--
	}
	part := &r.patch.parts[len(r.patch.parts)-1]
	part.added += added
	part.removed += removed
	for _, line := range r.lines[first:] {
		r.patch.last = max(r.patch.last, line.number)
	}
	if old != before.count || now != after.count {
		r.lines = slices.Insert(r.lines, first, diffLine{kind: diffNote, src: header, text: "! block of " +
			strconv.Itoa(old) + " old and " + strconv.Itoa(now) + " new lines, not the " +
			strconv.Itoa(before.count) + " and " + strconv.Itoa(after.count) + " of its header" + diffAtLine(header)})
	}
}

// endsBlock reports whether a line that starts with "-" is not of the block but
// the signature of a mail or the names of the next file. A removed line can look
// like either. Before the block is complete, the names take a header after them,
// unless they are exactly what is missing.
func (r *diffReader) endsBlock(text string, next int, complete, exact bool) bool {
	if r.signs(text, next, complete) {
		return true
	}
	if !strings.HasPrefix(text, "--- ") || !strings.HasPrefix(r.src[next:], "+++ ") {
		return false
	}
	if complete {
		return true
	}
	_, next = r.lineAt(next)
	return !exact && strings.HasPrefix(r.src[next:], "@@ -")
}

// diffHeader reads "@@ -a,b +c,d @@ title". A count left out is one.
func diffHeader(text string) (before, after diffRange, title string, ok bool) {
	rest := strings.TrimPrefix(text, "@@ -")
	if before, rest, ok = diffSide(rest); !ok {
		return
	}
	if rest, ok = strings.CutPrefix(rest, " +"); !ok {
		return
	}
	if after, rest, ok = diffSide(rest); !ok {
		return
	}
	title, ok = strings.CutPrefix(rest, " @@")
	return before, after, strings.TrimPrefix(title, " "), ok
}

// diffSide reads the start and the count of one side of a header.
func diffSide(text string) (side diffRange, rest string, ok bool) {
	side.count = 1
	if side.start, rest, ok = diffNumber(text); !ok {
		return side, rest, false
	}
	if count, found := strings.CutPrefix(rest, ","); found {
		side.count, rest, ok = diffNumber(count)
	}
	return side, rest, ok
}

// diffNumber reads the digits text starts with. It is not ok without any, or
// when they are more than an int holds.
func diffNumber(text string) (n int, rest string, ok bool) {
	i := 0
	for ; i < len(text) && text[i] >= '0' && text[i] <= '9'; i++ {
		digit := int(text[i] - '0')
		if n > (math.MaxInt-digit)/10 {
			return 0, text, false
		}
		n = n*10 + digit
	}
	return n, text[i:], i > 0
}

// diffPayloadLine reports whether text is of the content of a binary file, whose
// base 85 has no spaces. Any other line ends it, such as the next commit in what
// git log writes.
func diffPayloadLine(text string) bool {
	return strings.IndexByte(text, ' ') < 0 || strings.HasPrefix(text, "literal ") || strings.HasPrefix(text, "delta ")
}

// diffStatLine reports whether text is of the table of files of a mail, where each
// line starts with one space. What a person writes over it does not.
func diffStatLine(text string) bool {
	return len(text) > 1 && text[0] == ' ' && text[1] != ' '
}

// diffMailStart reports whether text is the line git starts each mail with:
// "From", the name of the commit and a date.
func diffMailStart(text string) bool {
	hash, ok := strings.CutPrefix(text, "From ")
	digits := diffHashDigits(hash)
	return ok && (digits == 40 || digits == 64) && strings.HasPrefix(hash[digits:], " ") // SHA-1 and SHA-256
}

// diffLineBreaks makes a space of each line break that a header can bring in.
var diffLineBreaks = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ")

// diffDecoded decodes the words of a header that mail programs write in ASCII,
// such as "=?UTF-8?q?caf=C3=A9?=". One that is not well written stays as it is.
func diffDecoded(text string) string {
	if !strings.Contains(text, "=?") {
		return text
	}
	decoder := mime.WordDecoder{}
	decoded, err := decoder.DecodeHeader(text)
	if err != nil {
		return text
	}
	return strings.ToValidUTF8(diffLineBreaks.Replace(decoded), "\ufffd")
}

// diffCommitStart reports whether text is the line git log starts a commit with.
// A name may be cut short, to 7 digits as git does or more.
func diffCommitStart(text string) bool {
	hash, ok := strings.CutPrefix(text, "commit ")
	digits := diffHashDigits(hash)
	return ok && digits >= 7 && digits <= 64 && (digits == len(hash) || hash[digits] == ' ')
}

// diffHashDigits is how many hexadecimal digits text starts with.
func diffHashDigits(text string) int {
	return len(text) - len(strings.TrimLeft(text, "0123456789abcdef"))
}

// diffAtLine is the end of a note about a line, given from 0.
func diffAtLine(line int) string { return " (line " + strconv.Itoa(line+1) + ")" }
