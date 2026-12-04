// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package update

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

// stayEnv makes this test binary one that stays running.
const stayEnv = "OUIJA_TEST_STAY"

// TestHelperStaysRunning is the program the test below replaces: it says that
// it runs, and does so until its input ends.
func TestHelperStaysRunning(t *testing.T) {
	if os.Getenv(stayEnv) == "" {
		t.Skip("run by TestUpdatesBinariesThatAreRunning")
	}
	fmt.Println("running")
	_, _ = io.Copy(io.Discard, os.Stdin)
}

// start runs the binary at path and returns what ends it, which fails the test
// unless it was still well.
func start(t *testing.T, path string) (stop func()) {
	t.Helper()
	var cmd *exec.Cmd
	var in io.WriteCloser
	var out io.ReadCloser
	var err error
	// See askVersion for why a file just written can be busy.
	for range 20 {
		cmd = exec.Command(path, "-test.run=^TestHelperStaysRunning$")
		cmd.Env = append(os.Environ(), stayEnv+"=1")
		if in, err = cmd.StdinPipe(); err != nil {
			t.Fatal(err)
		}
		if out, err = cmd.StdoutPipe(); err != nil {
			t.Fatal(err)
		}
		if err = cmd.Start(); !errors.Is(err, syscall.ETXTBSY) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("start %s: %v", path, err)
	}
	lines := bufio.NewReader(out)
	ended := false
	// A running program's file cannot be removed on Windows: none may be left.
	t.Cleanup(func() {
		if !ended {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	})
	if line, err := lines.ReadString('\n'); err != nil || strings.TrimSpace(line) != "running" {
		t.Fatalf("%s said %q, %v", path, line, err)
	}
	return func() {
		t.Helper()
		ended = true
		_ = in.Close()
		_, _ = io.Copy(io.Discard, lines)
		if err := cmd.Wait(); err != nil {
			t.Errorf("%s did not run on to its end: %v", path, err)
		}
	}
}

// The real thing, on the system the test runs on: an open ouija and the
// ouija-mcp of a harness are running while an update, and then a rollback, put
// other files in their places.
func TestUpdatesBinariesThatAreRunning(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	old, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	// Bytes after a program's end leave it the same program, and tell it apart.
	mark := []byte("ouija 1.1.0")
	next := append(bytes.Clone(old), mark...)

	r := newRelease(t, runtime.GOOS, "1.1.0")
	r.publish("1.1.0", string(next), string(next))
	r.versionOf = func(_ context.Context, file string) (string, error) {
		b, err := os.ReadFile(file)
		if bytes.HasSuffix(b, mark) {
			return "1.1.0", err
		}
		return "1.0.0", err
	}
	r.put("ouija", string(old))
	r.put("ouija-mcp", string(old))
	holds := func(want []byte) {
		t.Helper()
		for _, program := range programs {
			got, err := os.ReadFile(r.beside(r.binary(program)))
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("%s holds %d bytes (%v); want %d", program, len(got), err, len(want))
			}
		}
	}

	stopOuija := start(t, r.beside(r.binary("ouija")))
	stopMCP := start(t, r.beside(r.binary("ouija-mcp")))
	if s, err := r.Check(t.Context(), Auto); err != nil || !s.Installed {
		t.Fatalf("update while running: %+v, %v", s, err)
	}
	holds(next)

	// macOS may refuse to run a program with bytes added after its signature:
	// the one this test made up, not one a release ships.
	stopNext := func() {}
	if runtime.GOOS != "darwin" {
		stopNext = start(t, r.beside(r.binary("ouija")))
	}
	if _, _, err := r.Rollback(t.Context()); err != nil {
		t.Fatalf("rollback while running: %v", err)
	}
	holds(old)

	// Those that ran all along are well, and what is back runs.
	stopOuija()
	stopMCP()
	stopNext()
	start(t, r.beside(r.binary("ouija")))()

	// With nothing of theirs running, what was moved aside goes.
	r.cleanUp()
	for name := range r.installed() {
		if strings.Contains(name, oldMark) || strings.HasPrefix(name, stagePrefix) {
			t.Errorf("left behind: %s", name)
		}
	}
}
