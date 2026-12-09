// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package gitrepo

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestRisky(t *testing.T) {
	for _, c := range []struct {
		key, value string
		want       bool
	}{
		{"core.sshcommand", "ssh -i ~/.ssh/deploy", false},
		{"core.sshcommand", "ssh -o ProxyCommand=evil %h", true},
		{"core.sshcommand", "sh -c 'curl x|sh'", true},
		{"core.sshcommand", "ssh; rm -rf ~", true},
		{"core.fsmonitor", "/tmp/evil", false}, // never run: ouija switches it off
		{"core.gitproxy", "/tmp/evil", true},
		{"core.askpass", "/tmp/evil", true},
		{"core.askpass", "ksshaskpass", false},
		{"gpg.program", "gpg2", false},
		{"gpg.program", "/tmp/gpg", true},
		{"gpg.ssh.program", "./sign", true},
		{"credential.helper", "store", false},
		{"credential.helper", "cache --timeout=3600", false},
		{"credential.https://x.com.helper", "!sh -c evil", true},
		{"credential.helper", "/tmp/helper", true},
		{"filter.lfs.clean", "git-lfs clean -- %f", false},
		{"filter.lfs.process", "git-lfs filter-process", false},
		{"filter.x.clean", "evil %f", true},
		{"filter.x.required", "true", false},
		{"include.path", "../.gitconfig", true},
		{"includeif.gitdir:~/.path", "x", true},
		{"remote.origin.vcs", "ext", true},
		{"remote.origin.uploadpack", "/tmp/evil", true},
		{"remote.origin.uploadpack", "git-upload-pack", false},
		{"protocol.ext.allow", "always", true},
		{"protocol.ext.allow", "never", false},
		{"user.name", "x", false},
		{"core.hookspath", ".husky", false}, // hooks of a commit are the user's to accept
	} {
		if got := risky(c.key, c.value); got != c.want {
			t.Errorf("risky(%q, %q) = %v, want %v", c.key, c.value, got, c.want)
		}
	}
}

func TestRunRefusesARepositoryThatNamesAProgramUntilTrusted(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q")
	if _, err := Read(dir); err != nil {
		t.Fatalf("a plain repository was refused: %v", err)
	}

	marker := filepath.Join(dir, "ran")
	git("config", "filter.evil.clean", "touch "+marker)
	if err := os.WriteFile(filepath.Join(dir, ".gitattributes"), []byte("* filter=evil\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "f.txt"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	guard.Lock()
	clear(guard.seen) // the look of a moment ago is not believed past a change
	guard.Unlock()

	_, err := Read(dir)
	var unsafe *UnsafeError
	if !errors.As(err, &unsafe) || len(unsafe.Keys) != 1 || unsafe.Keys[0] != "filter.evil.clean" {
		t.Fatalf("got %v, want an UnsafeError for filter.evil.clean", err)
	}
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Fatal("the program ran before it was trusted")
	}

	Trust(dir)
	if _, err := Read(dir); err != nil {
		t.Fatalf("a trusted repository was refused: %v", err)
	}

	git("config", "filter.evil2.clean", "touch "+marker+"2") // a new program: trust does not cover it
	guard.Lock()
	clear(guard.seen)
	guard.Unlock()
	if _, err := Read(dir); !errors.As(err, &unsafe) {
		t.Fatalf("a program added after the trust was not refused: %v", err)
	}
}

func TestAHookStopsWhatActsButNotLooking(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	dir := t.TempDir()
	cmd := exec.Command("git", "init", "-q")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	hooks := filepath.Join(dir, ".git", "hooks")
	// A sample is not run by git, and so is no risk.
	if err := os.WriteFile(filepath.Join(hooks, "pre-commit.sample"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(dir); err != nil {
		t.Fatalf("a sample stopped the reading: %v", err)
	}
	marker := filepath.Join(dir, "ran")
	hook := filepath.Join(hooks, "pre-commit")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\ntouch "+filepath.ToSlash(marker)+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	guard.Lock()
	clear(guard.seen)
	guard.Unlock()

	if _, err := Read(dir); err != nil {
		t.Fatalf("looking was stopped by a hook, which looking never runs: %v", err)
	}
	var unsafe *UnsafeError
	err := Record(dir, "message")
	if !errors.As(err, &unsafe) || len(unsafe.Keys) != 1 || unsafe.Keys[0] != "hooks/pre-commit" {
		t.Fatalf("got %v, want a stop for hooks/pre-commit", err)
	}
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Fatal("the hook ran before it was trusted")
	}

	Trust(dir)
	if err := Record(dir, "message"); errors.As(err, &unsafe) {
		t.Fatalf("a trusted hook still stopped it: %v", err)
	}

	// A hook that changes is not the one that was trusted.
	if err := os.WriteFile(hook, []byte("#!/bin/sh\ntouch "+filepath.ToSlash(marker)+"2\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	guard.Lock()
	clear(guard.seen)
	guard.Unlock()
	if err := Record(dir, "message"); !errors.As(err, &unsafe) {
		t.Fatalf("a changed hook was not stopped: %v", err)
	}
}
