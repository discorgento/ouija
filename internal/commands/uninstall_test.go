// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"
)

func uninstallFixture(t *testing.T) (home, dir string) {
	t.Helper()
	home = t.TempDir()
	dir = filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"ouija", "ouija-mcp", ".previous-ouija", ".ouija-pin", "other-tool"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	rc := filepath.Join(home, ".zshrc")
	body := "alias a=b\n\n# ouija\nexport PATH=\"" + dir + ":$PATH\"\nexport KEEP=1\n"
	if err := os.WriteFile(rc, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return home, dir
}

func TestUninstallRemovesWhatInstallPut(t *testing.T) {
	home, dir := uninstallFixture(t)
	var buf bytes.Buffer
	err := runUninstall(colorprofile.NewWriter(&buf, nil), uninstallPlan{
		dir: dir, home: home, shell: "/bin/zsh", goos: "linux", yes: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"ouija", "ouija-mcp", ".previous-ouija", ".ouija-pin"} {
		if _, err := os.Stat(filepath.Join(dir, n)); err == nil {
			t.Errorf("%s is still there", n)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "other-tool")); err != nil {
		t.Error("removed a file that is not ouija's")
	}
	data, _ := os.ReadFile(filepath.Join(home, ".zshrc"))
	if strings.Contains(string(data), ".local/bin") || strings.Contains(string(data), "# ouija") || !strings.Contains(string(data), "KEEP=1") || !strings.Contains(string(data), "alias a=b") {
		t.Errorf("the rc file: %q", data)
	}
	if !strings.Contains(buf.String(), "removed the PATH line") {
		t.Errorf("output:\n%s", buf.String())
	}
}

func TestUninstallAsksFirst(t *testing.T) {
	home, dir := uninstallFixture(t)
	run := func(p uninstallPlan) error {
		p.dir, p.home, p.shell, p.goos = dir, home, "/bin/zsh", "linux"
		return runUninstall(colorprofile.NewWriter(&bytes.Buffer{}, nil), p)
	}
	if err := run(uninstallPlan{}); err == nil || !strings.Contains(err.Error(), "--yes") {
		t.Errorf("without a terminal: %v", err)
	}
	asked := 0
	if err := run(uninstallPlan{interactive: true, ask: func(string) (bool, error) { asked++; return false, nil }}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "ouija")); err != nil || asked != 1 {
		t.Errorf("a no removed ouija (asked %d)", asked)
	}
}

func TestOwnFile(t *testing.T) {
	for name, want := range map[string]bool{
		"ouija": true, "ouija.exe": true, "ouija-mcp": true, "ouija.exe.old123": true,
		".previous-ouija": true, ".ouija-new-ab": true, ".ouija-skip": true,
		"ouija-other": false, "go": false, "ouija.sh": false,
	} {
		if got := ownFile(name); got != want {
			t.Errorf("ownFile(%q) = %v", name, got)
		}
	}
}
