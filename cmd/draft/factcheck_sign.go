// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/atomicfile"
	"github.com/sebastienrousseau/draft/internal/c2pa"
	"github.com/sebastienrousseau/draft/provenance"
)

var signCorrectionCredential = c2pa.Sign

func (s *correctionSet) requireSigning(ctx context.Context, cfg config.Config) error {
	if s.signed || cfg.SignCert != "" || cfg.SignKey != "" {
		if err := requireCorrectionSigner(cfg); err != nil {
			return err
		}
	}
	if s.signed {
		sig := signatureForContext(ctx, s.bodyPath, s.manifestPath, true, verifyOptions{requireSignature: true})
		if sig == nil || !sig.Checked || !sig.Acceptable() {
			return fmt.Errorf("the original article's signed credential does not verify")
		}
	}
	return nil
}

func requireCorrectionSigner(cfg config.Config) error {
	if cfg.SignCert == "" || cfg.SignKey == "" || !c2paAvail() {
		return fmt.Errorf("correction needs a configured certificate, key and c2patool; a signed set cannot be downgraded")
	}
	return nil
}

func (s *correctionSet) signCorrection(ctx context.Context, cfg config.Config, work string, files map[string][]byte) error {
	if cfg.SignCert == "" {
		return nil
	}
	marked, err := provenance.MarkSigned(files[s.manifestPath])
	if err != nil {
		return err
	}
	stagedBody := filepath.Join(work, "signed-body.md")
	if err := atomicfile.Write(stagedBody, files[s.bodyPath], 0600); err != nil {
		return err
	}
	credential, err := signCorrectionCredential(ctx, stagedBody, marked, c2pa.Signer{CertPath: cfg.SignCert, KeyPath: cfg.SignKey, Alg: cfg.SignAlg})
	if err != nil {
		return err
	}
	files[s.manifestPath] = marked
	files[sidecarPath(s.manifestPath)] = credential
	return nil
}
