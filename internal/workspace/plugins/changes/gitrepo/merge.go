// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package gitrepo

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
)

// ErrConflicts is a merge that stopped because the branches changed the same
// lines. Nothing is lost: it is solved and committed, or it is aborted.
var ErrConflicts = errors.New("the merge stopped on conflicts")

// merging reports whether a merge waits to be finished.
func merging(root string) bool {
	_, _, err := run(root, "", false, "rev-parse", "-q", "--verify", "MERGE_HEAD")
	return err == nil
}

// Merge brings a branch into the one the repository is on, with the message git
// makes, and never opens an editor. When the branches clash it stops, leaves the
// conflicts in the files, and says so with ErrConflicts.
func Merge(root string, b Branch) error {
	switch {
	case b.Current:
		return errors.New("that is the branch you are on")
	case merging(root):
		return errors.New("finish or abort the merge in progress first")
	}
	if err := checkName(root, b.Name); err != nil {
		return err
	}
	err := act(root, "", "merge", "--no-edit", b.Name)
	if err != nil && merging(root) {
		return ErrConflicts
	}
	return err
}

// AbortMerge gives the repository back as it was before the merge.
func AbortMerge(root string) error {
	if !merging(root) {
		return errors.New("there is no merge to abort")
	}
	return act(root, "", "merge", "--abort")
}

// hasMarks reports whether a file still has the lines git writes where two
// branches clash. It reads no more than a file of ordinary size.
func hasMarks(root, path string) bool {
	full := filepath.Join(root, filepath.FromSlash(path))
	// Only a regular file is opened, as newFile does: a link leads elsewhere,
	// and opening a pipe would wait for ever.
	if info, err := os.Lstat(full); err != nil || !info.Mode().IsRegular() {
		return false // a file taken away, or not one, has none
	}
	f, err := os.Open(full)
	if err != nil {
		return false
	}
	defer f.Close()
	data, _ := io.ReadAll(io.LimitReader(f, maxOut))
	data = append([]byte("\n"), data...)
	return bytes.Contains(data, []byte("\n<<<<<<< ")) || bytes.Contains(data, []byte("\n>>>>>>> "))
}
