// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package iconfont

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Remove undoes what Setup did, as far as ouija can know it: the font files, the
// fontconfig file, the file that sets the font of Windows Terminal, and the
// OUIJA_ICONS lines or variable. It returns what it removed, one thing a line.
// What it cannot know stays: the font Terminal on macOS was set to, which is
// chosen again in its settings.
func Remove(goos, home, shell string) ([]string, error) {
	var done []string
	var errs []error
	drop := func(path, what string) {
		switch err := os.RemoveAll(path); {
		case err != nil:
			errs = append(errs, err)
		default:
			if _, gone := os.Stat(path); gone != nil {
				done = append(done, what)
			}
		}
	}
	exists := func(path string) bool { _, err := os.Stat(path); return err == nil }

	folder := Folder(goos, home, os.Getenv("LOCALAPPDATA"))
	// Only the fonts ouija wrote: the folder of a Mac or Windows is the user's,
	// and may hold the same font from somewhere else.
	owned := ownedFonts(folder)
	for _, name := range owned {
		if file := filepath.Join(folder, name); exists(file) {
			drop(file, "the font "+name)
		}
	}
	_ = os.Remove(filepath.Join(folder, manifest))
	if goos == "linux" && os.Getenv("WSL_DISTRO_NAME") != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		wsl, err := removeWSL(ctx)
		cancel()
		done = append(done, wsl...)
		if err != nil {
			errs = append(errs, err)
		}
	}
	if goos == "linux" {
		_ = os.Remove(folder) // the folder of ouija's own, when empty
		// The cache of fontconfig forgets the font only when told.
		defer func() {
			if len(done) > 0 {
				_ = exec.Command("fc-cache", "-f", filepath.Dir(folder)).Run()
			}
		}()
		for _, name := range []string{ouijaConf, confEntry} { // the older file too
			if conf := filepath.Join(confDir(home), name); exists(conf) {
				drop(conf, "the fontconfig file")
			}
		}
	}
	if goos == "windows" {
		if err := unregisterUserFonts(folder, owned); err != nil {
			errs = append(errs, err)
		} else if len(owned) > 0 {
			done = append(done, "the fonts' registry entries")
		}
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			base = filepath.Join(home, "AppData", "Local")
		}
		if dir := filepath.Join(base, "Microsoft", "Windows Terminal", "Fragments", "ouija"); exists(dir) {
			drop(dir, "the Windows Terminal font file")
		}
		if n, err := RemoveSettingsFont(base); err != nil {
			errs = append(errs, err)
		} else if n > 0 {
			done = append(done, "the font in the settings of Windows Terminal")
		}
		if hadUserEnv("OUIJA_ICONS") {
			if err := DeleteUserEnv("OUIJA_ICONS"); err != nil {
				errs = append(errs, err)
			} else {
				done = append(done, "OUIJA_ICONS from your environment")
			}
		}
		return done, errors.Join(errs...)
	}
	if rc, ok := rcFile(shell, home, goos); ok {
		if n, err := DropLines(rc, EnvLine(shell, "nerd"), EnvLine(shell, "plain")); err != nil {
			errs = append(errs, err)
		} else if n > 0 {
			done = append(done, "OUIJA_ICONS from "+rc)
		}
	}
	return done, errors.Join(errs...)
}

// rcFile is the shell file TurnOn writes to.
func rcFile(shell, home, goos string) (string, bool) {
	if home == "" {
		return "", false
	}
	switch {
	case strings.HasSuffix(shell, "/zsh"):
		return filepath.Join(home, ".zshrc"), true
	case strings.HasSuffix(shell, "/fish"):
		return filepath.Join(home, ".config", "fish", "conf.d", "ouija.fish"), true
	case goos == "darwin":
		return filepath.Join(home, ".bash_profile"), true
	}
	return filepath.Join(home, ".bashrc"), true
}

// DropLines removes the given lines from the file, and the "# ouija" comment
// above each, and says how many it removed. Nothing else in the file changes.
func DropLines(file string, lines ...string) (int, error) {
	data, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	var kept []string
	removed := 0
	for _, l := range strings.Split(string(data), "\n") {
		drop := false
		for _, want := range lines {
			drop = drop || l == want
		}
		if !drop {
			kept = append(kept, l)
			continue
		}
		removed++
		if n := len(kept); n > 0 && kept[n-1] == "# ouija" {
			kept = kept[:n-1]
		}
	}
	if removed == 0 {
		return 0, nil
	}
	return removed, os.WriteFile(file, []byte(strings.Join(kept, "\n")), 0o644)
}

// manifest is the file, in the font folder, that lists the fonts ouija wrote
// there, one a line.
const manifest = ".ouija-fonts"

// ownedFonts are the fonts ouija wrote in folder. Its own folder on Linux holds
// nothing else, so there the font is ouija's even without the list.
func ownedFonts(folder string) []string {
	data, err := os.ReadFile(filepath.Join(folder, manifest))
	if err != nil {
		if filepath.Base(folder) == "ouija" {
			return append([]string{symbolsFile}, hackFiles...)
		}
		return nil
	}
	var names []string
	for _, l := range strings.Split(string(data), "\n") {
		if l = strings.TrimSpace(l); l != "" && l == filepath.Base(l) {
			names = append(names, l)
		}
	}
	return names
}

// claim records that ouija wrote the font name in folder, unless it was there
// before ouija came: that one is the user's, and stays so.
func claim(folder, name string, existed bool) error {
	if existed {
		return nil
	}
	f, err := os.OpenFile(filepath.Join(folder, manifest), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(name + "\n")
	return errors.Join(err, f.Close())
}

// FontGone reports whether ouija installed the Hack font on this Mac or Windows
// (the manifest of the font folder says so) and the file is not there any more: the
// terminal then draws boxes where the icons of OUIJA_ICONS=nerd should be. A font
// that was the user's own, or any other system, is never reported gone.
func FontGone(goos, home string) bool {
	if goos != "darwin" && goos != "windows" {
		return false
	}
	folder := Folder(goos, home, os.Getenv("LOCALAPPDATA"))
	for _, name := range ownedFonts(folder) {
		if name == hackFiles[0] {
			_, err := os.Stat(filepath.Join(folder, name))
			return err != nil
		}
	}
	return false
}
