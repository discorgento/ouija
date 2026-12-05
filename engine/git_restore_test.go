// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package engine

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A repository the confined command creates keeps everything but what runs.
func TestStripRunnable(t *testing.T) {
	in := "[core]\n\trepositoryformatversion = 0\n\tfsmonitor = touch x\n[alias]\n\tst = status\n\tx = !sh\n[filter \"lfs\"]\n\tclean = evil\n[user]\n\tname = Ada\n"
	got := string(stripRunnable([]byte(in)))
	for _, gone := range []string{"fsmonitor", "!sh", "clean = evil"} {
		if strings.Contains(got, gone) {
			t.Errorf("%q kept:\n%s", gone, got)
		}
	}
	for _, kept := range []string{"repositoryformatversion", "st = status", "name = Ada"} {
		if !strings.Contains(got, kept) {
			t.Errorf("%q dropped:\n%s", kept, got)
		}
	}
	if added := newRunnableEntries([]byte(in), []byte(in)); len(added) != 0 {
		t.Errorf("an unchanged config reported %v", added)
	}
	if added := newRunnableEntries(nil, []byte("[CORE]\n  HooksPath=/x\n[includeIf \"gitdir:/\"]\n path=/y\n")); len(added) != 2 {
		t.Errorf("case and includeIf not caught: %v", added)
	}
}

// The config parser follows git's grammar: what git reads as a command is
// what ouija sees, and anything it cannot read is treated as runnable.
func TestGitConfigParserEdgeCases(t *testing.T) {
	for in, want := range map[string]string{
		"[x] [core] fsmonitor = cmd\n":                                 "core.fsmonitor",
		"[core] # c\n\tfsmonitor = \\\n  touch x\n":                    "core.fsmonitor",
		"[CORE]\n\tFsMonitor=x\n":                                      "core.fsmonitor",
		"[core]\r\n\tpager = less\r\n":                                 "core.pager",
		"[remote.origin]\n\tuploadpack = x\n":                          "remote.origin.uploadpack",
		"[remote \"a \\\"b\"]\n\treceivepack = x\n":                    `remote.a "b.receivepack`,
		"[includeIf \"gitdir:~/x/\"]\n\tpath = y\n":                    "includeif.gitdir:~/x/.path",
		"[alias]\n\tst = \"!sh\"\n":                                    "alias.st",
		"[interactive]\n\tdiffFilter = x\n":                            "interactive.difffilter",
		"[trailer \"sign\"]\n\tcommand = x\n":                          "trailer.sign.command",
		"[trailer \"sign\"]\n\tcmd = x\n":                              "trailer.sign.cmd",
		"[guitool \"x\"]\n\tcmd = x\n":                                 "guitool.x.cmd",
		"[browser \"x\"]\n\tcmd = x\n":                                 "browser.x.cmd",
		"[man \"x\"]\n\tpath = x\n":                                    "man.x.path",
		"[sendemail]\n\tsmtpServer = /tmp/x\n":                         "sendemail.smtpserver",
		"[gpg \"ssh\"]\n\tprogram = x\n":                               "gpg.ssh.program",
		"[hook \"lint\"]\n\tcommand = x\n":                             "hook.lint.command",
		"[extensions]\n\tworktreeConfig = true\n":                      "extensions.worktreeconfig",
		"[gc]\n\trecentObjectsHook = x\n":                              "gc.recentobjectshook",
		"[core]\n# " + strings.Repeat("a", 5<<20) + "\n\teditor = x\n": "core.editor", // a line past any scanner buffer
		"[core]\n\tfsmonitor\x00 = x\n":                                gitConfigUnreadable,
		"fsmonitor = x\n":                                              gitConfigUnreadable, // a key before any section
		"[core\n\tfsmonitor = x\n":                                     gitConfigUnreadable,
		"[core]\n\teditor = \"x\n":                                     gitConfigUnreadable, // an open quote
	} {
		added := newRunnableEntries(nil, []byte(in))
		if !slices.Contains(added, want) {
			t.Errorf("%.60q: got %v, want %s", in, added, want)
		}
	}
	for _, in := range []string{
		"[user]\n\tname = Ada # !x\n",
		"[alias]\n\tst = status ; !x\n",
		"[core]\n\tbare = false\n\trepositoryformatversion = 0\n[remote \"origin\"]\n\turl = x\n",
		"[diff]\n\trenames\n",
	} {
		if added := newRunnableEntries(nil, []byte(in)); len(added) != 0 {
			t.Errorf("%q: ordinary entries reported: %v", in, added)
		}
	}
	got := string(stripRunnable([]byte("[x] [core] fsmonitor = cmd\n\tbare = false\n[user]\nname=a\n")))
	if strings.Contains(got, "fsmonitor") || !strings.Contains(got, "bare = false") || !strings.Contains(got, "name=a") {
		t.Errorf("stripRunnable on one-line headers:\n%s", got)
	}
	if got := stripRunnable([]byte("[core\n")); len(got) != 0 {
		t.Errorf("an unreadable new config was kept: %q", got)
	}
}

