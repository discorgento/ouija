// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package ouijaconfig manages the user's global configuration stored at
// ~/.config/ouija/config.json (XDG Base Directory). This holds API keys for
// all providers and the default provider/model selection.
package ouijaconfig

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"runtime"

	"github.com/discorgento/ouija/engine"
	"github.com/discorgento/ouija/internal/atomicfile"
)

const (
	dirPerm  os.FileMode = 0700
	filePerm os.FileMode = 0600
)

// ─── Global config (~/.config/ouija/config.json) ──────────────────────────

// Config is the on-disk structure of ~/.config/ouija/config.json.
// API keys for every provider are stored here; defaults pick the active one.
// Backward compat: if old-style provider/model exist at top level (no defaults
// block), they are treated as the defaults.
type Config struct {
	APIKeys  map[string]string `json:"apiKeys,omitempty"`
	Defaults *Defaults         `json:"defaults,omitempty"`

	// TrustedProjects maps a project config's absolute path to the SHA-256 of
	// the contents the user trusted (`ouija trust`); see internal/app/trust.go.
	TrustedProjects map[string]string `json:"trustedProjects,omitempty"`

	// Agents are commands the workspace lists as agents besides the ones it
	// knows (internal/workspace). Only the user's config says it, never a
	// project's: the names are typed into a terminal when the workspace comes back.
	Agents []string `json:"agents,omitempty"`

	// Theme is the UI's color theme (internal/theme; "" is ouija's own).
	Theme string `json:"theme,omitempty"`

	// Update is what ouija does about a new release on its own: "auto" (the
	// default), "notify" or "off" (internal/update). Only the user's config
	// says it, never a project's.
	Update string `json:"update,omitempty"`

	// Sandbox, when enabled, confines bash in every project, trusted or not:
	// a repository's own config cannot turn it off, only add the paths and
	// ports it needs once trusted (see internal/app).
	Sandbox *engine.SandboxConfig `json:"sandbox,omitempty"`

	// Legacy fields — kept for backward compat with old configs.
	Provider string `json:"provider,omitempty"`
	Model    string `json:"model,omitempty"`
}

// agentName is what the name of an agent the user adds may look like: it is
// typed into a terminal when the workspace comes back.
var agentName = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z._-]{0,31}$`)

// ValidAgentName reports whether name may be listed in Config.Agents.
func ValidAgentName(name string) bool { return agentName.MatchString(name) }

// Defaults selects a provider and model as the active choice.
type Defaults struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
}

// DefaultProvider returns the effective default provider.
func (c *Config) DefaultProvider() string {
	if c.Defaults != nil && c.Defaults.Provider != "" {
		return c.Defaults.Provider
	}
	return c.Provider
}

// DefaultModel returns the effective default model.
func (c *Config) DefaultModel() string {
	if c.Defaults != nil && c.Defaults.Model != "" {
		return c.Defaults.Model
	}
	return c.Model
}

// HasKey reports whether a provider has an API key stored.
func (c *Config) HasKey(provider string) bool {
	if c == nil || c.APIKeys == nil {
		return false
	}
	return c.APIKeys[provider] != ""
}

// Path returns the XDG config path ~/.config/ouija/config.json (or
// $XDG_CONFIG_HOME/ouija/config.json), or "" when there is no absolute config
// directory (HOME unset, a relative XDG_CONFIG_HOME). It used to fall back to
// the relative .config/ouija/config.json: inside a cloned repository that is
// the repository's own file, so it could ship a "global" config that trusts
// its project config and turns the sandbox off.
func Path() string {
	dir, err := os.UserConfigDir()
	if err != nil || !filepath.IsAbs(dir) {
		return ""
	}
	return filepath.Join(dir, "ouija", "config.json")
}

// errNoConfigDir is Save's error when Path has no answer.
var errNoConfigDir = errors.New("no config directory: set HOME (or an absolute XDG_CONFIG_HOME)")

// Load reads the config file. Returns nil, nil when the file does not exist
// (first run) — callers should prompt the user to run `ouija setup`.
func Load() (*Config, error) {
	p := Path()
	if p == "" {
		return nil, nil // no config directory: run without a global config, trusting nothing
	}
	fi, err := os.Stat(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil // first run
		}
		return nil, fmt.Errorf("stat %s: %w", p, err)
	}
	// Windows reports every file as 0666 and Chmod cannot narrow it: the
	// check would warn on every run.
	if runtime.GOOS != "windows" && fi.Mode()&0o077 != 0 {
		slog.Warn("loose config permissions, fixing", "path", p, "mode", fi.Mode()&0o777)
		if err := os.Chmod(p, filePerm); err != nil {
			slog.Warn("chmod failed", "path", p, "err", err)
		}
	}

	b, err := os.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", p, err)
	}
	cfg := &Config{}
	if err := json.Unmarshal(b, cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", p, err)
	}
	return cfg, nil
}

// Save writes the config to the XDG path with permission 0600.
func Save(cfg *Config) error {
	p := Path()
	if p == "" {
		return errNoConfigDir
	}
	if err := os.MkdirAll(filepath.Dir(p), dirPerm); err != nil {
		return fmt.Errorf("mkdir: %w", err)
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	if err := atomicfile.Write(p, b, filePerm, false); err != nil {
		return fmt.Errorf("write %s: %w", p, err)
	}
	return nil
}
