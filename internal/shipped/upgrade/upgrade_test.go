// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

//go:build shipped

// Package upgrade checks, before users get a release, that the ouija they have
// installs it: the published binary of the release before, the real archives of
// the new one and their real attestations, on each system.
//
// A release not yet out is one the updater does not take, so a proxy on this
// machine answers as GitHub and lists it as out. Attestations are asked of the
// real GitHub, and every other host is passed through untouched.
//
// TestThePublishedOuijaUpdatesFromGitHub asks the same of a release that is
// out, with GitHub's own listing: the proxy only puts a token on what is asked
// of the API, which without one is rate-limited on shared runners.
//
// OLD_OUIJA is the folder of the binaries of the release before, NEW_DIST the
// folder of the new archives and SHA256SUMS, NEW_VERSION its version. The
// published binary must trust the proxy's certificate: on Linux it is told to
// by the environment; on macOS and Windows it goes into the system's store,
// which TRUST_SYSTEM=1 allows, for a machine that is thrown away afterwards.
package upgrade

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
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
	caName   = "ouija upgrade test"
)

func need(t *testing.T, name string) string {
	t.Helper()
	v := os.Getenv(name)
	if v == "" {
		t.Fatal(name + " is not set")
	}
	return v
}

func TestThePublishedOuijaInstallsTheNewOne(t *testing.T) {
	old, dist, version := need(t, "OLD_OUIJA"), need(t, "NEW_DIST"), need(t, "NEW_VERSION")
	proxy, bundle := serve(t, dist, version)

	t.Run("by ouija update, and back", func(t *testing.T) {
		o := install(t, old, proxy, bundle)
		was := o.version(t)
		o.run(t, "update")
		if got := o.version(t); got != "ouija "+version {
			t.Fatalf("after ouija update: %q, want %s", got, version)
		}
		t.Log("updated; going back")
		o.run(t, "update", "--rollback")
		if got := o.version(t); got != was {
			t.Fatalf("after a rollback: %q, want %q", got, was)
		}
	})

	t.Run("on its own, while open", func(t *testing.T) {
		o := install(t, old, proxy, bundle)
		o.openUntil(t, "ouija "+version)
		t.Log("installed by the open ouija")
	})
}

func TestThePublishedOuijaUpdatesFromGitHub(t *testing.T) {
	old, version := need(t, "OLD_OUIJA"), need(t, "NEW_VERSION")
	proxy, bundle := serve(t, "", version)
	o := install(t, old, proxy, bundle)
	was := o.version(t)
	o.run(t, "update")
	if got := o.version(t); got != "ouija "+version {
		t.Fatalf("after ouija update: %q, want %s", got, version)
	}
	o.run(t, "update", "--rollback")
	if got := o.version(t); got != was {
		t.Fatalf("after a rollback: %q, want %q", got, was)
	}
}

// installed is an ouija in a folder of its own, with a home of its own.
type installed struct {
	bin, work string
	env       []string
}

func install(t *testing.T, from, proxy, bundle string) *installed {
	t.Helper()
	root := t.TempDir()
	dir, home, work := filepath.Join(root, "bin"), filepath.Join(root, "home"), filepath.Join(root, "work")
	for _, folder := range []string{dir, home, work} {
		if err := os.MkdirAll(folder, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	for _, program := range []string{"ouija", "ouija-mcp"} {
		data, err := os.ReadFile(filepath.Join(from, program+ext))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, program+ext), data, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	o := &installed{bin: filepath.Join(dir, "ouija"+ext), work: work}
	// CI would keep an open ouija from looking for releases.
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if name = strings.ToUpper(name); name == "CI" || strings.HasPrefix(name, "OUIJA_") || strings.HasPrefix(name, "GITHUB_") || name == "GH_TOKEN" {
			continue
		}
		o.env = append(o.env, kv)
	}
	o.env = append(o.env, "TERM=xterm-256color", "HTTPS_PROXY="+proxy, "NO_PROXY=",
		"HOME="+home, "USERPROFILE="+home, "APPDATA="+home, "LOCALAPPDATA="+home,
		"XDG_CONFIG_HOME="+home, "XDG_STATE_HOME="+home, "XDG_CACHE_HOME="+home, "XDG_RUNTIME_DIR="+home)
	if bundle != "" {
		o.env = append(o.env, "SSL_CERT_FILE="+bundle, "SSL_CERT_DIR="+filepath.Join(root, "none"))
	}
	return o
}

func (o *installed) command(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, o.bin, args...)
	cmd.Env, cmd.Dir = o.env, o.work
	return cmd
}

