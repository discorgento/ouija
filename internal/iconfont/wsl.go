// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package iconfont

import (
	"context"
	"crypto/sha1" //nolint:gosec // the name of a profile of Windows Terminal is a version 5 UUID: SHA-1 is its rule
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf16"
)

// ouija inside WSL runs on Linux, but the terminal that draws its screen is
// Windows Terminal, so the font has to be the Windows one. WSL lets a Linux
// program run the Windows ones (cmd.exe, reg.exe, wsl.exe) and write the
// Windows files through /mnt/c, which is all that is needed: the fonts go in
// the Windows user's font folder, are registered with reg.exe, and a fragment
// file tells Windows Terminal to use them.

// winRun runs a program for WSL: a Windows one through its interop, or wslpath.
// Tests replace it.
var winRun = func(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if _, err := os.Stat("/mnt/c"); err == nil {
		cmd.Dir = "/mnt/c" // cmd.exe complains about a folder it cannot show
	}
	return cmd.Output()
}

// fetchHack downloads the archive of the full font; tests replace it.
var fetchHack = func(ctx context.Context, onBytes func(done, total int64)) (string, error) {
	return fetch(ctx, hackURL, hackSHA256, os.TempDir(), hackMax, onBytes)
}

// winPaths are the user's Windows local data folder, as Windows writes it and as
// WSL sees it.
func winPaths(ctx context.Context) (win, linux string, err error) {
	out, err := winRun(ctx, "cmd.exe", "/c", "echo %LOCALAPPDATA%")
	if err != nil {
		return "", "", fmt.Errorf("ask Windows where its data folder is: %w", err)
	}
	for _, l := range strings.Split(string(out), "\n") {
		if l = strings.TrimSpace(l); strings.Contains(l, `:\`) && !strings.Contains(l, "%") {
			win = l
		}
	}
	if win == "" {
		return "", "", errors.New("Windows did not say where its data folder is")
	}
	out, err = winRun(ctx, "wslpath", "-u", win)
	if err != nil {
		return "", "", fmt.Errorf("find %s from WSL: %w", win, err)
	}
	return win, strings.TrimSpace(string(out)), nil
}

func wslFontFolder(base string) string { return filepath.Join(base, "Microsoft", "Windows", "Fonts") }

// haveWSL reports whether the font is already in the Windows user's folder.
func haveWSL() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, linux, err := winPaths(ctx)
	if err != nil {
		return false
	}
	_, err = os.Stat(filepath.Join(wslFontFolder(linux), hackFiles[0]))
	return err == nil
}

const fontsKey = `HKCU\Software\Microsoft\Windows NT\CurrentVersion\Fonts`

// setupWSL installs the full font on the Windows side and sets Windows Terminal
// to it, from inside WSL.
func setupWSL(ctx context.Context, home, shell string, onBytes func(done, total int64)) (string, error) {
	win, linux, err := winPaths(ctx)
	if err != nil {
		return "", err
	}
	folder := wslFontFolder(linux)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return "", err
	}
	archive, err := fetchHack(ctx, onBytes)
	if err != nil {
		return "", err
	}
	defer os.Remove(archive)
	var family string
	for _, name := range hackFiles {
		file := filepath.Join(folder, name)
		if _, had := os.Stat(file); had != nil { // a font the user has already stays as it is
			if file, err = unpackAs(archive, name, folder, name); err != nil {
				return "", fmt.Errorf("install the font: %w", err)
			}
			if err := claim(folder, name, false); err != nil {
				return "", err
			}
		}
		fam, full, _, err := Names(file)
		if err != nil {
			return "", fmt.Errorf("install the font: %w", err)
		}
		if strings.HasSuffix(name, "-Regular.ttf") {
			family = fam
		}
		winFile := win + `\Microsoft\Windows\Fonts\` + name
		if _, err := winRun(ctx, "reg.exe", "add", fontsKey, "/v", full+" (TrueType)", "/t", "REG_SZ", "/d", winFile, "/f"); err != nil {
			return "", fmt.Errorf("tell Windows about the font: %w", err)
		}
	}
	if family == "" {
		return "", errors.New("could not read the font's name")
	}
	dir := filepath.Join(linux, "Microsoft", "Windows Terminal", "Fragments", "ouija")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "ouija.json"), Fragment(family, wslProfiles(ctx)...), 0o644); err != nil {
		return "", err
	}
	if _, err := Set(shell, home, "linux", "nerd", nil); err != nil {
		return "Font installed for Windows Terminal: close all its windows and open it again, then set OUIJA_ICONS=nerd.", nil
	}
	return "Font installed for Windows Terminal: close all its windows and open it again. Still squares? Sign out of Windows once.", nil
}

// wslProfiles are the GUIDs of the profiles Windows Terminal makes for the WSL
// distributions: this one, and the ones wsl.exe lists, and for Git Bash. A GUID
// of a profile that is not there does nothing.
func wslProfiles(ctx context.Context) []string {
	names := map[string]bool{}
	if n := os.Getenv("WSL_DISTRO_NAME"); n != "" {
		names[n] = true
	}
	if out, err := winRun(ctx, "wsl.exe", "-l", "-q"); err == nil {
		for _, n := range strings.Split(utf16Text(out), "\n") {
			if n = strings.TrimSpace(n); n != "" {
				names[n] = true
			}
		}
	}
	var guids []string
	for n := range names {
		guids = append(guids, wslGUID(n))
	}
	// Sorted: the same file every time.
	sortStrings(guids)
	return guids
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// utf16Text reads what wsl.exe prints, which is UTF-16 (or plain text when it is
// not: no NUL bytes in it).
func utf16Text(b []byte) string {
	head := b[:min(len(b), 8)]
	if len(b) < 2 || !(b[0] == 0xff && b[1] == 0xfe) && !slices.Contains(head, 0) {
		return strings.ReplaceAll(string(b), "\r", "")
	}
	u := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		u = append(u, uint16(b[i])|uint16(b[i+1])<<8)
	}
	return strings.ReplaceAll(strings.TrimPrefix(string(utf16.Decode(u)), string(rune(0xFEFF))), "\r", "")
}

// wslGUID is the GUID Windows Terminal gives the profile of a WSL distribution:
// a version 5 UUID of its name, in UTF-16, in the namespace of its WSL generator.
func wslGUID(distro string) string {
	ns := [16]byte{0x2b, 0xde, 0x4a, 0x90, 0xd0, 0x5f, 0x40, 0x1c, 0x94, 0x92, 0xe4, 0x08, 0x84, 0xea, 0xd1, 0xd8}
	h := sha1.New() //nolint:gosec // see above
	h.Write(ns[:])
	for _, u := range utf16.Encode([]rune(distro)) {
		h.Write([]byte{byte(u), byte(u >> 8)})
	}
	s := h.Sum(nil)[:16]
	s[6] = s[6]&0x0f | 0x50
	s[8] = s[8]&0x3f | 0x80
	return fmt.Sprintf("{%x-%x-%x-%x-%x}", s[0:4], s[4:6], s[6:8], s[8:10], s[10:16])
}

// removeWSL undoes setupWSL on the Windows side: the fonts ouija wrote, their
// registry values and the fragment.
func removeWSL(ctx context.Context) (done []string, err error) {
	_, linux, perr := winPaths(ctx)
	if perr != nil {
		return nil, nil // not in a WSL that reaches Windows: nothing there to undo
	}
	var errs []error
	folder := wslFontFolder(linux)
	for _, name := range ownedFonts(folder) {
		file := filepath.Join(folder, name)
		if _, full, _, nerr := Names(file); nerr == nil {
			_, _ = winRun(ctx, "reg.exe", "delete", fontsKey, "/v", full+" (TrueType)", "/f")
		}
		if rerr := os.Remove(file); rerr == nil {
			done = append(done, "the Windows font "+name)
		} else if !errors.Is(rerr, os.ErrNotExist) {
			errs = append(errs, rerr)
		}
	}
	_ = os.Remove(filepath.Join(folder, manifest))
	frag := filepath.Join(linux, "Microsoft", "Windows Terminal", "Fragments", "ouija")
	if _, serr := os.Stat(frag); serr == nil {
		if rerr := os.RemoveAll(frag); rerr != nil {
			errs = append(errs, rerr)
		} else {
			done = append(done, "the Windows Terminal font file")
		}
	}
	return done, errors.Join(errs...)
}
