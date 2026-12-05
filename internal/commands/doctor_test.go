// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package commands

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/engine"
	"github.com/discorgento/ouija/internal/ouijaconfig"

	_ "github.com/discorgento/ouija/totems" // doctor reports the registered totems
)

func TestReport_Counters(t *testing.T) {
	var buf bytes.Buffer
	r := &report{w: &buf}
	r.ok("a", "fine")
	r.warn("b", "careful")
	r.fail("c", "broken")

	if len(r.warnings) != 1 || len(r.problems) != 1 {
		t.Fatalf("warnings = %d, problems = %d; want 1 and 1", len(r.warnings), len(r.problems))
	}
	out := ansi.Strip(buf.String())
	for _, want := range []string{"✓ a", "! b", "✗ c"} {
		if !strings.Contains(out, want) {
			t.Errorf("output is missing %q:\n%s", want, out)
		}
	}
}

func TestReport_Finish(t *testing.T) {
	var buf bytes.Buffer
	r := &report{w: &buf}

	if err := r.finish(); err != nil {
		t.Errorf("finish() with nothing = %v, want nil", err)
	}
	if !strings.Contains(buf.String(), "all good") {
		t.Errorf("finish() output = %q, want 'all good'", buf.String())
	}

	// A warning must not fail the run.
	buf.Reset()
	r.warn("x", "just a warning")
	if err := r.finish(); err != nil {
		t.Errorf("finish() with warnings = %v, want nil", err)
	}
	if !strings.Contains(buf.String(), "1 warning") {
		t.Errorf("finish() output = %q, want the warning count", buf.String())
	}

	// A problem must fail the run.
	buf.Reset()
	r.fail("p", "really broken")
	if err := r.finish(); err == nil {
		t.Error("finish() with a problem = nil, want an error")
	}
	if !strings.Contains(buf.String(), "1 problem") {
		t.Errorf("finish() output = %q, want the problem count", buf.String())
	}
}

func TestKeyNames(t *testing.T) {
	c := &ouijaconfig.Config{APIKeys: map[string]string{"openai": "x", "anthropic": "y", "empty": ""}}

	got := keyNames(c)
	if len(got) != 2 || got[0] != "anthropic" || got[1] != "openai" {
		t.Errorf("keyNames = %v, want [anthropic openai] (sorted, blank dropped)", got)
	}
}

// isolateDoctor points every path doctor reads (home, config, PATH) at temp
// dirs and chdirs somewhere config-free, so the checks never touch the real
// machine and never discover this repo's .ouija/config.json.
func isolateDoctor(t *testing.T) (configDir string) {
	t.Helper()

	home := t.TempDir()
	xdg := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv("AppData", xdg)
	t.Setenv("PATH", t.TempDir()) // hide `claude` so no CLI is spawned
	t.Chdir(t.TempDir())
	// Stay off the network: the provider API answers with the default model.
	old := probeModels
	probeModels = func(context.Context, engine.ModelLister) ([]engine.ModelInfo, error) {
		return []engine.ModelInfo{{ID: "big-pickle"}}, nil
	}
	t.Cleanup(func() { probeModels = old })

	// Where this OS keeps it under the temp home: XDG on Linux, AppData on
	// Windows, ~/Library/Application Support on macOS (which ignores XDG).
	return filepath.Dir(ouijaconfig.Path())
}

