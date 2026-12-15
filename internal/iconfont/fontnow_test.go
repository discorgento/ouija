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
		"JetBrainsMonoNF-Regular":      true, // what Terminal calls "JetBrainsMono Nerd Font"
		"JetBrainsMonoNLNF-Bold":       true,
		"ConfNF1-Regular":              false,
		"Conf-Regular":                 false,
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

// macFont makes the Mac answer reply about a font, and returns the scripts it was sent.
func macFont(t *testing.T, reply string) *[]string {
	t.Helper()
	old := fontScript
	t.Cleanup(func() { fontScript = old })
	var seen []string
	fontScript = func(_ context.Context, script string) (string, error) {
		seen = append(seen, script)
		if reply == "ERR" {
			return "", errors.New("osascript failed")
		}
		return reply, nil
	}
	return &seen
}

// The profile of Terminal can name a Nerd Font that the Mac does not have working, or
// that lacks an icon: nothing is drawn there, so the name is not enough.
func TestFontOKOfTerminalAppAsksTheMacForTheIcons(t *testing.T) {
	scriptsFor(t, map[string]string{"": "HackNFM-Regular"})
	for reply, want := range map[string]bool{"yes": true, "no such font": false, "lacks f0f3": false, "": false, "ERR": false} {
		seen := macFont(t, reply)
		if got := FontOK(context.Background(), "darwin", t.TempDir(), "f0f3 e0b0", termProgram("Apple_Terminal")); got != want {
			t.Errorf("the Mac says %q: FontOK = %v, want %v", reply, got, want)
		}
		if len(*seen) != 1 || !strings.Contains((*seen)[0], `"HackNFM-Regular"`) || !strings.Contains((*seen)[0], "f0f3 e0b0") {
			t.Errorf("asked the Mac %q, want the font and the icons in it", *seen)
		}
	}
}

func TestFontOKOfTerminalAppFollowsTheFontOfTheWindow(t *testing.T) {
	oldTTY := ttyName
	t.Cleanup(func() { ttyName = oldTTY })
	ttyName = func() string { return "/dev/ttys003" }
	macFont(t, "yes")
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
		if got := FontOK(context.Background(), "darwin", t.TempDir(), "f0f3 e0b0", termProgram("Apple_Terminal")); got != c.want {
			t.Errorf("%s: FontOK = %v, want %v", c.name, got, c.want)
		}
	}
}

// The variable the installer sets reaches every terminal of a Mac or of Windows: in one
// that cannot be looked at, it is no reason to draw icons.
func TestFontOKLooksOnlyWhereOuijaSetTheFont(t *testing.T) {
	calls := scriptsFor(t, map[string]string{"": "HackNerdFontMono-Regular"})
	for _, c := range []struct {
		goos, program string
		want          bool
	}{
		{"darwin", "iTerm.app", false},
		{"darwin", "vscode", false},
		{"darwin", "", false},
		{"windows", "Apple_Terminal", false},
		{"linux", "Apple_Terminal", true}, // there it is the user who sets it
		{"freebsd", "", true},
	} {
		if got := FontOK(context.Background(), c.goos, t.TempDir(), "f0f3 e0b0", termProgram(c.program)); got != c.want {
			t.Errorf("%s %q: FontOK = %v, want %v", c.goos, c.program, got, c.want)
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
	if FontOK(context.Background(), "windows", t.TempDir(), "f0f3 e0b0", env) {
		t.Error("Windows Terminal with Consolas drew icons")
	}
	writeSettings(t, base, `{ "profiles": { "defaults": { "font": { "face": "Hack Nerd Font Mono" } } } }`)
	if !FontOK(context.Background(), "windows", t.TempDir(), "f0f3 e0b0", env) {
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

// A console that Windows hands over to Windows Terminal (PowerShell from the Start menu)
// is not told its profile: one with a font of its own that has no icons may be it.
func TestFontOKWithoutTheProfileIsNoWhereOneHasNoIcons(t *testing.T) {
	base := t.TempDir()
	t.Setenv("LOCALAPPDATA", base)
	env := func(k string) string { return map[string]string{"WT_SESSION": "window"}[k] }
	const hack = `"defaults": { "font": { "face": "Hack Nerd Font Mono" } }`
	for settings, want := range map[string]bool{
		`{ "profiles": { ` + hack + ` } }`: true,
		`{ "profiles": { ` + hack + `, "list": [ { "guid": "` + wtGuid + `", "font": { "face": "JetBrainsMono Nerd Font" } } ] } }`: true,
		`{ "profiles": { ` + hack + `, "list": [ { "guid": "` + wtGuid + `", "font": { "face": "Consolas" } } ] } }`:                false,
		`{ "profiles": { "defaults": {} } }`: false,
	} {
		writeSettings(t, base, settings)
		if got := FontOK(t.Context(), "windows", t.TempDir(), "f0f3", env); got != want {
			t.Errorf("%s: FontOK = %v, want %v", settings, got, want)
		}
	}
}