func (o *installed) run(t *testing.T, args ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	out, err := o.command(ctx, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("ouija %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

func (o *installed) version(t *testing.T) string { return o.run(t, "version") }

// openUntil runs the workspace in a terminal until the installed ouija answers
// want.
func (o *installed) openUntil(t *testing.T, want string) {
	t.Helper()
	pty, err := xpty.NewPty(160, 45)
	if err != nil {
		t.Fatal(err)
	}
	cmd := o.command(context.Background())
	if err := pty.Start(cmd); err != nil {
		t.Fatal(err)
	}
	go func() { _, _ = io.Copy(io.Discard, pty) }()
	defer func() {
		_ = cmd.Process.Kill()
		_ = xpty.WaitProcess(context.Background(), cmd)
		_ = pty.Close()
	}()
	t.Log("ouija is open")
	got := ""
	for deadline := time.Now().Add(5 * time.Minute); time.Now().Before(deadline); time.Sleep(2 * time.Second) {
		out, err := o.command(t.Context(), "version").Output()
		if got = strings.TrimSpace(string(out)); err == nil && got == want {
			return
		}
	}
	t.Fatalf("the open ouija did not install it: it says %q, want %q", got, want)
}

// serve answers as GitHub with the release in dist listed as out, or, with no
// dist, as GitHub itself, asked with a token. It returns the proxy's address
// and, on Linux, the certificates to trust.
func serve(t *testing.T, dist, version string) (proxy, bundle string) {
	t.Helper()
	var entries []os.DirEntry
	if dist != "" {
		var err error
		if entries, err = os.ReadDir(dist); err != nil {
			t.Fatal(err)
		}
	}
	download := releases + "/download/v" + version + "/"
	var assets []map[string]string
	for _, e := range entries {
		assets = append(assets, map[string]string{
			"name": e.Name(), "browser_download_url": "https://github.com" + download + e.Name(),
		})
	}
	direct := &http.Client{Transport: &http.Transport{}, Timeout: time.Minute}
	token := os.Getenv("GH_TOKEN")
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch {
		case dist != "" && req.Host == "api.github.com" && req.URL.Path == "/repos"+releases:
			_ = json.NewEncoder(w).Encode([]map[string]any{{"tag_name": "v" + version, "assets": assets}})
		case dist != "" && req.Host == "github.com" && req.URL.Path == releases+"/latest":
			http.Redirect(w, req, "https://github.com"+releases+"/tag/v"+version, http.StatusFound)
		case dist != "" && req.Host == "github.com" && strings.HasPrefix(req.URL.Path, download):
			http.ServeFile(w, req, filepath.Join(dist, filepath.Base(req.URL.Path)))
		case req.Host == "api.github.com" && (dist == "" || strings.HasPrefix(req.URL.Path, "/repos/discorgento/ouija/attestations/")):
			ask, err := http.NewRequestWithContext(req.Context(), http.MethodGet, "https://api.github.com"+req.URL.RequestURI(), nil)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadGateway)
				return
			}
			ask.Header.Set("Accept", req.Header.Get("Accept"))
			ask.Header.Set("User-Agent", req.UserAgent())
			if token != "" {
				ask.Header.Set("Authorization", "Bearer "+token)
			}
			resp, err := direct.Do(ask)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadGateway)
				return
			}
			defer resp.Body.Close()
			w.WriteHeader(resp.StatusCode)
			_, _ = io.Copy(w, resp.Body)
		default:
			t.Logf("not served: %s %s%s", req.Method, req.Host, req.URL.Path)
			http.NotFound(w, req)
		}
	})

	cert, ca := certificates(t)
	tunnels := &listener{conns: make(chan net.Conn), done: make(chan struct{}), ours: []string{"api.github.com:443"}}
	if dist != "" {
		tunnels.ours = append(tunnels.ours, "github.com:443")
	}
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
	return "http://" + front.Addr().String(), trust(t, ca)
}

