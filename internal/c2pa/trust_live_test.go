// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package c2pa

import (
	"context"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/sebastienrousseau/draft/internal/c2pa/c2patest"
)

// signedLive signs a one-line article with the test chain and returns the
// article, its credential and the chain's root certificate as a PEM file.
func signedLive(t *testing.T) (article string, cred []byte, root string) {
	t.Helper()
	if !Available() {
		t.Skip("c2patool not installed")
	}
	dir := t.TempDir()
	cert, key := c2patest.MustChain(dir)
	article = filepath.Join(dir, "a.md")
	if err := os.WriteFile(article, []byte("# T\n\nA sentence about a result.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cred, err := Sign(context.Background(), article, []byte(`{"claim_generator_info":[{"name":"draft","version":"test"}],"assertions":[]}`), Signer{CertPath: cert, KeyPath: key})
	if err != nil {
		t.Fatal(err)
	}
	chain, _ := os.ReadFile(cert)
	var last *pem.Block
	for rest := chain; ; {
		b, r := pem.Decode(rest)
		if b == nil {
			break
		}
		last, rest = b, r
	}
	root = filepath.Join(dir, "root.pem")
	if err := os.WriteFile(root, pem.EncodeToMemory(last), 0o644); err != nil {
		t.Fatal(err)
	}
	return article, cred, root
}

// A chain that ends at a root which signed itself, and which no trust
// list names, is reported as exactly that, with the root's name.
func TestSelfSignedIsReportedAsSelfSigned(t *testing.T) {
	article, cred, _ := signedLive(t)
	rep, err := Verify(context.Background(), article, cred, "")
	if err != nil {
		t.Fatal(err)
	}
	if !rep.SignatureValid || rep.Trusted || !rep.SelfSigned || rep.Root != "draft dev root" {
		t.Errorf("valid %v trusted %v self-signed %v root %q", rep.SignatureValid, rep.Trusted, rep.SelfSigned, rep.Root)
	}
}

// A trust list naming the root makes the credential trusted; one naming
// another root does not.
func TestTrustListDecidesTrust(t *testing.T) {
	article, cred, root := signedLive(t)
	rep, err := Verify(context.Background(), article, cred, root)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.SignatureValid || !rep.Trusted {
		t.Errorf("with its root listed: valid %v trusted %v", rep.SignatureValid, rep.Trusted)
	}
	other, _ := c2patest.MustChain(t.TempDir())
	rep, err = Verify(context.Background(), article, cred, other)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.SignatureValid || rep.Trusted {
		t.Errorf("with another root listed: valid %v trusted %v", rep.SignatureValid, rep.Trusted)
	}
}

// A trust list that is missing, or holds no certificate, is refused
// before c2patool runs, so a typo never reads as "nothing is trusted".
func TestUnusableTrustListIsRefused(t *testing.T) {
	article := writeArticle(t)
	notPEM := filepath.Join(t.TempDir(), "list.pem")
	if err := os.WriteFile(notPEM, []byte("https://example.com/list.pem\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, list := range []string{filepath.Join(t.TempDir(), "missing.pem"), notPEM} {
		if _, err := Verify(context.Background(), article, []byte("x"), list); !errors.Is(err, ErrTrustList) {
			t.Errorf("%s: %v", list, err)
		}
	}
}

func TestChainRootWithoutCertificates(t *testing.T) {
	if name, self := chainRoot([]byte("no certificates here")); name != "" || self {
		t.Errorf("%q %v", name, self)
	}
}
