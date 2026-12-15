// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package update

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// release is a fake GitHub with one release, and an installed ouija to update.
// A "binary" is a file holding what `ouija version` would print.
type release struct {
	*Updater
	t        *testing.T
	files    map[string][]byte // what the release serves, by name
	requests []string
	// others are listed beside the release, with no files.
	others []map[string]any
	notes  string // of the release
	latest string
}

func newRelease(t *testing.T, system, latest string) *release {
	t.Helper()
	r := &release{t: t, files: map[string][]byte{}, latest: latest}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		r.requests = append(r.requests, req.URL.Path)
		if req.URL.Path == "/latest" {
			http.Redirect(w, req, "/releases/tag/v"+r.latest, http.StatusFound)
			return
		}
		if req.URL.Path == "/releases" {
			var assets []map[string]string
			for name := range r.files {
				assets = append(assets, map[string]string{
					"name": name, "browser_download_url": "https://" + req.Host + "/files/" + name,
				})
			}
			listing := append(slices.Clone(r.others), map[string]any{"tag_name": "v" + r.latest, "assets": assets, "body": r.notes})
			_ = json.NewEncoder(w).Encode(listing)
			return
		}
		data, ok := r.files[strings.TrimPrefix(req.URL.Path, "/files/")]
		if !ok {
			http.NotFound(w, req)
			return
		}
		_, _ = w.Write(data)
	}))
	t.Cleanup(server.Close)
	r.Updater = &Updater{
		current: "1.0.0", release: true, system: system, arch: "amd64",
		api: server.URL, page: server.URL + "/latest", client: server.Client(),
		verify: func(context.Context, string) (bool, error) { return true, nil },
		versionOf: func(_ context.Context, file string) (string, error) {
			b, err := os.ReadFile(file)
			if err != nil {
				return "", err
			}
			v, ok := strings.CutPrefix(string(b), "ouija ")
			if !ok {
				return "", errors.New("not ouija")
			}
			return v, nil
		},
	}
	dir := t.TempDir()
	r.executable = filepath.Join(dir, r.binary("ouija"))
	r.put("ouija", "ouija 1.0.0")
	r.put("ouija-mcp", "mcp 1.0.0")
	r.publish(latest, "ouija "+latest, "mcp "+latest)
	return r
}

// put writes an installed binary.
func (r *release) put(program, content string) {
	r.t.Helper()
	if err := os.WriteFile(filepath.Join(r.Dir(), r.binary(program)), []byte(content), 0o755); err != nil {
		r.t.Fatal(err)
	}
}

// publish serves the archive of a version, laid out as `make dist` does.
func (r *release) publish(version, ouija, mcp string) {
	r.t.Helper()
	dir := fmt.Sprintf("ouija_%s_%s_amd64", version, r.system)
	entries := map[string]string{dir + "/" + r.binary("ouija"): ouija, dir + "/" + r.binary("ouija-mcp"): mcp}
	var out bytes.Buffer
	name := dir + ".tar.gz"
	if r.system == "windows" {
		name = dir + ".zip"
		z := zip.NewWriter(&out)
		for entry, content := range entries {
			w, err := z.Create(entry)
			if err != nil {
				r.t.Fatal(err)
			}
			_, _ = w.Write([]byte(content))
		}
		if err := z.Close(); err != nil {
			r.t.Fatal(err)
		}
	} else {
		gz := gzip.NewWriter(&out)
		w := tar.NewWriter(gz)
		for entry, content := range entries {
			if err := w.WriteHeader(&tar.Header{Name: entry, Mode: 0o755, Size: int64(len(content))}); err != nil {
				r.t.Fatal(err)
			}
			_, _ = w.Write([]byte(content))
		}
		if err := errors.Join(w.Close(), gz.Close()); err != nil {
			r.t.Fatal(err)
		}
	}
	r.files[name] = out.Bytes()
	r.files["SHA256SUMS"] = fmt.Appendf(nil, "%x  %s\n", sha256.Sum256(out.Bytes()), name)
}

// installed is what the folder of the binaries holds: name → content.
func (r *release) installed() map[string]string {
	r.t.Helper()
	entries, err := os.ReadDir(r.Dir())
	if err != nil {
		r.t.Fatal(err)
	}
	got := map[string]string{}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(r.Dir(), e.Name()))
		if err != nil {
			r.t.Fatal(err)
		}
		got[e.Name()] = string(b)
	}
	return got
}

