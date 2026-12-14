// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build published && linux

// Package published checks, before a change is merged, that the ouija people
// already have can still update to it: an updater that stops working cannot be
// fixed by an update. PUBLISHED_OUIJA is the folder of the latest published
// binaries (`make test-published` fetches them).
//
// The published one installs only what the release workflow attested, which
// nothing built here can be. So it is taken as far as that check: it must find
// this code's release, fetch it, match it against SHA256SUMS, ask who built it,
// and be left as it was. The install itself is run by this code.
//
// The published binary knows only GitHub's addresses, so a proxy on this
// machine answers as GitHub, with a certificate the binary is told to trust.
// Only Linux lets a Go program be told that.
package published

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/charmbracelet/x/xpty"
)

const (
	releases = "/discorgento/ouija/releases"
	// The versions this code is built as: later than any published one.
	candidate = "999.0.0"
	after     = "999.0.1"
)

var programs = []string{"ouija", "ouija-mcp"}

func TestThePublishedOuijaUpdatesToThisOne(t *testing.T) {
	published := os.Getenv("PUBLISHED_OUIJA")
	if published == "" {
		t.Fatal("PUBLISHED_OUIJA must name the folder of the published binaries")
	}
	published, err := filepath.Abs(published)
	if err != nil {
		t.Fatal(err)
	}
	// No workflow has attested these archives: this code, which checks that, is
	// built not to. The published one is run as it is, and refuses them.
	next := build(t, after)
	this := build(t, candidate, "GOFLAGS=-tags=ouija_unattested")
	unpacked := t.TempDir()
	for _, program := range programs {
		if err := os.WriteFile(filepath.Join(unpacked, program), packed(t, this, candidate, program), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("the published one to this code, by ouija update", func(t *testing.T) {
		github := serve(t, candidate, this, true)
		o := install(t, published, github)
		was := o.version()
		out, err := o.command(t.Context(), "update").CombinedOutput()
		if err == nil || !strings.Contains(string(out), "provenance check failed") {
			t.Fatalf("ouija update: %v\n%s\nwant it refused for its provenance", err, out)
		}
		if !github.asked(digest(t, this, candidate)) {
			t.Fatalf("it did not ask who built the archive of %s", candidate)
		}
		o.unchanged(was, published)
	})
	t.Run("the published one to this code, while open", func(t *testing.T) {
		github := serve(t, candidate, this, true)
		o := install(t, published, github)
		was := o.version()
		sum := digest(t, this, candidate)
		o.open(func() bool { return github.asked(sum) }, "ask who built the archive of "+candidate)
		o.unchanged(was, published)
	})
	github := serve(t, after, next, false)
	t.Run("this code to a later one, by ouija update", func(t *testing.T) {
		o := install(t, unpacked, github)
		was := o.version()
		o.run("update")
		o.holds(after, next)
		o.run("update", "--rollback")
		if got := o.version(); got != was {
			t.Fatalf("after a rollback: %q; want %q", got, was)
		}
	})
	t.Run("this code to a later one, while open", func(t *testing.T) {
		o := install(t, unpacked, github)
		o.open(func() bool {
			out, err := o.command(t.Context(), "version").Output()
			return err == nil && strings.TrimSpace(string(out)) == "ouija "+after
		}, "install "+after)
		o.holds(after, next)
	})
}

// archiveName is the archive of a release for this machine.
func archiveName(version string) string {
	return fmt.Sprintf("ouija_%s_linux_%s", version, runtime.GOARCH)
}

// digest is the SHA-256 of that archive in dist.
func digest(t *testing.T, dist, version string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dist, archiveName(version)+".tar.gz"))
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

// build packs this checkout as a release is: the published updater reads the
// names, the layout and the SHA256SUMS that `make dist` gives them. It returns
// the folder of the files. Windows goes along, as the recipe needs a zip.
func build(t *testing.T, version string, env ...string) string {
	t.Helper()
	dist := filepath.Join(t.TempDir(), "dist")
	cmd := exec.CommandContext(t.Context(), "make", "-C", "../../..", "dist",
		"DIST="+dist, "VERSION="+version, "PLATFORMS=linux/"+runtime.GOARCH+" windows/amd64")
	cmd.Env = append(os.Environ(), env...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("make dist: %v\n%s", err, out)
	}
	return dist
}

// packed is what the release of dist has for a program on this machine.
func packed(t *testing.T, dist, version, program string) []byte {
	t.Helper()
	name := archiveName(version)
	f, err := os.Open(filepath.Join(dist, name+".tar.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	for r := tar.NewReader(gz); ; {
		h, err := r.Next()
		if err != nil {
			t.Fatalf("no %s in the archive: %v", program, err)
		}
		if h.Name == name+"/"+program {
			data, err := io.ReadAll(r)
			if err != nil {
				t.Fatal(err)
			}
			return data
		}
	}
}

// github is the proxy that stands for GitHub.
type github struct {
	proxy, ca string
	// digests has those whose attestation was looked for.
	digests *sync.Map
}

func (g github) asked(digest string) bool {
	_, ok := g.digests.Load(digest)
	return ok
}

// serve answers as GitHub with one release, of the binaries in dir. With
// attestations, it may be asked for one, and has none.
func serve(t *testing.T, version, dir string, attestations bool) github {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[e.Name()] = data
	}
	download := releases + "/download/v" + version + "/"
	digests := &sync.Map{}
	const attestation = "/repos/discorgento/ouija/attestations/sha256:"
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch {
		case req.Host == "api.github.com" && req.URL.Path == "/repos"+releases:
			var assets []map[string]string
			for file := range files {
				assets = append(assets, map[string]string{
					"name": file, "browser_download_url": "https://github.com" + download + file,
				})
			}
			_ = json.NewEncoder(w).Encode([]map[string]any{{"tag_name": "v" + version, "assets": assets}})
		case req.Host == "github.com" && req.URL.Path == releases+"/latest":
			http.Redirect(w, req, "https://github.com"+releases+"/tag/v"+version, http.StatusFound)
		case req.Host == "github.com" && strings.HasPrefix(req.URL.Path, download):
			_, _ = w.Write(files[strings.TrimPrefix(req.URL.Path, download)])
		case attestations && req.Host == "api.github.com" && strings.HasPrefix(req.URL.Path, attestation):
			digests.Store(strings.TrimPrefix(req.URL.Path, attestation), true)
			http.NotFound(w, req)
		default:
			t.Errorf("unexpected request: %s %s%s", req.Method, req.Host, req.URL.Path)
			http.NotFound(w, req)
		}
	})
	cert, ca := certificate(t)
	tunnels := &listener{conns: make(chan net.Conn), done: make(chan struct{})}
	server := &http.Server{Handler: handler, ReadHeaderTimeout: time.Minute}
	go func() {
		_ = server.Serve(tls.NewListener(tunnels, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}))
	}()
	front, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			conn, err := front.Accept()
			if err != nil {
				return
			}
			go tunnels.take(conn)
		}
	}()
	t.Cleanup(func() { _ = front.Close(); _ = server.Close() })
	return github{proxy: "http://" + front.Addr().String(), ca: ca, digests: digests}
}

