// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package files

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// diffText writes a patch read as text, a row for each part and each line, with
// the line of the patch first.
func diffText(p diffPatch) string {
	var out strings.Builder
	for _, part := range p.parts {
		if part.file {
			fmt.Fprintf(&out, "%d file %q", part.src, part.path)
			if part.from != "" {
				fmt.Fprintf(&out, " from %q", part.from)
			}
			if len(part.tags) > 0 {
				fmt.Fprintf(&out, " [%s]", strings.Join(part.tags, ", "))
			}
			fmt.Fprintf(&out, " +%d -%d\n", part.added, part.removed)
		} else {
			fmt.Fprintf(&out, "%d text\n", part.src)
		}
		for _, line := range part.lines {
			fmt.Fprintf(&out, "%d ", line.src)
			switch line.kind {
			case diffContext, diffAdded, diffRemoved:
				fmt.Fprintf(&out, "%d%c%s", line.number, " +-"[line.kind], line.text)
			case diffHunk:
				out.WriteString("@" + line.text)
			case diffNoEnd:
				out.WriteString(`\` + line.text)
			case diffSubject:
				out.WriteString("subject " + line.text)
			case diffNote, diffProse:
				out.WriteString(": " + line.text)
			}
			out.WriteByte('\n')
		}
	}
	return out.String()
}

// diffRows joins the lines of a patch or of what it is read as.
func diffRows(lines ...string) string { return strings.Join(lines, "\n") + "\n" }

const (
	diffMailLine = "From 46806e4248133e75dae8b4c23f7b5f3964b3a274 Mon Sep 17 00:00:00 2001"
	diffPlain    = "--- x\n+++ x\n"
)

func TestReadDiff(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ name, src, want string }{
		{"nothing", "", ""},
		{"only line breaks", "\n\n\n", ""},
		{"one block, numbers from the header", diffRows("diff --git a/x.go b/x.go", "index 1..2 100644", "--- a/x.go", "+++ b/x.go",
			"@@ -10,3 +20,3 @@ func F() {", " one", "-two", "+TWO", " three"),
			diffRows(`0 file "x.go" +1 -1`, "4 @func F() {", "5 20 one", "6 11-two", "7 21+TWO", "8 22 three")},
		{"no line break at the end", diffPlain + "@@ -1 +1 @@\n-a\n+b", diffRows(`0 file "x" +1 -1`, "2 @", "3 1-a", "4 1+b")},
		{"CRLF", "--- x\r\n+++ x\r\n@@ -1,2 +1,2 @@ t\r\n-a\r\n+b\r\n\r\n",
			diffRows(`0 file "x" +1 -1`, "2 @t", "3 1-a", "4 1+b", "5 2 ")},
		{"only one carriage return is dropped", diffPlain + "@@ -0,0 +1 @@\n+a\r\r\n", diffRows(`0 file "x" +1 -0`, "2 @", "3 1+a\r")},
		{"no end of file on both sides", diffPlain + "@@ -1 +1 @@\n-a\n\\ No newline at end of file\n+b\n\\ No newline at end of file\n",
			diffRows(`0 file "x" +1 -1`, "2 @", "3 1-a", `4 \No newline at end of file`, "5 1+b", `6 \No newline at end of file`)},
		{"plain diff -u keeps the folders and drops the dates", diffRows("--- old/a.c\t2026-01-01 00:00:00 +0000", "+++ new/a.c\t2026-01-02 00:00:00 +0000",
			"@@ -1 +1 @@", "-a", "+b", "--- old/b.c\t2026", "+++ new/b.c\t2026", "@@ -1 +1 @@", "-a", "+b"),
			diffRows(`0 file "new/a.c" +1 -1`, "2 @", "3 1-a", "4 1+b", `5 file "new/b.c" +1 -1`, "7 @", "8 1-a", "9 1+b")},
		{"diff -ru: its commands are left out, its text is not", diffRows("diff -ru old/x new/x", "--- old/x\t2026", "+++ new/x\t2026", "@@ -1 +1 @@", "-a", "+b",
			"Only in new: y", "diff -ru old/z new/z", "--- old/z", "+++ new/z", "@@ -1 +1 @@", "-a", "+b", "diff -ru old/w new/w", "not names"),
			diffRows(`1 file "new/x" +1 -1`, "3 @", "4 1-a", "5 1+b", "6 text", "6 : Only in new: y",
				`8 file "new/z" +1 -1`, "10 @", "11 1-a", "12 1+b", "13 text", "13 : diff -ru old/w new/w", "14 : not names")},
		{"a command of diff ends a section of git without blocks", diffRows("diff --git a/x b/x", "old mode 100644", "new mode 100755",
			"diff -u p q", "--- p", "+++ q", "@@ -1 +1 @@", "-a", "+b"),
			diffRows(`0 file "x" [mode changed] +0 -0`, `4 file "q" +1 -1`, "6 @", "7 1-a", "8 1+b")},
		{"blocks of -U0", diffPlain + diffRows("@@ -3 +2,0 @@", "-c", "@@ -9,0 +9,2 @@ f", "+x", "+y", "@@ -20,2 +22 @@", "-p", "-q", "+r"),
			diffRows(`0 file "x" +3 -3`, "2 @", "3 3-c", "4 @f", "5 9+x", "6 10+y", "7 @", "8 20-p", "9 21-q", "10 22+r")},
		{"block without a file", "@@ -1 +1 @@\n-a\n+b\n", diffRows(`0 file "" +1 -1`, "0 @", "1 1-a", "2 1+b")},
		{"empty context without its space", diffPlain + "@@ -1,3 +1,3 @@\n a\n\n-b\n+c\n", diffRows(`0 file "x" +1 -1`, "2 @", "3 1 a", "4 2 ", "5 3-b", "6 3+c")},
		{"git log -p", diffRows("commit 46806e4248133e75dae8b4c23f7b5f3964b3a274", "Author: Ana", "", "    One", "    ", "", "    More", "", "diff --git a/x b/x", "--- a/x", "+++ b/x", "@@ -1 +1 @@", "-a", "+b", "",
			"commit 56806e4", "", "    Two", "", "diff --git a/y b/y", "--- a/y", "+++ b/y", "@@ -1 +1 @@", "-a", "+b"),
			diffRows("0 text", "0 : commit 46806e4248133e75dae8b4c23f7b5f3964b3a274", "1 : Author: Ana", "2 : ", "3 :     One", "4 : ", "6 :     More",
				`8 file "x" +1 -1`, "11 @", "12 1-a", "13 1+b", "15 text", "15 : commit 56806e4", "16 : ", "17 :     Two",
				`19 file "y" +1 -1`, "22 @", "23 1-a", "24 1+b")},
		{"text that starts like a header", "Binary files are big\nBinary files a and b are big\n*** note\n@@ note\nFrom me\ndiff of x\n",
			diffRows("0 text", "0 : Binary files are big", "1 : Binary files a and b are big", "2 : *** note", "3 : @@ note", "4 : From me", "5 : diff of x")},
		{"text alone", "\nnothing here\n\n\n--- alone\n+++\n", diffRows("1 text", "1 : nothing here", "2 : ", "4 : --- alone", "5 : +++")},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := diffText(readDiff(test.src)); got != test.want {
				t.Errorf("read as\n%s\nwant\n%s", got, test.want)
			}
		})
	}
}

func TestReadDiffFileHeaders(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ name, src, want string }{
		{"rename without blocks", "diff --git a/o b/n\nsimilarity index 100%\nrename from o\nrename to n\n", `0 file "n" from "o" [renamed] +0 -0`},
		{"copy", "diff --git a/o b/n\nsimilarity index 100%\ncopy from o\ncopy to n\n", `0 file "n" from "o" [copied] +0 -0`},
		{"rename with a folder of one letter and no prefix", "diff --git c/o c/n\nrename from c/o\nrename to c/n\n--- c/o\n+++ c/n\n", `0 file "c/n" from "c/o" [renamed] +0 -0`},
		{"quoted rename", "diff --git \"a/\\303\\241\" b/n\nrename from \"\\303\\241\"\nrename to n\n", `0 file "n" from "á" [renamed] +0 -0`},
		{"mode", "diff --git a/x b/x\nold mode 100644\nnew mode 100755\n", `0 file "x" [mode changed] +0 -0`},
		{"new and empty", "diff --git a/x b/x\nnew file mode 100644\nindex 0000000..e69de29\n", `0 file "x" [new] +0 -0`},
		{"deleted and empty", "diff --git a/x b/x\ndeleted file mode 100644\n", `0 file "x" [deleted] +0 -0`},
		{"new", "diff --git a/x b/x\nnew file mode 100644\n--- /dev/null\n+++ b/x\n", `0 file "x" [new] +0 -0`},
		{"deleted", "diff --git a/x b/x\ndeleted file mode 100644\n--- a/x\n+++ /dev/null\n", `0 file "x" [deleted] +0 -0`},
		{"new without git", "--- /dev/null\n+++ x\n", `0 file "x" [new] +0 -0`},
		{"deleted without git", "--- x\t2026\n+++ /dev/null\t2026\n", `0 file "x" [deleted] +0 -0`},
		{"several tags in their order", "diff --git a/o b/n\nold mode 1\nnew mode 2\nrename from o\nrename to n\nBinary files a/o and b/n differ\n", `0 file "n" from "o" [renamed, mode changed, binary] +0 -0`},
		{"binary in git", "diff --git a/x b/x\nindex 1..2\nBinary files a/x and b/x differ\n", `0 file "x" [binary] +0 -0`},
		{"binary in git, and a file of diff -u after it", "diff --git a/l.png b/l.png\nindex 1..2 100644\nBinary files a/l.png and b/l.png differ\n--- old/x\n+++ new/x\n@@ -1 +1 @@\n-a\n+b\n",
			diffRows(`0 file "l.png" [binary] +0 -0`, `3 file "new/x" +1 -1`, "5 @", "6 1-a") + "7 1+b"},
		{"binary without git", "Binary files old/x and new/x differ\n", `0 file "new/x" [binary] +0 -0`},
		{"binary with prefixes", "Binary files a/x and b/x differ\n", `0 file "x" [binary] +0 -0`},
		{"new binary without git", "Binary files /dev/null and x differ\n", `0 file "x" [new, binary] +0 -0`},
		{"deleted binary without git", "Binary files x and /dev/null differ\n", `0 file "x" [deleted, binary] +0 -0`},
		{"binary with and in its name", "Binary files o/a and b and n/a and b differ\n", `0 file "n/a and b" [binary] +0 -0`},
		{"prefixes without git", "--- a/x\n+++ b/x\n", `0 file "x" +0 -0`},
		{"new with a prefix, without git", "--- /dev/null\n+++ b/x\n", `0 file "x" [new] +0 -0`},
		{"deleted with a prefix, without git", "--- a/x\n+++ /dev/null\n", `0 file "x" [deleted] +0 -0`},
		{"new in a folder a", "--- /dev/null\n+++ a/x\n", `0 file "a/x" [new] +0 -0`},
		{"deleted in a folder b", "--- b/x\n+++ /dev/null\n", `0 file "b/x" [deleted] +0 -0`},
		{"folders a and b", "--- a/x\n+++ b/y\n", `0 file "b/y" +0 -0`},
		{"a name that looks like the rest of the other", "--- b\n+++ a/b\n", `0 file "a/b" +0 -0`},
		{"mnemonic prefixes", "diff --git i/x w/x\n--- i/x\n+++ w/x\n", `0 file "x" +0 -0`},
		{"no prefix keeps a folder", "diff --git a/x a/x\n--- a/x\n+++ a/x\n", `0 file "a/x" +0 -0`},
		{"no prefix alone keeps a folder", "diff --git a/x a/x\nold mode 1\nnew mode 2\n", `0 file "a/x" [mode changed] +0 -0`},
		{"spaces", "diff --git a/one two b/one two\n--- a/one two\t\n+++ b/one two\t\n", `0 file "one two" +0 -0`},
		{"spaces and no other line", "diff --git a/one two b/one two\nnew file mode 100644\n", `0 file "one two" [new] +0 -0`},
		{"b/ in the name", "diff --git a/x b/y b/x b/y\n", `0 file "x b/y" +0 -0`},
		{"two names and no other line", "diff --git a/one two b/three\n", `0 file "three" +0 -0`},
		{"names that cannot be told apart", "diff --git one two three\n", `0 file "one two three" +0 -0`},
		{"quoted, octal", "diff --git \"a/caf\\303\\251.txt\" \"b/caf\\303\\251.txt\"\n--- \"a/caf\\303\\251.txt\"\n+++ \"b/caf\\303\\251.txt\"\n", `0 file "café.txt" +0 -0`},
		{"quoted and no other line", "diff --git \"a/caf\\303\\251\" \"b/caf\\303\\251\"\n", `0 file "café" +0 -0`},
		{"quoted in the second only", "diff --git a/x \"b/\\303\\251 z\"\n", `0 file "é z" +0 -0`},
		{"quoted in the first only", "diff --git \"a/\\303\\251\" b/x y\n", `0 file "x y" +0 -0`},
		{"escapes", "--- x\n+++ \"q\\\"\\\\\\t\\n\\a\\033\"\t2026\n", `0 file "q\"\\\t\n\a\x1b" +0 -0`},
		{"bytes that are not text", "--- x\n+++ \"\\377\"\n", `0 file "` + "\ufffd" + `" +0 -0`},
		{"bad escape", "--- x\n+++ \"a\\q\"\n", `0 file "\"a\\q\"" +0 -0`},
		{"octal too big", "--- x\n+++ \"a\\777\"\n", `0 file "\"a\\777\"" +0 -0`},
		{"octal cut short", "--- x\n+++ \"a\\30\"\n", `0 file "\"a\\30\"" +0 -0`},
		{"quotes closed by nothing but an escape", "--- x\n+++ \"a\\\"\n", `0 file "\"a\\\"" +0 -0`},
		{"letters in octal", "--- x\n+++ \"\\3z1\"\n", `0 file "\"\\3z1\"" +0 -0`},
		{"two names without prefix", "diff --git one two\n", `0 file "two" +0 -0`},
		{"quotes not closed", "--- x\n+++ \"a\n", `0 file "\"a" +0 -0`},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := diffText(readDiff(test.src)); got != test.want+"\n" {
				t.Errorf("read as\n%s\nwant\n%s", got, test.want)
			}
		})
	}
}

func TestReadDiffBlockEnds(t *testing.T) {
	t.Parallel()
	const file = `0 file "x" `
	for _, test := range []struct{ name, src, want string }{
		{"removed line that looks like a name", "@@ -1,2 +1 @@\n--- a/x\n a\n", diffRows(file+"+0 -1", "2 @", "3 1--- a/x", "4 1 a")},
		{"both names are exactly what is missing", "@@ -1 +1 @@\n--- old\n+++ new\n@@ -5 +5 @@\n-a\n+b\n",
			diffRows(file+"+2 -2", "2 @", "3 1--- old", "4 1+++ new", "5 @", "6 5-a", "7 5+b")},
		{"next file after a complete block", "@@ -1 +1 @@\n-a\n+b\n--- y\n+++ y\n@@ -1 +1 @@\n-a\n+b\n",
			diffRows(file+"+1 -1", "2 @", "3 1-a", "4 1+b", `5 file "y" +1 -1`, "7 @", "8 1-a", "9 1+b")},
		{"next file before the block is complete", "@@ -1,3 +1,3 @@\n-a\n+b\n--- y\n+++ y\n@@ -1 +1 @@\n-a\n+b\n",
			diffRows(file+"+1 -1", "2 @", "2 : ! block of 1 old and 1 new lines, not the 3 and 3 of its header (line 3)", "3 1-a", "4 1+b",
				`5 file "y" +1 -1`, "7 @", "8 1-a", "9 1+b")},
		{"names without a header do not end a block that is not complete", "@@ -1,3 +1,3 @@\n--- y\n+++ y\n a\n b\n",
			diffRows(file+"+1 -1", "2 @", "3 1--- y", "4 1+++ y", "5 2 a", "6 3 b")},
		{"line added by hand", "@@ -1,2 +1,2 @@\n a\n+new\n-b\n+c\n",
			diffRows(file+"+2 -1", "2 @", "2 : ! block of 2 old and 3 new lines, not the 2 and 2 of its header (line 3)", "3 1 a", "4 2+new", "5 2-b", "6 3+c")},
		{"line added at the end", "@@ -1 +1 @@\n a\n+new\n b\n",
			diffRows(file+"+1 -0", "2 @", "2 : ! block of 2 old and 3 new lines, not the 1 and 1 of its header (line 3)", "3 1 a", "4 2+new", "5 3 b")},
		{"cut short", "@@ -1,9 +1,9 @@\n a\n-b",
			diffRows(file+"+0 -1", "2 @", "2 : ! block of 2 old and 1 new lines, not the 9 and 9 of its header (line 3)", "3 1 a", "4 2-b")},
		{"header alone", "@@ -1 +1 @@", diffRows(file+"+0 -0", "2 @", "2 : ! block of 0 old and 0 new lines, not the 1 and 1 of its header (line 3)")},
		{"empty lines at the end of a complete block", "@@ -1 +1 @@\n a\n\n\n", diffRows(file+"+0 -0", "2 @", "3 1 a")},
		{"empty lines that only exceed the count", "@@ -1,2 +1,3 @@\n a\n b\n\n\n",
			diffRows(file+"+0 -0", "2 @", "2 : ! block of 2 old and 2 new lines, not the 2 and 3 of its header (line 3)", "3 1 a", "4 2 b")},
		{"a stray line does not end the file", "@@ -1,2 +1,2 @@\n a\nwrapped\n b\n\n@@ -9 +9 @@\n c\n",
			diffRows(file+"+0 -0", "2 @", "2 : ! block of 1 old and 1 new lines, not the 2 and 2 of its header (line 3)", "3 1 a",
				"4 : wrapped", "5 :  b", "7 @", "8 9 c")},
		{"signature", "@@ -1 +1 @@\n a\n-- \n2.98.0\n\nafter\n", diffRows(file+"+0 -0", "2 @", "3 1 a", "7 text", "7 : after")},
		{"a removed line that starts with a dash is no signature", "@@ -1,2 +1,2 @@\n a\n+typed\n+b\n-c\n-- \n x\n@@ -20 +20 @@\n-d\n+e\n",
			diffRows(file+"+3 -3", "2 @", "2 : ! block of 4 old and 4 new lines, not the 2 and 2 of its header (line 3)", "3 1 a", "4 2+typed", "5 3+b",
				"6 2-c", "7 3-- ", "8 4 x", "9 @", "10 20-d", "11 20+e")},
		{"outside a mail only a version makes a signature", "@@ -1 +1 @@\n a\n-- \nAna\n",
			diffRows(file+"+0 -1", "2 @", "2 : ! block of 2 old and 1 new lines, not the 1 and 1 of its header (line 3)", "3 1 a", "4 2-- ", "5 text", "5 : Ana")},
		{"nor at the end", "@@ -1 +1 @@\n a\n-- \n",
			diffRows(file+"+0 -1", "2 @", "2 : ! block of 2 old and 1 new lines, not the 1 and 1 of its header (line 3)", "3 1 a", "4 2-- ")},
		{"nor after a header not valid", "@@ -x\n-a\n-- \n-b\n", diffRows(file+"+0 -0", "2 : ! block header not valid (line 3)", "3 : -a", "4 : -- ", "5 : -b")},
		{"signature of a block not complete", "@@ -1,2 +1,2 @@\n a\n-- \n2.39.5 (Apple Git-154)\n",
			diffRows(file+"+0 -0", "2 @", "2 : ! block of 1 old and 1 new lines, not the 2 and 2 of its header (line 3)", "3 1 a")},
		{"signature that would complete the block", "@@ -1,2 +1 @@\n a\n-- \n2.98.0\n",
			diffRows(file+"+0 -0", "2 @", "2 : ! block of 1 old and 1 new lines, not the 2 and 1 of its header (line 3)", "3 1 a")},
		{"removed line that looks like a signature", "@@ -1,2 +1 @@\n-- \n a\n", diffRows(file+"+0 -1", "2 @", "3 1-- ", "4 1 a")},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := diffText(readDiff(diffPlain + test.src)); got != test.want {
				t.Errorf("read as\n%s\nwant\n%s", got, test.want)
			}
		})
	}
}

func TestReadDiffBlockHeaders(t *testing.T) {
	t.Parallel()
	most := strconv.Itoa(math.MaxInt)
	for _, header := range []string{
		"@@ -1 +1", "@@ -1 @@", "@@ -a +1 @@", "@@ -1,a +1 @@", "@@ -1, +1 @@", "@@ --1 +1 @@", "@@ -1,-1 +1 @@", "@@ -1 -1 @@", "@@ -",
		"@@ -" + most + "0 +1 @@", "@@ -1 +1," + most + "0 @@", "@@ -" + most + " +1 @@", "@@ -1 +" + most + " @@",
	} {
		src := diffPlain + header + "\n-a\n\n+b\n\n@@ -3 +3 @@\n c\n"
		want := diffRows(`0 file "x" +0 -0`, "2 : ! block header not valid (line 3)", "3 : -a", "4 : ", "5 : +b", "7 @", "8 3 c")
		if got := diffText(readDiff(src)); got != want {
			t.Errorf("%s read as\n%s\nwant\n%s", header, got, want)
		}
	}
	p := readDiff(diffPlain + "@@ -1," + most + " +1," + most + " @@ t\n a\n")
	if want := "! block of 1 old and 1 new lines, not the " + most + " and " + most + " of its header (line 3)"; p.parts[0].lines[1].text != want {
		t.Errorf("the note is %q, want %q", p.parts[0].lines[1].text, want)
	}
	if got := diffText(readDiff("@@ -x\na\n")); got != diffRows(`0 file "" +0 -0`, "0 : ! block header not valid (line 1)", "1 : a") {
		t.Errorf("without a file it is read as\n%s", got)
	}
}

func TestReadDiffFormatsLeftOut(t *testing.T) {
	t.Parallel()
	next := []string{"diff --git a/y b/y", "--- a/y", "+++ b/y", "@@ -1 +1 @@", "-a", "+b"}
	combined := []string{"index 1,2..3", "--- a/x", "+++ b/x", "@@@ -1,2 -1,2 +1,2 @@@", "  a", "--b", "++c"}
	for _, test := range []struct {
		name string
		src  []string
		want []string
	}{
		{"diff --cc", append([]string{"diff --cc x y"}, combined...), []string{`0 file "x y" +0 -0`, "0 : ! combined diff not supported (line 1)"}},
		{"diff --combined", append([]string{"diff --combined x"}, combined...), []string{`0 file "x" +0 -0`, "0 : ! combined diff not supported (line 1)"}},
		{"combined without its command", combined[1:], []string{`0 file "x" +0 -0`, "2 : ! combined diff not supported (line 3)"}},
		{"combined block alone", combined[3:], []string{`0 file "" +0 -0`, "0 : ! combined diff not supported (line 1)"}},
		{"context", []string{"*** o/x\t2026", "--- n/x\t2026", "***************", "*** 1,2 ****", "! a", "--- 1,2 ----", "! b"},
			[]string{`0 file "n/x" +0 -0`, "0 : ! context diff not supported (line 1)"}},
		{"payload", []string{"diff --git a/x b/x", "index 1..2", "GIT binary patch", "literal 7", "OcmeAS@N;KiW&r>QQUP`V", "", "delta 3", "Kcm-", ""},
			[]string{`0 file "x" [binary] +0 -0`}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			at := len(test.src)
			for _, end := range []struct {
				src  []string
				want []string
			}{
				{next, []string{fmt.Sprintf(`%d file "y" +1 -1`, at), fmt.Sprintf("%d @", at+3), fmt.Sprintf("%d 1-a", at+4), fmt.Sprintf("%d 1+b", at+5)}},
				{[]string{diffMailLine, "Subject: s"}, []string{fmt.Sprintf("%d text", at+1), fmt.Sprintf("%d subject s", at+1)}},
				{[]string{"commit 46806e4 (HEAD)", "", "    more"}, []string{fmt.Sprintf("%d text", at), fmt.Sprintf("%d : commit 46806e4 (HEAD)", at), fmt.Sprintf("%d : ", at+1), fmt.Sprintf("%d :     more", at+2)}},
			} {
				src, want := diffRows(slices.Concat(test.src, end.src)...), diffRows(slices.Concat(test.want, end.want)...)
				if got := diffText(readDiff(src)); got != want {
					t.Errorf("before %q read as\n%s\nwant\n%s", end.src[0], got, want)
				}
			}
		})
	}
	for _, line := range []string{"commit the change", "commit 46806e", "commit 46806e4x", "commit " + strings.Repeat("a", 65)} {
		src := diffRows("diff --cc x", line)
		if got := diffText(readDiff(src)); strings.Count(got, "\n") != 2 {
			t.Errorf("%q ends what is skipped:\n%s", line, got)
		}
	}
	src := diffRows("*** o/x", "--- n/x", "***************", "diff -c o/y n/y", "*** o/y", "--- n/y", "***************")
	want := diffRows(`0 file "n/x" +0 -0`, "0 : ! context diff not supported (line 1)", "3 text", "3 : diff -c o/y n/y",
		`4 file "n/y" +0 -0`, "4 : ! context diff not supported (line 5)")
	if got := diffText(readDiff(src)); got != want {
		t.Errorf("two context diffs read as\n%s\nwant\n%s", got, want)
	}
	src = diffRows("*** note ***", "--- end") + diffPlain + "@@ -1 +1 @@\n-a\n+b\n"
	want = diffRows("0 text", "0 : *** note ***", "1 : --- end", `2 file "x" +1 -1`, "4 @", "5 1-a", "6 1+b")
	if got := diffText(readDiff(src)); got != want {
		t.Errorf("text that looks like a context diff read as\n%s\nwant\n%s", got, want)
	}
}

func TestReadDiffMails(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ name, src, want string }{
		{"two mails", diffRows(diffMailLine, "From: Ana <ana@example.com>", "Date: Sun, 27 Dec 2026", "Subject: [PATCH 1/2] a subject that", "  goes on", "\tand on", "X-Other: 1", "", "",
			"The message.", "", "---", " x | 2 +-", " 1 file changed", "", "diff --git a/x b/x", "--- a/x", "+++ b/x", "@@ -1 +1 @@", "-a", "+b", "-- ", "2.98.0", "",
			diffMailLine, "Subject: two", "", "---", " y | 0", "", "diff --git a/y b/y", "new file mode 100644", "-- ", "2.98.0", ""),
			diffRows("1 text", "1 : From: Ana <ana@example.com>", "2 : Date: Sun, 27 Dec 2026", "3 subject [PATCH 1/2] a subject that goes on and on", "6 : X-Other: 1", "7 : ",
				"9 : The message.", `15 file "x" +1 -1`, "18 @", "19 1-a", "20 1+b", "25 text", "25 subject two", `30 file "y" [new] +0 -0`)},
		{"a mail without files has its own part", diffRows(diffMailLine, "Subject: cover", "", "Hello", "-- ", "2.98.0", "", diffMailLine, "Subject: next", "", "Bye"),
			diffRows("1 text", "1 subject cover", "2 : ", "3 : Hello", "8 text", "8 subject next", "9 : ", "10 : Bye")},
		{"a signature with text in a message is text", diffRows(diffMailLine, "Subject: s", "", "a", "-- ", "b"),
			diffRows("1 text", "1 subject s", "2 : ", "3 : a", "4 : -- ", "5 : b")},
		{"SHA-256", diffRows("From "+strings.Repeat("a", 64)+" Mon", "Subject: s"), diffRows("1 text", "1 subject s")},
		{"no subject", diffRows(diffMailLine, "Subject:", "", "a"), diffRows("3 text", "3 : a")},
		{"no message and no empty line before the table", diffRows(diffMailLine, "Subject: s", "---", " a | 2 +-", "", "diff --git a/x b/x", "old mode 1", "new mode 2", "-- ", "2.98.0"),
			diffRows("1 text", "1 subject s", `5 file "x" [mode changed] +0 -0`)},
		{"sentences about binary files", diffRows(diffMailLine, "Subject: s", "", "Binary files usually differ", "Binary files of both builds differ", "Binary files  and b differ", "Binary files a and  differ", "---", " a | 0", "", "diff --git a/x b/x"),
			diffRows("1 text", "1 subject s", "2 : ", "3 : Binary files usually differ", "4 : Binary files of both builds differ", "5 : Binary files  and b differ", "6 : Binary files a and  differ", `10 file "x" +0 -0`)},
		{"encoded headers", diffRows(diffMailLine, "From: =?UTF-8?q?Jos=C3=A9=20Lima?= <jose@example.com>", "Subject: [PATCH] =?UTF-8?q?corre=C3=A7?=", " =?UTF-8?q?=C3=A3o?= of =?UTF-8?b?w6k=?=",
			"MIME-Version: 1.0", "Content-Type: text/plain; charset=UTF-8", "Content-Transfer-Encoding: 8bit", "", "a"),
			diffRows("1 text", "1 : From: José Lima <jose@example.com>", "2 subject [PATCH] correção of é", "7 : ", "8 : a")},
		{"a long name in two lines", diffRows(diffMailLine, "From: =?UTF-8?q?Jos=C3=A9?=", " <jose@example.com>", "Content-Type: multipart/mixed;", " boundary=x", "Subject: s"),
			diffRows("1 text", "1 : From: José <jose@example.com>", "5 subject s")},
		{"a line break in an encoded word", diffRows(diffMailLine, "From: =?UTF-8?q?a=0D=0Ab=0Dc?=", "Subject: =?UTF-8?q?a=0Ab=1B[2J?="), diffRows("1 text", "1 : From: a b c", "2 subject a b\x1b[2J")},
		{"encoded words not read", diffRows(diffMailLine, "From: =?koi8-r?q?=C1?=", "Subject: =?UTF-8?q?=C?= =?UTF-8"), diffRows("1 text", "1 : From: =?koi8-r?q?=C1?=", "2 subject =?UTF-8?q?=C?= =?UTF-8")},
		{"encoded bytes that are not text", diffRows(diffMailLine, "Subject: =?UTF-8?q?a=FF?="), diffRows("1 text", "1 subject a\ufffd")},
		{"those headers in a message are text", diffRows(diffMailLine, "Subject: s", "", "Content-Type: a"), diffRows("1 text", "1 subject s", "2 : ", "3 : Content-Type: a")},
		{"a signature of the user", diffRows(diffMailLine, "Subject: s", "", "---", "diff --git a/x b/x", "--- a/x", "+++ b/x", "@@ -1 +1 @@", "-a", "+b", "-- ", "Ana", "", diffMailLine, "Subject: t"),
			diffRows("1 text", "1 subject s", `4 file "x" +1 -1`, "7 @", "8 1-a", "9 1+b", "11 text", "11 : Ana", "14 text", "14 subject t")},
		{"a removed line in a mail", diffRows(diffMailLine, "Subject: s", "", "---", "diff --git a/x b/x", "--- a/x", "+++ b/x", "@@ -1 +1 @@", "-a", "+b", "-- ", "@@ -9 +9 @@", "-c", "+d", "-- ", "2.98.0"),
			diffRows("1 text", "1 subject s", `4 file "x" +2 -3`, "7 @", "7 : ! block of 2 old and 1 new lines, not the 1 and 1 of its header (line 8)", "8 1-a", "9 1+b", "10 2-- ", "11 @", "12 9-c", "13 9+d")},
		{"headers of blocks in a message", diffRows(diffMailLine, "Subject: s", "", "@@ -12,5 +12,6 @@", "@@@ -1 -1 +1 @@@", "---", " a | 2 +-", "", "diff --git a/x b/x", "old mode 1", "new mode 2"),
			diffRows("1 text", "1 subject s", "2 : ", "3 : @@ -12,5 +12,6 @@", "4 : @@@ -1 -1 +1 @@@", `8 file "x" [mode changed] +0 -0`)},
		{"text over the table", diffRows(diffMailLine, "Subject: s", "", "a", "---", "v2: changed", "", "Notes:", "    more", "", " a => b | 2 +-", " 1 file changed", "", "diff --git a/x b/x", "old mode 1", "new mode 2"),
			diffRows("1 text", "1 subject s", "2 : ", "3 : a", "5 : v2: changed", "6 : ", "7 : Notes:", "8 :     more", `13 file "x" [mode changed] +0 -0`)},
		{"names of headers without a colon are text", diffRows(diffMailLine, "Subject", "Content-Type", "From"), diffRows("1 text", "1 : Subject", "2 : Content-Type", "3 : From")},
		{"not the line of a mail", diffRows("From Ana Mon", "Subject: s", "", "---", "a"),
			diffRows("0 text", "0 : From Ana Mon", "1 : Subject: s", "2 : ", "3 : ---", "4 : a")},
		{"a name of a commit of another length", diffRows("From " + strings.Repeat("a", 41) + " Mon"), diffRows("0 text", "0 : From "+strings.Repeat("a", 41)+" Mon")},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := diffText(readDiff(test.src)); got != test.want {
				t.Errorf("read as\n%s\nwant\n%s", got, test.want)
			}
		})
	}
}

