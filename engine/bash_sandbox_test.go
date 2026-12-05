// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package engine

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Where the OS cannot confine the command, bash refuses instead of running
// unconfined. Every system plays one that cannot: the real check passes on
// Linux and macOS.
func TestBashSandboxFailsClosed(t *testing.T) {
	saved := checkSandbox
	checkSandbox = func() error { return errSandboxUnsupported }
	t.Cleanup(func() { checkSandbox = saved })
	tools := NewTools(t.TempDir())
	tools.sandbox = &SandboxConfig{Enabled: true}
	res := tools.Run(context.Background(), ToolCall{Name: "bash", Input: map[string]any{"command": "echo hi"}})
	if res.Error == nil || res.Error.Code != ErrCodeNotAllowed {
		t.Fatalf("got %+v; want a NOT_ALLOWED refusal", res)
	}
}

func fmtData(r ToolResult) string {
	if r.Error != nil {
		return r.Error.Message
	}
	return r.String()
}

// A grant may not cover a credential directory: not the home directory, not
// ~/.config, not the filesystem root.
func TestCheckSandboxGrant(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // os.UserHomeDir on Windows
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("AppData", filepath.Join(home, ".config"))
	for path, ok := range map[string]bool{
		home:                                  false,
		filepath.Join(home, ".config"):        false,
		"/":                                   false,
		filepath.Join(home, ".ssh", "id_rsa"): false,
		filepath.Join(home, ".cache", "go-build"): true,
		filepath.Join(home, "projects", "app"):    true,
	} {
		if err := checkSandboxGrant(path); (err == nil) != ok {
			t.Errorf("checkSandboxGrant(%s) = %v, want ok=%v", path, err, ok)
		}
	}
}

// With no sandbox in any config, the engine turns the default one on.
func TestEngineDefaultsToTheSandbox(t *testing.T) {
	e := New(EngineConfig{Config: DefaultConfig()})
	if sb := e.tools.sandbox; sb == nil || !sb.Enabled || !sb.Optional {
		t.Fatalf("default sandbox = %+v, want enabled and optional", sb)
	}
	off := DefaultConfig()
	off.Tools = &ToolsConfig{Bash: &BashConfig{Sandbox: &SandboxConfig{Enabled: false}}}
	if sb := New(EngineConfig{Config: off}).tools.sandbox; sb == nil || sb.Enabled {
		t.Fatalf("an explicit enabled:false was not kept: %+v", sb)
	}
}

// The default sandbox on an OS that cannot enforce it runs bash unconfined;
// a sandbox a config asked for is refused there instead.
func TestOptionalSandboxFallsBack(t *testing.T) {
	saved := checkSandbox
	checkSandbox = func() error { return errSandboxUnsupported }
	t.Cleanup(func() { checkSandbox = saved })

	tools := NewTools(t.TempDir())
	tools.sandbox = DefaultSandbox()
	run := func() ToolResult {
		return tools.Run(context.Background(), ToolCall{Name: "bash", Input: map[string]any{"command": "echo hi"}})
	}
	if res := run(); res.Error != nil || !strings.Contains(res.String(), "hi") {
		t.Fatalf("default sandbox without OS support: %+v, want the command to run", res)
	}
	tools.sandbox = &SandboxConfig{Enabled: true}
	if res := run(); res.Error == nil || res.Error.Code != ErrCodeNotAllowed {
		t.Fatalf("asked-for sandbox without OS support: %+v, want a refusal", res)
	}
}

// With no permission config bash is refused (write tier); asking to run it
// outside the sandbox must not get further than that (#27).
func TestUnsandboxedWithoutPermissionConfigIsRefused(t *testing.T) {
	eng := newTestEngine(&mockProvider{}, t.TempDir())
	eng.tools.sandbox = DefaultSandbox()
	asked := false
	am := NewApprovalManager()
	am.SetCallback(func(context.Context, string, map[string]any) (ApprovalResult, error) {
		asked = true
		return ApprovalResult{Allowed: true}, nil
	})
	eng.SetApprovalManager(am)
	res := eng.runner.Run(context.Background(), "t", ToolCall{Name: "bash", Input: map[string]any{"command": "echo RAN", "unsandboxed": true}}, nil, nil)
	if strings.Contains(res.String(), "RAN") || asked {
		t.Fatalf("ran (asked=%v): %s", asked, res.String())
	}
}

// The default sandbox falling back to unconfined bash says so, once per
// process; a sandbox the machine enforces, or one turned off, says nothing.
func TestSandboxFallbackIsAnnounced(t *testing.T) {
	saved := checkSandbox
	checkSandbox = func() error { return fmt.Errorf("%w: Landlock ABI 6 is too old, need 9", errSandboxUnsupported) }
	var shown []string
	SetSandboxFallbackNotice(func(msg string) { shown = append(shown, msg) })
	t.Cleanup(func() {
		checkSandbox = saved
		SetSandboxFallbackNotice(func(msg string) { fmt.Fprintln(os.Stderr, "ouija: ⚠ "+msg) })
		sandboxFallbackNotice.once = false
	})
	sandboxFallbackNotice.once = false

	if w := SandboxFallbackWarning(DefaultSandbox()); !strings.Contains(w, "ABI 6") || !strings.Contains(w, "unconfined") {
		t.Errorf("warning = %q", w)
	}
	for _, sb := range []*SandboxConfig{nil, {Enabled: false}, {Enabled: true}} {
		if w := SandboxFallbackWarning(sb); w != "" {
			t.Errorf("%+v: warned %q", sb, w)
		}
	}
	tools := NewTools(t.TempDir())
	tools.sandbox = DefaultSandbox()
	for range 2 {
		tools.Run(context.Background(), ToolCall{Name: "bash", Input: map[string]any{"command": "true"}})
	}
	if len(shown) != 1 || !strings.Contains(shown[0], "unconfined") {
		t.Errorf("shown = %q, want the warning once", shown)
	}
}

// With no port open, npm and pip are told not to retry: npm otherwise spent
// over a minute on a registry it could never reach. A port open, or a value
// the user set, leaves them alone.
func TestClosedSandboxTurnsOffPackageManagerRetries(t *testing.T) {
	t.Setenv("npm_config_fetch_retries", "")
	t.Setenv("PIP_RETRIES", "")
	closed, err := buildSandboxPolicy(t.TempDir(), &SandboxConfig{Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"npm_config_fetch_retries=0", "PIP_RETRIES=0"} {
		if !slices.Contains(closed.Env, want) {
			t.Errorf("closed network: %s missing from %v", want, closed.Env)
		}
	}
	open, err := buildSandboxPolicy(t.TempDir(), &SandboxConfig{Enabled: true, Network: &SandboxNetwork{Connect: []uint16{443}}})
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(open.Env, "npm_config_fetch_retries=0") {
		t.Error("a port open: retries turned off anyway")
	}
	t.Setenv("PIP_RETRIES", "3")
	mine, _ := buildSandboxPolicy(t.TempDir(), &SandboxConfig{Enabled: true})
	if slices.Contains(mine.Env, "PIP_RETRIES=0") {
		t.Error("the user's PIP_RETRIES was overridden")
	}
}
