// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// The site: its pages come from docs/, but its components say things of their
// own, which a change in the docs or in the code would leave behind.

package doccheck

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// siteSources reads the TypeScript of the site, by its path from the root.
func siteSources(t *testing.T) map[string]string {
	t.Helper()
	root := repoRoot(t)
	out := map[string]string{}
	err := filepath.WalkDir(filepath.Join(root, "site", "src"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if ext := filepath.Ext(p); ext != ".ts" && ext != ".tsx" {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		out[filepath.ToSlash(rel)] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 {
		t.Fatal("no TypeScript in site/src: has it moved?")
	}
	return out
}

// sitePages maps the slug of each page of the site to its Markdown.
func sitePages(t *testing.T) map[string]string {
	t.Helper()
	manifest := read(t, "site/src/lib/docs-manifest.ts")
	pages := map[string]string{}
	for _, m := range regexp.MustCompile(`slug: '([^']+)',\s+sourcePath: '([^']+)'`).FindAllStringSubmatch(manifest, -1) {
		pages[m[1]] = m[2]
	}
	if len(pages) == 0 {
		t.Fatal("no pages in site/src/lib/docs-manifest.ts: has its shape changed?")
	}
	return pages
}

// Every page under docs/ is on the site.
func TestSiteHasEveryPage(t *testing.T) {
	root := repoRoot(t)
	has := map[string]bool{"docs/index.md": true} // its own page, /docs
	for _, source := range sitePages(t) {
		has[source] = true
	}
	for _, file := range docFiles(t, root) {
		rel, err := filepath.Rel(root, file)
		if err != nil {
			t.Fatal(err)
		}
		if rel = filepath.ToSlash(rel); strings.HasPrefix(rel, "docs/") && !has[rel] {
			t.Errorf("%s is not in site/src/lib/docs-manifest.ts", rel)
		}
	}
}

// Every link of the site to a page of the docs, and to a section of it, exists.
func TestSiteLinksResolve(t *testing.T) {
	slugs := map[string]map[string]bool{}
	for slug, source := range sitePages(t) {
		slugs[slug] = headingSlugs(stripNoise(read(t, source)))
	}
	link := regexp.MustCompile("[\"'`]/docs/([a-z0-9-]+)(?:#([^\"'`]+))?[\"'`]")
	bare := regexp.MustCompile(`href="#([^"]+)"`)
	found := 0
	for file, body := range siteSources(t) {
		for _, m := range link.FindAllStringSubmatch(body, -1) {
			found++
			page, ok := slugs[m[1]]
			switch {
			case !ok:
				t.Errorf("%s: /docs/%s is not a page of the site", file, m[1])
			case m[2] != "" && !page[m[2]]:
				t.Errorf("%s: /docs/%s has no section #%s", file, m[1], m[2])
			}
		}
		if !strings.HasPrefix(file, "site/src/components/docs/") {
			continue
		}
		// "#section" alone does not say of which page, so it could not be checked.
		// The icons of the sprite are "#i-…".
		for _, m := range bare.FindAllStringSubmatch(body, -1) {
			if !strings.HasPrefix(m[1], "i-") && m[1] != "docs-content" {
				t.Errorf("%s: write the link to #%s with its page, as /docs/<page>#%s", file, m[1], m[1])
			}
		}
	}
	if found < 10 {
		t.Errorf("found only %d links to the docs in site/src", found)
	}
}

// Every flag and OUIJA_* variable the docs components and the FAQ name is in the
// reference pages.
func TestSiteNamesRealFlagsAndVariables(t *testing.T) {
	cli, env := read(t, "docs/reference/cli.md"), read(t, "docs/reference/environment.md")
	flag := regexp.MustCompile("(?:^|[\\s>(/\"'`])(--[a-z][a-z-]+)")
	variable := regexp.MustCompile(`OUIJA_[A-Z_]+`)
	for file, body := range siteSources(t) {
		if !strings.HasPrefix(file, "site/src/components/docs/") && file != "site/src/lib/constants.ts" {
			continue
		}
		for _, m := range flag.FindAllStringSubmatch(body, -1) {
			if strings.HasPrefix(m[1], "--docs-") { // a variable of the styles
				continue
			}
			if !regexp.MustCompile(regexp.QuoteMeta(m[1]) + `([^a-z-]|$)`).MatchString(cli) {
				t.Errorf("%s: the flag %s is not in docs/reference/cli.md", file, m[1])
			}
		}
		for _, name := range variable.FindAllString(body, -1) {
			if !strings.Contains(env, "`"+name+"`") {
				t.Errorf("%s: %s is not in docs/reference/environment.md", file, name)
			}
		}
	}
}

// The plugins the site's docs list are the ones there are, with their keys.
func TestSiteListsEveryPlugin(t *testing.T) {
	list := read(t, "site/src/lib/workspace-plugins.ts")
	files, err := filepath.Glob(filepath.Join(repoRoot(t), "internal", "workspace", "plugins", "*", "plugin.go"))
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, filepath.Join(repoRoot(t), "internal", "workspace", "manager.go"))
	re := regexp.MustCompile(`(?m)^\s+Letter: +"(.)",.*\n\s+Chord: +"alt\+shift\+(.)"`)
	for _, file := range files {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		m := re.FindStringSubmatch(strings.ReplaceAll(string(b), "\r\n", "\n"))
		if m == nil {
			t.Errorf("no keys in %s: have they moved?", file)
			continue
		}
		name := filepath.Base(filepath.Dir(file))
		if filepath.Base(file) == "manager.go" {
			name = "plugins"
		}
		entry := regexp.MustCompile(`name: '` + name + `',[^}]*letter: '` + regexp.QuoteMeta(m[1]) +
			`',[^}]*chord: 'Alt\+Shift\+` + strings.ToUpper(m[2]) + `'`)
		if !entry.MatchString(list) {
			t.Errorf("site/src/lib/workspace-plugins.ts has no %s with %q and Alt+Shift+%s", name, m[1], strings.ToUpper(m[2]))
		}
	}
}

// The numbers at the top of the features page are written by hand, so they
// follow the code: the splits of a tab, the states an agent shows and the
// plugins of the toolbar.
func TestFeaturesPageStatsMatchTheCode(t *testing.T) {
	const source = "site/src/components/FeaturesSections.tsx"
	page := read(t, source)
	stat := func(label string) string {
		m := regexp.MustCompile(`value: '(\d+)', label: '` + label + `'`).FindStringSubmatch(page)
		if m == nil {
			t.Fatalf("no %q stat in %s: has its shape changed?", label, source)
		}
		return m[1]
	}

	layout := regexp.MustCompile(`const maxPanes = (\d+)`).FindStringSubmatch(read(t, "internal/workspace/layout.go"))
	if layout == nil {
		t.Fatal("no maxPanes in internal/workspace/layout.go: has it moved?")
	}
	if got := stat("splits per tab"); got != layout[1] {
		t.Errorf("the features page says %s splits per tab, the code allows %s", got, layout[1])
	}

	block := regexp.MustCompile(`(?s)const \(\n\tstateRunning state = iota.*?\n\)`).FindString(read(t, "internal/workspace/status.go"))
	if block == "" {
		t.Fatal("no state constants in internal/workspace/status.go: has it moved?")
	}
	// stateRunning is ouija not knowing yet, not a state the user sees.
	shown := strings.Count(block, "\n\tstate") - 1
	if got := stat("agent states"); got != strconv.Itoa(shown) {
		t.Errorf("the features page says %s agent states, the code shows %d", got, shown)
	}

	plugins, err := filepath.Glob(filepath.Join(repoRoot(t), "internal", "workspace", "plugins", "*", "plugin.go"))
	if err != nil {
		t.Fatal(err)
	}
	if got := stat("plugins"); got != strconv.Itoa(len(plugins)) {
		t.Errorf("the features page says %s plugins, the code has %d", got, len(plugins))
	}
}

// A route group of app/, such as (en): a folder that is not part of the address.
var routeGroup = regexp.MustCompile(`\([^/)]*\)/`)

// Every page of the site has a Markdown copy at its address with .md at the
// end, for the agents that read the site, and names it in its head. A page at
// app/<path>/page.tsx is copied by app/<path>.md/route.ts (the home by
// app/index.md); the pages of the docs, whose segment is dynamic, by
// app/docs-md/[slug]/route.ts, which the build moves beside them.
func TestEveryPageHasAMarkdownCopy(t *testing.T) {
	root := repoRoot(t)
	app := filepath.Join(root, "site", "src", "app")
	found := 0
	err := filepath.WalkDir(app, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != "page.tsx" {
			return err
		}
		found++
		dir, err := filepath.Rel(app, filepath.Dir(p))
		if err != nil {
			return err
		}
		dir = filepath.ToSlash(dir)
		// A route group, (en), is not part of the address. A page in another
		// language, [lang]/..., has its own copy under [lang] too.
		page := p
		dir = routeGroup.ReplaceAllString(dir+"/", "")
		lang := ""
		if strings.HasPrefix(dir, "[lang]/") {
			lang, dir = "[lang]/", strings.TrimPrefix(dir, "[lang]/")
		}
		if dir = strings.TrimSuffix(dir, "/"); dir == "" {
			dir = "."
		}
		var route string
		switch {
		case dir == ".":
			route = lang + "index.md/route.ts"
		case dir == "docs/[slug]":
			route = lang + "docs-md/[slug]/route.ts"
		case strings.Contains(dir, "["):
			t.Errorf("app/%s/page.tsx has a dynamic segment with no Markdown copy: add a route for it and a case here", dir)
			return nil
		default:
			route = lang + dir + ".md/route.ts"
		}
		if _, err := os.Stat(filepath.Join(app, route)); err != nil {
			t.Errorf("app/%s%s/page.tsx has no Markdown copy: add app/%s", lang, dir, route)
		}
		body, err := os.ReadFile(page)
		if err != nil {
			return err
		}
		// pageMetadata names the copy through pageAlternates.
		if !strings.Contains(string(body), "pageAlternates(") && !strings.Contains(string(body), "pageMetadata(") {
			rel, _ := filepath.Rel(app, page)
			t.Errorf("app/%s does not name its Markdown copy in its head: use pageMetadata or pageAlternates", filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if found == 0 {
		t.Fatal("no page.tsx in site/src/app: has it moved?")
	}
}
