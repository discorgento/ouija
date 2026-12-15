// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package iconfont

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const hackFace = "Hack Nerd Font Mono"

// What Windows Terminal writes: comments and trailing commas included.
const storeSettings = `{
    // This file was created by Windows Terminal.
    "$help": "https://aka.ms/terminal-documentation",
    "defaultProfile": "{61c54bbd-c2c6-5271-96e7-009a87ff44bf}",
    "profiles":
    {
        "defaults": { /* mine */ "opacity": 90, },
        "list": [ { "guid": "{61c54bbd-c2c6-5271-96e7-009a87ff44bf}", "name": "Windows PowerShell" }, ],
    },
    "schemes": [],
}
`

func TestSettingsFontIsPutInAndEverythingElseStays(t *testing.T) {
	for name, in := range map[string]string{
		"a real file":         storeSettings,
		"defaults is empty":   `{ "profiles": { "defaults": {}, "list": [] } }`,
		"no defaults":         `{ "profiles": { "list": [] } }`,
		"no profiles":         `{ "theme": "dark" }`,
		"nothing but braces":  `{}`,
		"a name with a brace": `{ "a": "}{", "profiles": { "defaults": { "x": "\"}" } } }`,
	} {
		t.Run(name, func(t *testing.T) {
			out, err := AddFontToSettings([]byte(in), hackFace)
			if err != nil {
				t.Fatal(err)
			}
			if err := checkFont(out, hackFace); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			// Taking it out leaves no font and a file that is still readable.
			back, changed := DropFontFromSettings(out)
			if !changed || strings.Contains(string(back), settingsMark) || strings.Contains(string(back), "Hack") {
				t.Errorf("the font stayed: %s", back)
			}
			if err := json.Unmarshal(plainJSON(back), &map[string]any{}); err != nil {
				t.Errorf("the file is not readable after the font is out: %v\n%s", err, back)
			}
		})
	}
}

func TestSettingsFontKeepsTheCommentsOfTheUser(t *testing.T) {
	out, err := AddFontToSettings([]byte(storeSettings), hackFace)
	if err != nil {
		t.Fatal(err)
	}
	for _, keep := range []string{"// This file was created by Windows Terminal.", "/* mine */", `"opacity": 90,`, `"schemes": [],`} {
		if !strings.Contains(string(out), keep) {
			t.Errorf("lost %q:\n%s", keep, out)
		}
	}
}

func TestSettingsFontIsPutInOnce(t *testing.T) {
	once, err := AddFontToSettings([]byte(storeSettings), hackFace)
	if err != nil {
		t.Fatal(err)
	}
	twice, err := AddFontToSettings(once, hackFace)
	if err != nil || !bytes.Equal(once, twice) {
		t.Errorf("a second time changed the file (%v):\n%s", err, twice)
	}
}

// A font of the user's own wins over the one of ouija, and ouija does not know that
// it has the icons: it is an error, not a font quietly not used.
func TestSettingsFontOfTheUserIsNotOverwritten(t *testing.T) {
	in := `{ "profiles": { "defaults": { "font": { "face": "Consolas" } } } }`
	if _, err := AddFontToSettings([]byte(in), hackFace); !errors.Is(err, errHasFont) {
		t.Errorf("err = %v, want the font of the user to be kept", err)
	}
	if _, err := AddFontToSettings([]byte(`{ "profiles": [ ] }`), hackFace); err == nil {
		t.Error("an old settings.json, with profiles as a list, was taken")
	}
	if _, err := AddFontToSettings([]byte(`{ "profiles": { "defaults": `), hackFace); err == nil {
		t.Error("a file that ends in the middle was taken")
	}
}

func TestSetSettingsFontWritesReadsBackAndRemoves(t *testing.T) {
	base := t.TempDir()
	store := SettingsFiles(base)[0]
	if err := os.MkdirAll(filepath.Dir(store), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(store, []byte(storeSettings), 0o644); err != nil {
		t.Fatal(err)
	}
	n, err := SetSettingsFont(base, hackFace)
	if err != nil || n != 1 {
		t.Fatalf("set %d, %v", n, err)
	}
	got, _ := os.ReadFile(store)
	if err := checkFont(got, hackFace); err != nil {
		t.Fatalf("%v\n%s", err, got)
	}
	if bak, _ := os.ReadFile(store + ".ouija-bak"); string(bak) != storeSettings {
		t.Errorf("no copy of the file as it was: %q", bak)
	}
	if _, err := os.Stat(SettingsFiles(base)[2]); err == nil {
		t.Error("made a settings.json of the build without a package where one of the Store exists")
	}
	if n, err := RemoveSettingsFont(base); err != nil || n != 1 {
		t.Fatalf("removed %d, %v", n, err)
	}
	got, _ = os.ReadFile(store)
	if strings.Contains(string(got), "Hack") || strings.Contains(string(got), settingsMark) {
		t.Errorf("the font stayed:\n%s", got)
	}
	if _, err := os.Stat(store + ".ouija-bak"); err == nil {
		t.Error("the copy stayed")
	}
}

// With no settings.json at all (Windows Terminal never ran) one is made, and
// removed with the font.
func TestSetSettingsFontMakesTheFileWhenThereIsNone(t *testing.T) {
	base := t.TempDir()
	if n, err := SetSettingsFont(base, hackFace); err != nil || n != 1 {
		t.Fatalf("set %d, %v", n, err)
	}
	got, err := os.ReadFile(SettingsFiles(base)[2])
	if err != nil || checkFont(got, hackFace) != nil {
		t.Fatalf("%v: %s", err, got)
	}
}

// A file that the change would leave unreadable is put back as it was.
func TestSetSettingsFontPutsTheFileBackWhenItDoesNotTake(t *testing.T) {
	base := t.TempDir()
	file := SettingsFiles(base)[2]
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	const broken = `{ "profiles": { "defaults": { "x": ` // ends in the middle
	if err := os.WriteFile(file, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := SetSettingsFont(base, hackFace); err == nil {
		t.Fatal("a file that cannot be read took the font")
	}
	if got, _ := os.ReadFile(file); string(got) != broken {
		t.Errorf("the file was changed: %q", got)
	}
}