// holds checks that both binaries are at version, with nothing else beside
// them but what is kept for a rollback.
func (r *release) holds(version string) {
	r.t.Helper()
	got := r.installed()
	for name := range got {
		if strings.HasPrefix(name, previousPrefix) {
			delete(got, name)
		}
	}
	if len(got) != 2 || got[r.binary("ouija")] != "ouija "+version || got[r.binary("ouija-mcp")] != "mcp "+version {
		r.t.Fatalf("installed = %v; want both binaries at %s and nothing else", got, version)
	}
}

func (r *release) downloaded() bool {
	return slices.ContainsFunc(r.requests, func(p string) bool { return strings.HasPrefix(p, "/files/") })
}

func TestInstallReplacesBothBinaries(t *testing.T) {
	for _, system := range []string{"linux", "darwin", "windows"} {
		t.Run(system, func(t *testing.T) {
			r := newRelease(t, system, "1.1.0")
			latest, err := r.Latest(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			verified, err := r.Install(t.Context(), latest)
			if err != nil || !verified {
				t.Fatalf("Install = %v, %v; want verified", verified, err)
			}
			r.holds("1.1.0")
		})
	}
}

func TestInstallLeavesOuijaAloneWhenSomethingIsWrong(t *testing.T) {
	tests := []struct {
		name  string
		spoil func(*release)
		want  string
	}{
		{"checksum mismatch", func(r *release) {
			r.files["ouija_1.1.0_linux_amd64.tar.gz"] = append(r.files["ouija_1.1.0_linux_amd64.tar.gz"], 0)
		}, "checksum mismatch"},
		{"not in SHA256SUMS", func(r *release) { r.files["SHA256SUMS"] = []byte("abc  other.tar.gz\n") }, "not listed"},
		{"provenance refused", func(r *release) {
			r.verify = func(context.Context, string) (bool, error) { return false, errors.New("provenance check failed") }
		}, "provenance"},
		{"says another version", func(r *release) { r.publish("1.1.0", "ouija 0.0.1", "mcp 1.1.0") }, "says it is"},
		{"does not run", func(r *release) { r.publish("1.1.0", "garbage", "mcp 1.1.0") }, "does not run"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRelease(t, "linux", "1.1.0")
			tt.spoil(r)
			s, err := r.Check(t.Context(), Auto)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v; want %q", err, tt.want)
			}
			if s.Version != "1.1.0" || s.Installed || !strings.Contains(s.Problem, tt.want) {
				t.Errorf("status = %+v; want 1.1.0 not installed, and why", s)
			}
			r.holds("1.0.0")
		})
	}
}

