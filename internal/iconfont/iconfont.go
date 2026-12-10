// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package iconfont installs the icon font ouija's buttons use: the Hack Nerd Font
// Mono, whole. On Linux it goes in the user's own font folder, with no
// administrator, and the system takes the icons from it wherever the font of a
// terminal lacks them; where ouija can set the font of the terminal (macOS,
// Windows), it is set. Both the installer and the workspace offer it.
package iconfont

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// The pinned release of Nerd Fonts, and the files of fontconfig. A font of the
// terminals' own is the one they draw the text with: the icons of the Hack Nerd
// Font Mono come in the size of its cells, which the small "Symbols Only" font, taken
// as a fallback, does not do (the ends of the buttons came out apart from them).
const (
	version = "v3.5.1"
	// symbolsFile is the font that an older ouija installed, a small one of just the
	// icons: still taken away by --remove-font.
	symbolsFile = "SymbolsNerdFontMono-Regular.ttf"
	// confEntry is the file of fontconfig that an older ouija took from the archive of
	// the Symbols Only font: still taken away by --remove-font.
	confEntry = "10-nerd-font-symbols.conf"
	// ouijaConf is the file of fontconfig that offers the Hack Nerd Font Mono for the
	// icons that the font of a terminal lacks, which a few terminals (Konsole) do not
	// look for otherwise.
	ouijaConf = "10-ouija-nerd-font.conf"
	maxBytes  = 16 << 20 // the largest file of the archive is 3 MB: anything near this is not it
)

const ouijaConfText = `<?xml version="1.0"?>
<!DOCTYPE fontconfig SYSTEM "urn:fontconfig:fonts.dtd">
<fontconfig>
  <!-- ouija: the icons that the font of a terminal lacks come from the Hack Nerd Font Mono -->
  <match target="pattern">
    <test name="family"><string>monospace</string></test>
    <edit name="family" mode="append"><string>Hack Nerd Font Mono</string></edit>
  </match>
</fontconfig>
`

// Folder is where the font goes for the user, with no administrator.
func Folder(goos, home, localAppData string) string {
	switch goos {
	case "darwin":
		return filepath.Join(home, "Library", "Fonts")
	case "windows":
		return filepath.Join(localAppData, "Microsoft", "Windows", "Fonts")
	}
	return filepath.Join(xdg("XDG_DATA_HOME", filepath.Join(home, ".local", "share")), "fonts", "ouija")
}

// xdg is the folder the environment variable names, when it is an absolute one
// (the rule of the XDG spec), and otherwise fallback.
func xdg(name, fallback string) string {
	if v := os.Getenv(name); filepath.IsAbs(v) {
		return v
	}
	return fallback
}

// confDir is where fontconfig reads the files of the user.
func confDir(home string) string {
	return filepath.Join(xdg("XDG_CONFIG_HOME", filepath.Join(home, ".config")), "fontconfig", "conf.d")
}

// fetch downloads the font archive to a file in dir, calling progress as
// bytes arrive, and checks it against the pinned checksum. It returns the file.
func fetch(ctx context.Context, url, sum, dir string, limit int64, onBytes func(done, total int64)) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	client := &http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(r *http.Request, _ []*http.Request) error {
		if r.URL.Scheme != "https" {
			return errors.New("redirected off HTTPS")
		}
		return nil
	}}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("download the font: %w (by hand: %s)", err, url)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download the font: %s (by hand: %s)", resp.Status, url)
	}
	f, err := os.CreateTemp(dir, "ouija-font-*.zip")
	if err != nil {
		return "", err
	}
	h := sha256.New()
	var done int64
	body := io.TeeReader(io.LimitReader(resp.Body, limit+1), io.MultiWriter(h, writerFunc(func(n int) {
		done += int64(n)
		if onBytes != nil {
			onBytes(done, resp.ContentLength)
		}
	})))
	n, err := io.Copy(f, body)
	if err = errors.Join(err, f.Close()); err == nil && n > limit {
		err = errors.New("larger than expected")
	}
	if err == nil {
		if got := hex.EncodeToString(h.Sum(nil)); got != sum {
			err = fmt.Errorf("checksum mismatch: got %s, want %s", got, sum)
		}
	}
	if err != nil {
		_ = os.Remove(f.Name())
		return "", fmt.Errorf("download the font: %w", err)
	}
	return f.Name(), nil
}

