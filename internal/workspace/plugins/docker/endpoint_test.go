// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package docker

import (
	"context"
	"strings"
	"testing"
)

func TestClassify(t *testing.T) {
	for _, c := range []struct {
		host, tls string
		ok        bool // used with no question
		refused   bool // never used
	}{
		{"", "", true, false},
		{"unix:///var/run/docker.sock", "", true, false},
		{"npipe:////./pipe/docker_engine", "", true, false},
		{"tcp://127.0.0.1:2375", "", true, false},
		{"tcp://localhost:2375", "", true, false},
		{"ssh://deploy@build.example.com", "", false, false},
		{"tcp://build.example.com:2376", "1", false, false},
		{"tcp://build.example.com:2375", "", false, true},
		{"tcp://build.example.com:2375", "0", false, true},
		{"http://build.example.com", "1", false, true},
		{"::bad::", "", false, true},
	} {
		ok, err := classify(c.host, c.tls)
		if ok != c.ok || (err != nil && err.Refused != c.refused) || (!ok && err == nil) {
			t.Errorf("classify(%q, %q) = %v, %v; want ok %v refused %v", c.host, c.tls, ok, err, c.ok, c.refused)
		}
	}
}

func TestDockerElsewhereWaitsForAYes(t *testing.T) {
	t.Setenv("DOCKER_HOST", "ssh://deploy@build.example.com")
	t.Setenv("DOCKER_TLS_VERIFY", "")
	endpoint.Lock()
	endpoint.at = endpoint.at.AddDate(-1, 0, 0)
	delete(endpoint.trusted, "ssh://deploy@build.example.com")
	endpoint.Unlock()

	// The real command is what is gated: nothing reaches the machine before the yes.
	if _, _, err := command(context.Background(), "ps"); err == nil || !strings.Contains(err.Error(), "Press t") {
		t.Fatalf("got %v, want it to wait for a yes", err)
	}
	c := &Card{host: &room{}, plugin: &Plugin{found: true, run: command, guarded: true, shells: map[string]*session{}}, folded: map[string]bool{}}
	answer(c, c.read())
	if got := screen(c); !strings.Contains(got, "another machine") || !strings.Contains(got, "t uses it") {
		t.Fatalf("not said\n%s", got)
	}
	press(c, "t")
	if !strings.Contains(c.ask, "ssh://deploy@build.example.com") {
		t.Fatalf("not asked: %q", c.ask)
	}
	press(c, "n") // anything but y keeps it refused
	if err := allowed(context.Background()); err == nil {
		t.Fatal("used without a yes")
	}
	press(c, "t", "y")
	if err := allowed(context.Background()); err != nil {
		t.Fatalf("not used after the yes: %v", err)
	}
}

func TestDockerWithNoEncryptionIsNeverUsed(t *testing.T) {
	t.Setenv("DOCKER_HOST", "tcp://build.example.com:2375")
	t.Setenv("DOCKER_TLS_VERIFY", "")
	endpoint.Lock()
	endpoint.at = endpoint.at.AddDate(-1, 0, 0)
	endpoint.Unlock()
	trust("tcp://build.example.com:2375")
	if err := allowed(context.Background()); err == nil || !strings.Contains(err.Error(), "does not use it") {
		t.Fatalf("got %v, want a refusal that a yes cannot lift", err)
	}
}
