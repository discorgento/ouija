// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package gitrepo is what ouija asks of git to review and commit: reading a
// repository, its diffs and history, and marking, committing and sending them.
//
// It runs the user's git on the user's repository, so commits and pushes run
// their hooks, but looking never starts a program that the repository's
// settings name: no monitor, hook, external diff, text conversion or signature
// check.
package gitrepo

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/discorgento/ouija/internal/termsafe"
)

const (
	gitFor      = 15 * time.Second // to look
	gitActFor   = 3 * time.Minute  // to commit, with its hooks, or reach a remote
	maxOut      = 2 << 20          // bytes read of what git prints
	maxChanged  = 2000             // files listed
	maxCommits  = 100              // of the history
	maxDiffRows = 4000             // lines of a diff that are shown
)

// capped keeps the start of what is written to it.
type capped struct {
	bytes.Buffer
	over bool
}

func (c *capped) Write(p []byte) (int, error) {
	if room := maxOut - c.Len(); len(p) > room {
		c.over = true
		c.Buffer.Write(p[:max(room, 0)])
		return len(p), nil
	}
	return c.Buffer.Write(p)
}

// run runs git in dir, if the config of its repository names no program that
// is not the user's. With act it may change the repository.
func run(dir, stdin string, act bool, args ...string) (out string, cut bool, err error) {
	if err := check(dir, act); err != nil {
		return "", false, err
	}
	return runRaw(dir, stdin, act, args...)
}

// runRaw is run with no look at the config: for the look itself.
func runRaw(dir, stdin string, act bool, args ...string) (out string, cut bool, err error) {
	limit := gitFor
	base := []string{"--no-pager", "--literal-pathspecs",
		"-c", "core.quotepath=false", "-c", "core.fsmonitor=false", "-c", "log.showSignature=false"}
	env := append(foreignEnv(), "GIT_TERMINAL_PROMPT=0")
	if act {
		limit = gitActFor
	} else {
		base = append(base, "-c", "core.hooksPath="+os.DevNull)
		env = append(env, "GIT_OPTIONAL_LOCKS=0")
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append(base, args...)...)
	cmd.Dir, cmd.Env = dir, env
	cmd.Stdin = strings.NewReader(stdin)
	cmd.WaitDelay = time.Second
	detach(cmd) // a password prompt must not write over the screen
	var stdout, stderr capped
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		why := strings.TrimSpace(stderr.String())
		if why == "" {
			why = strings.TrimSpace(stdout.String())
		}
		if why == "" {
			why = err.Error()
		}
		return stdout.String(), stdout.over, &Refused{line: oneLine(why), full: fullText(why)}
	}
	return stdout.String(), stdout.over, nil
}

// foreignEnv is the environment without the variables that point git at another
// repository, as when ouija was started from inside a hook: it must look at the
// folder it is given.
func foreignEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		switch strings.ToUpper(name) {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY",
			"GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_COMMON_DIR", "GIT_NAMESPACE", "GIT_PREFIX":
			continue
		}
		env = append(env, kv)
	}
	return env
}

// Refused is what git answered when it did not do what it was asked. Error is the
// line that tells the most, for one line; Full is all it said, for a box.
type Refused struct{ line, full string }

func (e *Refused) Error() string { return e.line }

// Full is everything git said, safe to print, as lines.
func (e *Refused) Full() string { return e.full }

const (
	fullLines = 14
	fullBytes = 1500
)

// fullText is what git said, cleaned line by line and kept to a size a box can show.
func fullText(s string) string {
	var out []string
	for _, l := range strings.Split(strings.TrimSpace(s), "\n") {
		out = append(out, clean(strings.TrimRight(l, " \t\r")))
		if len(out) == fullLines {
			out = append(out, "…")
			break
		}
	}
	text := strings.Join(out, "\n")
	if len(text) > fullBytes {
		text = strings.ToValidUTF8(text[:fullBytes], "") + "…"
	}
	return text
}

// oneLine is the line of what git said that tells the most, safe to print.
func oneLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	pick := lines[0]
	for _, l := range lines {
		if strings.HasPrefix(l, "error:") || strings.HasPrefix(l, "fatal:") || strings.Contains(l, "[rejected]") {
			pick = l
			break
		}
	}
	return clean(strings.TrimSpace(pick))
}

