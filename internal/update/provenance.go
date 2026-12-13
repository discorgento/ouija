// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

package update

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/golang/snappy"
	"github.com/sigstore/sigstore-go/pkg/bundle"
	"github.com/sigstore/sigstore-go/pkg/root"
	"github.com/sigstore/sigstore-go/pkg/tuf"
	"github.com/sigstore/sigstore-go/pkg/verify"
)

// Every release archive is attested by the release workflow: GitHub keeps a
// Sigstore bundle that says which workflow, of which repository and branch,
// built the file with that digest. Checking it takes no account and no tool.

const (
	// maxBundle bounds a bundle fetched on its own.
	maxBundle = 4 << 20
	// verifyTimeout bounds the check of one archive.
	verifyTimeout = 2 * time.Minute

	oidcIssuer = "https://token.actions.githubusercontent.com"
	sourceRepo = "https://github.com/" + repo
	// signer is the only workflow whose archives are installed.
	signer = sourceRepo + "/.github/workflows/release.yml@refs/heads/main"
)

// shippedRoot is Sigstore's trusted keys as they were when this binary was
// built, for a machine that cannot reach Sigstore. Refresh it with
// `make trusted-root`.
//
//go:embed trusted_root.json
var shippedRoot []byte

// trustedRoot is Sigstore's trusted keys: the current ones, which it rotates,
// or those shipped when they cannot be fetched.
func (u *Updater) trustedRoot(ctx context.Context) (*root.TrustedRoot, error) {
	opts := tuf.DefaultOptions().WithContext(ctx)
	if u.cache == "" {
		opts.WithDisableLocalCache()
	} else {
		opts.WithCachePath(filepath.Join(filepath.Dir(u.cache), "sigstore"))
	}
	client, err := tuf.New(opts)
	if err == nil {
		var current *root.TrustedRoot
		if current, err = root.GetTrustedRoot(client); err == nil {
			return current, nil
		}
	}
	shipped, shippedErr := root.NewTrustedRootFromJSON(shippedRoot)
	if shippedErr != nil {
		return nil, errors.Join(err, shippedErr)
	}
	return shipped, nil
}

// checkProvenance reports whether the release workflow built the archive. It
// is an error when it did not, or when that cannot be told.
func (u *Updater) checkProvenance(ctx context.Context, archive string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, verifyTimeout)
	defer cancel()
	f, err := os.Open(archive)
	if err != nil {
		return false, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return false, err
	}
	if err := u.verifyDigest(ctx, h.Sum(nil), signer); err != nil {
		return false, fmt.Errorf("provenance check failed, not installed: %w", err)
	}
	return true, nil
}

// verifyDigest looks for an attestation of digest signed by the workflow who.
func (u *Updater) verifyDigest(ctx context.Context, digest []byte, who string) error {
	bundles, err := u.attestations(ctx, digest)
	if err != nil {
		return err
	}
	trusted, err := u.roots(ctx)
	if err != nil {
		return err
	}
	verifier, err := verify.NewVerifier(trusted, verify.WithSignedCertificateTimestamps(1),
		verify.WithTransparencyLog(1), verify.WithObserverTimestamps(1))
	if err != nil {
		return err
	}
	identity, err := verify.NewShortCertificateIdentity(oidcIssuer, "", who, "")
	if err != nil {
		return err
	}
	identity.SourceRepositoryURI = sourceRepo
	policy := verify.NewPolicy(verify.WithArtifactDigest("sha256", digest), verify.WithCertificateIdentity(identity))
	err = errors.New("there is no attestation of this file")
	for _, raw := range bundles {
		b := &bundle.Bundle{}
		if err = b.UnmarshalJSON(raw); err != nil {
			continue
		}
		if _, err = verifier.Verify(b, policy); err == nil {
			return nil
		}
	}
	return err
}

// attestations are the Sigstore bundles GitHub holds for a digest.
func (u *Updater) attestations(ctx context.Context, digest []byte) ([]json.RawMessage, error) {
	body, err := u.get(ctx, fmt.Sprintf("%s/attestations/sha256:%x", u.api, digest), "application/vnd.github+json")
	if err != nil {
		return nil, fmt.Errorf("look for the attestation: %w", err)
	}
	defer body.Close()
	var listing struct {
		Attestations []struct {
			Bundle    json.RawMessage `json:"bundle"`
			BundleURL string          `json:"bundle_url"`
		} `json:"attestations"`
	}
	if err := json.NewDecoder(io.LimitReader(body, maxListing)).Decode(&listing); err != nil {
		return nil, fmt.Errorf("read the attestation: %w", err)
	}
	var bundles []json.RawMessage
	for _, a := range listing.Attestations {
		if len(a.Bundle) > 0 && string(a.Bundle) != "null" {
			bundles = append(bundles, a.Bundle)
			continue
		}
		// GitHub may give only the address of a bundle.
		raw, err := u.fetchBundle(ctx, a.BundleURL)
		if err != nil {
			return nil, fmt.Errorf("read the attestation: %w", err)
		}
		bundles = append(bundles, raw)
	}
	return bundles, nil
}

// fetchBundle reads a bundle from its own address, where it is compressed with
// Snappy.
func (u *Updater) fetchBundle(ctx context.Context, url string) (json.RawMessage, error) {
	body, err := u.get(ctx, url, "*/*")
	if err != nil {
		return nil, err
	}
	defer body.Close()
	packed, err := io.ReadAll(io.LimitReader(body, maxBundle))
	if err != nil {
		return nil, err
	}
	if n, err := snappy.DecodedLen(packed); err != nil || n > maxBundle {
		return nil, fmt.Errorf("not a bundle of at most %d bytes", maxBundle)
	}
	return snappy.Decode(nil, packed)
}
