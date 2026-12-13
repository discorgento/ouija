// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package update

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	maxArchive = 200 << 20
	maxBinary  = 200 << 20
	maxSums    = 1 << 20
	sumsName   = "SHA256SUMS"
	// stagePrefix starts the name of a binary on its way in, and oldMark is in
	// the name of one that was moved aside.
	stagePrefix = ".ouija-new-"
	oldMark     = ".old-"
	// staleAfter is when a staged binary is taken to be left by a run that died.
	staleAfter     = time.Hour
	versionTimeout = 10 * time.Second
	verifyTimeout  = 2 * time.Minute
)

// programs are what a release ships, in the order they are replaced: ouija
// last, so that its version says whether both are in.
var programs = []string{"ouija-mcp", "ouija"}

// Install puts the binaries of r in place of the installed ones. It reports
// whether the build provenance of the download was verified; where it can be
// checked and fails, nothing is installed.
func (u *Updater) Install(ctx context.Context, r Release) (verified bool, err error) {
	if err := u.Managed(); err != nil {
		return false, err
	}
	if _, ok := parseVersion(r.Version); !ok {
		return false, fmt.Errorf("%q is not a release version", r.Version)
	}
	u.cleanUp()

	name := u.archiveName(r.Version)
	// The folder inside the archive has its name.
	dir := strings.TrimSuffix(strings.TrimSuffix(name, ".tar.gz"), ".zip")
	archiveURL, sumsURL := r.assets[name], r.assets[sumsName]
	if archiveURL == "" || sumsURL == "" {
		return false, fmt.Errorf("release %s has no %s or no %s", r.Version, name, sumsName)
	}

	tmp, err := os.MkdirTemp("", "ouija-update-*")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(tmp)
	archive := filepath.Join(tmp, name)
	if err := u.download(ctx, archiveURL, archive); err != nil {
		return false, fmt.Errorf("download %s: %w", name, err)
	}
	if err := u.checkSum(ctx, sumsURL, name, archive); err != nil {
		return false, err
	}
	if verified, err = u.verify(ctx, archive); err != nil {
		return false, err
	}

	staged := map[string]string{} // program → the file it waits in
	defer func() {
		for _, file := range staged {
			_ = os.Remove(file) // gone already once it is in place
		}
	}()
	for _, program := range programs {
		file, err := u.stage(archive, path.Join(dir, u.binary(program)))
		if err != nil {
			return false, fmt.Errorf("extract %s: %w", program, err)
		}
		staged[program] = file
	}
	// What goes over the working binary must run here.
	got, err := u.versionOf(ctx, staged["ouija"])
	if err != nil {
		return false, fmt.Errorf("the downloaded ouija does not run: %w", err)
	}
	if got != r.Version {
		return false, fmt.Errorf("the downloaded ouija says it is %q, not %s", got, r.Version)
	}
	// One at a time: `ouija update` may run beside an open ouija.
	release, err := u.lockBinaries(ctx)
	if err != nil {
		return false, err
	}
	defer release()
	// Past here nothing waits on ctx: both binaries go in, or ouija stays.
	if err := ctx.Err(); err != nil {
		return false, err
	}
	// Installing again what is installed, as `ouija update` beside an open
	// ouija may, must not lose the version a rollback goes back to.
	if disk, err := u.OnDisk(ctx); err != nil || disk != r.Version {
		if err := u.keepPrevious(); err != nil {
			return false, err
		}
	}
	for _, program := range programs {
		if err := u.replace(staged[program], u.beside(u.binary(program))); err != nil {
			return false, fmt.Errorf("install %s: %w", program, err)
		}
	}
	return verified, u.unrestrain()
}

// download writes what url holds to the file at to.
func (u *Updater) download(ctx context.Context, url, to string) error {
	body, total, err := u.getSized(ctx, url, "application/octet-stream")
	if err != nil {
		return err
	}
	defer body.Close()
	f, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	var dst io.Writer = f
	if u.progress != nil {
		dst = &counting{w: f, total: total, on: u.progress}
	}
	return errors.Join(copyAtMost(dst, body, maxArchive), f.Close())
}

// copyAtMost copies src to dst, failing on one longer than limit.
func copyAtMost(dst io.Writer, src io.Reader, limit int64) error {
	n, err := io.Copy(dst, io.LimitReader(src, limit+1))
	if err == nil && n > limit {
		err = fmt.Errorf("larger than %d bytes", limit)
	}
	return err
}

// checkSum compares the archive with its line of the release's SHA256SUMS.
func (u *Updater) checkSum(ctx context.Context, sumsURL, name, archive string) error {
	body, err := u.get(ctx, sumsURL, "application/octet-stream")
	if err != nil {
		return fmt.Errorf("download SHA256SUMS: %w", err)
	}
	defer body.Close()
	sums, err := io.ReadAll(io.LimitReader(body, maxSums))
	if err != nil {
		return fmt.Errorf("download SHA256SUMS: %w", err)
	}
	want := ""
	for lines := bufio.NewScanner(bytes.NewReader(sums)); lines.Scan() && want == ""; {
		if f := strings.Fields(lines.Text()); len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			want = strings.ToLower(f[0])
		}
	}
	if want == "" {
		return fmt.Errorf("%s is not listed in SHA256SUMS", name)
	}
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != want {
		return fmt.Errorf("checksum mismatch for %s: got %s, want %s", name, got, want)
	}
	return nil
}

// stage writes the archive's entry to a staged file. The destination is ouija's
// own choice: no name in the archive says where anything is written.
func (u *Updater) stage(archive, entry string) (string, error) {
	read := readTar
	if strings.HasSuffix(archive, ".zip") {
		read = readZip
	}
	return u.staged(func(w io.Writer) error {
		return read(archive, entry, func(r io.Reader) error { return copyAtMost(w, r, maxBinary) })
	})
}

