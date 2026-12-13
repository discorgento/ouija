// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package update

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/discorgento/ouija/internal/atomicfile"
	"github.com/discorgento/ouija/internal/filelock"
)

// What is kept beside the binaries about what not to install on its own.
const (
	// pinFile is written by the install scripts when they are asked for a given
	// version: new releases are then only told about.
	pinFile = ".ouija-pin"
	// skipFile holds the version a rollback left: neither it nor an earlier one
	// is installed or told about on its own.
	skipFile = ".ouija-skip"
	// previousPrefix starts the name of a binary the last update replaced.
	previousPrefix = ".previous-"
)

func (u *Updater) beside(name string) string { return filepath.Join(u.Dir(), name) }

// previous is where the binary a program had before the last update is kept.
func (u *Updater) previous(program string) string {
	return u.beside(previousPrefix + u.binary(program))
}

// pinned reports whether the install scripts left ouija on a chosen version.
func (u *Updater) pinned() bool {
	_, err := os.Stat(u.beside(pinFile))
	// What cannot be told is taken as pinned: that installs nothing.
	return !errors.Is(err, fs.ErrNotExist)
}

// skipped is the version a rollback left, or "".
func (u *Updater) skipped() string {
	b, err := os.ReadFile(u.beside(skipFile))
	if err != nil {
		return ""
	}
	v := strings.TrimSpace(string(b))
	if _, ok := parseVersion(v); !ok {
		return ""
	}
	return v
}

// passedOver reports whether version is one a rollback said to leave alone.
func (u *Updater) passedOver(version string) bool {
	skipped := u.skipped()
	return skipped != "" && !Newer(version, skipped)
}

// unrestrain forgets the pin and the rollback, once a release is installed.
func (u *Updater) unrestrain() error {
	var errs []error
	for _, name := range []string{pinFile, skipFile} {
		if err := os.Remove(u.beside(name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// Restraint says what keeps this ouija from installing releases on its own,
// beyond its mode, or "".
func (u *Updater) Restraint() string {
	var why []string
	if u.pinned() {
		why = append(why, "a version was chosen with the install script: new ones are only told about")
	}
	if v := u.skipped(); v != "" {
		why = append(why, "rolled back from "+v+": only a later release is installed")
	}
	return strings.Join(why, "; ")
}

// copyOver puts a copy of the file at from in place of the one at to.
func (u *Updater) copyOver(from, to string) error {
	src, err := os.Open(from)
	if err != nil {
		return err
	}
	defer src.Close()
	file, err := u.staged(func(w io.Writer) error { return copyAtMost(w, src, maxBinary) })
	if err != nil {
		return err
	}
	if err := u.replace(file, to); err != nil {
		_ = os.Remove(file)
		return err
	}
	return nil
}

// lockWait bounds the wait for another to be done with the binaries, which
// takes it moments.
const lockWait = time.Minute

// lockBinaries keeps any other ouija of this user from changing the installed
// binaries until release is called. Where it cannot lock, as with no cache
// folder, the change goes ahead.
func (u *Updater) lockBinaries(ctx context.Context) (release func(), err error) {
	free := func() {}
	if u.cache == "" || os.MkdirAll(filepath.Dir(u.cache), 0o700) != nil {
		return free, nil
	}
	f, err := os.OpenFile(filepath.Join(filepath.Dir(u.cache), "update.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return free, nil
	}
	ctx, cancel := context.WithTimeout(ctx, lockWait)
	defer cancel()
	for {
		if err := filelock.Try(f); !errors.Is(err, filelock.ErrHeld) {
			return func() { _ = f.Close() }, nil
		}
		select {
		case <-ctx.Done():
			_ = f.Close()
			return nil, fmt.Errorf("another ouija is changing the installed binaries: %w", ctx.Err())
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// keepPrevious copies the installed binaries aside, for a rollback.
func (u *Updater) keepPrevious() error {
	for _, program := range programs {
		err := u.copyOver(u.beside(u.binary(program)), u.previous(program))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("keep the current %s: %w", program, err)
		}
	}
	return nil
}

// Rollback puts back the binaries the last update replaced, and keeps the
// version it leaves from being installed on its own again. It returns the
// version it left and the one it brought back.
func (u *Updater) Rollback(ctx context.Context) (from, to string, err error) {
	if err := u.Managed(); err != nil {
		return "", "", err
	}
	if _, err := os.Stat(u.previous("ouija")); err != nil {
		return "", "", fmt.Errorf("no earlier version is kept in %s: an update keeps the one it replaces", u.Dir())
	}
	to, err = u.versionOf(ctx, u.previous("ouija"))
	if err != nil {
		return "", "", fmt.Errorf("the version kept does not run: %w", err)
	}
	// A binary too broken to say is still the one to leave.
	if from, err = u.OnDisk(ctx); err != nil {
		from = u.current
	}
	if from == to {
		return "", "", fmt.Errorf("ouija %s, the version kept, is the one installed", to)
	}
	release, err := u.lockBinaries(ctx)
	if err != nil {
		return "", "", err
	}
	defer release()
	// First, so that an open ouija does not bring it back meanwhile.
	if err := atomicfile.Write(u.beside(skipFile), []byte(from+"\n"), 0o644, false); err != nil {
		return "", "", err
	}
	for _, program := range programs {
		err := u.copyOver(u.previous(program), u.beside(u.binary(program)))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return "", "", fmt.Errorf("put back %s: %w", program, err)
		}
	}
	return from, to, nil
}
