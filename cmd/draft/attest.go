// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/frontmatter"
	"github.com/sebastienrousseau/draft/internal/atomicfile"
	"github.com/sebastienrousseau/draft/internal/c2pa"
	"github.com/sebastienrousseau/draft/internal/runes"
	"github.com/sebastienrousseau/draft/provenance"
)

// Seams so the attest path is testable without c2patool or a fixed clock.
var (
	attestSign = c2pa.Sign
	attestNow  = time.Now
)

// runAttest records in an article's manifest that a named person reviewed it
// as it now stands and takes editorial responsibility for it. With a signing
// certificate configured, the manifest is signed again so the review is
// covered by the credential; without one it is recorded unsigned, and said so.
func runAttest(o options, stdout, stderr io.Writer) int {
	if code := checkReviewer(o, "--attest", stderr); code != 0 {
		return code
	}
	cfg := config.Load(o.flags)
	for _, w := range cfg.Warnings {
		fmt.Fprintln(stderr, "draft: warning:", w)
	}
	rv, signed, manifestPath, err := attest(cfg, o)
	if err != nil {
		fmt.Fprintln(stderr, "draft: attest:", err)
		return 1
	}
	fmt.Fprint(stdout, reviewReport(rv, signed, manifestPath))
	return 0
}

// checkReviewer refuses a review with no reviewer or a malformed role, for
// the mode named by flag.
func checkReviewer(o options, flag string, stderr io.Writer) int {
	if strings.TrimSpace(o.reviewedBy) == "" {
		fmt.Fprintf(stderr, "draft: %s needs --reviewed-by <name or id>: the person taking editorial responsibility\n", flag)
		return 2
	}
	if o.role != "" {
		if err := provenance.ValidRole(o.role); err != nil {
			fmt.Fprintln(stderr, "draft: --role:", err)
			return 2
		}
	}
	return 0
}

// reviewReport says what a recorded review holds, one line per fact.
func reviewReport(rv provenance.Review, signed bool, manifestPath string) string {
	what := "the text draft wrote"
	if rv.Edited {
		what = "an edited text (the grounding figures describe draft's version)"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "draft: recorded a review by %s at %s of %s in %s\n", reviewerName(rv), rv.When, what, filepath.Base(manifestPath))
	if n := len(rv.Accepted); n > 0 {
		fmt.Fprintf(&b, "draft: the reviewer accepted %s one by one\n", sentenceCount(n))
	}
	if !signed {
		b.WriteString("draft: the review is unsigned, so it is a statement, not proof; set DRAFT_C2PA_CERT and DRAFT_C2PA_KEY to sign it\n")
	}
	return b.String()
}

// attest writes the review into the set's manifest, and a fresh credential
// beside it when it can sign. Both are written together or not at all, so a
// manifest never carries a review its credential does not cover.
func attest(cfg config.Config, o options) (rv provenance.Review, signed bool, manifestPath string, err error) {
	bodyPath, manifestPath, err := locateSet(o.attestPath)
	if err != nil {
		return rv, false, "", err
	}
	body, err := readBodyOrFinal(bodyPath, o.attestPath)
	if err != nil {
		return rv, false, "", err
	}
	manifest, err := os.ReadFile(manifestPath)
	if err != nil {
		return rv, false, "", fmt.Errorf("no manifest for this article: %w", err)
	}
	// The same bytes --verify hashes, so the review is checked against what
	// it approved.
	decisions, err := decisionsOf(o)
	if err != nil {
		return rv, false, "", err
	}
	accepted, err := applyDecisions(decisions, body+"\n")
	if err != nil {
		return rv, false, "", err
	}
	updated, rv, err := provenance.AttestWith(manifest, body+"\n", provenance.Attestation{
		Reviewer: o.reviewedBy, Role: o.role, When: attestNow(), Accepted: accepted,
	})
	if err != nil {
		return rv, false, "", err
	}
	updated, cred, err := signReview(cfg, bodyPath, manifestPath, updated)
	if err != nil {
		return rv, false, "", err
	}
	files := map[string][]byte{manifestPath: updated}
	if cred != nil {
		files[sidecarPath(manifestPath)] = cred
	}
	if err := markReviewed(files, bodyPath); err != nil {
		return rv, false, "", err
	}
	return rv, cred != nil, manifestPath, atomicfile.WriteSet(files, 0o644)
}

