// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import "strings"

// diffTags is what a patch says of a file as a whole.
type diffTags uint8

const (
	diffNew diffTags = 1 << iota
	diffDeleted
	diffRenamed
	diffCopied
	diffModeChanged
	diffBinary
)

// diffTagNames has the word of each tag, in the order they are drawn.
var diffTagNames = [...]string{"new", "deleted", "renamed", "copied", "mode changed", "binary"}

// diffNowhere is the name of the side that a new or a deleted file does not have.
const diffNowhere = "/dev/null"

// diffNames is what the header of a file says of it, as written.
type diffNames struct {
	git           bool
	command       string // the two names in the line "diff --git"
	before, after string // in the lines "--- " and "+++ "
	source, moved string // of a rename or a copy, which have no prefix
	tags          diffTags
}

// gitLine reads a line that git writes between "diff --git" and the names.
func (n *diffNames) gitLine(text string) bool {
	for _, known := range [...]struct {
		start string
		tag   diffTags
		name  *string
	}{
		{"index ", 0, nil},
		{"similarity index ", 0, nil},
		{"dissimilarity index ", 0, nil},
		{"new file mode ", diffNew, nil},
		{"deleted file mode ", diffDeleted, nil},
		{"old mode ", diffModeChanged, nil},
		{"new mode ", diffModeChanged, nil},
		{"rename from ", diffRenamed, &n.source},
		{"rename to ", diffRenamed, &n.moved},
		{"copy from ", diffCopied, &n.source},
		{"copy to ", diffCopied, &n.moved},
	} {
		rest, ok := strings.CutPrefix(text, known.start)
		if !ok {
			continue
		}
		n.tags |= known.tag
		if known.name != nil {
			*known.name = rest
		}
		return true
	}
	return false
}

// resolve is the name of the file, the one it had when it was renamed or copied,
// and its tags.
func (n *diffNames) resolve() (path, from string, tags []string) {
	before, after, moved := diffName(n.before), diffName(n.after), diffName(n.moved)
	if before == diffNowhere {
		n.tags |= diffNew
	}
	if after == diffNowhere {
		n.tags |= diffDeleted
	}
	switch {
	case after != "" && after != diffNowhere:
		path = n.bare(after, before, moved, 'b')
	case before != "" && before != diffNowhere:
		path = n.bare(before, after, moved, 'a')
	case moved != "":
		path = moved
	case n.git:
		path = diffCommandName(n.command)
	}
	if n.tags&(diffRenamed|diffCopied) != 0 {
		from = diffName(n.source)
	}
	for i, word := range diffTagNames {
		if n.tags&(1<<i) != 0 {
			tags = append(tags, word)
		}
	}
	return path, from, tags
}

// bare is name without the prefix that git puts before it. Outside a section of
// git, a/ is taken as one only when the other name is the same one after b/, since
// diff writes the names of real folders, or when there is no other file, which only
// git writes: side is then the prefix of its side, 'a' or 'b'. Nor is it a prefix
// when git was told to write none, which shows in both names of its line being the
// same, or in the new name of a rename, which never has one.
func (n *diffNames) bare(name, other, moved string, side byte) string {
	rest, ok := diffUnprefixed(name)
	if !ok {
		return name
	}
	if n.git {
		if _, _, same := diffHalves(n.command); same || name == moved {
			return name
		}
		return rest
	}
	if other == diffNowhere && name[0] == side {
		return rest
	}
	otherRest, ok := diffUnprefixed(other)
	if ok && rest == otherRest && (name[0] == 'a' && other[0] == 'b' || name[0] == 'b' && other[0] == 'a') {
		return rest
	}
	return name
}

// diffUnprefixed takes off one of the prefixes that git writes: a/ and b/, or the
// ones of diff.mnemonicPrefix for the index, the work tree, a commit and an object.
func diffUnprefixed(name string) (string, bool) {
	if len(name) > 2 && name[1] == '/' && strings.IndexByte("abiwco", name[0]) >= 0 {
		return name[2:], true
	}
	return name, false
}

