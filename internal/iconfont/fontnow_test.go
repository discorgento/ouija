// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package iconfont

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsNerdName(t *testing.T) {
	for name, want := range map[string]bool{
		"HackNerdFontMono-Regular":     true,
		"Hack Nerd Font Mono":          true,
		"JetBrainsMonoNFM-Regular":     true,
		"FiraCode Nerd Font":           true,
		"MesloLGS NF":                  true,
		"MesloLGS-NF-Regular":          true,
		"CaskaydiaCoveNFP-Bold":        true,
		"Menlo-Regular":                false,
		"Consolas":                     false,
		"Cascadia Mono":                false,
		"SFMono-Regular":               false,
		"Inconsolata":                  false,
		"Infinity Sans":                false,
		"":                             false,
		"   ":                          false,
		"Hack":                         false,
		"SourceCodePro-Regular":        false,
		"Nerd":                         false,
		"DejaVuSansMono":               false,
		"Terminus (TTF) for Windows":   false,
		"Noto Sans Mono CJK JP":        false,
		"Roboto Mono for Powerline NF": true,
	} {
		if got := IsNerdName(name); got != want {
			t.Errorf("IsNerdName(%q) = %v, want %v", name, got, want)
		}
	}
}

func scriptsFor(t *testing.T, replies map[string]string) (calls *[]string) {
	t.Helper()
	old := osascript
	t.Cleanup(func() { osascript = old })
	var seen []string
	osascript = func(_ context.Context, script string) (string, error) {
		seen = append(seen, script)
		for key, reply := range replies {
			if strings.Contains(script, key) {
				if reply == "ERR" {
					return "", errors.New("not allowed to control Terminal")
				}
				return reply, nil
			}
		}
		return "", errors.New("no reply")
	}
	return &seen
}

func termProgram(v string) func(string) string {
	return func(k string) string {
		if k == "TERM_PROGRAM" {
			return v
		}
		return ""
	}
}