// File is a file that git status lists: what the index has of it (staged)
// and what the folder has beyond that (work).
type File struct {
	Path, From   string // From is the name it had before a rename
	Staged, Work byte
}

func (c File) Untracked() bool { return c.Staged == '?' }

func (c File) Conflicted() bool {
	return c.Staged == 'U' || c.Work == 'U' || c.Staged == c.Work && (c.Staged == 'A' || c.Staged == 'D')
}

// Marked is how much of it the next commit takes: none, part or all.
func (c File) Marked() (some, all bool) {
	some = c.Staged != ' ' && c.Staged != '?' && !c.Conflicted()
	return some, some && c.Work == ' '
}

func (c File) Letter() string {
	switch {
	case c.Conflicted():
		return "!"
	case c.Untracked():
		return "A"
	case c.Staged != ' ':
		return string(c.Staged)
	}
	return string(c.Work)
}

// paths are those git needs to act on the file.
func (c File) paths() []string {
	if c.From != "" {
		return []string{c.From, c.Path}
	}
	return []string{c.Path}
}

// parseStatus reads git status --porcelain -z.
func parseStatus(out string) (files []File) {
	parts := strings.Split(out, "\x00")
	for i := 0; i < len(parts) && len(files) < maxChanged; i++ {
		p := parts[i]
		if len(p) < 4 || p[2] != ' ' {
			continue
		}
		c := File{Staged: p[0], Work: p[1], Path: p[3:]}
		if (c.Staged == 'R' || c.Staged == 'C' || c.Work == 'R') && i+1 < len(parts) {
			i++
			c.From = parts[i]
		}
		files = append(files, c)
	}
	return files
}

// Commit is a commit of the history.
type Commit struct {
	Hash, Subject, Author string
	At                    time.Time
	Refs                  []string // the names on it, as in Labels
	Labels                []Label
	Full                  string   // its whole hash, which the graph follows
	Parents               []string // as Full
}

// LabelKind is what a name on a commit is.
type LabelKind int

const (
	LabelBranch LabelKind = iota // a local branch
	LabelHead                    // the branch checked out
	LabelRemote                  // a branch of a remote
	LabelTag
)

// Label is a branch or a tag that stands on a commit.
type Label struct {
	Name string
	Kind LabelKind
}

// logFormat is what parseLog reads: with --decorate=full, so that a branch is
// told from a remote's and a tag.
const logFormat = "--format=%h%x00%s%x00%an%x00%ct%x00%D%x00%H%x00%P%x1e"

func parseLog(out string) (commits []Commit) {
	for record := range strings.SplitSeq(out, "\x1e") {
		f := strings.Split(strings.TrimLeft(record, "\n"), "\x00")
		if len(f) != 7 {
			continue
		}
		seconds, _ := strconv.ParseInt(f[3], 10, 64)
		c := Commit{Hash: f[0], Subject: clean(f[1]), Author: clean(f[2]), At: time.Unix(seconds, 0),
			Full: f[5], Parents: strings.Fields(f[6])}
		for ref := range strings.SplitSeq(f[4], ", ") {
			if l, ok := parseLabel(ref); ok {
				c.Labels = append(c.Labels, l)
				c.Refs = append(c.Refs, l.Name)
			}
		}
		slices.SortStableFunc(c.Labels, func(a, b Label) int { return labelOrder(a.Kind) - labelOrder(b.Kind) })
		commits = append(commits, c)
	}
	return commits
}

// labelOrder puts the branch checked out first, then the others, the remotes and
// the tags.
func labelOrder(k LabelKind) int {
	return [...]int{LabelBranch: 1, LabelHead: 0, LabelRemote: 2, LabelTag: 3}[k]
}

// parseLabel reads a name of %D with --decorate=full.
func parseLabel(ref string) (Label, bool) {
	switch {
	case strings.HasPrefix(ref, "HEAD -> refs/heads/"):
		return Label{clean(strings.TrimPrefix(ref, "HEAD -> refs/heads/")), LabelHead}, true
	case strings.HasPrefix(ref, "refs/heads/"):
		return Label{clean(strings.TrimPrefix(ref, "refs/heads/")), LabelBranch}, true
	case strings.HasPrefix(ref, "refs/remotes/"):
		name := strings.TrimPrefix(ref, "refs/remotes/")
		if strings.HasSuffix(name, "/HEAD") {
			return Label{}, false
		}
		return Label{clean(name), LabelRemote}, true
	case strings.HasPrefix(ref, "tag: refs/tags/"):
		return Label{clean(strings.TrimPrefix(ref, "tag: refs/tags/")), LabelTag}, true
	}
	return Label{}, false
}