// listener hands the server the connections that came through the proxy.
type listener struct {
	conns chan net.Conn
	done  chan struct{}
	once  sync.Once
}

// take answers a CONNECT and passes the connection on.
func (l *listener) take(conn net.Conn) {
	// The client sends nothing past the request before it is answered, so the
	// reader holds nothing of what follows.
	req, err := http.ReadRequest(bufio.NewReader(conn))
	if err != nil || req.Method != http.MethodConnect {
		_ = conn.Close()
		return
	}
	if _, err := io.WriteString(conn, "HTTP/1.1 200 OK\r\n\r\n"); err != nil {
		_ = conn.Close()
		return
	}
	select {
	case l.conns <- conn:
	case <-l.done:
		_ = conn.Close()
	}
}

func (l *listener) Accept() (net.Conn, error) {
	select {
	case c := <-l.conns:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}

func (l *listener) Close() error   { l.once.Do(func() { close(l.done) }); return nil }
func (l *listener) Addr() net.Addr { return &net.TCPAddr{} }

// certificate is one for GitHub's names, and the file of the authority that
// signed it.
func certificate(t *testing.T) (tls.Certificate, string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "published-test"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		DNSNames: []string{"github.com", "api.github.com"}, IsCA: true, BasicConstraintsValid: true,
		KeyUsage:    x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	ca := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, ca
}

// installed is an ouija in a folder of its own, with a home of its own.
type installed struct {
	t         *testing.T
	dir, work string
	env       []string
}

func install(t *testing.T, from string, g github) *installed {
	t.Helper()
	root := t.TempDir()
	o := &installed{t: t, dir: filepath.Join(root, "bin"), work: filepath.Join(root, "work")}
	// Built from nothing: CI, for one, would keep ouija from looking.
	o.env = []string{
		"SHELL=/bin/sh", "TERM=xterm-256color", "HTTPS_PROXY=" + g.proxy,
		"SSL_CERT_FILE=" + g.ca, "SSL_CERT_DIR=" + filepath.Join(root, "none"),
	}
	for name, folder := range map[string]string{
		"HOME": "home", "XDG_STATE_HOME": "state", "XDG_CACHE_HOME": "cache",
		"XDG_CONFIG_HOME": "config", "XDG_RUNTIME_DIR": "run", "PATH": "path",
	} {
		path := filepath.Join(root, folder)
		if err := os.MkdirAll(path, 0o700); err != nil {
			t.Fatal(err)
		}
		o.env = append(o.env, name+"="+path)
	}
	for _, folder := range []string{o.dir, o.work} {
		if err := os.MkdirAll(folder, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, program := range programs {
		data, err := os.ReadFile(filepath.Join(from, program))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(o.dir, program), data, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return o
}

func (o *installed) command(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, filepath.Join(o.dir, "ouija"), args...)
	cmd.Env, cmd.Dir = o.env, o.work
	return cmd
}

func (o *installed) run(args ...string) string {
	o.t.Helper()
	ctx, cancel := context.WithTimeout(o.t.Context(), 2*time.Minute)
	defer cancel()
	out, err := o.command(ctx, args...).CombinedOutput()
	if err != nil {
		o.t.Fatalf("ouija %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

func (o *installed) version() string { return o.run("version") }

// holds checks that both binaries are the ones of the release in dist.
func (o *installed) holds(version, dist string) {
	o.t.Helper()
	if got := o.version(); got != "ouija "+version {
		o.t.Fatalf("version = %q; want %s", got, version)
	}
	for _, program := range programs {
		got, err := os.ReadFile(filepath.Join(o.dir, program))
		if err != nil {
			o.t.Fatal(err)
		}
		if !slices.Equal(got, packed(o.t, dist, version, program)) {
			o.t.Fatalf("%s is not the one of %s", program, version)
		}
	}
}

// unchanged checks that the installed ouija is still the one of the folder from.
func (o *installed) unchanged(version, from string) {
	o.t.Helper()
	if got := o.version(); got != version {
		o.t.Fatalf("version = %q; want %q still", got, version)
	}
	for _, program := range programs {
		got, err := os.ReadFile(filepath.Join(o.dir, program))
		if err != nil {
			o.t.Fatal(err)
		}
		want, err := os.ReadFile(filepath.Join(from, program))
		if err != nil {
			o.t.Fatal(err)
		}
		if !slices.Equal(got, want) {
			o.t.Fatalf("%s was replaced", program)
		}
	}
}

// open runs the workspace in a terminal until done, which is what it has to do.
func (o *installed) open(done func() bool, what string) {
	o.t.Helper()
	pty, err := xpty.NewPty(160, 45)
	if err != nil {
		o.t.Fatal(err)
	}
	defer pty.Close()
	cmd := o.command(o.t.Context())
	if err := pty.Start(cmd); err != nil {
		o.t.Fatal(err)
	}
	drained := make(chan struct{})
	var screen strings.Builder
	go func() { defer close(drained); _, _ = io.Copy(&screen, pty) }()
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		_ = pty.Close()
		<-drained
		if o.t.Failed() {
			o.t.Logf("screen: %q", screen.String()[max(screen.Len()-2000, 0):])
		}
	}()
	for deadline := time.Now().Add(time.Minute); time.Now().Before(deadline); time.Sleep(500 * time.Millisecond) {
		if done() {
			return
		}
	}
	o.t.Errorf("the open ouija did not %s within a minute", what)
}
