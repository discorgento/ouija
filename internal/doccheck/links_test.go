// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package doccheck

import (
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// hrefRE catches absolute links written as HTML attributes — the README badges
// are `href`/`src`, not Markdown links.
var hrefRE = regexp.MustCompile(`(?:href|src)="(https?://[^"]+)"`)

// externalLinks returns the absolute http(s) links a page renders, in order of
// appearance. Links inside code do not render, so they are not returned.
func externalLinks(body string) []string {
	body = inlineCodeRE.ReplaceAllString(stripNoise(body), "")

	var targets []string
	for _, m := range linkRE.FindAllStringSubmatch(body, -1) {
		targets = append(targets, m[1])
	}
	for _, m := range hrefRE.FindAllStringSubmatch(body, -1) {
		targets = append(targets, m[1])
	}

	var links []string
	for _, target := range targets {
		if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
			links = append(links, target)
		}
	}
	return links
}

// linksNotIn returns the links of links that are absent from baseline.
func linksNotIn(links, baseline []string) []string {
	known := make(map[string]bool, len(baseline))
	for _, link := range baseline {
		known[link] = true
	}

	var fresh []string
	for _, link := range links {
		if !known[link] {
			fresh = append(fresh, link)
		}
	}
	return fresh
}

func TestExternalLinks(t *testing.T) {
	body := "[a](https://a.example/x) and [rel](docs/x.md) and `[c](https://code.example)`\n" +
		"<img src=\"https://img.example/badge\">\n" +
		"```\n[f](https://fence.example)\n```\n" +
		"<!-- [h](https://comment.example) -->\n"
	want := []string{"https://a.example/x", "https://img.example/badge"}
	if got := externalLinks(body); !reflect.DeepEqual(got, want) {
		t.Errorf("externalLinks = %v, want %v", got, want)
	}
}

func TestLinksNotIn(t *testing.T) {
	tests := []struct {
		name     string
		links    []string
		baseline []string
		want     []string
	}{
		{"nothing changed", []string{"https://a", "https://b"}, []string{"https://b", "https://a"}, nil},
		{"link added", []string{"https://a", "https://b"}, []string{"https://a"}, []string{"https://b"}},
		{"link edited", []string{"https://a/v2"}, []string{"https://a/v1"}, []string{"https://a/v2"}},
		{"new page has no baseline", []string{"https://a"}, nil, []string{"https://a"}},
		{"link removed", nil, []string{"https://a"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := linksNotIn(tt.links, tt.baseline); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("linksNotIn = %v, want %v", got, tt.want)
			}
		})
	}
}