// State is a repository as the card shows it.
type State struct {
	Root          string
	Branch        string
	Upstream      bool
	Ahead, Behind int
	Merging       bool // a merge stopped, and waits to be finished or aborted
	Files         []File
	Log           []Commit
}

// Read reads the repository that holds dir.
func Read(dir string) (s State, err error) {
	root, _, err := run(dir, "", false, "rev-parse", "--show-toplevel")
	if err != nil {
		return s, err
	}
	s.Root = filepath.FromSlash(strings.TrimRight(root, "\r\n"))
	status, _, err := run(s.Root, "", false, "status", "--porcelain", "-z", "--untracked-files=all")
	if err != nil {
		return s, err
	}
	s.Files = parseStatus(status)
	s.Branch = branch(s.Root)
	s.Merging = merging(s.Root)
	if out, _, err := run(s.Root, "", false, "rev-list", "--left-right", "--count", "@{upstream}...HEAD"); err == nil {
		if f := strings.Fields(out); len(f) == 2 {
			s.Behind, _ = strconv.Atoi(f[0])
			s.Ahead, _ = strconv.Atoi(f[1])
			s.Upstream = true
		}
	}
	// A repository with no commit yet has no history to read.
	if out, _, err := run(s.Root, "", false, "log", "-n", strconv.Itoa(maxCommits),
		"--topo-order", "--decorate=full", logFormat); err == nil {
		s.Log = parseLog(out)
	}
	return s, nil
}

// Row is a line of a hunk.
type Row struct {
	Sign   byte // ' ', '+' or '-'
	Number int  // in the new file, or in the old one for a removed line
	Text   string
}

// Hunk is a stretch of a diff that can be marked on its own.
type Hunk struct {
	Title  string
	Start  int // the first line changed, in the new file
	Rows   []Row
	Staged bool
	patch  string // what git apply takes to mark or discard it; "" is the whole file
}

// Alone reports whether it can be marked or discarded apart from its file.
func (h Hunk) Alone() bool { return h.patch != "" }

// Diff is what changed in one file.
type Diff struct {
	Path  string
	Note  string // why there is nothing, or not all, to show
	Hunks []Hunk
}

// parseDiff reads a unified diff, of one file or more.
func parseDiff(out string, staged bool) (files []Diff) {
	var header []string
	var f *Diff
	var h *Hunk
	var raw strings.Builder
	oldN, newN, rows := 0, 0, 0
	flush := func() {
		if h != nil {
			h.patch = strings.Join(header, "") + raw.String()
			f.Hunks = append(f.Hunks, *h)
			h = nil
		}
		raw.Reset()
	}
	end := func() {
		flush()
		if f != nil {
			files = append(files, *f)
			f = nil
		}
	}
	for text := range strings.SplitAfterSeq(out, "\n") {
		bare := strings.TrimRight(text, "\r\n")
		switch {
		case strings.HasPrefix(text, "diff --git "):
			end()
			header = []string{text}
			f = &Diff{}
			if i := strings.LastIndex(bare, " b/"); i >= 0 {
				f.Path = bare[i+3:]
			}
		case f == nil:
		case strings.HasPrefix(text, "@@ "):
			flush()
			var title string
			oldN, newN, title = hunkHeader(bare)
			h = &Hunk{Title: clean(title), Start: newN, Staged: staged}
			raw.WriteString(text)
		case h == nil:
			header = append(header, text)
			if strings.HasPrefix(bare, "Binary files ") {
				f.Note = "A binary file: nothing to show."
			}
		case bare != "" || strings.HasSuffix(text, "\n"):
			raw.WriteString(text)
			if bare == "" {
				bare = " "
			}
			sign := bare[0]
			if sign != ' ' && sign != '+' && sign != '-' {
				continue // "\ No newline at end of file"
			}
			row := Row{Sign: sign, Number: newN, Text: printable(bare[1:])}
			if sign != ' ' && !slices.ContainsFunc(h.Rows, func(r Row) bool { return r.Sign != ' ' }) {
				h.Start = newN
			}
			switch sign {
			case '+':
				newN++
			case '-':
				row.Number = oldN
				oldN++
			default:
				oldN++
				newN++
			}
			if rows++; rows <= maxDiffRows {
				h.Rows = append(h.Rows, row)
			} else {
				f.Note = "Only the start of the changes is shown."
			}
		}
	}
	end()
	return files
}

