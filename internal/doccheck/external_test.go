// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// This check needs the network: it is built only with the external tag, which
// the docs-links workflow sets, so `go test ./...` stays offline and has no
// test that would skip.

//go:build external

package doccheck

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

// baseEnv names the git revision a pull request is compared against. When set,
// only links the revision does not already have are probed: a third-party
// outage on a link the change never touched must not block the change. Unset
// (the weekly run, a manual dispatch), every link is probed, which is the
// check that catches rot.
const baseEnv = "DOCCHECK_BASE"

// baselineLinks returns the links page rel had at revision ref, or none when
// the page did not exist there.
func baselineLinks(t *testing.T, root, ref, rel string) []string {
	t.Helper()
	spec := ref + ":" + filepath.ToSlash(rel)
	if err := exec.Command("git", "-C", root, "cat-file", "-e", spec).Run(); err != nil {
		return nil
	}
	out, err := exec.Command("git", "-C", root, "show", spec).Output()
	if err != nil {
		t.Fatalf("git show %s: %v", spec, err)
	}
	return externalLinks(string(out))
}

// TestExternalLinksReachable verifies that every absolute http(s) link in the
// documentation still resolves.
func TestExternalLinksReachable(t *testing.T) {
	root := repoRoot(t)
	base := os.Getenv(baseEnv)
	if base != "" {
		// Fail closed: a revision the checkout cannot see would otherwise make
		// every link look new, or none of them.
		if err := exec.Command("git", "-C", root, "rev-parse", "--verify", "--quiet", base+"^{commit}").Run(); err != nil {
			t.Fatalf("%s=%q is not a commit in this checkout: %v", baseEnv, base, err)
		}
	}
	uses := map[string][]string{} // URL → pages that link to it
	for _, file := range docFiles(t, root) {
		rel, err := filepath.Rel(root, file)
		if err != nil {
			t.Fatalf("rel: %v", err)
		}
		// release-please writes the changelog's links, and a release PR links
		// the compare view of a tag it has not created yet (404 until merged):
		// a check there only ever turns release PRs red.
		if filepath.Base(rel) == "CHANGELOG.md" {
			continue
		}
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		links := externalLinks(string(raw))
		if base != "" {
			links = linksNotIn(links, baselineLinks(t, root, base, rel))
		}
		for _, link := range links {
			uses[link] = append(uses[link], rel)
		}
	}

	urls := make([]string, 0, len(uses))
	for u := range uses {
		urls = append(urls, u)
	}
	sort.Strings(urls)

	client := &http.Client{Timeout: 15 * time.Second}
	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		failures []string
	)
	sem := make(chan struct{}, 8) // stay polite: at most 8 concurrent requests
	for _, u := range urls {
		u := u
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			if err := probe(client, u); err != nil {
				mu.Lock()
				failures = append(failures, fmt.Sprintf("%s → %v (%s)", u, err, strings.Join(uses[u], ", ")))
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if len(failures) > 0 {
		sort.Strings(failures)
		for _, f := range failures {
			t.Errorf("broken external link: %s", f)
		}
	}
	mode := "all links"
	if base != "" {
		mode = "links added or changed since " + base
	}
	t.Logf("checked %d unique external links (%s) in %d documents", len(urls), mode, len(docFiles(t, root)))
}

// probe fetches url, retrying twice on transport errors, 408 and 5xx (a badge
// service times out now and then while it asks its own upstream). 401/403/429
// count as reachable: they depend on the caller (bot protection, rate limit),
// not on the documentation being wrong.
func probe(client *http.Client, url string) error {
	var last error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 2 * time.Second)
		}
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			return err // malformed URL: retrying cannot help
		}
		req.Header.Set("User-Agent", "ouija-doccheck/1.0 (+https://github.com/discorgento/ouija)")
		req.Header.Set("Accept", "*/*")

		resp, err := client.Do(req)
		if err != nil {
			last = err
			continue
		}
		resp.Body.Close() // only the status matters; never read the body
		code := resp.StatusCode
		switch {
		case code >= 200 && code < 400,
			code == http.StatusUnauthorized,
			code == http.StatusForbidden,
			code == http.StatusTooManyRequests:
			return nil
		case code == http.StatusRequestTimeout, code >= 500:
			last = fmt.Errorf("HTTP %d", code)
		default:
			return fmt.Errorf("HTTP %d", code)
		}
	}
	if last == nil {
		last = fmt.Errorf("gave up")
	}
	return last
}
