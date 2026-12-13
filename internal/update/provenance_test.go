// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package update

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/golang/snappy"
	"github.com/sigstore/sigstore-go/pkg/root"
)

// releaseDigest is that of ouija_0.27.2_linux_amd64.tar.gz, and testdata holds
// what GitHub answers about it: the build provenance of a real release, beside
// the attestation GitHub makes of an immutable one.
const releaseDigest = "23f4888f90fd04693d1f13ed7f6a034d41af532383e572a87c7e42bc8bae643c"

// attestedBy serves the attestation of that release, or what change makes of
// it, to an updater that trusts the shipped keys.
func attestedBy(t *testing.T, change func(url string, bundle json.RawMessage) map[string]any) (*Updater, []byte) {
	t.Helper()
	data, err := os.ReadFile("testdata/attestation-0.27.2.json")
	if err != nil {
		t.Fatal(err)
	}
	var held struct {
		Attestations []struct {
			Bundle json.RawMessage `json:"bundle"`
		} `json:"attestations"`
	}
	if err := json.Unmarshal(data, &held); err != nil || len(held.Attestations) == 0 {
		t.Fatalf("testdata: %v", err)
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		base := "https://" + req.Host
		switch {
		case strings.HasPrefix(req.URL.Path, "/bundle/"):
			n, err := strconv.Atoi(strings.TrimPrefix(req.URL.Path, "/bundle/"))
			if err != nil || n < 0 || n >= len(held.Attestations) {
				http.NotFound(w, req)
				return
			}
			_, _ = w.Write(snappy.Encode(nil, held.Attestations[n].Bundle))
		case strings.HasPrefix(req.URL.Path, "/attestations/sha256:"):
			list := []any{}
			for n, a := range held.Attestations {
				list = append(list, change(fmt.Sprintf("%s/bundle/%d", base, n), a.Bundle))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"attestations": list})
		default:
			http.NotFound(w, req)
		}
	}))
	t.Cleanup(server.Close)
	digest, err := hex.DecodeString(releaseDigest)
	if err != nil {
		t.Fatal(err)
	}
	return &Updater{
		current: "1.0.0", api: server.URL, client: server.Client(),
		roots: func(context.Context) (*root.TrustedRoot, error) { return root.NewTrustedRootFromJSON(shippedRoot) },
	}, digest
}

func asGiven(_ string, bundle json.RawMessage) map[string]any {
	return map[string]any{"bundle": bundle}
}

func TestARealAttestationVerifies(t *testing.T) {
	u, digest := attestedBy(t, asGiven)
	if err := u.verifyDigest(t.Context(), digest, signer); err != nil {
		t.Fatal(err)
	}
}

func TestABundleGivenByItsAddressVerifies(t *testing.T) {
	u, digest := attestedBy(t, func(url string, _ json.RawMessage) map[string]any {
		return map[string]any{"bundle": nil, "bundle_url": url}
	})
	if err := u.verifyDigest(t.Context(), digest, signer); err != nil {
		t.Fatal(err)
	}
}

func TestProvenanceRefusesWhatTheReleaseDidNotBuild(t *testing.T) {
	u, digest := attestedBy(t, asGiven)
	other := append([]byte(nil), digest...)
	other[0]++
	if err := u.verifyDigest(t.Context(), other, signer); err == nil {
		t.Error("another file passed")
	}
	for _, who := range []string{
		strings.Replace(signer, "release.yml", "ci.yml", 1),
		strings.Replace(signer, "refs/heads/main", "refs/heads/other", 1),
		strings.Replace(signer, "discorgento/ouija", "someone/ouija", 1),
	} {
		if err := u.verifyDigest(t.Context(), digest, who); err == nil {
			t.Errorf("passed as built by %s", who)
		}
	}
}

func TestProvenanceNeedsAnAttestation(t *testing.T) {
	u, digest := attestedBy(t, asGiven)
	u.api += "/none"
	if err := u.verifyDigest(t.Context(), digest, signer); err == nil {
		t.Fatal("a file with no attestation passed")
	}
	file := t.TempDir() + "/archive"
	if err := os.WriteFile(file, []byte("not a release"), 0o600); err != nil {
		t.Fatal(err)
	}
	if ok, err := u.checkProvenance(t.Context(), file); ok || err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Fatalf("checkProvenance = %v, %v", ok, err)
	}
}