// trust makes the published binary accept ca.
func trust(t *testing.T, ca []byte) (bundle string) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "ca.pem")
	if runtime.GOOS == "linux" {
		// The variable replaces the system's certificates: keep them, for the
		// hosts that are passed through.
		system, err := os.ReadFile("/etc/ssl/certs/ca-certificates.crt")
		if err != nil {
			t.Fatal(err)
		}
		ca = append(append(system, '\n'), ca...)
	}
	if err := os.WriteFile(file, ca, 0o600); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "linux" {
		return file
	}
	if os.Getenv("TRUST_SYSTEM") != "1" {
		t.Fatal("on this system the certificate goes into the system's store: set TRUST_SYSTEM=1, on a throwaway machine only")
	}
	sh := func(args ...string) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, args[0], args[1:]...)
		cmd.WaitDelay = 5 * time.Second // a child of sudo may outlive it
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	switch runtime.GOOS {
	case "darwin":
		sh("sudo", "security", "add-trusted-cert", "-d", "-r", "trustRoot", "-k", "/Library/Keychains/System.keychain", file)
		// The machine is thrown away: a certificate that stays is no failure.
		// It is not removed: that waits for a password on the screen, and what
		// is left waiting holds up the next certificate. The machine is thrown
		// away.
	case "windows":
		sh("certutil", "-addstore", "-f", "Root", file)
		t.Cleanup(func() { sh("certutil", "-delstore", "Root", caName) })
	default:
		t.Fatal("no release for " + runtime.GOOS)
	}
	return ""
}

// certificates are an authority made for this run, and a short-lived server
// certificate it signed for GitHub's names.
func certificates(t *testing.T) (tls.Certificate, []byte) {
	t.Helper()
	sign := func(template, parent *x509.Certificate, pub, key *ecdsa.PrivateKey) []byte {
		der, err := x509.CreateCertificate(rand.Reader, template, parent, &pub.PublicKey, key)
		if err != nil {
			t.Fatal(err)
		}
		return der
	}
	newKey := func() *ecdsa.PrivateKey {
		k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	from, to := time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour)
	// A number of its own: a machine may still hold an earlier run's.
	serial, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		t.Fatal(err)
	}
	authority := &x509.Certificate{
		SerialNumber: serial, Subject: pkix.Name{CommonName: caName}, NotBefore: from, NotAfter: to,
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	caKey, key := newKey(), newKey()
	ca := sign(authority, authority, caKey, caKey)
	leaf := sign(&x509.Certificate{
		SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "github.com"}, NotBefore: from, NotAfter: to,
		DNSNames: []string{"github.com", "api.github.com"}, KeyUsage: x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}, authority, key, caKey)
	return tls.Certificate{Certificate: [][]byte{leaf, ca}, PrivateKey: key},
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: ca})
}

// listener hands the server the connections meant for GitHub.
type listener struct {
	conns chan net.Conn
	done  chan struct{}
	once  sync.Once
	ours  []string // the hosts answered here
}

// take answers a CONNECT: the hosts that are ours go to the server here, any
// other is reached for real.
func (l *listener) take(conn net.Conn) {
	// The client sends nothing past the request before it is answered, so the
	// reader holds nothing of what follows.
	req, err := http.ReadRequest(bufio.NewReader(conn))
	if err != nil || req.Method != http.MethodConnect {
		_ = conn.Close()
		return
	}
	var far net.Conn
	if !slices.Contains(l.ours, req.Host) {
		if far, err = net.DialTimeout("tcp", req.Host, 30*time.Second); err != nil {
			_ = conn.Close()
			return
		}
	}
	if _, err := io.WriteString(conn, "HTTP/1.1 200 OK\r\n\r\n"); err != nil {
		_ = conn.Close()
		return
	}
	if far != nil {
		go func() { _, _ = io.Copy(far, conn); _ = far.Close() }()
		_, _ = io.Copy(conn, far)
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
