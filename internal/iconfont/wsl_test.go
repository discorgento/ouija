// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package iconfont

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
)

// The GUIDs Windows Terminal gives its profiles of WSL distributions are known
// (they are in every settings.json that has one).
func TestWSLGUIDIsWhatWindowsTerminalCalculates(t *testing.T) {
	for name, want := range map[string]string{
		"Ubuntu": "{2c4de342-38b7-51cf-b940-2309a097f518}",
		"Debian": "{58ad8b0c-3ef8-5f4d-bc6f-13e4c00f2530}",
	} {
		if got := wslGUID(name); got != want {
			t.Errorf("wslGUID(%q) = %s, want %s", name, got, want)
		}
	}
}

func TestDetectInsideWSL(t *testing.T) {
	if got := Detect("linux", env(map[string]string{"WSL_DISTRO_NAME": "Ubuntu", "WT_SESSION": "x"})); got != WSLTerminal {
		t.Errorf("WSL in Windows Terminal: %v", got)
	}
	if got := Detect("linux", env(map[string]string{"WSL_DISTRO_NAME": "Ubuntu"})); got != None {
		t.Errorf("WSL in another console: %v", got)
	}
}

func TestUTF16Text(t *testing.T) {
	u := utf16.Encode([]rune("\ufeffUbuntu\r\nDebian\r\n"))
	var b []byte
	for _, c := range u {
		b = append(b, byte(c), byte(c>>8))
	}
	if got := utf16Text(b); got != "Ubuntu\nDebian\n" {
		t.Errorf("%q", got)
	}
	if got := utf16Text([]byte("Ubuntu\r\n")); got != "Ubuntu\n" {
		t.Errorf("plain: %q", got)
	}
}

// fakeWindows stands for the Windows side of WSL: a data folder that is a folder
// of the test, and the programs that are run.
func fakeWindows(t *testing.T) (linux string, calls *[]string) {
	t.Helper()
	linux = t.TempDir()
	calls = new([]string)
	old := winRun
	t.Cleanup(func() { winRun = old })
	winRun = func(_ context.Context, name string, args ...string) ([]byte, error) {
		*calls = append(*calls, name+" "+strings.Join(args, " "))
		switch name {
		case "cmd.exe":
			return []byte("C:\\Users\\u\\AppData\\Local\r\n"), nil
		case "wslpath":
			return []byte(linux + "\n"), nil
		case "wsl.exe":
			var b []byte
			for _, c := range utf16.Encode([]rune("Ubuntu\r\nDebian\r\n")) {
				b = append(b, byte(c), byte(c>>8))
			}
			return b, nil
		}
		return nil, nil
	}
	return linux, calls
}

func hackArchive(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "Hack.zip")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for _, name := range hackFiles {
		w, _ := zw.Create(name)
		_, _ = w.Write(font("Hack Nerd Font Mono", "Hack Nerd Font Mono "+name, "HackNFM-"+name))
	}
	_ = zw.Close()
	_ = f.Close()
	return path
}

func TestSetupInsideWSLInstallsOnTheWindowsSide(t *testing.T) {
	linux, calls := fakeWindows(t)
	old := fetchHack
	t.Cleanup(func() { fetchHack = old })
	archive := hackArchive(t)
	fetchHack = func(context.Context, func(done, total int64)) (string, error) {
		// Setup removes the archive when done: give it a copy.
		data, _ := os.ReadFile(archive)
		cp := filepath.Join(t.TempDir(), "copy.zip")
		_ = os.WriteFile(cp, data, 0o644)
		return cp, nil
	}
	t.Setenv("WSL_DISTRO_NAME", "Ubuntu")
	home := t.TempDir()
	note, err := Setup(t.Context(), WSLTerminal, "linux", home, "/bin/zsh", nil)
	if err != nil || !strings.Contains(note, "close all its windows") {
		t.Fatalf("%q %v", note, err)
	}
	folder := wslFontFolder(linux)
	for _, name := range hackFiles {
		if _, err := os.Stat(filepath.Join(folder, name)); err != nil {
			t.Errorf("no %s on the Windows side", name)
		}
	}
	reg := 0
	for _, c := range *calls {
		if strings.HasPrefix(c, "reg.exe add") && strings.Contains(c, `C:\Users\u\AppData\Local\Microsoft\Windows\Fonts\HackNerdFontMono-`) {
			reg++
		}
	}
	if reg != len(hackFiles) {
		t.Errorf("registered %d of %d fonts: %v", reg, len(hackFiles), *calls)
	}
	frag, err := os.ReadFile(filepath.Join(linux, "Microsoft", "Windows Terminal", "Fragments", "ouija", "ouija.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{wslGUID("Ubuntu"), wslGUID("Debian"), "Hack Nerd Font Mono", "{0caa0dad-35be-5f56-a8ff-afceeeaa6101}"} {
		if !strings.Contains(string(frag), want) {
			t.Errorf("the fragment misses %s:\n%s", want, frag)
		}
	}
	if rc, _ := os.ReadFile(filepath.Join(home, ".zshrc")); !strings.Contains(string(rc), "OUIJA_ICONS=nerd") {
		t.Errorf("OUIJA_ICONS is not on: %q", rc)
	}
	if !Have(WSLTerminal, "linux", home) {
		t.Error("Have does not see the font")
	}

	// And the undo takes it all off the Windows side, and only what ouija wrote.
	other := filepath.Join(folder, "Other.ttf")
	_ = os.WriteFile(other, []byte("x"), 0o644)
	done, err := Remove("linux", home, "/bin/zsh")
	if err != nil || len(done) == 0 {
		t.Fatalf("%v %v", done, err)
	}
	if _, err := os.Stat(filepath.Join(folder, hackFiles[0])); err == nil {
		t.Error("the font stays")
	}
	if _, err := os.Stat(other); err != nil {
		t.Error("removed a font that is not ouija's")
	}
	if _, err := os.Stat(filepath.Join(linux, "Microsoft", "Windows Terminal", "Fragments", "ouija")); err == nil {
		t.Error("the fragment stays")
	}
	deleted := 0
	for _, c := range *calls {
		if strings.HasPrefix(c, "reg.exe delete") {
			deleted++
		}
	}
	if deleted != len(hackFiles) {
		t.Errorf("deleted %d registry values", deleted)
	}
}
