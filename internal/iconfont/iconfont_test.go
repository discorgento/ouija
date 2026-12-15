// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package iconfont

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFolder(t *testing.T) {
	for goos, want := range map[string]string{
		"linux":   filepath.FromSlash("/h/.local/share/fonts/ouija"),
		"darwin":  filepath.FromSlash("/h/Library/Fonts"),
		"windows": filepath.Join("/la", "Microsoft", "Windows", "Fonts"),
	} {
		if got := Folder(goos, "/h", "/la"); got != want {
			t.Errorf("%s: %s", goos, got)
		}
	}
}

func zipWith(t *testing.T, names ...string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "*.zip")
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for _, n := range names {
		w, _ := zw.Create(n)
		_, _ = w.Write([]byte("font"))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	return f.Name()
}

func TestUnpackFontTakesOnlyTheFont(t *testing.T) {
	folder := t.TempDir()
	file, err := unpackAs(zipWith(t, "README.md", "../evil", hackFiles[0]), hackFiles[0], folder, hackFiles[0])
	if err != nil || file != filepath.Join(folder, hackFiles[0]) {
		t.Fatalf("%q %v", file, err)
	}
	if entries, _ := os.ReadDir(folder); len(entries) != 1 {
		t.Errorf("extra files: %v", entries)
	}
	if _, err := unpackAs(zipWith(t, "README.md"), hackFiles[0], t.TempDir(), hackFiles[0]); err == nil || !strings.Contains(err.Error(), "not in the archive") {
		t.Errorf("%v", err)
	}
}

func TestFetchFontChecksTheSum(t *testing.T) {
	// A refused connection is enough to see the error carries the way to do it by hand.
	_, err := fetch(context.Background(), "https://127.0.0.1:1/x.zip", "00", t.TempDir(), maxBytes, nil)
	if err == nil || !strings.Contains(err.Error(), "by hand") {
		t.Errorf("%v", err)
	}
	sum := sha256.Sum256([]byte("x"))
	if len(hex.EncodeToString(sum[:])) != len(hackSHA256) {
		t.Error("the pinned checksum is not a SHA-256")
	}
}

func TestIconsEnvLine(t *testing.T) {
	if EnvLine("/usr/bin/fish", "nerd") != "set -gx OUIJA_ICONS nerd" || EnvLine("/bin/zsh", "plain") != "export OUIJA_ICONS=plain" {
		t.Error("wrong syntax")
	}
}

func TestTurnOnWritesOnceInTheRightFile(t *testing.T) {
	home := t.TempDir()
	where, err := TurnOn("/bin/zsh", home, "darwin", nil)
	if err != nil || where != filepath.Join(home, ".zshrc") {
		t.Fatalf("%q %v", where, err)
	}
	_, _ = TurnOn("/bin/zsh", home, "darwin", nil)
	data, _ := os.ReadFile(where)
	if strings.Count(string(data), "export OUIJA_ICONS=nerd") != 1 {
		t.Errorf("rc: %q", data)
	}
	var got string
	where, err = TurnOn("", home, "windows", func(n, v string) error { got = n + "=" + v; return nil })
	if err != nil || got != "OUIJA_ICONS=nerd" || where == "" {
		t.Errorf("windows: %q %q %v", where, got, err)
	}
}

func TestUnpackAsTakesAnyEntry(t *testing.T) {
	folder := t.TempDir()
	file, err := unpackAs(zipWith(t, hackFiles[0], confEntry), confEntry, folder, confEntry)
	if err != nil || file != filepath.Join(folder, confEntry) {
		t.Fatalf("%q %v", file, err)
	}
}

// fontconfig must offer the Hack Nerd Font Mono for the icons the font of a terminal
// lacks, and the file must be one fontconfig can read.
func TestOuijaConfOffersTheHackFont(t *testing.T) {
	var doc struct {
		Match struct {
			Test string `xml:"test>string"`
			Edit string `xml:"edit>string"`
		} `xml:"match"`
	}
	if err := xml.Unmarshal([]byte(ouijaConfText), &doc); err != nil {
		t.Fatalf("not XML: %v", err)
	}
	if doc.Match.Test != "monospace" || doc.Match.Edit != "Hack Nerd Font Mono" {
		t.Errorf("offers %q for %q", doc.Match.Edit, doc.Match.Test)
	}
}