// What git show --remerge-diff says of a conflict is inside the header of a file.
func TestReadDiffRemerge(t *testing.T) {
	t.Parallel()
	src := diffRows("diff --git a/x b/y", "similarity index 90%", "remerge CONFLICT (content): Merge conflict in x", " and more", "rename from x", "rename to y",
		"index 1..2 100644", "--- a/x", "+++ b/y", "@@ -1 +1 @@", "-a", "+b")
	want := diffRows(`0 file "y" from "x" [renamed] +1 -1`, "2 : remerge CONFLICT (content): Merge conflict in x", "3 :  and more", "9 @", "10 1-a", "11 1+b")
	if got := diffText(readDiff(src)); got != want {
		t.Errorf("read as\n%s\nwant\n%s", got, want)
	}
	// Text after a header without blocks is not of the file.
	src = diffRows("diff --git a/x b/x", "old mode 1", "new mode 2", "", "commit 46806e4", "    a")
	want = diffRows(`0 file "x" [mode changed] +0 -0`, "4 text", "4 : commit 46806e4", "5 :     a")
	if got := diffText(readDiff(src)); got != want {
		t.Errorf("read as\n%s\nwant\n%s", got, want)
	}
}

func TestReadDiffTotals(t *testing.T) {
	t.Parallel()
	p := readDiff("text\n" + diffPlain + "@@ -998,2 +7,3 @@\n-a\n-b\n+c\n+d\n+e\n--- /dev/null\n+++ y\n@@ -0,0 +1 @@\n+a\n\n")
	if p.files != 2 || p.added != 4 || p.removed != 2 || p.last != 999 {
		t.Errorf("%d files, +%d -%d, last %d; want 2, +4 -2, last 999", p.files, p.added, p.removed, p.last)
	}
	// The number of an old line that is only context is not drawn.
	if p = readDiff(diffPlain + "@@ -5000 +7 @@\n a\n"); p.last != 7 {
		t.Errorf("last is %d, want 7", p.last)
	}
}

