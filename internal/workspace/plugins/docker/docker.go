// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package docker

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"net/netip"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/discorgento/ouija/internal/workspace/ui"
)

// What is asked of Docker goes through its own command, so that its context,
// remote host and credentials are the user's.

const (
	listFor   = 5 * time.Second
	actFor    = 90 * time.Second
	tailLines = 200
	maxOutput = 1 << 20 // bytes of an answer that are read
)

// runner runs docker with args and returns what it wrote.
type runner func(ctx context.Context, args ...string) (stdout, stderr []byte, err error)

// capped keeps the first maxOutput bytes written to it.
type capped struct{ bytes.Buffer }

func (c *capped) Write(p []byte) (int, error) {
	c.Buffer.Write(p[:min(len(p), max(maxOutput-c.Len(), 0))])
	return len(p), nil
}

func command(ctx context.Context, args ...string) ([]byte, []byte, error) {
	if err := allowed(ctx); err != nil {
		return nil, nil, err
	}
	cmd := exec.CommandContext(ctx, "docker", args...)
	var out, errs capped
	cmd.Stdout, cmd.Stderr = &out, &errs
	cmd.WaitDelay = time.Second
	err := cmd.Run()
	return out.Bytes(), errs.Bytes(), err
}

// container is one of those of the machine.
type container struct {
	id, name, image string
	state, status   string
	ports           []string // those published on the machine
	project         string   // of Compose; "" for one made by hand
	service         string
}

// short is the name inside its group.
func (c container) short() string { return cmp.Or(c.service, c.name) }

func (c container) running() bool {
	return c.state == "running" || c.state == "restarting" || c.state == "paused"
}

// health is "healthy", "unhealthy", "starting" or "" for one with no check.
func (c container) health() string {
	switch {
	case strings.Contains(c.status, "(unhealthy)"):
		return "unhealthy"
	case strings.Contains(c.status, "(healthy)"):
		return "healthy"
	case strings.Contains(c.status, "(health: starting)"):
		return "starting"
	}
	return ""
}

// exitCode is what a stopped one ended with.
func (c container) exitCode() int {
	_, rest, ok := strings.Cut(c.status, "Exited (")
	if !ok {
		return 0
	}
	code, _, _ := strings.Cut(rest, ")")
	n, _ := strconv.Atoi(code)
	return n
}

var units = map[string]string{"second": "s", "minute": "m", "hour": "h", "day": "d", "week": "w", "month": "mo", "year": "y"}

// age is how long it has been so, short: "2h" from "Up 2 hours".
func (c container) age() string {
	words := strings.Fields(c.status)
	for i := 1; i < len(words); i++ {
		unit, ok := units[strings.TrimSuffix(words[i], "s")]
		if !ok {
			continue
		}
		switch words[i-1] {
		case "a", "an":
			return "1" + unit
		}
		if _, err := strconv.Atoi(words[i-1]); err == nil {
			return words[i-1] + unit
		}
		return "now"
	}
	return ""
}

const format = "{{.ID}}\t{{.Names}}\t{{.State}}\t{{.Status}}\t{{.Ports}}\t{{.Image}}\t" +
	`{{.Label "com.docker.compose.project"}}` + "\t" + `{{.Label "com.docker.compose.service"}}`

// published are the ports of the machine that lead into a container, from
// "0.0.0.0:8080->80/tcp, [::]:8080->80/tcp, 3306/tcp".
func published(ports string) (all []string) {
	for _, p := range strings.Split(ports, ",") {
		from, _, ok := strings.Cut(strings.TrimSpace(p), "->")
		if !ok {
			continue
		}
		port := from[strings.LastIndexByte(from, ':'):]
		if !slices.Contains(all, port) {
			all = append(all, port)
		}
	}
	return all
}

// parse reads the lines of format.
func parse(out string) (all []container) {
	for _, line := range strings.Split(out, "\n") {
		f := strings.Split(strings.TrimRight(line, "\r"), "\t")
		if len(f) != 8 || !validID(f[0]) {
			continue
		}
		for i := range f {
			f[i] = ui.OneLine(f[i])
		}
		all = append(all, container{id: f[0], name: f[1], state: f[2], status: f[3], ports: published(f[4]),
			image: f[5], project: f[6], service: f[7]})
	}
	return all
}

// validID reports whether id is one Docker made: hexadecimal. It goes into
// commands, one of them through cmd.exe on Windows, so nothing else gets there.
func validID(id string) bool {
	return id != "" && strings.Trim(id, "0123456789abcdef") == ""
}

// failure is what Docker said went wrong, on one line.
func failure(stderr []byte, err error) error {
	said, _, _ := strings.Cut(strings.TrimSpace(string(stderr)), "\n")
	if said == "" {
		return err
	}
	return errors.New(ui.OneLine(said))
}

func list(run runner) ([]container, error) {
	ctx, cancel := context.WithTimeout(context.Background(), listFor)
	defer cancel()
	out, errs, err := run(ctx, "ps", "--all", "--format", format)
	if err != nil {
		return nil, failure(errs, err)
	}
	return parse(string(out)), nil
}

// logs are the last lines a container wrote, safe to print.
func logs(run runner, id string) (lines []string) {
	ctx, cancel := context.WithTimeout(context.Background(), listFor)
	defer cancel()
	out, errs, err := run(ctx, "logs", "--tail", strconv.Itoa(tailLines), id)
	if err != nil {
		return []string{failure(errs, err).Error()}
	}
	// What it wrote to each of its two outputs comes on the one of the same.
	for _, text := range []string{string(out), string(errs)} {
		for _, l := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
			l = strings.ReplaceAll(ansi.Strip(strings.TrimRight(l, "\r")), "\t", "    ")
			if i := strings.LastIndexByte(l, '\r'); i >= 0 {
				l = l[i+1:] // a progress bar: what it ended showing
			}
			if text != "" {
				lines = append(lines, ui.OneLine(l))
			}
		}
	}
	return lines[max(len(lines)-tailLines, 0):]
}

// addresses are those of a container in its networks: none while it is stopped.
// Only what reads as an address is kept.
func addresses(run runner, id string) (all []string) {
	ctx, cancel := context.WithTimeout(context.Background(), listFor)
	defer cancel()
	out, _, err := run(ctx, "inspect", "--format", "{{range .NetworkSettings.Networks}}{{.IPAddress}} {{end}}", id)
	if err != nil {
		return nil
	}
	for _, f := range strings.Fields(string(out)) {
		if ip, err := netip.ParseAddr(f); err == nil && !slices.Contains(all, ip.String()) {
			all = append(all, ip.String())
		}
	}
	return all
}

// act starts, stops or restarts containers.
func act(run runner, verb string, ids []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), actFor)
	defer cancel()
	_, errs, err := run(ctx, append([]string{verb}, ids...)...)
	if err != nil {
		return failure(errs, err)
	}
	return nil
}

// followArgv shows the logs of a container as they come, and stays once they
// end so that the last of them can be read.
func followArgv(goos, id string) []string {
	if goos == "windows" {
		return []string{"cmd", "/c", "docker logs --follow --tail 500 " + id + " & pause"}
	}
	return []string{"sh", "-c",
		`docker logs --follow --tail 500 "$1"; printf '\n── the logs ended · enter closes ──'; read -r _`, "sh", id}
}

// shellArgv is a shell inside a container: bash where there is one.
func shellArgv(id string) []string {
	return []string{"docker", "exec", "-it", id, "sh", "-c",
		"command -v bash >/dev/null 2>&1 && exec bash || exec sh"}
}
