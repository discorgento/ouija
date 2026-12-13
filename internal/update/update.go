// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Package update keeps an installed ouija on the latest release: it finds the
// release on GitHub, checks the download as the install scripts do and puts the
// new binaries over the old ones. A running ouija keeps its version until it is
// started again.
//
// Only the binaries a release publishes update themselves. A build from source
// is the user's to update.
package update

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/sigstore/sigstore-go/pkg/root"

	"github.com/discorgento/ouija/internal/ouijaconfig"
	"github.com/discorgento/ouija/internal/version"
)

const (
	repo = "discorgento/ouija"
	// apiURL is the repository in GitHub's API.
	apiURL = "https://api.github.com/repos/" + repo
	// latestURL redirects to the latest release. It is not part of the API, so
	// asking it costs no body and none of the API's hourly allowance.
	latestURL = "https://github.com/" + repo + "/releases/latest"
	// listed is how many of the latest releases are looked through for one with
	// files, as the install scripts do.
	listed = 10
	// maxListing bounds the description of the releases read from the API.
	maxListing = 4 << 20
	// requestTimeout bounds one request, the download of an archive included.
	requestTimeout = 5 * time.Minute
	maxRedirects   = 10
)

// Mode is what ouija does about a new release on its own.
type Mode string

const (
	Auto   Mode = "auto"   // installs it
	Notify Mode = "notify" // tells about it
	Off    Mode = "off"    // does not look for it
)

// CurrentMode is the mode in force: OUIJA_UPDATE, then "update" of the global
// config, then Auto. A project's config has no say. When the user's choice
// cannot be told, it is Notify, which installs nothing, with the reason.
func CurrentMode() (Mode, error) {
	if v := os.Getenv("OUIJA_UPDATE"); v != "" {
		return parseMode("OUIJA_UPDATE", v)
	}
	cfg, err := ouijaconfig.Load()
	if err != nil {
		return Notify, err
	}
	if cfg == nil || cfg.Update == "" {
		return Auto, nil
	}
	return parseMode(`"update" in the config`, cfg.Update)
}

func parseMode(from, value string) (Mode, error) {
	switch m := Mode(strings.ToLower(strings.TrimSpace(value))); m {
	case Auto, Notify, Off:
		return m, nil
	}
	return Notify, fmt.Errorf("%s is %q: want auto, notify or off", from, value)
}

// Updater updates one installed ouija.
type Updater struct {
	current    string // the running version
	release    bool   // the running binary is one a release published
	executable string // where it is, links resolved
	cache      string // where Notice remembers what it saw
	system     string // its GOOS
	arch       string // its GOARCH
	api        string
	page       string // redirects to the latest release
	client     *http.Client
	// kept is the release Check last read, reused while it is still the latest.
	kept Release
	// verify checks who built an archive, reporting whether it did.
	verify func(ctx context.Context, archive string) (bool, error)
	// roots are the keys an attestation is checked against.
	roots func(ctx context.Context) (*root.TrustedRoot, error)
	// versionOf is the version the ouija at path says it is.
	versionOf func(ctx context.Context, path string) (string, error)
	// progress is told how much of the archive has come down.
	progress func(done, total int64)
}

// New is the updater of the running binary. Call it at startup: the path of a
// binary replaced later is no longer sure to be told.
func New() *Updater {
	exe, err := os.Executable()
	if err != nil {
		exe = ""
	} else if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	u := &Updater{
		current:    version.Version,
		release:    version.Release == "true",
		executable: exe,
		cache:      noticeCache(),
		system:     runtime.GOOS,
		arch:       runtime.GOARCH,
		api:        apiURL,
		page:       latestURL,
		client:     &http.Client{Timeout: requestTimeout, CheckRedirect: httpsOnly},
		versionOf:  askVersion,
	}
	u.roots = u.trustedRoot
	u.verify = u.checkProvenance
	if !attested {
		u.verify = func(context.Context, string) (bool, error) { return false, nil }
	}
	return u
}

// httpsOnly follows redirects, but never off HTTPS.
func httpsOnly(req *http.Request, via []*http.Request) error {
	if req.URL.Scheme != "https" {
		return fmt.Errorf("refusing a redirect to %s", req.URL.Redacted())
	}
	if len(via) >= maxRedirects {
		return errors.New("too many redirects")
	}
	return nil
}

// Current is the running version.
func (u *Updater) Current() string { return u.current }

// Executable is where the running binary is, which an update keeps.
func (u *Updater) Executable() string { return u.executable }