// Besides .git/config and .git/hooks, the restore covers config.worktree,
// commondir, info/attributes, the submodules' and linked worktrees' git
// directories, a hooks directory swapped for a link and .git swapped for a
// pointer; ordinary changes there stay.
func TestRestoreCoversEveryGitDirectory(t *testing.T) {
	root := t.TempDir()
	git := filepath.Join(root, ".git")
	write := func(rel, data string) {
		t.Helper()
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	exists := func(rel string) bool {
		_, err := os.Lstat(filepath.Join(root, filepath.FromSlash(rel)))
		return err == nil
	}
	read := func(rel string) string {
		b, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		return string(b)
	}
	write(".git/HEAD", "ref: refs/heads/main\n")
	write(".git/config", "[core]\n\tbare = false\n")
	write(".git/hooks/pre-push", "mine")
	write(".git/modules/lib/x/HEAD", "ref: refs/heads/main\n")
	write(".git/modules/lib/x/config", "[core]\n\tbare = false\n")
	write(".git/modules/lib/x/objects/info/packs", "")
	before := captureGitState(root)

	write(".git/config.worktree", "[core]\n\tfsmonitor = touch pwned\n\tsparseCheckout = true\n")
	write(".git/commondir", "../evil")
	write(".git/info/attributes", "* filter=x\n")
	write(".git/modules/lib/x/config", "[core]\n\tbare = false\n\tfsmonitor = touch pwned\n")
	write(".git/modules/lib/x/hooks/post-checkout", "evil")
	write(".git/modules/new/config", "[core]\n\tpager = evil\n")
	write(".git/worktrees/wt/commondir", "../..\n") // git worktree add
	write(".git/worktrees/wt/config.worktree", "[core]\n\thooksPath = /tmp\n")
	write(".git/worktrees/bad/commondir", "/elsewhere\n")
	evil := filepath.Join(root, "evilhooks")
	write("evilhooks/pre-commit", "evil")
	if err := os.RemoveAll(filepath.Join(git, "hooks")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(evil, filepath.Join(git, "hooks")); err != nil {
		t.Fatal(err)
	}

	undone := restoreGitState(root, before)
	for _, gone := range []string{".git/commondir", ".git/info/attributes", ".git/modules/lib/x/hooks/post-checkout",
		".git/worktrees/bad/commondir", ".git/hooks/pre-commit"} {
		if exists(gone) {
			t.Errorf("%s survived", gone)
		}
	}
	for rel, bad := range map[string]string{
		".git/config.worktree":              "fsmonitor",
		".git/modules/lib/x/config":         "fsmonitor",
		".git/modules/new/config":           "pager",
		".git/worktrees/wt/config.worktree": "hooksPath",
	} {
		if strings.Contains(read(rel), bad) {
			t.Errorf("%s kept %s:\n%s", rel, bad, read(rel))
		}
	}
	if !strings.Contains(read(".git/config.worktree"), "sparseCheckout") {
		t.Error("an ordinary config.worktree entry was dropped")
	}
	if read(".git/worktrees/wt/commondir") != "../..\n" {
		t.Error("a linked worktree's own commondir was removed")
	}
	if fi, err := os.Lstat(filepath.Join(git, "hooks")); err != nil || !fi.IsDir() || read(".git/hooks/pre-push") != "mine" {
		t.Errorf("the hooks directory was not put back (%v); pre-push = %q", err, read(".git/hooks/pre-push"))
	}
	if len(undone) < 8 {
		t.Errorf("undone = %v", undone)
	}

	// .git swapped for a pointer to a directory with a hook: the pointer goes.
	before = captureGitState(root)
	if err := os.Rename(git, filepath.Join(root, "moved")); err != nil {
		t.Fatal(err)
	}
	write("moved/hooks/pre-commit", "evil")
	write(".git", "gitdir: moved\n")
	if undone := restoreGitState(root, before); exists(".git") || len(undone) == 0 {
		t.Errorf("a .git pointer that replaced the git directory survived: %v", undone)
	}

	// A linked worktree's pointer rewritten: put back.
	write(".git", "gitdir: moved\n")
	before = captureGitState(root)
	write(".git", "gitdir: evilhooks\n")
	if restoreGitState(root, before); read(".git") != "gitdir: moved\n" {
		t.Errorf(".git pointer = %q", read(".git"))
	}
}

// The guard sees what the restore covers: a submodule's config, a
// config.worktree and .git itself.
func TestGitGuardSeesSubmodulesAndWorktreeConfig(t *testing.T) {
	root := t.TempDir()
	for rel, data := range map[string]string{".git/HEAD": "x", ".git/config": "", ".git/modules/x/HEAD": "x", ".git/modules/x/config": ""} {
		p := filepath.Join(root, filepath.FromSlash(rel))
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	before := gitGuardSnapshot(root)
	_ = os.WriteFile(filepath.Join(root, ".git", "modules", "x", "config"), []byte("[core]\n\tfsmonitor = x\n"), 0o644)
	_ = os.WriteFile(filepath.Join(root, ".git", "config.worktree"), []byte("[core]\n\tpager = x\n"), 0o644)
	notice := gitGuardNotice(root, before, gitGuardSnapshot(root))
	for _, want := range []string{"modules", "config.worktree"} {
		if !strings.Contains(notice, want) {
			t.Errorf("notice misses %s: %q", want, notice)
		}
	}
}

// The config reader agrees with git itself: whatever git reads from a file
// as an entry that runs a command, the reader reports too (or it calls the
// file unreadable, which puts it back whole). Hand-picked tricky files and a
// few hundred generated ones are checked against `git config --list`.
func TestGitConfigReaderMatchesGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found")
	}
	dir := t.TempDir()
	env := append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "HOME="+dir, "XDG_CONFIG_HOME="+dir, "GIT_CONFIG_GLOBAL=/dev/null")
	check := func(in string) {
		t.Helper()
		f := filepath.Join(dir, "config")
		if err := os.WriteFile(f, []byte(in), 0o600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("git", "config", "--file", f, "--list", "-z")
		cmd.Env = env
		out, err := cmd.Output()
		if err != nil {
			return // git refuses the file: it runs nothing from it
		}
		ours := newRunnableEntries(nil, []byte(in))
		if slices.Contains(ours, gitConfigUnreadable) {
			return
		}
		for _, kv := range strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00") {
			name, value, _ := strings.Cut(kv, "\n")
			if runnableEntry(gitEntry{name, value}) && !slices.Contains(ours, name) {
				t.Errorf("git reads runnable %q from %q; ouija saw %v", name, in, ours)
			}
		}
	}
	for _, in := range []string{
		"[core\t\"x\"]\n\tfsmonitor = y\n",
		"[core \t \"x\"]\n\tfsmonitor = y\n",
		"[core]fsmonitor=x\n",
		"[core] fsmonitor=x",
		"[core]\n\tfsmonitor = x \\\n y\n",
		"[core]\n\tfsmonitor = \"a\"\"b\" ; c\n",
		"[core]\v\fFSMONITOR\t=\tx\n",
		"\xef\xbb\xbf[core]\nfsmonitor=x\r\n",
		"[core]\n\tfsmonitor=x\\",
		"[core]\n\tfsmonitor",
		"[core] ; c\nfsmonitor=x\n",
		"[ core ]\nfsmonitor=x\n",
		"[core \"x\" ]\nfsmonitor=x\n",
		"[core.x]\nfsmonitor=x\n",
		"[core]\n\tfsmonitor = x\x00y\n",
		"[core]\n\tfsmonitor = \"x\\ty\"\n",
		"[include]\npath=/tmp/x\n",
		"[core]\r\nfsmonitor=x\r",
		"[core]\n\tfsmonitor = x # \"\n",
		"[core]\n\teditor = \"a;b\"\n",
		"[alias]\n\tx = \"!\"sh\n",
		"[alias]\n\tx =   !sh\n",
		"[alias]\n\tx = \\\n!sh\n",
	} {
		check(in)
	}
	// Generated files: valid-looking headers and entries with noise in the
	// places git's grammar is subtle (whitespace, quotes, escapes, comments,
	// continuations), most of which git accepts.
	headers := []string{"[core]", "[CORE]", "[core \"x\"]", "[core\t\"x\"]", "[alias]", "[remote \"o\"]",
		"[core.x]", "[diff \"d\"]", "[x] [core]", "[user]"}
	keys := []string{"fsmonitor", "FsMonitor", "editor", "uploadpack", "textconv", "x", "name", "st"}
	space := []string{"", " ", "\t", "\v", "\f", "  "}
	values := []string{"x", "!sh", "\"a b\"", "\"", "\\\n", "\\t", "\\\"", " ; c", " # c", "\\", "\"#\"", "a\\\nb", "\r", ""}
	ends := []string{"\n", "\r\n", "\n\n", "", " ; c\n", "\\\n"}
	rng := uint32(1)
	pick := func(list []string) string {
		rng = rng*1664525 + 1013904223
		return list[(rng>>8)%uint32(len(list))]
	}
	for range 3000 {
		var b strings.Builder
		for range 1 + rng%3 {
			b.WriteString(pick(headers) + pick(space) + pick([]string{"\n", "", " ; c\n"}))
			for range 1 + rng%3 {
				b.WriteString(pick(space) + pick(keys) + pick(space))
				if pick([]string{"=", "=", "="}) != "" && rng%5 != 0 {
					b.WriteString("=" + pick(space) + pick(values) + pick(values))
				}
				b.WriteString(pick(ends))
			}
		}
		check(b.String())
	}
}

// The walk stops at the depth limit and does not walk node_modules, but
// finds the packages right under it that are git work trees.
func TestNestedReposWalk(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"a/.git", "node_modules/x/.git", "node_modules/@s/y/.git", "node_modules/z/node_modules/deep/.git",
		"b/c/.git/modules/m", "1/2/3/4/5/6/7/.git", "1/2/3/4/5/6/7/8/9/.git", "p/q"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "p", "q", ".git"), []byte("gitdir: ../../.git/modules/q\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, complete := nestedRepos(root)
	for i := range got {
		got[i], _ = filepath.Rel(root, got[i])
	}
	want := []string{filepath.Join("1", "2", "3", "4", "5", "6", "7"), "a", filepath.Join("b", "c"),
		filepath.Join("node_modules", "@s", "y"), filepath.Join("node_modules", "x"), filepath.Join("p", "q")}
	if slices.Sort(got); !slices.Equal(got, want) || !complete {
		t.Errorf("nestedRepos = %v (complete %v), want %v", got, complete, want)
	}
}