// staged makes an executable file beside the binaries, on the same file system,
// with what write puts in it, and returns its path.
func (u *Updater) staged(write func(io.Writer) error) (file string, err error) {
	pattern := stagePrefix + "*"
	if u.system == "windows" {
		pattern += ".exe"
	}
	f, err := os.CreateTemp(u.Dir(), pattern)
	if err != nil {
		return "", err
	}
	defer func() {
		err = errors.Join(err, f.Close())
		if err != nil {
			_ = os.Remove(f.Name())
			file = ""
		}
	}()
	if err := write(f); err != nil {
		return "", err
	}
	if err := f.Chmod(0o755); err != nil && u.system != "windows" {
		return "", err
	}
	return f.Name(), f.Sync()
}

// readTar hands the regular file called entry in a .tar.gz to use.
func readTar(archive, entry string, use func(io.Reader) error) error {
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	for r := tar.NewReader(gz); ; {
		h, err := r.Next()
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("no %s in the archive", entry)
		}
		if err != nil {
			return err
		}
		if h.Typeflag == tar.TypeReg && path.Clean(h.Name) == entry {
			return use(r)
		}
	}
}

// readZip is readTar for a .zip.
func readZip(archive, entry string, use func(io.Reader) error) error {
	z, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer z.Close()
	for _, file := range z.File {
		if !file.Mode().IsRegular() || path.Clean(file.Name) != entry {
			continue
		}
		r, err := file.Open()
		if err != nil {
			return err
		}
		defer r.Close()
		return use(r)
	}
	return fmt.Errorf("no %s in the archive", entry)
}

// replace puts the staged file at target. Elsewhere than Windows a rename does
// it in one step. Windows does not let a running program be written over, but
// does let it be renamed: it is moved aside, and removed once it can be.
func (u *Updater) replace(staged, target string) error {
	if u.system != "windows" {
		return os.Rename(staged, target)
	}
	old := fmt.Sprintf("%s%s%d", target, oldMark, time.Now().UnixNano())
	if err := os.Rename(target, old); errors.Is(err, fs.ErrNotExist) {
		old = ""
	} else if err != nil {
		return err
	}
	if err := os.Rename(staged, target); err != nil {
		if old != "" {
			err = errors.Join(err, os.Rename(old, target))
		}
		return err
	}
	if old != "" {
		_ = os.Remove(old) // fails while it runs; cleanUp gets it later
	}
	return nil
}

// cleanUp removes what earlier updates left beside the binaries.
func (u *Updater) cleanUp() {
	entries, err := os.ReadDir(u.Dir())
	if err != nil {
		return
	}
	for _, e := range entries {
		name := e.Name()
		remove := false
		for _, program := range programs {
			remove = remove || strings.HasPrefix(name, u.binary(program)+oldMark) ||
				strings.HasPrefix(name, previousPrefix+u.binary(program)+oldMark)
		}
		if strings.HasPrefix(name, stagePrefix) {
			info, err := e.Info()
			// A recent one may be another run's, still at work.
			remove = err == nil && time.Since(info.ModTime()) > staleAfter
		}
		if remove {
			_ = os.Remove(filepath.Join(u.Dir(), name))
		}
	}
}

// askVersion runs `<path> version` and returns the version it prints.
func askVersion(ctx context.Context, file string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, versionTimeout)
	defer cancel()
	var out []byte
	var err error
	// A file just written can be "busy" for a moment, while a program started
	// meanwhile still holds the descriptor it inherited (golang/go#22315).
	for range 20 {
		out, err = exec.CommandContext(ctx, file, "version").Output()
		if !errors.Is(err, syscall.ETXTBSY) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err != nil {
		return "", err
	}
	v, ok := strings.CutPrefix(strings.TrimSpace(string(out)), "ouija ")
	if !ok {
		return "", fmt.Errorf("%s does not answer as ouija", file)
	}
	return v, nil
}

// ghProvenance checks, with the GitHub CLI, that the release workflow built the
// archive from main, as the install scripts do. Without a `gh` that is logged
// in it reports that it could not check; with one, a failed check is an error.
func ghProvenance(ctx context.Context, archive string) (bool, error) {
	gh, err := exec.LookPath("gh")
	if err != nil {
		return false, nil
	}
	ctx, cancel := context.WithTimeout(ctx, verifyTimeout)
	defer cancel()
	if os.Getenv("GH_TOKEN") == "" && os.Getenv("GITHUB_TOKEN") == "" {
		// Reads the stored login without the network: a failed connection must
		// not pass for being logged out. The token it prints is discarded.
		if err := exec.CommandContext(ctx, gh, "auth", "token").Run(); err != nil {
			return false, ctx.Err()
		}
	}
	cmd := exec.CommandContext(ctx, gh, "attestation", "verify", archive, "--repo", repo,
		"--signer-workflow", repo+"/.github/workflows/release.yml", "--source-ref", "refs/heads/main")
	cmd.Dir = filepath.Dir(archive) // not in whatever repository ouija runs in
	if out, err := cmd.CombinedOutput(); err != nil {
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		return false, fmt.Errorf("provenance check failed, not installed: %w: %s",
			err, strings.Join(lines[max(len(lines)-3, 0):], " "))
	}
	return true, nil
}

// OnProgress sets what is told how much of the archive has come down, and of
// how much (total is -1 when the server does not say).
func (u *Updater) OnProgress(f func(done, total int64)) { u.progress = f }

// counting is a writer that reports how much went through it.
type counting struct {
	w     io.Writer
	done  int64
	total int64
	on    func(done, total int64)
}

func (c *counting) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.done += int64(n)
	c.on(c.done, c.total)
	return n, err
}