// TestReadDiffIsLinear reads the shapes that would cost the most to a reader that
// looks ahead or goes back, at 1 MiB. The time is far above what they take, and
// far below what a quadratic reader would.
func TestReadDiffIsLinear(t *testing.T) {
	t.Parallel()
	for name, unit := range map[string]string{
		"names in an open block": "--- \n+++ \n",
		"signatures":             "-- \n",
		"notes":                  "@@ -1 +1 @@\n+\n",
		"text and blocks":        "x\n@@ -1 +1 @@\n",
		"mails":                  diffMailLine + "\nSubject: a\n b\n",
		"continuation":           " a\n",
		"encoded subjects":       "Subject: =?UTF-8?q?caf=C3=A9?=\n",
		"encoded words":          " =?UTF-8?q?caf=C3=A9?=\n",
		"encoded words not read": " " + strings.Repeat("=?a?q?x", 580) + "\n",
		"commands":               "diff --git a b c b/d\n",
		"empty lines":            "\n",
		"lines of mails":         diffMailLine + "\n",
	} {
		for _, start := range []string{"", diffPlain + "@@ -1,9999999 +1,9999999 @@\n", diffMailLine + "\nSubject: a\n", `--- "a/` + strings.Repeat(`\303`, 1<<17) + "\"\n+++ /dev/null\n"} {
			src := start + strings.Repeat(unit, 1<<20/len(unit))
			begin := time.Now()
			p := readDiff(src)
			if took := time.Since(begin); took > 5*time.Second {
				t.Errorf("%s took %v", name, took)
			}
			before := -1
			for _, part := range p.parts {
				for _, line := range part.lines {
					if line.src < before || line.src == before && line.kind != diffNote {
						t.Fatalf("%s: line %d comes after line %d", name, line.src, before)
					}
					before = line.src
				}
			}
		}
	}
}
