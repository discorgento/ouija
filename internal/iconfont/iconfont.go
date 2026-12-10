// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package iconfont installs the icon font ouija's buttons use: Nerd Fonts'
// "Symbols Only", a font of nothing but the icons. It goes in the user's own
// font folder, with no administrator, and the system takes the icons from it
// wherever the font of a terminal lacks them. Both the installer and the
// workspace offer it.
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

// The icon font: Nerd Fonts' "Symbols Only", a font of nothing but the icons.
// Installed beside the user's own fonts, the system takes the icons from it
// wherever the font of a terminal lacks them, so nobody has to change their
// terminal's font. It is pinned to one release and its checksum, so what is
// downloaded is what was reviewed.
const (
	confEntry = "10-nerd-font-symbols.conf"
	version   = "v3.5.1"
	URL       = "https://github.com/ryanoasis/nerd-fonts/releases/download/" + version + "/NerdFontsSymbolsOnly.zip"
	SHA256    = "fdca3682534f6f65e1ccb2345b0362ccf67d9b8eca7c8025330946e93e2473bc"
	entry     = "SymbolsNerdFontMono-Regular.ttf"
	maxBytes  = 16 << 20 // the archive is 3 MB: anything near this is not it
)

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

// unpack writes the one font file of the archive into folder, through a
// temporary name, and returns its path. The name inside the archive is never
// used as a path.
func unpack(archive, folder string) (string, error) { return unpackAs(archive, entry, folder, entry) }

// unpackAs writes the archive's file name into folder as to.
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

// Install downloads, checks and puts the icon font in the user's font
// folder, and tells the system about it. It returns the installed file.
func Install(ctx context.Context, goos, home string, onBytes func(done, total int64)) (string, error) {
	folder := Folder(goos, home, os.Getenv("LOCALAPPDATA"))
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return "", err
	}
	archive, err := fetch(ctx, URL, SHA256, os.TempDir(), maxBytes, onBytes)
	if err != nil {
		return "", err
	}
	defer os.Remove(archive)
	_, had := os.Stat(filepath.Join(folder, entry))
	file, err := unpack(archive, folder)
	if err != nil {
		return "", fmt.Errorf("install the font: %w", err)
	}
	if err := claim(folder, entry, had == nil); err != nil {
		return "", err
	}
	switch goos {
	case "windows":
		err = registerUserFont(file, "Symbols Nerd Font Mono")
	case "linux":
		// The cache is how fontconfig finds the font; a failure only means a
		// new terminal may need a moment, or a sign-out.
		// The conf makes fontconfig offer this font for the icons that the
		// font of a terminal lacks, which a few terminals (Konsole) do not
		// look for otherwise.
		if conf := confDir(home); os.MkdirAll(conf, 0o755) == nil {
			_, _ = unpackAs(archive, confEntry, conf, confEntry)
		}
		_ = exec.CommandContext(ctx, "fc-cache", "-f", folder).Run()
	}
	return file, err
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
