// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package iconfont

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// The installer sets a Nerd Font in the profile of Terminal.app or Windows Terminal
// and turns OUIJA_ICONS=nerd on for good. The user can change that font later, and
// the icons are then boxes on the screen: ouija looks at the font of the profile when
// it starts, and keeps the plain symbols where it is not a Nerd Font, or where it
// cannot tell. The variable reaches every terminal of the user, so in one that cannot
// be looked at it says nothing.

// IsNerdName reports whether the name of a font, its family or PostScript name, is
// that of a Nerd Font: "Hack Nerd Font Mono", "HackNerdFontMono-Regular",
// "JetBrainsMonoNFM-Regular", "JetBrainsMonoNF-Regular", "MesloLGS NF". A name it does not know is not one.
func IsNerdName(name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "" {
		return false
	}
	flat := strings.NewReplacer(" ", "", "-", "", "_", "").Replace(n)
	if strings.Contains(flat, "nerdfont") {
		return true
	}
	for _, s := range []string{"nfm", "nfp"} {
		if strings.HasSuffix(flat, s) || strings.Contains(flat, s+"regular") || strings.Contains(flat, s+"bold") ||
			strings.Contains(flat, s+"italic") {
			return true
		}
	}
	// "JetBrainsMonoNF-Regular": the PostScript name of a Nerd Font that is not a Mono or
	// a Propo, which is what Terminal.app tells. NF ends the family, in capitals.
	if family, _, _ := strings.Cut(strings.TrimSpace(name), "-"); strings.HasSuffix(family, "NF") {
		return true
	}
	// "MesloLGS NF", "Meslo LG S NF Regular": NF as a word of its own.
	for _, w := range strings.FieldsFunc(n, func(r rune) bool { return r == ' ' || r == '-' || r == '_' }) {
		if w == "nf" {
			return true
		}
	}
	return false
}

// FontOK reports whether the terminal's font can draw the icons where ouija can look
// at it: Terminal.app and iTerm2 on a Mac, and Windows Terminal. It is false when the
// font is not a Nerd Font, when it cannot be read and in any other terminal there, since
// a guess that is wrong is a box, or nothing, where an icon should be. On other systems
// it is true: there ouija does not set OUIJA_ICONS=nerd, the user does. chars are the
// icons, in hex with spaces between, which a Mac is asked for one by one.
func FontOK(ctx context.Context, goos, home, chars string, getenv func(string) string) bool {
	switch goos {
	case "darwin":
		switch getenv("TERM_PROGRAM") {
		case "Apple_Terminal":
			return appleTerminalFontOK(ctx, chars)
		case "iTerm.app":
			return itermFontOK(ctx, getenv("ITERM_PROFILE"), chars)
		}
		return false
	case "windows":
		if getenv("WT_SESSION") == "" {
			return false
		}
		return windowsTerminalFontOK(localAppData(home), getenv("WT_PROFILE_ID"))
	}
	return true
}