func TestInstallReportsAnUnverifiedDownload(t *testing.T) {
	r := newRelease(t, "linux", "1.1.0")
	r.verify = func(context.Context, string) (bool, error) { return false, nil }
	latest, err := r.Latest(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if verified, err := r.Install(t.Context(), latest); err != nil || verified {
		t.Fatalf("Install = %v, %v; want installed and not verified", verified, err)
	}
	r.holds("1.1.0")
}

func TestCheck(t *testing.T) {
	available := Status{Version: "1.1.0"}
	ready := Status{Version: "1.1.0", Installed: true}
	tests := []struct {
		name     string
		mode     Mode
		latest   string
		setup    func(*release)
		want     Status
		onDisk   string
		download bool
	}{
		{name: "auto installs", mode: Auto, latest: "1.1.0", want: ready, onDisk: "1.1.0", download: true},
		{name: "notify only tells", mode: Notify, latest: "1.1.0", want: available, onDisk: "1.0.0"},
		{name: "up to date", mode: Auto, latest: "1.0.0", onDisk: "1.0.0"},
		{name: "never goes back", mode: Auto, latest: "0.9.0", onDisk: "1.0.0"},
		{name: "installed already", mode: Auto, latest: "1.1.0", onDisk: "1.1.0", want: ready,
			setup: func(r *release) { r.put("ouija", "ouija 1.1.0"); r.put("ouija-mcp", "mcp 1.1.0") }},
		{name: "newer than what is installed", mode: Auto, latest: "1.2.0", onDisk: "1.2.0", download: true,
			want:  Status{Version: "1.2.0", Installed: true},
			setup: func(r *release) { r.put("ouija", "ouija 1.1.0") }},
		{name: "an installed one stays on offer", mode: Notify, latest: "1.2.0", onDisk: "1.1.0", want: ready,
			setup: func(r *release) { r.put("ouija", "ouija 1.1.0") }},
		{name: "a build put over it stays", mode: Auto, latest: "1.1.0", onDisk: "1.0.0-3-gabc-dirty", want: available,
			setup: func(r *release) { r.put("ouija", "ouija 1.0.0-3-gabc-dirty") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRelease(t, "linux", tt.latest)
			if tt.setup != nil {
				tt.setup(r)
			}
			got, err := r.Check(t.Context(), tt.mode)
			if err != nil || got != tt.want {
				t.Fatalf("Check = %+v, %v; want %+v", got, err, tt.want)
			}
			if disk, _ := r.OnDisk(t.Context()); disk != tt.onDisk {
				t.Errorf("on disk = %q; want %q", disk, tt.onDisk)
			}
			if r.downloaded() != tt.download {
				t.Errorf("requests = %v; download = %v wanted", r.requests, tt.download)
			}
		})
	}
}

func TestCheckLooksForNothing(t *testing.T) {
	tests := []struct {
		name  string
		mode  Mode
		setup func(*release)
	}{
		{"off", Off, func(*release) {}},
		{"build from source", Auto, func(r *release) { r.release = false }},
		{"dirty version", Auto, func(r *release) { r.current = "1.0.0-3-gabc-dirty" }},
		{"renamed binary", Auto, func(r *release) { r.executable = filepath.Join(r.Dir(), "other") }},
		{"relative path", Auto, func(r *release) { r.executable = "ouija" }},
		{"unknown path", Auto, func(r *release) { r.executable = "" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRelease(t, "linux", "1.1.0")
			tt.setup(r)
			if s, err := r.Check(t.Context(), tt.mode); err != nil || s != (Status{}) || len(r.requests) != 0 {
				t.Fatalf("Check = %+v, %v with requests %v; want nothing at all", s, err, r.requests)
			}
		})
	}
}

func TestCheckAsksOnlyForTheTagWhenThatSettlesIt(t *testing.T) {
	r := newRelease(t, "linux", "1.0.0")
	if _, err := r.Check(t.Context(), Auto); err != nil || !slices.Equal(r.requests, []string{"/latest"}) {
		t.Fatalf("up to date: requests = %v, %v", r.requests, err)
	}
	r.latest = "1.1.0"
	r.publish("1.1.0", "ouija 1.1.0", "mcp 1.1.0")
	r.notes = "## Features\n* one thing"
	first, err := r.Check(t.Context(), Auto)
	if err != nil || !first.Installed {
		t.Fatalf("Check = %+v, %v", first, err)
	}
	r.requests = nil
	// Waiting for a restart, the releases are not read again.
	if s, err := r.Check(t.Context(), Auto); err != nil || s != first || !slices.Equal(r.requests, []string{"/latest"}) {
		t.Fatalf("Check = %+v, %v with requests %v; want %+v", s, err, r.requests, first)
	}
}

func TestCheckReadsTheReleasesWhenTheTagCannotBeTold(t *testing.T) {
	r := newRelease(t, "linux", "1.1.0")
	r.page = r.api + "/missing"
	if s, err := r.Check(t.Context(), Auto); err != nil || !s.Installed {
		t.Fatalf("Check = %+v, %v", s, err)
	}
}

func TestCheckKeepsOfferingWhatIsInstalledWhenTheNextFails(t *testing.T) {
	r := newRelease(t, "linux", "1.2.0")
	r.put("ouija", "ouija 1.1.0")
	r.verify = func(context.Context, string) (bool, error) { return false, errors.New("provenance check failed") }
	s, err := r.Check(t.Context(), Auto)
	if err == nil || s != (Status{Version: "1.1.0", Installed: true}) {
		t.Fatalf("Check = %+v, %v; want 1.1.0 still ready, and the error", s, err)
	}
}

func TestCheckOfflineStillTellsWhatIsInstalled(t *testing.T) {
	r := newRelease(t, "linux", "1.1.0")
	r.put("ouija", "ouija 1.1.0")
	r.api = "https://127.0.0.1:1"
	s, err := r.Check(t.Context(), Auto)
	if err == nil || s != (Status{Version: "1.1.0", Installed: true}) {
		t.Fatalf("Check = %+v, %v; want 1.1.0 ready, and the error", s, err)
	}
}

func TestInstallCleansWhatEarlierOnesLeft(t *testing.T) {
	r := newRelease(t, "windows", "1.1.0")
	r.put("ouija", "ouija 1.0.0")
	old := filepath.Join(r.Dir(), "ouija.exe"+oldMark+"1")
	stale := filepath.Join(r.Dir(), stagePrefix+"stale.exe")
	for _, f := range []string{old, stale} {
		if err := os.WriteFile(f, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	long := time.Now().Add(-2 * staleAfter)
	if err := os.Chtimes(stale, long, long); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Check(t.Context(), Auto); err != nil {
		t.Fatal(err)
	}
	r.holds("1.1.0")
}

func TestLatestNeedsARelease(t *testing.T) {
	tests := []struct {
		name  string
		spoil func(*release)
	}{
		{"no SHA256SUMS", func(r *release) { delete(r.files, "SHA256SUMS") }},
		{"no archive for this machine", func(r *release) { r.arch = "riscv64" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRelease(t, "linux", "1.1.0")
			tt.spoil(r)
			if s, err := r.Check(t.Context(), Auto); err == nil || s != (Status{}) || r.downloaded() {
				t.Fatalf("Check = %+v, %v; want only an error", s, err)
			}
		})
	}
	t.Run("a tag that is not vX.Y.Z", func(t *testing.T) {
		r := newRelease(t, "linux", "1.1.0-rc.1")
		if _, err := r.Latest(t.Context()); err == nil {
			t.Fatal("accepted")
		}
	})
}

func TestLatestSkipsWhatCannotBeInstalled(t *testing.T) {
	r := newRelease(t, "linux", "1.1.0")
	r.others = []map[string]any{
		{"tag_name": "v3.0.0", "prerelease": true},
		{"tag_name": "v2.0.0", "draft": true},
		{"tag_name": "v1.2.0"}, // CI is still building it
	}
	latest, err := r.Latest(t.Context())
	if err != nil || latest.Version != "1.1.0" || latest.Pending != "1.2.0" {
		t.Fatalf("Latest = %q pending %q, %v; want 1.1.0 pending 1.2.0", latest.Version, latest.Pending, err)
	}
	// The one that has files goes in, and the check asks to be done again soon.
	s, err := r.Check(t.Context(), Auto)
	if err == nil || !strings.Contains(err.Error(), "1.2.0") || s != (Status{Version: "1.1.0", Installed: true}) {
		t.Fatalf("Check = %+v, %v; want 1.1.0 ready and 1.2.0 awaited", s, err)
	}
	r.holds("1.1.0")
}

func TestPause(t *testing.T) {
	want := []time.Duration{every, retry, 2 * retry, 4 * retry, 8 * retry, every, every}
	for failures, d := range want {
		if got := pause(failures); got != d {
			t.Errorf("pause(%d) = %v; want %v", failures, got, d)
		}
	}
	if got := pause(1000); got != every {
		t.Errorf("pause(1000) = %v; want %v", got, every)
	}
}

func TestWatchLooksAgainSoonAfterAFailure(t *testing.T) {
	r := newRelease(t, "linux", "1.1.0")
	t.Setenv("OUIJA_UPDATE", "notify")
	t.Setenv("CI", "")
	check, stop := r.Watch()
	defer stop()
	api := r.api
	r.api = "https://127.0.0.1:1"
	for _, want := range []time.Duration{retry, 2 * retry} {
		if _, next := check(); next != want {
			t.Fatalf("after a failure: next in %v; want %v", next, want)
		}
	}
	r.api = api
	if _, next := check(); next != every {
		t.Fatalf("once it works: next in %v; want %v", next, every)
	}
}

// Each try at installing downloads the whole archive: one that keeps failing
// must not be tried as often as a look.
func TestWatchSpacesOutAnInstallationThatKeepsFailing(t *testing.T) {
	r := newRelease(t, "linux", "1.1.0")
	r.verify = func(context.Context, string) (bool, error) { return false, errors.New("provenance check failed") }
	t.Setenv("OUIJA_UPDATE", "auto")
	t.Setenv("CI", "")
	check, stop := r.Watch()
	defer stop()
	for _, want := range []time.Duration{15 * time.Minute, 30 * time.Minute, time.Hour, 2 * time.Hour, 4 * time.Hour, 4 * time.Hour} {
		if s, next := check(); next != want || s.Problem == "" {
			t.Fatalf("Check = %+v, next in %v; want the problem told and %v", s, next, want)
		}
	}
}

func TestOnlyHTTPS(t *testing.T) {
	r := newRelease(t, "linux", "1.1.0")
	if _, err := r.get(t.Context(), "http://example.com/x", "*/*"); err == nil {
		t.Error("a plain HTTP URL was requested")
	}
	req := httptest.NewRequest(http.MethodGet, "http://example.com/x", nil)
	if httpsOnly(req, nil) == nil {
		t.Error("a redirect off HTTPS was followed")
	}
}

func TestNewer(t *testing.T) {
	tests := []struct {
		a, b string
		want bool
	}{
		{"1.0.1", "1.0.0", true},
		{"1.10.0", "1.9.9", true},
		{"2.0.0", "1.99.99", true},
		{"1.0.0", "1.0.0", false},
		{"1.0.0", "1.0.1", false},
		{"1.1.0", "1.0.0-3-gabc", false},
		{"1.1.0-rc.1", "1.0.0", false},
		{"01.1.0", "1.0.0", false},
		{"1.1", "1.0.0", false},
	}
	for _, tt := range tests {
		if got := Newer(tt.a, tt.b); got != tt.want {
			t.Errorf("Newer(%q, %q) = %v; want %v", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestCurrentMode(t *testing.T) {
	tests := []struct {
		name, env, config string
		want              Mode
		fails             bool
	}{
		{name: "auto by default", want: Auto},
		{name: "config", config: `{"update":"off"}`, want: Off},
		{name: "environment over config", env: "notify", config: `{"update":"off"}`, want: Notify},
		{name: "a typo installs nothing", config: `{"update":"of"}`, want: Notify, fails: true},
		{name: "a broken config installs nothing", config: `{`, want: Notify, fails: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("AppData", home)
			t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
			t.Setenv("OUIJA_UPDATE", tt.env)
			if tt.config != "" {
				dir, err := os.UserConfigDir()
				if err != nil {
					t.Fatal(err)
				}
				file := filepath.Join(dir, "ouija", "config.json")
				if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, []byte(tt.config), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			got, err := CurrentMode()
			if got != tt.want || (err != nil) != tt.fails {
				t.Fatalf("CurrentMode = %q, %v; want %q, failing %v", got, err, tt.want, tt.fails)
			}
		})
	}
}

func TestWatchDoesNothingInCIOrOnceStopped(t *testing.T) {
	r := newRelease(t, "linux", "1.1.0")
	t.Setenv("OUIJA_UPDATE", "notify")
	t.Setenv("CI", "true")
	check, stop := r.Watch()
	if s, _ := check(); s != (Status{}) || len(r.requests) != 0 {
		t.Fatalf("in CI: %+v, requests %v", s, r.requests)
	}
	t.Setenv("CI", "")
	if s, _ := check(); s != (Status{Version: "1.1.0"}) {
		t.Fatalf("check = %+v; want 1.1.0 available", s)
	}
	stop()
	if s, _ := check(); s != (Status{}) {
		t.Fatalf("after stop: %+v", s)
	}
}

func TestAskVersion(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(asOuijaEnv, "1.2.3")
	if v, err := askVersion(t.Context(), self); err != nil || v != "1.2.3" {
		t.Fatalf("askVersion = %q, %v", v, err)
	}
}

// Without the mark, no published ouija would ever update itself.
// The tag that turns the check of a download off is for the update test alone.
func TestNoReleaseIsBuiltUnattested(t *testing.T) {
	for _, file := range []string{"Makefile", ".github/workflows/release.yml"} {
		b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(file)))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "ouija_unattested") {
			t.Errorf("%s builds with ouija_unattested", file)
		}
	}
	if !attested {
		t.Error("these tests were built with ouija_unattested")
	}
}

func TestDistMarksReleaseBuilds(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	makefile := string(b)
	if !strings.Contains(makefile, "-X $(VERSION_PKG).Release=true") {
		t.Error("the Makefile does not set version.Release")
	}
	if got := strings.Count(makefile, "-trimpath $(DIST_LDFLAGS)"); got != len(programs) {
		t.Errorf("`make dist` builds %d programs with DIST_LDFLAGS; want %d", got, len(programs))
	}
}
