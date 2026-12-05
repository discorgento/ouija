// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Command testreport reads `go test -json` on its input and proves every test
// ran: it fails when a test fails, when a package does not build, and when a
// test is skipped. A skipped test proves nothing, so none is let through: a
// test of what a system does not have belongs in a file built only for the
// systems that have it.
//
// Each package's output goes to its own collapsed group in a GitHub Actions
// log, open when it failed, and the run's summary page gets a table of every
// package (tests run, passed, skipped, time) and each skipped test with the
// reason its code gives.
//
//	go test -json ./... | go run ./internal/tools/testreport
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
)

// event is one line of `go test -json` (cmd/test2json).
type event struct {
	Action  string
	Package string
	Test    string
	Elapsed float64
	Output  string
}

type skip struct{ test, reason string }

type pkg struct {
	name        string
	out         strings.Builder
	ran, passed int // top-level tests
	failed      []string
	skipped     []skip
	result      string // pass, fail or skip (no test files)
	secs        float64
	lastLog     map[string]string
}

// logLine is a line a test logged (t.Log, t.Skip, t.Error): its message.
var logLine = regexp.MustCompile(`^\s+\S+\.go:\d+: (.*)$`)

func main() {
	pkgs, err := read(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "testreport:", err)
		os.Exit(2)
	}
	bad := report(os.Stdout, pkgs)
	if path := os.Getenv("GITHUB_STEP_SUMMARY"); path != "" {
		if err := appendSummary(path, pkgs); err != nil {
			fmt.Fprintln(os.Stderr, "testreport:", err)
			os.Exit(2)
		}
	}
	if bad {
		os.Exit(1)
	}
}

// read collects the events by package, in the order the packages finish.
func read(r io.Reader) ([]*pkg, error) {
	byName := map[string]*pkg{}
	var order []*pkg
	get := func(name string) *pkg {
		p := byName[name]
		if p == nil {
			p = &pkg{name: name, lastLog: map[string]string{}}
			byName[name] = p
			order = append(order, p)
		}
		return p
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		var e event
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil || e.Package == "" {
			// Not an event: what go itself printed, a build error among it.
			fmt.Println(sc.Text())
			continue
		}
		p := get(e.Package)
		switch e.Action {
		case "output", "build-output":
			p.out.WriteString(e.Output)
			if m := logLine.FindStringSubmatch(strings.TrimRight(e.Output, "\n")); m != nil && e.Test != "" {
				p.lastLog[e.Test] = m[1]
			}
		case "run":
			if !strings.Contains(e.Test, "/") {
				p.ran++
			}
		case "pass", "fail", "skip":
			switch {
			case e.Test == "":
				p.result, p.secs = e.Action, e.Elapsed
			case e.Action == "pass":
				if !strings.Contains(e.Test, "/") {
					p.passed++
				}
			case e.Action == "fail":
				p.failed = append(p.failed, e.Test)
			default:
				p.skipped = append(p.skipped, skip{e.Test, p.lastLog[e.Test]})
			}
		case "build-fail":
			p.result = "fail"
		}
	}
	return order, sc.Err()
}

// report prints each package, a failed or skipping one in the open, and says
// whether any was.
func report(w io.Writer, pkgs []*pkg) (bad bool) {
	for _, p := range pkgs {
		if p.result == "skip" && p.ran == 0 { // no test files
			continue
		}
		ok := p.result == "pass" && len(p.failed) == 0 && len(p.skipped) == 0
		line := fmt.Sprintf("%s (%.1fs): %d tests ran, %d passed, %d skipped", p.name, p.secs, p.ran, p.passed, len(p.skipped))
		if ok {
			fmt.Fprintf(w, "::group::ok   %s\n%s::endgroup::\n", line, p.out.String())
			continue
		}
		bad = true
		fmt.Fprintf(w, "%s", p.out.String())
		fmt.Fprintf(w, "::error::FAIL %s\n", line)
		if len(p.failed) > 0 {
			fmt.Fprintf(w, "::error::%s: failed: %s\n", p.name, strings.Join(p.failed, ", "))
		}
		for _, s := range p.skipped {
			fmt.Fprintf(w, "::error::%s: %s was skipped (%s): a skipped test proves nothing; build it only where it can run\n", p.name, s.test, s.reason)
		}
	}
	return bad
}

// appendSummary adds the table of packages and the skipped tests to the run's
// summary page.
func appendSummary(path string, pkgs []*pkg) error {
	var b strings.Builder
	var ran, passed, skipped, failed, okPkgs, total int
	rows := slices.Clone(pkgs)
	rows = slices.DeleteFunc(rows, func(p *pkg) bool { return p.result == "skip" && p.ran == 0 })
	isOK := func(p *pkg) bool { return p.result == "pass" && len(p.failed) == 0 && len(p.skipped) == 0 }
	slices.SortStableFunc(rows, func(a, b *pkg) int {
		if isOK(a) != isOK(b) {
			if isOK(a) {
				return 1
			}
			return -1
		}
		return strings.Compare(a.name, b.name)
	})
	for _, p := range rows {
		total++
		if isOK(p) {
			okPkgs++
		}
		ran, passed, skipped, failed = ran+p.ran, passed+p.passed, skipped+len(p.skipped), failed+len(p.failed)
	}
	fmt.Fprintf(&b, "### Tests: %d of %d packages passed\n\n", okPkgs, total)
	fmt.Fprintf(&b, "%d tests ran: %d passed, %d skipped, %d failed.\n\n", ran, passed, skipped, failed)
	b.WriteString("| | package | ran | passed | skipped | time |\n|---|---|---|---|---|---|\n")
	for _, p := range rows {
		mark := "ok"
		if !isOK(p) {
			mark = "**FAIL**"
		}
		fmt.Fprintf(&b, "| %s | `%s` | %d | %d | %d | %.1fs |\n", mark, p.name, p.ran, p.passed, len(p.skipped), p.secs)
	}
	if skipped > 0 {
		b.WriteString("\n**Skipped tests**: a skipped test fails the run.\n\n| package | test | reason |\n|---|---|---|\n")
		for _, p := range rows {
			for _, s := range p.skipped {
				fmt.Fprintf(&b, "| `%s` | %s | %s |\n", p.name, s.test, strings.ReplaceAll(s.reason, "|", `\|`))
			}
		}
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(b.String())
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}