// Dir is the folder of the binaries.
func (u *Updater) Dir() string { return filepath.Dir(u.executable) }

// Managed says why this ouija is not one to be updated, or nil when it is.
func (u *Updater) Managed() error {
	if _, ok := parseVersion(u.current); !u.release || !ok {
		return fmt.Errorf("ouija %s is not a release build: update it the way it was installed "+
			"(from a checkout: `git pull && make install`), or install a release with the install script", u.current)
	}
	// A relative path would be looked up on PATH to be run, and written to
	// under whatever the working directory is.
	if !filepath.IsAbs(u.executable) || filepath.Base(u.executable) != u.binary("ouija") {
		return fmt.Errorf("the running binary (%q) is not an installed %s", u.executable, u.binary("ouija"))
	}
	return nil
}

// binary is the file name of a program on the updater's system.
func (u *Updater) binary(name string) string {
	if u.system == "windows" {
		return name + ".exe"
	}
	return name
}

// writable reports whether files can be put in the folder of the binaries.
func (u *Updater) writable() bool {
	f, err := os.CreateTemp(u.Dir(), stagePrefix+"*")
	if err != nil {
		return false
	}
	_ = f.Close()
	return os.Remove(f.Name()) == nil
}

// Release is a published version and its files.
type Release struct {
	Version string
	// Pending is a later version that has no files for this machine yet, or "".
	Pending string
	changes map[string][]string // what each listed release brought, by version
	assets  map[string]string   // name → download URL
}

// archiveName is what the release pipeline calls this machine's archive of a
// version (`make dist`).
func (u *Updater) archiveName(version string) string {
	ext := ".tar.gz"
	if u.system == "windows" {
		ext = ".zip"
	}
	return fmt.Sprintf("ouija_%s_%s_%s%s", version, u.system, u.arch, ext)
}

// Latest is the newest release, pre-releases aside, that has this machine's
// files. A release is published minutes before CI attaches them, and one whose
// build failed never gets them.
func (u *Updater) Latest(ctx context.Context) (Release, error) {
	body, err := u.get(ctx, fmt.Sprintf("%s/releases?per_page=%d", u.api, listed), "application/vnd.github+json")
	if err != nil {
		return Release{}, fmt.Errorf("look for the latest release: %w", err)
	}
	defer body.Close()
	var releases []struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
		Notes      string `json:"body"`
		Assets     []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(body, maxListing)).Decode(&releases); err != nil {
		return Release{}, fmt.Errorf("read the releases: %w", err)
	}
	var best Release
	newest := ""
	changes := map[string][]string{} // by version
	for _, listed := range releases {
		r := Release{Version: strings.TrimPrefix(listed.Tag, "v"), assets: map[string]string{}}
		// The version names files and is shown on the terminal.
		if _, ok := parseVersion(r.Version); !ok || listed.Draft || listed.Prerelease {
			continue
		}
		if newest == "" || Newer(r.Version, newest) {
			newest = r.Version
		}
		changes[r.Version] = highlights(listed.Notes)
		for _, a := range listed.Assets {
			r.assets[a.Name] = a.URL
		}
		if r.assets[u.archiveName(r.Version)] == "" || r.assets[sumsName] == "" {
			continue
		}
		if best.Version == "" || Newer(r.Version, best.Version) {
			best = r
		}
	}
	if best.Version == "" {
		return Release{}, fmt.Errorf("no recent release has %s_%s files and %s", u.system, u.arch, sumsName)
	}
	if Newer(newest, best.Version) {
		best.Pending = newest
	}
	best.changes = changes
	return best, nil
}

// latestTag is the version of the latest release, as the redirect of its page
// names it, or "" when that cannot be told.
func (u *Updater) latestTag(ctx context.Context) string {
	if !strings.HasPrefix(u.page, "https://") {
		return ""
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, u.page, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "ouija/"+u.current)
	client := *u.client
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	_ = resp.Body.Close()
	to, err := resp.Location()
	if err != nil {
		return ""
	}
	_, tag, _ := strings.Cut(to.Path, "/releases/tag/v")
	if _, ok := parseVersion(tag); !ok {
		return ""
	}
	return tag
}

// since joins the changes of the releases after the running one, up to the
// version to, the newest first.
func (u *Updater) since(changes map[string][]string, to string) string {
	versions := slices.SortedFunc(maps.Keys(changes), func(a, b string) int {
		if Newer(a, b) {
			return -1
		}
		return 1
	})
	var list []string
	for _, v := range versions {
		if Newer(v, u.current) && !Newer(v, to) {
			list = append(list, changes[v]...)
		}
	}
	return strings.Join(list[:min(len(list), maxHighlights)], "\n")
}

