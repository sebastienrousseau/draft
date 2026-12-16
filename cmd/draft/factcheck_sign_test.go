// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/c2pa"
	"github.com/sebastienrousseau/draft/provenance"
)

func correctionSigner(t *testing.T) {
	t.Helper()
	oldAvailable, oldSign, oldVerify := c2paAvail, signCorrectionCredential, c2paVerify
	t.Cleanup(func() { c2paAvail, signCorrectionCredential, c2paVerify = oldAvailable, oldSign, oldVerify })
	c2paAvail = func() bool { return true }
	t.Setenv("DRAFT_C2PA_CERT", "/test/cert.pem")
	t.Setenv("DRAFT_C2PA_KEY", "/test/key.pem")
}

func TestFactcheckSignsBeforePublishingAndBindsTheNewLog(t *testing.T) {
	article, _ := factcheckFixture(t, correctionAnswer)
	correctionSigner(t)
	_, manifest, err := locateSet(article)
	if err != nil {
		t.Fatal(err)
	}
	signCorrectionCredential = func(_ context.Context, body string, data []byte, _ c2pa.Signer) ([]byte, error) {
		if filepath.Dir(body) == filepath.Dir(article) {
			t.Fatal("signer received the live article path")
		}
		contents, err := os.ReadFile(body)
		if err != nil || string(contents) != "The score was 0.82.\n" {
			t.Fatalf("wrong staged body: %q %v", contents, err)
		}
		g, _, err := provenance.ParseManifest(data)
		if err != nil || !g.Signed || g.CorrectionLog == nil {
			t.Fatal("new evidence was not signed")
		}
		return []byte("credential"), nil
	}
	var out bytes.Buffer
	if code := run([]string{"factcheck", article}, &out, &out); code != 0 {
		t.Fatalf("signing failed: %d %s", code, out.String())
	}
	c2paVerify = func(context.Context, string, []byte, string) (c2pa.Report, error) {
		return c2pa.Report{SignatureValid: true, Assertions: signedAssertions(t, manifest)}, nil
	}
	out.Reset()
	if code := run([]string{"--json", "--verify", article}, &out, &out); code != 0 {
		t.Fatalf("new credential not verified: %s", out.String())
	}
}

func TestFactcheckSigningFailureKeepsTheEntireOldSet(t *testing.T) {
	article, _ := factcheckFixture(t, correctionAnswer)
	correctionSigner(t)
	before := correctionTree(t, filepath.Dir(filepath.Dir(article)))
	signCorrectionCredential = func(context.Context, string, []byte, c2pa.Signer) ([]byte, error) {
		return nil, errors.New("signer failed")
	}
	var out bytes.Buffer
	if code := run([]string{"factcheck", article}, &out, &out); code != 1 {
		t.Fatalf("signing failure accepted: %d %s", code, out.String())
	}
	after := correctionTree(t, filepath.Dir(filepath.Dir(article)))
	if len(after) != len(before) {
		t.Fatal("signing failure added files")
	}
	for path, contents := range before {
		if after[path] != contents {
			t.Fatalf("signing failure modified %s", path)
		}
	}
}

func TestFactcheckRefusesInvalidOriginalSignatureAndUnavailableSigner(t *testing.T) {
	article, _ := factcheckFixture(t, correctionAnswer)
	correctionSigner(t)
	set, err := loadCorrectionSet(article)
	if err != nil {
		t.Fatal(err)
	}
	set.signed = true
	writeFile(t, sidecarPath(set.manifestPath), "old credential")
	cfg := config.Load(config.Flags{})
	c2paVerify = func(context.Context, string, []byte, string) (c2pa.Report, error) {
		return c2pa.Report{}, errors.New("invalid credential")
	}
	if err := set.requireSigning(context.Background(), cfg); err == nil {
		t.Fatal("bad original signature accepted")
	}
	c2paVerify = func(context.Context, string, []byte, string) (c2pa.Report, error) {
		return c2pa.Report{SignatureValid: true, Assertions: signedAssertions(t, set.manifestPath)}, nil
	}
	if err := set.requireSigning(context.Background(), cfg); err != nil {
		t.Fatalf("valid original signature rejected: %v", err)
	}
	c2paAvail = func() bool { return false }
	if err := set.requireSigning(context.Background(), cfg); err == nil {
		t.Fatal("unavailable signer accepted")
	}
}