// printable is a line of a file, safe to print.
func printable(s string) string {
	s = strings.ToValidUTF8(strings.ReplaceAll(s, "\t", "    "), "�")
	return strings.ReplaceAll(termsafe.Clean(s), "\r", "")
}

// hunkHeader reads "@@ -a,b +c,d @@ title".
func hunkHeader(s string) (oldStart, newStart int, title string) {
	parts := strings.SplitN(s, "@@", 3)
	if len(parts) < 3 {
		return 1, 1, ""
	}
	for _, f := range strings.Fields(parts[1]) {
		n, _, _ := strings.Cut(f[1:], ",")
		value, _ := strconv.Atoi(n)
		if f[0] == '-' {
			oldStart = value
		} else {
			newStart = value
		}
	}
	title = strings.TrimSpace(parts[2])
	if title == "" { // git names no function there: say which lines
		first, count := max(newStart, 1), 1
		for _, f := range strings.Fields(parts[1]) {
			if _, n, ok := strings.Cut(f, ","); ok && f[0] == '+' {
				count, _ = strconv.Atoi(n)
			}
		}
		title = "line " + strconv.Itoa(first)
		if count > 1 {
			title = "lines " + strconv.Itoa(first) + "–" + strconv.Itoa(first+count-1)
		}
	}
	return oldStart, newStart, title
}

// diffArgs make the diff the same whatever the user's settings say.
var diffArgs = []string{"--no-color", "--no-ext-diff", "--no-textconv", "-U3", "-M",
	"--src-prefix=a/", "--dst-prefix=b/"}

// Change is what changed in a file: what is marked and what is not.
func Change(root string, c File) Diff {
	f := Diff{Path: c.Path}
	switch {
	case c.Untracked():
		return newFile(root, c.Path)
	case c.Conflicted():
		f.Note = "It has a conflict: solve it in the terminal, or ask the agent."
		return f
	}
	read := func(staged bool) {
		args := []string{"diff"}
		if staged {
			args = append(args, "--cached")
		}
		out, cut, err := run(root, "", false, append(append(append(args, diffArgs...), "--"), c.paths()...)...)
		if err != nil {
			f.Note = err.Error()
			return
		}
		for _, d := range parseDiff(out, staged) {
			if d.Note != "" {
				f.Note = d.Note
			}
			if cut && len(d.Hunks) > 0 { // the last one is not whole
				d.Hunks, f.Note = d.Hunks[:len(d.Hunks)-1], "Only the start of the changes is shown."
			}
			f.Hunks = append(f.Hunks, d.Hunks...)
		}
	}
	if c.Staged != ' ' {
		read(true)
	}
	if c.Work != ' ' {
		read(false)
	}
	slices.SortStableFunc(f.Hunks, func(a, b Hunk) int { return a.Start - b.Start })
	if len(f.Hunks) == 0 && f.Note == "" {
		f.Note = "No line changed: a new name or new permissions."
	}
	return f
}

// newFile shows a file git does not track yet, all of it as added.
func newFile(root, path string) Diff {
	f := Diff{Path: path}
	full := filepath.Join(root, path)
	// Only a regular file is opened: a link leads elsewhere, and reading a pipe
	// would wait for ever.
	info, err := os.Lstat(full)
	switch {
	case err != nil:
		f.Note = "It cannot be read."
		return f
	case info.Mode()&fs.ModeSymlink != 0:
		f.Note = "A new link: nothing to show."
		return f
	case !info.Mode().IsRegular():
		f.Note = "Not a regular file."
		return f
	}
	file, err := os.Open(full)
	if err != nil {
		f.Note = "It cannot be read."
		return f
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxOut))
	switch {
	case err != nil:
		f.Note = "It cannot be read."
		return f
	case bytes.IndexByte(data[:min(len(data), 8000)], 0) >= 0:
		f.Note = "A binary file: nothing to show."
		return f
	case len(data) == 0:
		f.Note = "An empty file."
		return f
	}
	h := Hunk{Title: "new file", Start: 1}
	for text := range strings.SplitSeq(strings.TrimSuffix(string(data), "\n"), "\n") {
		if len(h.Rows) == maxDiffRows {
			f.Note = "Only the start of the file is shown."
			break
		}
		h.Rows = append(h.Rows, Row{Sign: '+', Number: len(h.Rows) + 1, Text: printable(strings.TrimSuffix(text, "\r"))})
	}
	f.Hunks = []Hunk{h}
	return f
}