// markReviewed adds to files the set's frontmatter and final document, where
// they ask for a review, saying they had one. The manifest does not cover
// the frontmatter, so the review and its credential stand.
func markReviewed(files map[string][]byte, bodyPath string) error {
	stem := strings.TrimSuffix(filepath.Base(bodyPath), "-body.md")
	day := filepath.Dir(filepath.Dir(bodyPath))
	for _, path := range []string{
		filepath.Join(day, "yaml", stem+"-frontmatter.yaml"),
		filepath.Join(day, "final", stem+"-final.md"),
	} {
		b, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			continue // a set may be kept without them
		}
		if err != nil {
			return fmt.Errorf("cannot record the review in the article: %w", err)
		}
		if marked := frontmatter.MarkReviewed(string(b)); marked != string(b) {
			files[path] = []byte(marked)
		}
	}
	return nil
}

// decisionsOf is the decisions o carries: those the review view made, or
// the file --decisions names; nil when there are none.
func decisionsOf(o options) ([]byte, error) {
	if o.decisionsPath == "" {
		return o.decisions, nil
	}
	b, err := os.ReadFile(o.decisionsPath)
	if err != nil {
		return nil, fmt.Errorf("cannot read the decisions file: %w", err)
	}
	return b, nil
}

// applyDecisions checks decisions, when there are any, against text, and
// returns the sentences accepted. A flagged sentence refuses the
// review: the reviewer has said the text is not ready, so recording that
// they take responsibility for it would be false. The notes are shown back
// so the reviewer sees what to fix.
func applyDecisions(b []byte, text string) ([]int, error) {
	if b == nil {
		return nil, nil
	}
	accepted, flagged, err := provenance.ReadDecisions(b, text)
	if err != nil || len(flagged) == 0 {
		return accepted, err
	}
	var msg strings.Builder
	if len(flagged) == 1 {
		msg.WriteString("1 sentence is flagged")
	} else {
		fmt.Fprintf(&msg, "%d sentences are flagged", len(flagged))
	}
	msg.WriteString("; edit the text and review it again:")
	for _, d := range flagged {
		// The note is the reviewer's own words, but it came from a file, and
		// it is printed to a terminal.
		fmt.Fprintf(&msg, "\n  sentence %d: %s", d.Index, runes.TerminalSafe(d.Note))
	}
	return nil, errors.New(msg.String())
}

// signReview signs the updated manifest when a signer is configured, and
// returns the manifest to write with the credential: marked as signed when it
// was. Without a signer it refuses to touch a signed article: its credential
// would no longer match the manifest, and --verify would rightly call it
// invalid.
func signReview(cfg config.Config, bodyPath, manifestPath string, manifest []byte) ([]byte, []byte, error) {
	if cfg.SignCert == "" || cfg.SignKey == "" {
		if _, err := os.Stat(sidecarPath(manifestPath)); err == nil {
			return nil, nil, errors.New("this article has a signed credential; set DRAFT_C2PA_CERT and DRAFT_C2PA_KEY so the review is signed as well")
		}
		return manifest, nil, nil
	}
	if !c2paAvail() {
		return nil, nil, errors.New("signing is configured but c2patool is not installed")
	}
	marked, err := provenance.MarkSigned(manifest)
	if err != nil {
		return nil, nil, err
	}
	cred, err := attestSign(context.Background(), bodyPath, marked, c2pa.Signer{
		CertPath: cfg.SignCert, KeyPath: cfg.SignKey, Alg: cfg.SignAlg,
	})
	return marked, cred, err
}

// sidecarPath is the signed credential beside a manifest definition.
func sidecarPath(manifestPath string) string {
	return strings.TrimSuffix(manifestPath, ".json") + ".c2pa"
}