// get requests an HTTPS URL and returns the body of a successful answer.
func (u *Updater) get(ctx context.Context, url, accept string) (io.ReadCloser, error) {
	body, _, err := u.getSized(ctx, url, accept)
	return body, err
}

// getSized is get that also says how long the body is (-1 when not told).
func (u *Updater) getSized(ctx context.Context, url, accept string) (io.ReadCloser, int64, error) {
	if !strings.HasPrefix(url, "https://") {
		return nil, 0, fmt.Errorf("refusing %q: not an HTTPS URL", url)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("User-Agent", "ouija/"+u.current)
	req.Header.Set("Accept", accept)
	resp, err := u.client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, 0, fmt.Errorf("%s answered %s", req.URL.Host, resp.Status)
	}
	return resp.Body, resp.ContentLength, nil
}

// parseVersion reads a plain release version, "X.Y.Z". A build from source or
// a pre-release says more, and is not one.
func parseVersion(s string) (v [3]int, ok bool) {
	parts := strings.Split(s, ".")
	if len(parts) != len(v) {
		return v, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || strconv.Itoa(n) != p {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

// Newer reports whether a is a later release than b. Neither is when one of the
// two is not a release version.
func Newer(a, b string) bool {
	x, okA := parseVersion(a)
	y, okB := parseVersion(b)
	if !okA || !okB {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}

// OnDisk is the version of the installed binary, which an update leaves ahead
// of the running one until ouija is started again.
func (u *Updater) OnDisk(ctx context.Context) (string, error) {
	return u.versionOf(ctx, u.executable)
}

// Status is what there is to tell about newer versions.
type Status struct {
	Version   string // a version newer than the running one, or ""
	Installed bool   // it is installed: starting ouija again applies it
	Notes     string // what is new in it, a change a line
	Problem   string // why Auto could not install it
}

// Check does what mode asks about a new release: it looks for one and, in Auto,
// installs it. The status says what there is to tell even when it also returns
// an error, which means that it is worth checking again soon.
func (u *Updater) Check(ctx context.Context, mode Mode) (Status, error) {
	if mode == Off || u.Managed() != nil {
		return Status{}, nil
	}
	var s Status
	disk, diskErr := u.OnDisk(ctx)
	if diskErr == nil && Newer(disk, u.current) {
		s = Status{Version: disk, Installed: true} // by an earlier check, or by hand
	}
	// The tag alone settles most looks; the releases are read only when there is
	// something to tell about them.
	tag := u.latestTag(ctx)
	if tag != "" && (!Newer(tag, u.current) || !s.Installed && u.passedOver(tag)) {
		return s, nil
	}
	latest := u.kept
	if tag == "" || latest.Version != tag {
		var err error
		if latest, err = u.Latest(ctx); err != nil {
			return s, err
		}
	}
	s, err := u.apply(ctx, mode, latest, s, disk, diskErr)
	u.kept = latest
	if err != nil {
		u.kept = Release{} // read it again: it may have changed
	}
	if s.Version != "" {
		s.Notes = u.since(latest.changes, s.Version)
	}
	if err == nil && Newer(latest.Pending, u.current) {
		err = fmt.Errorf("ouija %s has no files for this machine yet", latest.Pending)
	}
	return s, err
}

// apply is Check once the latest release is known: s is what there was to tell
// before, and disk the installed version.
func (u *Updater) apply(ctx context.Context, mode Mode, latest Release, s Status, disk string, diskErr error) (Status, error) {
	_, onRelease := parseVersion(disk)
	onRelease = onRelease && diskErr == nil
	if !Newer(latest.Version, u.current) || onRelease && !Newer(latest.Version, disk) ||
		u.passedOver(latest.Version) {
		return s, nil
	}
	available := Status{Version: latest.Version}
	if s.Installed {
		available = s // a restart applies it now, whatever happens to the later one
	}
	// A binary that does not tell a release version was put there by someone:
	// it stays.
	if !onRelease {
		return available, diskErr
	}
	if mode != Auto || u.pinned() {
		return available, nil
	}
	if !u.writable() {
		if !s.Installed {
			available.Problem = "no permission to write in " + u.Dir()
		}
		return available, nil
	}
	if _, err := u.Install(ctx, latest); err != nil {
		if !s.Installed {
			available.Problem = err.Error()
		}
		return available, installError{err}
	}
	return Status{Version: latest.Version, Installed: true}, nil
}