// Show is what a commit changed.
func Show(root, hash string) ([]Diff, error) {
	args := append([]string{"show", "--format=", "--diff-merges=first-parent"}, diffArgs...)
	out, _, err := run(root, "", false, append(args, hash, "--")...)
	if err != nil {
		return nil, err
	}
	return parseDiff(out, false), nil
}

func act(root, stdin string, args ...string) error {
	_, _, err := run(root, stdin, true, args...)
	return err
}

// Mark puts all of a file in the next commit, or takes it all out.
func Mark(root string, c File, on bool) error {
	if c.Conflicted() {
		// Solved in the editor: what has no marks left is ready to go in.
		if !on || hasMarks(root, c.Path) {
			return errors.New("solve the conflict first: the file still has its <<<<<<< marks")
		}
		return act(root, "", "add", "-A", "--", c.Path)
	}
	if on {
		return act(root, "", append([]string{"add", "-A", "--"}, c.paths()...)...)
	}
	if _, _, err := run(root, "", false, "rev-parse", "--verify", "-q", "HEAD"); err != nil {
		return act(root, "", append([]string{"rm", "--cached", "-q", "-f", "--"}, c.paths()...)...)
	}
	return act(root, "", append([]string{"reset", "-q", "--"}, c.paths()...)...)
}

// MarkHunk puts a hunk in the next commit, or takes it out.
func MarkHunk(root string, c File, h Hunk) error {
	if h.patch == "" || c.From != "" {
		return Mark(root, c, !h.Staged)
	}
	args := []string{"apply", "--cached", "--whitespace=nowarn"}
	if h.Staged {
		args = append(args, "--reverse")
	}
	return act(root, h.patch, append(args, "-")...)
}

// Discard takes a file back to the last commit. It cannot be undone.
func Discard(root string, c File) error {
	switch {
	case c.Untracked():
		return act(root, "", "clean", "-f", "-q", "--", c.Path)
	case c.Staged == 'A':
		return act(root, "", "rm", "-f", "-q", "--", c.Path)
	}
	return act(root, "", append([]string{"restore", "--source=HEAD", "--staged", "--worktree", "--"}, c.paths()...)...)
}

// DiscardHunk takes the lines of a hunk back. It cannot be undone.
func DiscardHunk(root string, c File, h Hunk) error {
	if h.patch == "" || c.From != "" {
		return Discard(root, c)
	}
	args := []string{"apply", "--reverse", "--whitespace=nowarn"}
	if h.Staged {
		args = append(args, "--index")
	}
	return act(root, h.patch, append(args, "-")...)
}

// Push sends the branch, tying it to origin the first time.
func Push(root, branch string, upstream bool) error {
	if upstream {
		return act(root, "", "push")
	}
	return act(root, "", "push", "-u", "origin", "refs/heads/"+branch)
}

// Count is how many files of the repository that holds dir have changes.
func Count(dir string) int {
	out, _, _ := run(dir, "", false, "status", "--porcelain", "-z", "--untracked-files=all")
	return len(parseStatus(out))
}

// Record commits what is marked.
func Record(root, message string) error { return act(root, message+"\n", "commit", "-q", "-F", "-") }

// Pull brings what the remote has, only where it takes no merge.
func Pull(root string) error { return act(root, "", "pull", "--ff-only", "-q") }

// branch is the one checked out, or the short commit with none.
func branch(root string) string {
	out, _, err := run(root, "", false, "symbolic-ref", "--short", "-q", "HEAD")
	if err != nil {
		out, _, _ = run(root, "", false, "rev-parse", "--short", "HEAD")
	}
	return clean(strings.TrimSpace(out))
}

// clean is a name from the repository, safe to print on one line.
func clean(s string) string {
	return strings.NewReplacer("\n", " ", "\t", " ", "\r", " ").Replace(termsafe.Clean(s))
}
