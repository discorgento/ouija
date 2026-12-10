// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package iconfont

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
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
	for _, name := range append([]string{entry}, hackFiles...) {
		if file := filepath.Join(folder, name); exists(file) {
			drop(file, "the font "+name)
		}
	}
	if goos == "linux" {
		_ = os.Remove(folder) // the folder of ouija's own, when empty
		if conf := filepath.Join(home, ".config", "fontconfig", "conf.d", confEntry); exists(conf) {
			drop(conf, "the fontconfig file")
		}
	}
	if goos == "windows" {
		if err := unregisterUserFonts(folder); err != nil {
			errs = append(errs, err)
		} else {
			done = append(done, "the fonts' registry entries")
		}
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			base = filepath.Join(home, "AppData", "Local")
		}
		if dir := filepath.Join(base, "Microsoft", "Windows Terminal", "Fragments", "ouija"); exists(dir) {
			drop(dir, "the Windows Terminal font file")
		}
		if err := DeleteUserEnv("OUIJA_ICONS"); err == nil {
			done = append(done, "OUIJA_ICONS from your environment")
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