func TestFontOKOfTerminalAppFollowsTheFontOfTheWindow(t *testing.T) {
	oldTTY := ttyName
	t.Cleanup(func() { ttyName = oldTTY })
	ttyName = func() string { return "/dev/ttys003" }
	for _, c := range []struct {
		name    string
		replies map[string]string
		want    bool
	}{
		{"window with a Nerd Font", map[string]string{"ttys003": "HackNerdFontMono-Regular"}, true},
		{"window changed to Menlo", map[string]string{"ttys003": "Menlo-Regular", "default settings": "HackNerdFontMono-Regular"}, false},
		{"window not found, default is Nerd", map[string]string{"ttys003": "", "default settings": "HackNerdFontMono-Regular"}, true},
		{"window not found, default is Menlo", map[string]string{"ttys003": "", "default settings": "Menlo-Regular"}, false},
		{"Terminal cannot be asked", map[string]string{"ttys003": "ERR", "default settings": "ERR"}, false},
	} {
		scriptsFor(t, c.replies)
		if got := FontOK(context.Background(), "darwin", t.TempDir(), termProgram("Apple_Terminal")); got != c.want {
			t.Errorf("%s: FontOK = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestFontOKLooksOnlyWhereOuijaSetTheFont(t *testing.T) {
	calls := scriptsFor(t, map[string]string{"": "Menlo-Regular"})
	for _, c := range []struct{ goos, program string }{
		{"darwin", "iTerm.app"},
		{"darwin", "ghostty"},
		{"darwin", ""},
		{"linux", "Apple_Terminal"},
		{"windows", "Apple_Terminal"},
		{"freebsd", ""},
	} {
		if !FontOK(context.Background(), c.goos, t.TempDir(), termProgram(c.program)) {
			t.Errorf("%s %q: the terminal is the user's own, nothing to say against its font", c.goos, c.program)
		}
	}
	if len(*calls) != 0 {
		t.Errorf("asked Terminal %d times about terminals it does not own", len(*calls))
	}
}

const wtGuid = "{61c54bbd-c2c6-5271-96e7-009a87ff44bf}"

func writeSettings(t *testing.T, base, text string) {
	t.Helper()
	f := SettingsFiles(base)[0]
	if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFontOKOfWindowsTerminalReadsTheProfile(t *testing.T) {
	for _, c := range []struct {
		name, settings string
		want           bool
	}{
		{"defaults with the Nerd Font", `{ "profiles": { "defaults": { "font": { "face": "Hack Nerd Font Mono" } /* ouija */ }, "list": [] } }`, true},
		{"defaults changed to Consolas", `{ "profiles": { "defaults": { "font": { "face": "Consolas" } }, "list": [] } }`, false},
		{"old fontFace key with Consolas", `{ "profiles": { "defaults": { "fontFace": "Consolas" } } }`, false},
		{"profile has its own font", `{ "profiles": { "defaults": { "font": { "face": "Hack Nerd Font Mono" } },
			"list": [ { "guid": "` + wtGuid + `", "font": { "face": "Cascadia Mono" } } ] } }`, false},
		{"another profile has its own font", `{ "profiles": { "defaults": { "font": { "face": "Hack Nerd Font Mono" } },
			"list": [ { "guid": "{other}", "font": { "face": "Cascadia Mono" } } ] } }`, true},
		{"profile with a Nerd Font, defaults none", `{ "profiles": { "list": [ { "guid": "` + wtGuid + `", "font": { "face": "FiraCode Nerd Font" } } ] } }`, true},
		{"profiles as a list, Nerd", `{ "profiles": [ { "guid": "` + wtGuid + `", "fontFace": "MesloLGS NF" } ] }`, true},
		{"comments and trailing commas", "{ // mine\n \"profiles\": { \"defaults\": { \"font\": { \"face\": \"Consolas\", }, }, }, }", false},
		{"no font anywhere, no fragment", `{ "profiles": { "defaults": {}, "list": [] } }`, false},
		{"not json", `{ "profiles": `, false},
	} {
		base := t.TempDir()
		writeSettings(t, base, c.settings)
		if got := windowsTerminalFontOK(base, wtGuid); got != c.want {
			t.Errorf("%s: FontOK = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestFontOKOfWindowsTerminalFallsBackToTheFragment(t *testing.T) {
	base := t.TempDir()
	t.Setenv("LOCALAPPDATA", base)
	if err := writeFragment(base, "Hack Nerd Font Mono"); err != nil {
		t.Fatal(err)
	}
	if !windowsTerminalFontOK(base, wtGuid) {
		t.Error("no settings.json: the fragment gives the Nerd Font to this profile")
	}
	writeSettings(t, base, `{ "profiles": { "defaults": {}, "list": [] } }`)
	if !windowsTerminalFontOK(base, wtGuid) {
		t.Error("settings.json gives no font: the fragment does")
	}
	writeSettings(t, base, `{ "profiles": { "defaults": { "font": { "face": "Consolas" } } } }`)
	if windowsTerminalFontOK(base, wtGuid) {
		t.Error("settings.json of the user wins over the fragment: Consolas draws boxes")
	}
	if windowsTerminalFontOK(base, "") {
		t.Error("a window of which profile is unknown is not taken for one with the Nerd Font")
	}
}

func TestFontOKOfWindowsTerminalWantsEverySettingsFile(t *testing.T) {
	base := t.TempDir()
	nerd := `{ "profiles": { "defaults": { "font": { "face": "Hack Nerd Font Mono" } } } }`
	for i, text := range []string{nerd, `{ "profiles": { "defaults": { "font": { "face": "Consolas" } } } }`} {
		f := SettingsFiles(base)[i]
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if windowsTerminalFontOK(base, wtGuid) {
		t.Error("the Preview build has Consolas, and ouija cannot tell which build this window is: plain symbols")
	}
}

func TestFontOKReachesWindowsTerminalThroughTheEnvironment(t *testing.T) {
	base := t.TempDir()
	t.Setenv("LOCALAPPDATA", base)
	writeSettings(t, base, `{ "profiles": { "defaults": { "font": { "face": "Consolas" } } } }`)
	env := func(k string) string {
		return map[string]string{"WT_SESSION": "x", "WT_PROFILE_ID": wtGuid}[k]
	}
	if FontOK(context.Background(), "windows", t.TempDir(), env) {
		t.Error("Windows Terminal with Consolas drew icons")
	}
	writeSettings(t, base, `{ "profiles": { "defaults": { "font": { "face": "Hack Nerd Font Mono" } } } }`)
	if !FontOK(context.Background(), "windows", t.TempDir(), env) {
		t.Error("Windows Terminal with the Hack Nerd Font Mono did not draw icons")
	}
}

func TestRoundOKWhereWindowsTerminalDrawsTheEndsWithItsFont(t *testing.T) {
	env := func(k string) string {
		return map[string]string{"WT_SESSION": "x", "WT_PROFILE_ID": wtGuid}[k]
	}
	for _, c := range []struct {
		name, settings string
		want           bool
	}{
		{"no font set: Cascadia Mono", `{ "profiles": { "defaults": {} } }`, true},
		{"Cascadia Code", `{ "profiles": { "defaults": { "font": { "face": "Cascadia Code" } } } }`, true},
		{"Nerd Font", `{ "profiles": { "defaults": { "font": { "face": "Hack Nerd Font Mono" } } } }`, true},
		{"Consolas has no round ends", `{ "profiles": { "defaults": { "font": { "face": "Consolas" } } } }`, false},
		{"profile with Courier New", `{ "profiles": { "list": [ { "guid": "` + wtGuid + `", "font": { "face": "Courier New" } } ] } }`, false},
	} {
		base := t.TempDir()
		t.Setenv("LOCALAPPDATA", base)
		writeSettings(t, base, c.settings)
		if got := RoundOK("windows", t.TempDir(), env); got != c.want {
			t.Errorf("%s: RoundOK = %v, want %v", c.name, got, c.want)
		}
	}
	if !RoundOK("linux", t.TempDir(), env) || !RoundOK("darwin", t.TempDir(), env) {
		t.Error("only Windows Terminal is looked at")
	}
	if !RoundOK("windows", t.TempDir(), func(string) string { return "" }) {
		t.Error("another terminal on Windows is the user's own")
	}
}