func TestDoctor_Configured(t *testing.T) {
	configDir := isolateDoctor(t)

	if err := os.MkdirAll(configDir, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	cfg := `{"apiKeys":{"opencode":"sk-test"},"defaults":{"provider":"opencode","model":"big-pickle"}}`
	if err := os.WriteFile(filepath.Join(configDir, "config.json"), []byte(cfg), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	var buf bytes.Buffer
	if err := Doctor(&buf); err != nil {
		t.Fatalf("Doctor() = %v, want nil\n%s", err, buf.String())
	}

	out := buf.String()
	for _, want := range []string{"opencode (key set)", "totems", "valid", "no problems"} {
		if !strings.Contains(out, want) {
			t.Errorf("report is missing %q:\n%s", want, out)
		}
	}
}

func TestDoctor_NothingConfigured(t *testing.T) {
	isolateDoctor(t) // no config written

	var buf bytes.Buffer
	err := Doctor(&buf)
	if err == nil {
		t.Fatalf("Doctor() = nil, want an error when no key is configured\n%s", buf.String())
	}

	out := buf.String()
	if !strings.Contains(out, "ouija setup") {
		t.Errorf("report should point at `ouija setup`:\n%s", out)
	}
	if !strings.Contains(out, "problem") {
		t.Errorf("report should mention the problem:\n%s", out)
	}
}

func TestDoctor_ReportsHarnesses(t *testing.T) {
	isolateDoctor(t)

	var buf bytes.Buffer
	_ = Doctor(&buf)

	if !strings.Contains(buf.String(), "harnesses") {
		t.Errorf("report is missing the harness section:\n%s", buf.String())
	}
}

// A key the provider refuses is a problem doctor reports (setup cannot tell).
func TestDoctor_RefusedKey(t *testing.T) {
	configDir := isolateDoctor(t)
	probeModels = func(context.Context, engine.ModelLister) ([]engine.ModelInfo, error) {
		return nil, engine.ErrAuth("HTTP 401: invalid key")
	}
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := `{"apiKeys":{"opencode":"sk-bad"},"defaults":{"provider":"opencode","model":"big-pickle"}}`
	if err := os.WriteFile(filepath.Join(configDir, "config.json"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := Doctor(&buf); err == nil || !strings.Contains(buf.String(), "provider API") {
		t.Fatalf("Doctor() = %v; want the refused key reported\n%s", err, buf.String())
	}
}

// The safety section says whether bash runs confined, and how to turn that on
// where the machine can enforce it; a sandbox the global config enables shows
// as on, in every project.
func TestDoctor_Sandbox(t *testing.T) {
	configDir := isolateDoctor(t)
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		t.Fatal(err)
	}
	write := func(extra string) string {
		t.Helper()
		cfg := `{"apiKeys":{"opencode":"sk-test"},"defaults":{"provider":"opencode","model":"big-pickle"}` + extra + `}`
		if err := os.WriteFile(filepath.Join(configDir, "config.json"), []byte(cfg), 0o600); err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		_ = Doctor(&buf)
		return ansi.Strip(buf.String())
	}
	avail := engine.SandboxAvailable()

	// No sandbox in any config: the default one, on where the OS has it.
	def := write("")
	switch {
	case avail == nil && !strings.Contains(def, "bash sandbox     on (the default) — the OS confines every command (TCP closed)"):
		t.Errorf("default sandbox on a machine that supports it:\n%s", def)
	case avail != nil && !strings.Contains(def, "bash runs unconfined"):
		t.Errorf("default sandbox on a machine without it:\n%s", def)
	}

	off := write(`,"sandbox":{"enabled":false}`)
	switch {
	case avail == nil && !strings.Contains(off, "bash sandbox     off in the config — this machine supports it"):
		t.Errorf("sandbox off on a machine that supports it:\n%s", off)
	case avail != nil && !strings.Contains(off, "not available here"):
		t.Errorf("sandbox off on a machine without it:\n%s", off)
	}

	on := write(`,"sandbox":{"enabled":true}`)
	switch {
	case avail == nil && !strings.Contains(on, "bash sandbox     on — the OS confines every command (TCP closed)"):
		t.Errorf("global sandbox on:\n%s", on)
	case avail != nil && !strings.Contains(on, "cannot enforce it"):
		t.Errorf("global sandbox on, machine without it:\n%s", on)
	}
}

func TestDoctorChecksOuijaStatus(t *testing.T) {
	isolateHome(t)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	for _, c := range []struct{ pane, want string }{
		{"", "run `ouija doctor` in a terminal of the workspace"},
		{strings.Repeat("ab", 16), "hears what its agent's hooks say"},
		{"nope", "not a name the workspace gives"},
	} {
		t.Setenv("OUIJA_PANE", c.pane)
		var out strings.Builder
		_ = Doctor(&out)
		if !strings.Contains(out.String(), c.want) {
			t.Errorf("OUIJA_PANE=%q: no %q in\n%s", c.pane, c.want, out.String())
		}
	}
}
