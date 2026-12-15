// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package iconfont

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// The fragment that ouija writes for Windows Terminal is not read by every build of
// it (the one of a zip does not), and ouija cannot see what the terminal draws: a
// font that is not set is a box on the screen. So the font goes into the
// settings.json of the user as well, which every build reads, and ouija reads it
// back before it says the icons are on.
//
// settings.json has comments and trailing commas, which a JSON library would lose
// on writing, so the text is edited in one place and every other byte stays.

// settingsMark ends the text ouija puts in settings.json: what Remove looks for.
const settingsMark = "/* ouija */"

var errHasFont = errors.New("profiles.defaults of settings.json already has a font of its own")

// SettingsFiles are the settings.json that Windows Terminal reads here: the one of
// the Store build, the Preview, and the one of a build without a package. base is
// %LOCALAPPDATA%.
func SettingsFiles(base string) []string {
	return []string{
		filepath.Join(base, "Packages", "Microsoft.WindowsTerminal_8wekyb3d8bbwe", "LocalState", "settings.json"),
		filepath.Join(base, "Packages", "Microsoft.WindowsTerminalPreview_8wekyb3d8bbwe", "LocalState", "settings.json"),
		filepath.Join(base, "Microsoft", "Windows Terminal", "settings.json"),
	}
}

// SetSettingsFont puts face as the font of profiles.defaults in every settings.json
// of Windows Terminal that exists, or makes the one of the build without a package
// when there is none. It reads each one back, and puts the old file back where the
// font did not take. It returns how many it set.
func SetSettingsFont(base, face string) (int, error) {
	var files []string
	for _, f := range SettingsFiles(base) {
		if _, err := os.Stat(f); err == nil {
			files = append(files, f)
		}
	}
	if len(files) == 0 {
		files = []string{SettingsFiles(base)[2]}
	}
	var errs []error
	n := 0
	for _, f := range files {
		if err := setSettingsFont(f, face); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", f, err))
			continue
		}
		n++
	}
	return n, errors.Join(errs...)
}

func setSettingsFont(file, face string) error {
	old, err := os.ReadFile(file)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	out, err := AddFontToSettings(old, face)
	if err != nil {
		return err
	}
	if bytes.Equal(out, old) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	if len(old) > 0 {
		// A copy of the file as it was, made once.
		if _, err := os.Stat(file + ".ouija-bak"); err != nil {
			if err := os.WriteFile(file+".ouija-bak", old, 0o644); err != nil {
				return err
			}
		}
	}
	if err := writeAtomic(file, out); err != nil {
		return err
	}
	back, err := os.ReadFile(file)
	if err == nil {
		err = checkFont(back, face)
	}
	if err != nil {
		if len(old) > 0 {
			_ = writeAtomic(file, old)
		} else {
			_ = os.Remove(file)
		}
		return fmt.Errorf("the font did not take: %w", err)
	}
	return nil
}