// diffHalves parts two names written with a space between them, and reports
// whether they are the same text. ok is false when they are not halves alike.
func diffHalves(names string) (first, second string, same bool) {
	half := len(names) / 2
	if len(names)%2 == 0 || names[half] != ' ' {
		return "", "", false
	}
	return names[:half], names[half+1:], names[:half] == names[half+1:]
}

// diffCommandName is the name of a file from the line "diff --git" alone, for a
// file whose section has no other: the new one. Names with spaces are not quoted,
// so where the first ends is only sure when both are the same.
func diffCommandName(names string) string {
	if first, second, same := diffHalves(names); same {
		return diffName(first)
	} else if first != "" {
		a, okA := diffUnprefixed(diffName(first))
		b, okB := diffUnprefixed(diffName(second))
		if okA && okB && a == b {
			return b
		}
	}
	second := ""
	if end := diffQuoteEnd(names); end > 0 && end < len(names) && names[end] == ' ' {
		second = names[end+1:]
	} else if at := strings.Index(names, ` "`); at >= 0 {
		second = names[at+1:]
	} else if at := strings.LastIndex(names, " b/"); at >= 0 {
		second = names[at+1:]
	} else if strings.Count(names, " ") == 1 {
		_, second, _ = strings.Cut(names, " ")
	}
	if second == "" {
		return names
	}
	name, _ := diffUnprefixed(diffName(second))
	return name
}

// diffBinaryNames parts the names in "Binary files X and Y differ". They are not
// quoted, so with more than one " and " the middle one is taken when the names
// are as long as each other.
func diffBinaryNames(names string) (before, after string) {
	const and = " and "
	if half := (len(names) - len(and)) / 2; half > 0 && strings.HasPrefix(names[half:], and) {
		return names[:half], names[half+len(and):]
	}
	before, after, _ = strings.Cut(names, and)
	return before, after
}

// diffName reads a name as written in a header: up to a tab, after which comes a
// date, or in quotes. One in quotes that are not well written stays as it is.
func diffName(text string) string {
	if end := diffQuoteEnd(text); end > 0 && (end == len(text) || text[end] == '\t') {
		if name, ok := diffUnquote(text[1 : end-1]); ok {
			return name
		}
	}
	name, _, _ := strings.Cut(text, "\t")
	return name
}

// diffQuoteEnd is where the quotes that text starts with end, or 0.
func diffQuoteEnd(text string) int {
	if text == "" || text[0] != '"' {
		return 0
	}
	for i := 1; i < len(text); i++ {
		switch text[i] {
		case '\\':
			i++
		case '"':
			return i + 1
		}
	}
	return 0
}

// diffUnquote decodes a name that git wrote in quotes, where a byte that is not
// plain ASCII is three octal digits. The bytes may not be text, or be controls.
func diffUnquote(text string) (string, bool) {
	if strings.IndexByte(text, '\\') < 0 {
		return text, true
	}
	name := make([]byte, 0, len(text))
	for i := 0; i < len(text); i++ {
		if text[i] != '\\' {
			name = append(name, text[i])
			continue
		}
		i++
		if i == len(text) {
			return "", false
		}
		if at := strings.IndexByte(`abtnvfr"\`, text[i]); at >= 0 {
			name = append(name, "\a\b\t\n\v\f\r\"\\"[at])
			continue
		}
		if i+3 > len(text) || text[i] > '3' {
			return "", false
		}
		value := 0
		for _, digit := range []byte(text[i : i+3]) {
			if digit < '0' || digit > '7' {
				return "", false
			}
			value = value*8 + int(digit-'0')
		}
		name = append(name, byte(value))
		i += 2
	}
	return strings.ToValidUTF8(string(name), "\ufffd"), true
}
