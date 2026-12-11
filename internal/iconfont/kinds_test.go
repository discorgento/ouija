// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package iconfont

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestDetect(t *testing.T) {
	for name, c := range map[string]struct {
		goos string
		env  map[string]string
		want Kind
	}{
		"linux":            {"linux", nil, Symbols},
		"linux over ssh":   {"linux", map[string]string{"SSH_CONNECTION": "x"}, None},
		"linux console":    {"linux", map[string]string{"TERM": "linux"}, None},
		"windows terminal": {"windows", map[string]string{"WT_SESSION": "x"}, WindowsTerminal},
		"windows console":  {"windows", nil, None},
		"terminal.app":     {"darwin", map[string]string{"TERM_PROGRAM": "Apple_Terminal"}, AppleTerminal},
		"iterm2":           {"darwin", map[string]string{"TERM_PROGRAM": "iTerm.app"}, ITerm},
		"vs code on a mac": {"darwin", map[string]string{"TERM_PROGRAM": "vscode"}, None},
	} {
		if got := Detect(c.goos, env(c.env)); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// font builds the smallest font file that has a name table, with the three
// names of a Windows platform record.
func font(family, full, ps string) []byte {
	utf16 := func(s string) []byte {
		var b []byte
		for _, r := range s {
			b = binary.BigEndian.AppendUint16(b, uint16(r))
		}
		return b
	}
	names := map[uint16][]byte{1: utf16(family), 4: utf16(full), 6: utf16(ps)}
	var records, strs []byte
	for _, id := range []uint16{1, 4, 6} {
		records = binary.BigEndian.AppendUint16(records, 3)
		records = binary.BigEndian.AppendUint16(records, 1)
		records = binary.BigEndian.AppendUint16(records, 0x409)
		records = binary.BigEndian.AppendUint16(records, id)
		records = binary.BigEndian.AppendUint16(records, uint16(len(names[id])))
		records = binary.BigEndian.AppendUint16(records, uint16(len(strs)))
		strs = append(strs, names[id]...)
	}
	table := binary.BigEndian.AppendUint16(nil, 0)
	table = binary.BigEndian.AppendUint16(table, 3)
	table = binary.BigEndian.AppendUint16(table, uint16(6+len(records)))
	table = append(append(table, records...), strs...)
	head := binary.BigEndian.AppendUint32(nil, 0x00010000)
	head = binary.BigEndian.AppendUint16(head, 1)
	head = append(head, 0, 0, 0, 0, 0, 0)
	head = append(head, "name"...)
	head = binary.BigEndian.AppendUint32(head, 0)
	head = binary.BigEndian.AppendUint32(head, 28)
	head = binary.BigEndian.AppendUint32(head, uint32(len(table)))
	return append(head, table...)
}

func TestNamesReadsTheNameTable(t *testing.T) {
	family, full, ps, err := namesOf(font("Hack Nerd Font Mono", "Hack Nerd Font Mono Regular", "HackNFM-Regular"))
	if err != nil || family != "Hack Nerd Font Mono" || full != "Hack Nerd Font Mono Regular" || ps != "HackNFM-Regular" {
		t.Errorf("%q %q %q %v", family, full, ps, err)
	}
	for name, bad := range map[string][]byte{"empty": nil, "short": {0, 1, 0, 0}, "no table": font("a", "b", "c")[:20]} {
		if _, _, _, err := namesOf(bad); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestFragmentIsJSONThatUpdatesTheDefaultProfiles(t *testing.T) {
	var f struct {
		Profiles []struct {
			Updates string
			Font    struct{ Face string }
		}
	}
	if err := json.Unmarshal(Fragment(`Hack "Nerd" Font Mono`), &f); err != nil || len(f.Profiles) != len(wtProfiles) {
		t.Fatalf("%v %+v", err, f)
	}
	for i, p := range f.Profiles {
		if p.Updates != wtProfiles[i] || p.Font.Face != `Hack "Nerd" Font Mono` {
			t.Errorf("profile %d: %+v", i, p)
		}
	}
}

func TestFontScriptCannotBeBroken(t *testing.T) {
	got := FontScript(`Hack" & (do shell script "x") & "`)
	if strings.Count(got, `"`) != 4 || !strings.HasPrefix(got, `tell application "Terminal" to set font name of default settings to "`) {
		t.Errorf("%s", got)
	}
}

func TestDescribeSaysWhatChanges(t *testing.T) {
	for _, k := range []Kind{Symbols, WindowsTerminal, AppleTerminal, ITerm} {
		if text := strings.Join(k.Describe(), " "); !strings.Contains(text, k.Size()) {
			t.Errorf("%v: %q", k, text)
		}
	}
	if !strings.Contains(strings.Join(WindowsTerminal.Describe(), " "), "settings.json is not touched") {
		t.Error("does not say that settings.json is left alone")
	}
}

// fakeTerminal replaces osascript with a Terminal that takes the font only on the
// try-th time it is asked for it, and no pause waits for real.
func fakeTerminal(t *testing.T, takesOn int) *int {
	t.Helper()
	oldScript, oldPause := osascript, pause
	t.Cleanup(func() { osascript, pause = oldScript, oldPause })
	pause = func(context.Context, time.Duration) {}
	sets, current := 0, "SFMonoTerminal-Regular"
	osascript = func(_ context.Context, script string) (string, error) {
		switch {
		case strings.Contains(script, "set font name"):
			sets++
			if sets >= takesOn {
				current = "HackNFM-Regular"
			}
			return "", nil
		case script == FontReadScript:
			return current, nil
		}
		return "", errors.New("unexpected script " + script)
	}
	return &sets
}

func TestTerminalFontIsTriedAgainUntilTerminalTakesIt(t *testing.T) {
	sets := fakeTerminal(t, 3)
	if err := setTerminalFont(context.Background(), "HackNFM-Regular"); err != nil {
		t.Fatal(err)
	}
	if *sets != 3 {
		t.Errorf("set %d times, want 3", *sets)
	}
}

func TestTerminalFontThatIsNeverTakenIsAnError(t *testing.T) {
	fakeTerminal(t, 1000)
	err := setTerminalFont(context.Background(), "HackNFM-Regular")
	if err == nil || !strings.Contains(err.Error(), "SFMonoTerminal-Regular") {
		t.Errorf("want an error that says what Terminal has, got %v", err)
	}
}

func TestFontGoneOnlyWhenOuijaInstalledItAndItIsMissing(t *testing.T) {
	home := t.TempDir()
	folder := Folder("darwin", home, "")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if FontGone("darwin", home) {
		t.Error("gone, with no font of ouija ever installed")
	}
	if err := claim(folder, hackFiles[0], false); err != nil {
		t.Fatal(err)
	}
	if !FontGone("darwin", home) {
		t.Error("the font ouija wrote is not in the folder, and it is not said gone")
	}
	if err := os.WriteFile(filepath.Join(folder, hackFiles[0]), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if FontGone("darwin", home) {
		t.Error("gone, with the font in the folder")
	}
	_ = os.Remove(filepath.Join(folder, hackFiles[0]))
	if FontGone("linux", home) {
		t.Error("Linux has the font of its own kind, and is never asked")
	}
}

// Whoever has a Nerd Font of their own on a Mac or on Windows is not offered another.
func TestANerdFontOfTheUserIsEnough(t *testing.T) {
	for goos, kind := range map[string]Kind{"darwin": AppleTerminal, "windows": WindowsTerminal} {
		home := t.TempDir()
		t.Setenv("LOCALAPPDATA", filepath.Join(home, "local"))
		t.Setenv("SystemRoot", "")
		dir := Folder(goos, home, os.Getenv("LOCALAPPDATA"))
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		for _, f := range []struct {
			name string
			want bool
		}{{"Menlo.ttc", false}, {"JetBrainsMonoNerdFont-Regular.ttf", true}} {
			if err := os.WriteFile(filepath.Join(dir, f.name), nil, 0o600); err != nil {
				t.Fatal(err)
			}
			if got := HasNerdFont(dir); got != f.want {
				t.Errorf("%s with %s: HasNerdFont says %v", goos, f.name, got)
			}
		}
		if !Have(kind, goos, home) {
			t.Errorf("%s: another font is offered to whoever has one", goos)
		}
	}
}
