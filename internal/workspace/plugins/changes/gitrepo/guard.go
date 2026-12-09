// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package gitrepo

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

// A repository's own config can name programs that git runs: to send, to look
// for changes, to filter a file, to sign. A folder copied from elsewhere may
// carry one that is not the user's. Before ouija runs git in a repository it
// reads that config, which runs nothing, and refuses when it names a program it
// cannot tell is the user's, until the user trusts it. Trust lasts as long as
// ouija runs, and ends if the programs named change.

// UnsafeError says a repository's config names programs git would run.
type UnsafeError struct {
	Keys []string // the settings that name them
}

func (e *UnsafeError) Error() string {
	return "This repository's config can run programs (" + strings.Join(e.Keys, ", ") +
		"): ouija does not use git here until you trust it."
}

const guardFor = 2 * time.Second // how long a look at a config is believed

var guard = struct {
	sync.Mutex
	seen    map[string]seenConfig // by folder
	trusted map[string]string     // git folder → what was trusted
}{seen: map[string]seenConfig{}, trusted: map[string]string{}}

type seenConfig struct {
	at    time.Time
	keys  []string // settings that name programs: they stop all use of git
	hooks []string // hooks that are there: they stop what runs them, which is to act
	gitd  string
	sum   string
}

// check is nil when git may run in dir. A hook is run by what changes the
// repository, not by looking, so it only stops those that act.
func check(dir string, act bool) error {
	guard.Lock()
	s, ok := guard.seen[dir]
	guard.Unlock()
	if !ok || time.Since(s.at) > guardFor {
		s = look(dir)
		guard.Lock()
		guard.seen[dir] = s
		guard.Unlock()
	}
	keys := s.keys
	if act {
		keys = append(slices.Clone(keys), s.hooks...)
	}
	if len(keys) == 0 {
		return nil
	}
	guard.Lock()
	trusted := guard.trusted[s.gitd] == s.sum
	guard.Unlock()
	if trusted {
		return nil
	}
	return &UnsafeError{Keys: keys}
}

// Trust has ouija use git in the repository of dir, with the config it has now.
func Trust(dir string) {
	s := look(dir)
	if s.gitd == "" {
		return
	}
	guard.Lock()
	guard.trusted[s.gitd] = s.sum
	guard.seen[dir] = s
	guard.Unlock()
}

// look reads the config of the repository that holds dir. Not being in one, or
// not reading it, is no risk: the command that follows says why.
func look(dir string) seenConfig {
	s := seenConfig{at: time.Now()}
	out, _, err := runRaw(dir, "", false, "rev-parse", "--absolute-git-dir", "--git-common-dir")
	if err != nil {
		return s
	}
	paths := strings.Split(strings.TrimSpace(out), "\n")
	s.gitd = paths[0]
	common := s.gitd
	if len(paths) > 1 {
		common = paths[len(paths)-1]
		if !filepath.IsAbs(common) {
			common = filepath.Join(dir, common)
		}
	}
	// --local is the file of the repository, and nothing it includes is read.
	cfg, _, err := runRaw(dir, "", false, "config", "--local", "--list", "-z")
	if err != nil {
		return s
	}
	var lines []string
	for entry := range strings.SplitSeq(cfg, "\x00") {
		key, value, _ := strings.Cut(entry, "\n")
		if key = strings.ToLower(key); key != "" && risky(key, value) {
			s.keys = append(s.keys, key)
			lines = append(lines, key+"="+value)
		}
	}
	slices.Sort(s.keys)
	s.keys = slices.Compact(s.keys)
	hooks, hookLines := hooksIn(filepath.Join(common, "hooks"))
	s.hooks = hooks
	lines = append(lines, hookLines...)
	slices.Sort(lines)
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	s.sum = hex.EncodeToString(sum[:])
	return s
}

// maxHook bounds how much of a hook is read to tell if it changed.
const maxHook = 1 << 20

// hooksIn lists the hooks of a repository that are more than the samples git
// puts there: a file git would run. Their names are "hooks/<name>", and their
// lines carry what is in them, so that a hook that changes is not trusted.
func hooksIn(dir string) (names, lines []string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil
	}
	for _, e := range entries {
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() || strings.HasSuffix(e.Name(), ".sample") {
			continue
		}
		if runtime.GOOS != "windows" && info.Mode()&0o111 == 0 {
			continue // git does not run one that cannot be run
		}
		sum := sha256.New()
		if f, err := os.Open(filepath.Join(dir, e.Name())); err == nil {
			_, _ = io.Copy(sum, io.LimitReader(f, maxHook))
			f.Close()
		}
		name := "hooks/" + e.Name()
		names = append(names, name)
		lines = append(lines, name+"="+hex.EncodeToString(sum.Sum(nil)))
	}
	return names, lines
}

// risky reports whether a setting names a program git runs that is not plainly
// the user's own tool. key is lower case.
func risky(key, value string) bool {
	section := key[:max(strings.IndexByte(key, '.'), 0)]
	name := key[strings.LastIndexByte(key, '.')+1:]
	switch {
	case key == "core.sshcommand":
		return !plainSSH(value)
	case key == "core.gitproxy", key == "diff.external", key == "include.path":
		return value != ""
	case key == "core.askpass", key == "gpg.program", section == "gpg" && name == "program":
		return !bareProgram(value)
	case section == "includeif" && name == "path":
		return true
	case section == "credential" && name == "helper":
		first, _, _ := strings.Cut(strings.TrimSpace(value), " ")
		return strings.HasPrefix(first, "!") || strings.ContainsAny(first, `/\`)
	case section == "filter" && (name == "clean" || name == "smudge" || name == "process"):
		return !strings.HasPrefix(value, "git-lfs ")
	case section == "remote" && name == "vcs":
		return value != ""
	case section == "remote" && (name == "uploadpack" || name == "receivepack"):
		return value != "" && value != "git-upload-pack" && value != "git-receive-pack"
	case key == "protocol.allow":
		return value == "always"
	case section == "protocol" && name == "allow":
		return strings.HasSuffix(key, ".allow") && value != "never" && strings.Contains(key, ".ext.")
	}
	return false
}

// bareProgram is a program named with no path or arguments: one the user's own
// PATH decides.
func bareProgram(v string) bool {
	return v == "" || !strings.ContainsAny(v, "/\\ \t;&|`$<>()'\"\n")
}

// plainSSH is the ssh program, with options only: nothing that runs another.
func plainSSH(v string) bool {
	fields := strings.Fields(v)
	if len(fields) == 0 || fields[0] != "ssh" || strings.ContainsAny(v, ";&|`$<>()'\"\\\n") {
		return false
	}
	low := strings.ToLower(v)
	return !strings.Contains(low, "proxycommand") && !strings.Contains(low, "localcommand") &&
		!strings.Contains(low, "proxyjump")
}