// writerFunc is a writer that only counts what passes.
type writerFunc func(n int)

func (w writerFunc) Write(p []byte) (int, error) { w(len(p)); return len(p), nil }

// unpackAs writes the archive's file name into folder as to, through a temporary
// name, and returns its path. The name inside the archive is never used as a path.
func unpackAs(archive, name, folder, to string) (string, error) {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return "", err
	}
	defer zr.Close()
	for _, e := range zr.File {
		if e.Name != name {
			continue
		}
		src, err := e.Open()
		if err != nil {
			return "", err
		}
		defer src.Close()
		if err := os.MkdirAll(folder, 0o755); err != nil {
			return "", err
		}
		tmp, err := os.CreateTemp(folder, ".ouija-font-*")
		if err != nil {
			return "", err
		}
		_, err = io.Copy(tmp, io.LimitReader(src, maxBytes))
		if err = errors.Join(err, tmp.Close()); err == nil {
			err = os.Chmod(tmp.Name(), 0o644)
		}
		dest := filepath.Join(folder, to)
		if err == nil {
			err = os.Rename(tmp.Name(), dest)
		}
		if err != nil {
			_ = os.Remove(tmp.Name())
			return "", err
		}
		return dest, nil
	}
	return "", fmt.Errorf("%s is not in the archive", name)
}

// installHack downloads, checks and puts the Hack Nerd Font Mono in the user's font
// folder, and on Linux tells fontconfig about it, for a terminal that takes the icons
// from the fonts of the machine.
func installHack(ctx context.Context, goos, home string, onBytes func(done, total int64)) error {
	folder := Folder(goos, home, os.Getenv("LOCALAPPDATA"))
	if _, err := putHack(ctx, folder, onBytes); err != nil {
		return err
	}
	if goos == "linux" {
		if conf := confDir(home); os.MkdirAll(conf, 0o755) == nil {
			_ = os.WriteFile(filepath.Join(conf, ouijaConf), []byte(ouijaConfText), 0o644)
		}
		// The cache is how fontconfig finds the font; a failure only means a new
		// terminal may need a moment, or a sign-out.
		_ = exec.CommandContext(ctx, "fc-cache", "-f", folder).Run()
	}
	return nil
}

// EnvLine is the line that tells ouija the terminal draws the icons, in the
// syntax of the shell.
func EnvLine(shell, value string) string {
	if strings.HasSuffix(shell, "/fish") {
		return "set -gx OUIJA_ICONS " + value
	}
	return "export OUIJA_ICONS=" + value
}

// TurnOn sets OUIJA_ICONS=nerd for the terminals opened from now on, where a
// terminal cannot be asked whether it draws the icons (macOS and Windows): the
// user's environment on Windows, through setWinEnv, and a line in the shell's rc
// file elsewhere. It returns where it was set.
func TurnOn(shell, home, goos string, setWinEnv func(name, value string) error) (string, error) {
	return Set(shell, home, goos, "nerd", setWinEnv)
}

// Set sets OUIJA_ICONS to value for the terminals opened from now on, as TurnOn
// does for nerd: plain is for a terminal that was found to draw squares.
func Set(shell, home, goos, value string, setWinEnv func(name, value string) error) (string, error) {
	if goos == "windows" {
		return "your user environment", setWinEnv("OUIJA_ICONS", value)
	}
	if home == "" {
		return "", errors.New("no home folder")
	}
	rc, _ := rcFile(shell, home, goos)
	line := EnvLine(shell, value)
	if data, err := os.ReadFile(rc); err == nil && strings.Contains(string(data), line) {
		return rc, nil
	}
	if err := os.MkdirAll(filepath.Dir(rc), 0o755); err != nil {
		return "", err
	}
	f, err := os.OpenFile(rc, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}
	_, err = fmt.Fprintf(f, "\n# ouija\n%s\n", line)
	return rc, errors.Join(err, f.Close())
}
