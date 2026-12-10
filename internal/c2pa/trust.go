// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package c2pa

import (
	"bytes"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ErrTrustList is a trust list draft cannot use.
var ErrTrustList = errors.New("c2pa: trust list")

// anchorFile checks that path is a local PEM file of certificates and
// returns it absolute. c2patool also fetches a trust list from a URL; draft
// passes only a file, so verifying never reaches the network unasked.
func anchorFile(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrTrustList, err)
	}
	b, err := os.ReadFile(abs)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrTrustList, err)
	}
	if len(certificates(b)) == 0 {
		return "", fmt.Errorf("%w: %s holds no PEM certificate", ErrTrustList, path)
	}
	return abs, nil
}

// certificates parses every PEM certificate in b, skipping anything else
// (c2patool's --certs output, a bundle with comments).
func certificates(b []byte) []*x509.Certificate {
	var out []*x509.Certificate
	for {
		block, rest := pem.Decode(b)
		if block == nil {
			return out
		}
		if c, err := x509.ParseCertificate(block.Bytes); block.Type == "CERTIFICATE" && err == nil {
			out = append(out, c)
		}
		b = rest
	}
}

// chainRoot names the last certificate of a signing chain and says whether
// it signed itself.
func chainRoot(chain []byte) (name string, selfSigned bool) {
	certs := certificates(chain)
	if len(certs) == 0 {
		return "", false
	}
	root := certs[len(certs)-1]
	selfSigned = bytes.Equal(root.RawIssuer, root.RawSubject) && root.CheckSignatureFrom(root) == nil
	return root.Subject.CommonName, selfSigned
}
