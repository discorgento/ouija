// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package docker

import (
	"context"
	"net"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// Docker may be on another machine: DOCKER_HOST, or the context the user chose,
// can point anywhere. What that machine says is then what the card shows, and
// the shells and logs are its own. So ouija uses a Docker that is not on this
// machine only once the user said so, and never one it reaches with no
// encryption, where anyone on the way could answer in its place.

// RemoteError says Docker is not where ouija will use it.
type RemoteError struct {
	Host    string
	Refused bool // else it waits for the user's yes
}

func (e *RemoteError) Error() string {
	if e.Refused {
		return "Docker is at " + e.Host + ", with no encryption or no way to tell who answers: ouija does not use it. Use ssh:// or TLS (DOCKER_TLS_VERIFY=1)."
	}
	return "Docker is at " + e.Host + ", not on this machine. Press t to use it."
}

var endpoint = struct {
	sync.Mutex
	host    string
	at      time.Time
	trusted map[string]bool
}{trusted: map[string]bool{}}

const endpointFor = 5 * time.Second // how long a look at where Docker is is believed

// hostOf is where the docker command will talk to: "" is the machine's own.
// DOCKER_HOST comes before the context, as it does for the command. Looking at
// a context reaches no daemon.
func hostOf(ctx context.Context) string {
	if h := strings.TrimSpace(os.Getenv("DOCKER_HOST")); h != "" {
		return h
	}
	out, err := exec.CommandContext(ctx, "docker", "context", "inspect", "--format", "{{.Endpoints.docker.Host}}").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// classify says whether a Docker at host may be used, and if it takes a yes.
func classify(host, tlsVerify string) (ok bool, err *RemoteError) {
	if host == "" {
		return true, nil
	}
	u, perr := url.Parse(host)
	if perr != nil {
		return false, &RemoteError{Host: oneLine(host), Refused: true}
	}
	switch u.Scheme {
	case "unix", "npipe", "fd":
		return true, nil
	case "ssh":
		return false, &RemoteError{Host: oneLine(host)}
	case "tcp":
		if ip := net.ParseIP(u.Hostname()); (ip != nil && ip.IsLoopback()) || u.Hostname() == "localhost" {
			return true, nil
		}
		if tlsVerify != "" && tlsVerify != "0" {
			return false, &RemoteError{Host: oneLine(host)}
		}
	}
	return false, &RemoteError{Host: oneLine(host), Refused: true}
}

func oneLine(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, s)
}

// allowed is nil when the docker command may be run.
func allowed(ctx context.Context) error {
	endpoint.Lock()
	if time.Since(endpoint.at) > endpointFor {
		endpoint.Unlock()
		host := hostOf(ctx)
		endpoint.Lock()
		endpoint.host, endpoint.at = host, time.Now()
	}
	host := endpoint.host
	trusted := endpoint.trusted[host]
	endpoint.Unlock()
	ok, err := classify(host, os.Getenv("DOCKER_TLS_VERIFY"))
	switch {
	case ok:
		return nil
	case !err.Refused && trusted:
		return nil
	}
	return err
}

// trust has ouija use the Docker at host until it closes.
func trust(host string) {
	endpoint.Lock()
	endpoint.trusted[host] = true
	endpoint.Unlock()
}