func writeAtomic(file string, data []byte) error {
	tmp := file + ".ouija-tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, file); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// RemoveSettingsFont takes out of every settings.json what SetSettingsFont put in.
// It returns how many it changed.
func RemoveSettingsFont(base string) (int, error) {
	var errs []error
	n := 0
	for _, f := range SettingsFiles(base) {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		out, changed := DropFontFromSettings(data)
		if !changed {
			continue
		}
		if err := writeAtomic(f, out); err != nil {
			errs = append(errs, err)
			continue
		}
		_ = os.Remove(f + ".ouija-bak")
		n++
	}
	return n, errors.Join(errs...)
}

var ouijaFont = regexp.MustCompile(`"font": \{ "face": "(?:[^"\\]|\\.)*" \} ` + regexp.QuoteMeta(settingsMark) + `,? ?`)

// DropFontFromSettings is data without the font that AddFontToSettings put in.
func DropFontFromSettings(data []byte) ([]byte, bool) {
	out := ouijaFont.ReplaceAll(data, nil)
	return out, !bytes.Equal(out, data)
}

// AddFontToSettings is the settings.json in data with face as the font of
// profiles.defaults, and every other byte as it was. A font of the user's own there
// is an error: it wins, and ouija does not know it is a Nerd Font. An empty file
// gets a settings.json of its own.
func AddFontToSettings(data []byte, face string) ([]byte, error) {
	if bytes.Contains(data, []byte(settingsMark)) {
		if err := checkFont(data, face); err != nil {
			return nil, err
		}
		return data, nil
	}
	prop := fmt.Sprintf(`"font": { "face": %s } %s`, quote(face), settingsMark)
	if len(bytes.TrimSpace(data)) == 0 {
		return []byte("{\n  \"profiles\": {\n    \"defaults\": { " + prop + " }\n  }\n}\n"), nil
	}
	top := skip(data, 0)
	if top >= len(data) || data[top] != '{' {
		return nil, errors.New("settings.json is not an object")
	}
	prof, found, err := member(data, top, "profiles")
	if err != nil {
		return nil, err
	}
	var at int
	var text string
	switch {
	case !found:
		at, text = top+1, `"profiles": { "defaults": { `+prop+` } }`
		text = joinMember(data, at, text)
	case data[prof] != '{':
		return nil, errors.New(`"profiles" is a list (an old settings.json): edit it by hand`)
	default:
		def, found, err := member(data, prof, "defaults")
		if err != nil {
			return nil, err
		}
		if !found {
			at, text = prof+1, `"defaults": { `+prop+` }`
			text = joinMember(data, at, text)
			break
		}
		if data[def] != '{' {
			return nil, errors.New(`"defaults" is not an object`)
		}
		if _, has, err := member(data, def, "font"); err != nil {
			return nil, err
		} else if has {
			return nil, errHasFont
		}
		at, text = def+1, prop
		text = joinMember(data, at, text)
	}
	out := append(append(append([]byte{}, data[:at]...), " "+text+" "...), data[at:]...)
	if err := checkFont(out, face); err != nil {
		return nil, err
	}
	return out, nil
}

// joinMember is the text of a member to put at the start of an object, with a comma
// after it when the object has more members.
func joinMember(data []byte, at int, text string) string {
	if i := skip(data, at); i < len(data) && data[i] != '}' {
		return text + ","
	}
	return text
}

func quote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// checkFont reads settings.json the way Windows Terminal does and wants face as the
// font of profiles.defaults.
func checkFont(data []byte, face string) error {
	var s struct {
		Profiles struct {
			Defaults struct {
				Font struct {
					Face string `json:"face"`
				} `json:"font"`
			} `json:"defaults"`
		} `json:"profiles"`
	}
	if err := json.Unmarshal(plainJSON(data), &s); err != nil {
		return fmt.Errorf("settings.json is not readable after the change: %w", err)
	}
	if s.Profiles.Defaults.Font.Face != face {
		return fmt.Errorf("profiles.defaults has the font %q, not %q", s.Profiles.Defaults.Font.Face, face)
	}
	return nil
}

// plainJSON is data without the comments and the trailing commas that Windows
// Terminal accepts and encoding/json does not.
func plainJSON(data []byte) []byte {
	var out []byte
	for i := 0; i < len(data); {
		switch c := data[i]; {
		case c == '"':
			j := endString(data, i)
			out = append(out, data[i:j]...)
			i = j
		case c == '/' && i+1 < len(data) && (data[i+1] == '/' || data[i+1] == '*'):
			i = skipComment(data, i)
		case c == ',':
			if j := skip(data, i+1); j < len(data) && (data[j] == '}' || data[j] == ']') {
				i++
				continue
			}
			out = append(out, c)
			i++
		default:
			out = append(out, c)
			i++
		}
	}
	return out
}

// endString is the index after the string that starts at data[i].
func endString(data []byte, i int) int {
	for i++; i < len(data); i++ {
		switch data[i] {
		case '\\':
			i++
		case '"':
			return i + 1
		}
	}
	return len(data)
}

// skipComment is the index after the comment that starts at data[i].
func skipComment(data []byte, i int) int {
	if data[i+1] == '/' {
		for i < len(data) && data[i] != '\n' {
			i++
		}
		return i
	}
	if end := bytes.Index(data[i+2:], []byte("*/")); end >= 0 {
		return i + 2 + end + 2
	}
	return len(data)
}

// skip is the index of the next thing that is not a space or a comment.
func skip(data []byte, i int) int {
	for i < len(data) {
		switch {
		case data[i] == ' ' || data[i] == '\t' || data[i] == '\n' || data[i] == '\r':
			i++
		case data[i] == '/' && i+1 < len(data) && (data[i+1] == '/' || data[i+1] == '*'):
			i = skipComment(data, i)
		default:
			return i
		}
	}
	return i
}

// skipValue is the index after the JSON value that starts at data[i].
func skipValue(data []byte, i int) int {
	switch {
	case i >= len(data):
		return i
	case data[i] == '"':
		return endString(data, i)
	case data[i] == '{' || data[i] == '[':
		depth := 0
		for i < len(data) {
			switch c := data[i]; {
			case c == '"':
				i = endString(data, i)
				continue
			case c == '/' && i+1 < len(data) && (data[i+1] == '/' || data[i+1] == '*'):
				i = skipComment(data, i)
				continue
			case c == '{' || c == '[':
				depth++
			case c == '}' || c == ']':
				depth--
				if depth == 0 {
					return i + 1
				}
			}
			i++
		}
		return i
	}
	for i < len(data) && !strings.ContainsRune(",}] \t\r\n", rune(data[i])) {
		i++
	}
	return i
}

// member is the index of the value of key in the object that starts at data[open].
func member(data []byte, open int, key string) (int, bool, error) {
	i := open + 1
	for {
		i = skip(data, i)
		if i >= len(data) {
			return 0, false, errors.New("settings.json ends inside an object")
		}
		if data[i] == '}' {
			return 0, false, nil
		}
		if data[i] != '"' {
			return 0, false, fmt.Errorf("settings.json: unexpected %q where a name should be", data[i])
		}
		end := endString(data, i)
		var name string
		if err := json.Unmarshal(data[i:end], &name); err != nil {
			return 0, false, err
		}
		i = skip(data, end)
		if i >= len(data) || data[i] != ':' {
			return 0, false, errors.New("settings.json: a name has no value")
		}
		val := skip(data, i+1)
		if val >= len(data) {
			return 0, false, errors.New("settings.json: a name has no value")
		}
		if name == key {
			return val, true, nil
		}
		i = skip(data, skipValue(data, val))
		if i < len(data) && data[i] == ',' {
			i++
		}
	}
}
