// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package update

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/discorgento/ouija/internal/atomicfile"
)

const (
	// noticeEvery spaces out the looks of the commands that end by telling about
	// a new release, and noticeTimeout is how long one may hold them.
	noticeEvery   = 24 * time.Hour
	noticeTimeout = 3 * time.Second
)

// seen is what the last such look found.
type seen struct {
	At      time.Time `json:"at"`
	Version string    `json:"version"`
}

// noticeCache is where it is remembered, or "" with no cache folder.
func noticeCache() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "ouija", "update.json")
}

// Notice is a line about a newer release, for a command to end with, or "". It
// is for those who never open the workspace, which keeps itself up to date: it
// installs nothing, and looks at most once a day.
func (u *Updater) Notice(ctx context.Context) string {
	if mode, _ := CurrentMode(); mode == Off || u.Managed() != nil || os.Getenv("CI") != "" || u.cache == "" {
		return ""
	}
	var last seen
	if b, err := os.ReadFile(u.cache); err == nil {
		_ = json.Unmarshal(b, &last) // a broken one is looked up again
	}
	if age := time.Since(last.At); age >= noticeEvery || age < 0 {
		ctx, cancel := context.WithTimeout(ctx, noticeTimeout)
		defer cancel()
		if latest, err := u.Latest(ctx); err == nil {
			last.Version = latest.Version
		}
		// A failed look counts too: offline, not every command waits for one.
		last.At = time.Now()
		if b, err := json.Marshal(last); err == nil && os.MkdirAll(filepath.Dir(u.cache), 0o700) == nil {
			_ = atomicfile.Write(u.cache, b, 0o600, false)
		}
	}
	if !Newer(last.Version, u.current) || u.passedOver(last.Version) {
		return ""
	}
	return fmt.Sprintf("ouija %s is out (running %s): `ouija update` installs it", last.Version, u.current)
}
