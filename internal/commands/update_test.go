// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package commands

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/discorgento/ouija/internal/update"
)

type fakeUpdater struct {
	current, disk, latest string
	pending               string
	unmanaged             error
	verified              bool
	installed             int
}

func (f *fakeUpdater) Current() string                        { return f.current }
func (f *fakeUpdater) Dir() string                            { return "/bin" }
func (f *fakeUpdater) Managed() error                         { return f.unmanaged }
func (f *fakeUpdater) OnDisk(context.Context) (string, error) { return f.disk, nil }
func (f *fakeUpdater) Latest(context.Context) (update.Release, error) {
	return update.Release{Version: f.latest, Pending: f.pending}, nil
}
func (f *fakeUpdater) Install(context.Context, update.Release) (bool, error) {
	f.installed++
	return f.verified, nil
}

func (f *fakeUpdater) Rollback(context.Context) (string, string, error) {
	return f.disk, f.current, f.unmanaged
}

func TestRunRollback(t *testing.T) {
	var out bytes.Buffer
	if err := runRollback(t.Context(), &fakeUpdater{disk: "1.1.0", current: "1.0.0"}, &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"back to ouija 1.0.0 (was 1.1.0)", "1.1.0 is not installed on its own again"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output misses %q:\n%s", want, &out)
		}
	}
	nothing := errors.New("nothing kept")
	if err := runRollback(t.Context(), &fakeUpdater{unmanaged: nothing}, &out); !errors.Is(err, nothing) {
		t.Errorf("err = %v", err)
	}
}

func TestUpdateRefusesCheckWithRollback(t *testing.T) {
	if err := Update([]string{"--check", "--rollback"}); err == nil {
		t.Fatal("accepted")
	}
}

func TestRunUpdate(t *testing.T) {
	local := errors.New("not a release build")
	tests := []struct {
		name     string
		u        fakeUpdater
		check    bool
		want     []string
		installs int
		fails    bool
	}{
		{name: "installs", u: fakeUpdater{current: "1.0.0", disk: "1.0.0", latest: "1.1.0", verified: true},
			want: []string{"1.0.0 → 1.1.0", "provenance verified", "start it again"}, installs: 1},
		{name: "says when unverified", u: fakeUpdater{current: "1.0.0", disk: "1.0.0", latest: "1.1.0"},
			want: []string{"NOT verified"}, installs: 1},
		{name: "check only", u: fakeUpdater{current: "1.0.0", disk: "1.0.0", latest: "1.1.0"}, check: true,
			want: []string{"1.1.0 is available"}},
		{name: "up to date", u: fakeUpdater{current: "1.1.0", disk: "1.1.0", latest: "1.1.0"},
			want: []string{"1.1.0 is up to date"}},
		{name: "a release still being built",
			u:    fakeUpdater{current: "1.1.0", disk: "1.1.0", latest: "1.1.0", pending: "1.2.0"},
			want: []string{"1.2.0 is published", "1.1.0 is up to date"}},
		{name: "waiting for a restart", u: fakeUpdater{current: "1.0.0", disk: "1.1.0", latest: "1.1.0"},
			want: []string{"still 1.0.0"}},
		{name: "build from source", u: fakeUpdater{current: "1.0.0-dirty", latest: "1.1.0", unmanaged: local},
			fails: true},
		{name: "build from source, check", u: fakeUpdater{current: "1.0.0-dirty", latest: "1.1.0", unmanaged: local},
			check: true, want: []string{"latest release: ouija 1.1.0", "not a release build"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			err := runUpdate(t.Context(), &tt.u, tt.check, &out)
			if (err != nil) != tt.fails {
				t.Fatalf("err = %v; failing %v wanted", err, tt.fails)
			}
			for _, want := range tt.want {
				if !strings.Contains(out.String(), want) {
					t.Errorf("output misses %q:\n%s", want, &out)
				}
			}
			if tt.u.installed != tt.installs {
				t.Errorf("installed %d times; want %d", tt.u.installed, tt.installs)
			}
		})
	}
}

func TestUpdateEndsWithTheIconsHint(t *testing.T) {
	old := iconsHint
	defer func() { iconsHint = old }()
	iconsHint = func() string { return "new: sharper icons" }

	var out bytes.Buffer
	if err := runUpdate(t.Context(), &fakeUpdater{current: "1.0.0", disk: "1.0.0", latest: "1.1.0"}, false, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "new: sharper icons") {
		t.Errorf("the update does not say it:\n%s", &out)
	}
	out.Reset()
	if err := runRollback(t.Context(), &fakeUpdater{disk: "1.1.0", current: "1.0.0"}, &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "new: sharper icons") {
		t.Errorf("a rollback says it:\n%s", &out)
	}
}