// ttyName is the terminal device of this process; tests replace it.
var ttyName = func() string {
	cmd := exec.Command("tty")
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// windowFontScript asks Terminal for the font of the settings of the tab that runs on
// tty, which is the window of this ouija and not the one in front.
func windowFontScript(tty string) string {
	return `tell application "Terminal"
repeat with w in windows
repeat with t in tabs of w
if tty of t is "` + strings.ReplaceAll(tty, `"`, "") + `" then return font name of current settings of t
end repeat
end repeat
end tell
return ""`
}

// appleTerminalFontOK is whether the font of this window of Terminal is a Nerd Font that
// the Mac has, with every one of chars in it.
func appleTerminalFontOK(ctx context.Context, chars string) bool {
	name := ""
	if tty := ttyName(); strings.HasPrefix(tty, "/dev/") {
		if got, err := osascript(ctx, windowFontScript(tty)); err == nil {
			name = got
		}
	}
	if name == "" {
		got, err := osascript(ctx, FontReadScript)
		if err != nil {
			return false
		}
		name = got
	}
	if !IsNerdName(name) {
		return false
	}
	// The profile keeps the name of a font that is gone, off in Font Book or damaged, and
	// Terminal then draws nothing, or boxes, where the icons are: the system is asked.
	got, err := fontScript(ctx, fontCheckScript(name, chars))
	return err == nil && got == "yes"
}

// fontScript runs a script of JavaScript for Automation, which comes with every Mac and
// reaches its font system, and returns what it printed; tests replace it.
var fontScript = func(ctx context.Context, script string) (string, error) {
	out, err := exec.CommandContext(ctx, "osascript", "-l", "JavaScript", "-e", script).Output()
	return strings.TrimSpace(string(out)), err
}

// fontCheckScript prints "yes" when the Mac has the font of that name working, and the
// font has every one of chars (in hex, with spaces between).
func fontCheckScript(name, chars string) string {
	quoted, _ := json.Marshal(name)
	return `ObjC.import("AppKit");
(() => {
  const font = $.NSFont.fontWithNameSize(` + string(quoted) + `, 12);
  if (font.isNil()) return "no such font";
  const has = font.coveredCharacterSet;
  const lacks = "` + chars + `".split(" ").filter(c => !has.longCharacterIsMember(parseInt(c, 16)));
  return lacks.length ? "lacks " + lacks.join(" ") : "yes";
})()`
}

// windowsTerminalFontOK is whether the font of the profile of this window is a Nerd
// Font: every settings.json that exists has to say so, and one that gives none leaves
// the fragment of ouija.
func windowsTerminalFontOK(base, guid string) bool {
	for _, face := range windowsFaces(base, guid) {
		if !IsNerdName(face) {
			return false
		}
	}
	return true
}

// windowsFaces are the fonts that the profile of this window has: its own, the one of
// profiles.defaults, or the one of the fragment of ouija, in that order, for each
// settings.json that exists (the Store build, the Preview, a build without a package;
// ouija cannot tell which one this window is). "" is a profile with no font set,
// which Windows Terminal draws in Cascadia Mono.
func windowsFaces(base, guid string) []string {
	var files [][]byte
	for _, f := range SettingsFiles(base) {
		if data, err := os.ReadFile(f); err == nil {
			files = append(files, data)
		}
	}
	fragment, _ := os.ReadFile(filepath.Join(base, "Microsoft", "Windows Terminal", "Fragments", "ouija", "ouija.json"))
	if len(files) == 0 {
		face, _ := fragmentFace(fragment, guid)
		return []string{face}
	}
	var faces []string
	for _, data := range files {
		face, ok := settingsFace(data, guid)
		if !ok {
			face, _ = fragmentFace(fragment, guid)
		}
		faces = append(faces, face)
	}
	return faces
}

// RoundOK reports whether the terminal's font has the round ends of the buttons
// (Powerline symbols) where the terminal draws them with its own font: Windows
// Terminal does, so a font set in its profile that is not a Nerd Font or a Cascadia,
// the font it comes with, draws boxes at the ends. true for anything else.
func RoundOK(goos, home string, getenv func(string) string) bool {
	if goos != "windows" || getenv("WT_SESSION") == "" {
		return true
	}
	for _, face := range windowsFaces(localAppData(home), getenv("WT_PROFILE_ID")) {
		if face != "" && !IsNerdName(face) && !strings.HasPrefix(strings.ToLower(face), "cascadia") {
			return false
		}
	}
	return true
}

type fontKeys struct {
	Font struct {
		Face string `json:"face"`
	} `json:"font"`
	FontFace string `json:"fontFace"`
}

func (f fontKeys) face() string {
	if f.Font.Face != "" {
		return f.Font.Face
	}
	return f.FontFace
}

// settingsFace is the font that settings.json gives the profile guid: the profile's
// own, else profiles.defaults. ok is false where it gives none, or cannot be read. Where
// the profile is not known (guid is ""), one with a font that is no Nerd Font counts: it
// may be this one.
func settingsFace(data []byte, guid string) (string, bool) {
	var s struct {
		Profiles json.RawMessage `json:"profiles"`
	}
	if json.Unmarshal(plainJSON(data), &s) != nil || len(s.Profiles) == 0 {
		return "", false
	}
	type profile struct {
		fontKeys
		GUID string `json:"guid"`
	}
	var list []profile
	var defaults fontKeys
	var obj struct {
		Defaults fontKeys  `json:"defaults"`
		List     []profile `json:"list"`
	}
	if json.Unmarshal(s.Profiles, &obj) == nil {
		defaults, list = obj.Defaults, obj.List
	} else if json.Unmarshal(s.Profiles, &list) != nil {
		return "", false
	}
	for _, p := range list {
		if guid != "" && strings.EqualFold(p.GUID, guid) && p.face() != "" {
			return p.face(), true
		}
		if guid == "" && p.face() != "" && !IsNerdName(p.face()) {
			return p.face(), true
		}
	}
	if f := defaults.face(); f != "" {
		return f, true
	}
	return "", false
}

// fragmentFace is the font the fragment of ouija gives the profile guid.
func fragmentFace(data []byte, guid string) (string, bool) {
	var f struct {
		Profiles []struct {
			Updates string `json:"updates"`
			fontKeys
		} `json:"profiles"`
	}
	if guid == "" || json.Unmarshal(data, &f) != nil {
		return "", false
	}
	for _, p := range f.Profiles {
		if strings.EqualFold(p.Updates, guid) && p.face() != "" {
			return p.face(), true
		}
	}
	return "", false
}
