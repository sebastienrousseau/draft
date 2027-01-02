// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/data"
	"github.com/sebastienrousseau/draft/internal/c2pa"
	"github.com/sebastienrousseau/draft/internal/c2pa/c2patest"
	"github.com/sebastienrousseau/draft/pipeline"
	"github.com/sebastienrousseau/draft/provenance"
)

// writeSet lays out a minimal day-folder set with a body, a final document and
// a matching manifest, and returns the day root.
func writeSet(t *testing.T, body string, tamperManifest bool) (day, stem string) {
	t.Helper()
	day = t.TempDir()
	stem = "2026-09-06-a-grounded-article"
	for _, d := range []string{"source", "final", "provenance", "yaml"} {
		if err := os.MkdirAll(filepath.Join(day, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	saved := strings.TrimSpace(body) + "\n"
	must := func(p, content string) {
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	must(filepath.Join(day, "source", stem+"-body.md"), saved)
	must(filepath.Join(day, "final", stem+"-final.md"), "---\ntitle: x\n---\n\n"+saved)

	att := provenance.Attribute(saved, nil)
	man := provenance.NewManifest(provenance.ManifestInput{Title: "x", Body: saved, Version: "0.0.34", Engine: "claude", Attribution: &att})
	mb, _ := json.MarshalIndent(man, "", "  ")
	if tamperManifest {
		mb = []byte(`{"assertions":[]}`)
	}
	must(filepath.Join(day, "provenance", stem+"-c2pa.json"), string(mb))
	return day, stem
}

func TestRunVerifyHappyPath(t *testing.T) {
	day, stem := writeSet(t, "# Title\n\nA grounded sentence about a result.", false)
	var out, errb strings.Builder
	for _, entry := range []string{
		filepath.Join(day, "final", stem+"-final.md"),
		filepath.Join(day, "source", stem+"-body.md"),
		filepath.Join(day, "provenance", stem+"-c2pa.json"),
	} {
		out.Reset()
		errb.Reset()
		if code := runVerify(entry, verifyOptions{}, &out, &errb); code != 0 {
			t.Errorf("verify %s: exit %d, stderr %s", filepath.Base(entry), code, errb.String())
		}
		if !strings.Contains(out.String(), "Verified.") {
			t.Errorf("verify %s: output missing verdict:\n%s", filepath.Base(entry), out.String())
		}
	}
}

func TestRunVerifyDetectsAnEditedArticle(t *testing.T) {
	day, stem := writeSet(t, "# Title\n\nThe original sentence.", false)
	bodyPath := filepath.Join(day, "source", stem+"-body.md")
	if err := os.WriteFile(bodyPath, []byte("# Title\n\nThe original sentence, now edited.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb strings.Builder
	if code := runVerify(bodyPath, verifyOptions{}, &out, &errb); code != 1 {
		t.Errorf("an edited body should fail with exit 1, got %d", code)
	}
	if !strings.Contains(out.String(), "does NOT match") || !strings.Contains(out.String(), "Not verified.") {
		t.Errorf("output should explain the mismatch:\n%s", out.String())
	}
}

// The final document can be verified even when the body file is gone: the
// frontmatter is stripped and the remaining body is what the digest covers.
func TestRunVerifyFallsBackToFinalWhenBodyMissing(t *testing.T) {
	day, stem := writeSet(t, "# Title\n\nA grounded sentence.", false)
	if err := os.Remove(filepath.Join(day, "source", stem+"-body.md")); err != nil {
		t.Fatal(err)
	}
	var out, errb strings.Builder
	if code := runVerify(filepath.Join(day, "final", stem+"-final.md"), verifyOptions{}, &out, &errb); code != 0 {
		t.Errorf("final-only verify should pass, got %d: %s", code, errb.String())
	}
}

func TestRunVerifyErrors(t *testing.T) {
	day, stem := writeSet(t, "# Title\n\nBody.", false)
	cases := map[string]struct {
		path       string
		wantStderr string
	}{
		"not a set file":   {filepath.Join(day, "random.txt"), "not a draft set file"},
		"missing manifest": {filepath.Join(t.TempDir(), "source", "2026-09-06-x-body.md"), ""},
	}
	// Remove the manifest for the missing-manifest case's sibling lookup.
	if err := os.Remove(filepath.Join(day, "provenance", stem+"-c2pa.json")); err != nil {
		t.Fatal(err)
	}
	cases["manifest gone"] = struct {
		path       string
		wantStderr string
	}{filepath.Join(day, "final", stem+"-final.md"), "no manifest"}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var out, errb strings.Builder
			if code := runVerify(tc.path, verifyOptions{}, &out, &errb); code != 1 {
				t.Errorf("expected exit 1, got %d", code)
			}
			if tc.wantStderr != "" && !strings.Contains(errb.String(), tc.wantStderr) {
				t.Errorf("stderr = %q, want %q", errb.String(), tc.wantStderr)
			}
		})
	}
}

// A manifest that cannot be parsed is reported, not verified.
func TestRunVerifyReportsAForeignManifest(t *testing.T) {
	day, stem := writeSet(t, "# Title\n\nBody.", true)
	var out, errb strings.Builder
	if code := runVerify(filepath.Join(day, "final", stem+"-final.md"), verifyOptions{}, &out, &errb); code != 1 {
		t.Errorf("a foreign manifest should fail, got %d", code)
	}
	if !strings.Contains(out.String(), "Cannot verify.") {
		t.Errorf("output:\n%s", out.String())
	}
}

func TestASetIsFoundFromItsFinalFile(t *testing.T) {
	body, manifest, err := locateSet("/drafts/2026-09-06/final/2026-09-06-x-final.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(body, filepath.Join("2026-09-06", "source", "2026-09-06-x-body.md")) {
		t.Errorf("body = %s", body)
	}
	if !strings.HasSuffix(manifest, filepath.Join("provenance", "2026-09-06-x-c2pa.json")) {
		t.Errorf("manifest = %s", manifest)
	}
	if _, _, err := locateSet("/x/notaset.md"); err == nil {
		t.Error("a non-set filename must error")
	}
}

// writeRichSet builds a set whose manifest names a real source file and,
// optionally, leaves a kept ledger beside it, so --verify exercises the
// source-hashing and ledger-checking branches and the full report.
func writeRichSet(t *testing.T, sourceContent string, keepLedger bool, ungroundedNumber bool) (day, stem, sourcePath string) {
	t.Helper()
	return writeRichSetWith(t, sourceContent, keepLedger, ungroundedNumber, "")
}

// writeRichSetWith is writeRichSet for a run that records its ledger's file
// name in the manifest, as runs do since P0.13, and keeps it under that name.
func writeRichSetWith(t *testing.T, sourceContent string, keepLedger, ungroundedNumber bool, ledgerName string) (day, stem, sourcePath string) {
	t.Helper()
	day = t.TempDir()
	stem = "2026-09-06-rich"
	for _, d := range []string{"source", "final", "provenance"} {
		if err := os.MkdirAll(filepath.Join(day, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	sourcePath = filepath.Join(t.TempDir(), "paper.pdf")
	if err := os.WriteFile(sourcePath, []byte(sourceContent), 0o644); err != nil {
		t.Fatal(err)
	}
	body := "# Title\n\nThe system reached 0.82 on the test set."
	if ungroundedNumber {
		body += " Also 99 percent elsewhere."
	}
	saved := body + "\n"
	if err := os.WriteFile(filepath.Join(day, "source", stem+"-body.md"), []byte(saved), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(day, "final", stem+"-final.md"), []byte("---\nx: y\n---\n\n"+saved), 0o644); err != nil {
		t.Fatal(err)
	}
	ledgerBytes := []byte("# Verified Claim Ledger\n\nCLAIM: x\n")
	sum := sha256File(t, sourcePath)
	in := provenance.ManifestInput{
		Title: "Title", Body: saved, Version: "0.0.34", Engine: "claude", Model: "sonnet",
		Sources: []provenance.Source{{Path: sourcePath, SHA256: sum}},
	}
	if keepLedger {
		lsum := sha256Bytes(ledgerBytes)
		in.LedgerSHA256 = lsum
		name := stem + "-verified-claim-ledger.md"
		if ledgerName != "" {
			name, in.Ledger = ledgerName, ledgerName
		}
		if err := os.WriteFile(filepath.Join(day, name), ledgerBytes, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	att := provenance.Attribute(saved, nil)
	in.Attribution = &att
	man := provenance.NewManifest(in)
	mb, _ := json.MarshalIndent(man, "", "  ")
	if err := os.WriteFile(filepath.Join(day, "provenance", stem+"-c2pa.json"), mb, 0o644); err != nil {
		t.Fatal(err)
	}
	return day, stem, sourcePath
}

func TestRunVerifyChecksSourcesAndLedger(t *testing.T) {
	day, stem, sourcePath := writeRichSet(t, "the source text", true, true)
	final := filepath.Join(day, "final", stem+"-final.md")

	// Everything present and unchanged.
	var out, errb strings.Builder
	if code := runVerify(final, verifyOptions{}, &out, &errb); code != 0 {
		t.Fatalf("should verify, exit %d: %s", code, errb.String())
	}
	for _, want := range []string{"unchanged since it was read", "matches the verified claims", "written with", "carry a figure no claim contains"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("report missing %q:\n%s", want, out.String())
		}
	}

	// A changed source fails.
	if err := os.WriteFile(sourcePath, []byte("the source text, altered"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runVerify(final, verifyOptions{}, &out, &errb); code != 1 || !strings.Contains(out.String(), "differs from the source") {
		t.Errorf("a changed source should fail, exit %d:\n%s", code, out.String())
	}

	// An absent source is a note, not a failure.
	if err := os.Remove(sourcePath); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runVerify(final, verifyOptions{}, &out, &errb); code != 0 || !strings.Contains(out.String(), "not on this machine") {
		t.Errorf("an absent source must not fail, exit %d:\n%s", code, out.String())
	}

	// A sibling ledger from an earlier run in the same dated directory (sorting
	// lexicographically before stem) must not shadow this set's own ledger.
	otherLedger := filepath.Join(day, "2026-09-06-aaaa-earlier-verified-claim-ledger.md")
	if err := os.WriteFile(otherLedger, []byte("# Verified Claim Ledger\n\nCLAIM: unrelated earlier paper\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runVerify(final, verifyOptions{}, &out, &errb); code != 0 || !strings.Contains(out.String(), "matches the verified claims") {
		t.Errorf("sibling ledger in the same day folder broke verification, exit %d:\n%s", code, out.String())
	}
	// If no ledger matches the manifest's digest, findLedger falls back to the
	// first candidate so CheckArticle reports a ledger mismatch.
	if got := findLedger(day, stem, []byte(`{"assertions":[]}`)); string(got) != "# Verified Claim Ledger\n\nCLAIM: unrelated earlier paper\n" {
		t.Errorf("findLedger with unparseable manifest = %q", string(got))
	}
	if err := os.WriteFile(filepath.Join(day, stem+"-verified-claim-ledger.md"), []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runVerify(final, verifyOptions{}, &out, &errb); code != 1 {
		t.Errorf("tampered ledgers should fail verification, got %d", code)
	}
}

// A run cleans its own ledger up, but a failed job drafted into the same day
// folder leaves its ledger behind. That ledger belongs to another paper, so it
// must not be checked against this article's recorded digest.
func TestRunVerifyIgnoresAnotherPapersLedger(t *testing.T) {
	day, stem, _ := writeRichSet(t, "the source text", true, false)
	if err := os.Remove(filepath.Join(day, stem+"-verified-claim-ledger.md")); err != nil {
		t.Fatal(err)
	}
	foreign := filepath.Join(day, "2026-09-06-another-paper-verified-claim-ledger.md")
	if err := os.WriteFile(foreign, []byte("# Verified Claim Ledger\n\nCLAIM: another paper\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb strings.Builder
	final := filepath.Join(day, "final", stem+"-final.md")
	if code := runVerify(final, verifyOptions{}, &out, &errb); code != 0 || strings.Contains(out.String(), "does not match the recorded digest") {
		t.Errorf("another paper's ledger failed verification, exit %d:\n%s", code, out.String())
	}
}

// The pipeline names a ledger after the job's source, not the article, so a
// tampered ledger under that name is still this set's own and must fail.
func TestRunVerifyChecksALedgerNamedForTheSource(t *testing.T) {
	day, stem, _ := writeRichSet(t, "the source text", true, false)
	if err := os.Remove(filepath.Join(day, stem+"-verified-claim-ledger.md")); err != nil {
		t.Fatal(err)
	}
	own := filepath.Join(day, "2026-09-06-paper-verified-claim-ledger.md")
	if err := os.WriteFile(own, []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb strings.Builder
	final := filepath.Join(day, "final", stem+"-final.md")
	if code := runVerify(final, verifyOptions{}, &out, &errb); code != 1 || !strings.Contains(out.String(), "does not match the recorded digest") {
		t.Errorf("a tampered source-named ledger should fail, exit %d:\n%s", code, out.String())
	}
}

// A ledger now carries its run's token in its name. A tampered one is still
// this set's own, and must still fail.
func TestRunVerifyChecksALedgerNamedForTheRun(t *testing.T) {
	day, stem, _ := writeRichSet(t, "the source text", true, false)
	if err := os.Remove(filepath.Join(day, stem+"-verified-claim-ledger.md")); err != nil {
		t.Fatal(err)
	}
	own := filepath.Join(day, "2026-09-06-paper.0a1b2c3d-verified-claim-ledger.md")
	if err := os.WriteFile(own, []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb strings.Builder
	final := filepath.Join(day, "final", stem+"-final.md")
	if code := runVerify(final, verifyOptions{}, &out, &errb); code != 1 || !strings.Contains(out.String(), "does not match the recorded digest") {
		t.Errorf("a tampered run-named ledger should fail, exit %d:\n%s", code, out.String())
	}
}

func sha256File(t *testing.T, path string) string {
	t.Helper()
	got, ok, err := digestSource(path)
	if !ok || err != nil {
		t.Fatalf("hashing %s failed", path)
	}
	return got
}

func sha256Bytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func TestVerifyShortensHashesAndSkipsEmptyNames(t *testing.T) {
	if shortHash("abcdef0123456789") != "abcdef012345" {
		t.Errorf("shortHash long = %q", shortHash("abcdef0123456789"))
	}
	if shortHash("short") != "short" {
		t.Errorf("shortHash short = %q", shortHash("short"))
	}
	if firstNonEmpty("", "fallback") != "fallback" || firstNonEmpty("real", "x") != "real" || firstNonEmpty("  ", "b") != "b" {
		t.Error("firstNonEmpty")
	}
}

// A signed set verifies its signature: --verify reports the SIGNATURE section,
// accepts a valid dev-cert credential (untrusted but valid), and fails when the
// body is altered after signing.
func TestRunVerifySignature(t *testing.T) {
	if !c2paAvailable() {
		t.Skip("c2patool not installed")
	}
	day, stem := writeSet(t, "# Title\n\nA grounded sentence about a result.", false)
	certPath, keyPath := c2patest.MustChain(t.TempDir())
	bodyPath := filepath.Join(day, "source", stem+"-body.md")
	manifestPath := filepath.Join(day, "provenance", stem+"-c2pa.json")
	manifest, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	cred, err := c2paSign(bodyPath, manifest, certPath, keyPath)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	sidecarPath := strings.TrimSuffix(manifestPath, ".json") + ".c2pa"
	if err := os.WriteFile(sidecarPath, cred, 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errb strings.Builder
	if code := runVerify(filepath.Join(day, "final", stem+"-final.md"), verifyOptions{}, &out, &errb); code != 0 {
		t.Errorf("signed verify: exit %d, out %s", code, out.String())
	}
	if !strings.Contains(out.String(), "SIGNATURE") || !strings.Contains(out.String(), "valid") {
		t.Errorf("verify output missing signature section:\n%s", out.String())
	}

	// Alter the body after signing: the signature must now fail.
	if err := os.WriteFile(bodyPath, []byte("# Title\n\nAn altered sentence.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errb.Reset()
	if code := runVerify(bodyPath, verifyOptions{}, &out, &errb); code != 1 {
		t.Errorf("tampered signed verify: exit %d, want 1\n%s", code, out.String())
	}
}

func c2paAvailable() bool { return c2pa.Available() }

func c2paSign(bodyPath string, manifest []byte, cert, key string) ([]byte, error) {
	return c2pa.Sign(context.Background(), bodyPath, manifest, c2pa.Signer{CertPath: cert, KeyPath: key})
}

func TestPrintSignatureReportStates(t *testing.T) {
	cases := []struct {
		name    string
		sig     provenance.SignatureState
		wantOK  bool
		wantSub string
	}{
		{"unchecked", provenance.SignatureState{Present: true, Checked: false}, true, "install c2patool"},
		{"invalid", provenance.SignatureState{Present: true, Checked: true, Valid: false}, false, "INVALID"},
		{"valid trusted", provenance.SignatureState{Present: true, Checked: true, Valid: true, Trusted: true}, true, "trusted"},
		{"valid untrusted", provenance.SignatureState{Present: true, Checked: true, Valid: true, Trusted: false}, true, "trust list"},
	}
	for _, tc := range cases {
		var b strings.Builder
		sig := tc.sig
		if got := printSignatureReport(&b, &sig); got != tc.wantOK {
			t.Errorf("%s: ok = %v, want %v", tc.name, got, tc.wantOK)
		}
		if !strings.Contains(b.String(), tc.wantSub) {
			t.Errorf("%s: output %q missing %q", tc.name, b.String(), tc.wantSub)
		}
	}
}

func TestASignatureIsReportedOnlyWithACredential(t *testing.T) {
	origA, origV := c2paAvail, c2paVerify
	defer func() { c2paAvail, c2paVerify = origA, origV }()

	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "x-c2pa.json")
	sidecarPath := filepath.Join(dir, "x-c2pa.c2pa")
	bodyPath := filepath.Join(dir, "x-body.md")

	// No sidecar -> nil.
	if sig := signatureFor(bodyPath, manifestPath, false, verifyOptions{}); sig != nil {
		t.Errorf("no credential should yield nil, got %+v", sig)
	}
	if err := os.WriteFile(sidecarPath, []byte("cred"), 0o644); err != nil {
		t.Fatal(err)
	}
	mb, _ := json.Marshal(provenance.NewManifest(provenance.ManifestInput{Title: "x", Body: "b\n"}))
	if err := os.WriteFile(manifestPath, mb, 0o644); err != nil {
		t.Fatal(err)
	}

	// c2patool absent -> present, unchecked, not a failure.
	c2paAvail = func() bool { return false }
	sig := signatureFor(bodyPath, manifestPath, false, verifyOptions{})
	if sig == nil || !sig.Present || sig.Checked {
		t.Errorf("absent c2patool: %+v", sig)
	}

	c2paAvail = func() bool { return true }

	// verify error -> checked, invalid.
	c2paVerify = func(context.Context, string, []byte, string) (c2pa.Report, error) { return c2pa.Report{}, errVerify }
	sig = signatureFor(bodyPath, manifestPath, false, verifyOptions{})
	if sig == nil || !sig.Checked || sig.Valid {
		t.Errorf("verify error: %+v", sig)
	}

	// valid, untrusted.
	c2paVerify = func(context.Context, string, []byte, string) (c2pa.Report, error) {
		return c2pa.Report{SignatureValid: true, Trusted: false, State: "Valid", Assertions: signedAssertions(t, manifestPath)}, nil
	}
	sig = signatureFor(bodyPath, manifestPath, false, verifyOptions{})
	if sig == nil || !sig.Valid || sig.Trusted {
		t.Errorf("valid untrusted: %+v", sig)
	}

	// valid, but signing none of the manifest's assertions -> invalid.
	c2paVerify = func(context.Context, string, []byte, string) (c2pa.Report, error) {
		return c2pa.Report{SignatureValid: true, Trusted: true, State: "Valid"}, nil
	}
	sig = signatureFor(bodyPath, manifestPath, false, verifyOptions{})
	if sig == nil || sig.Valid || sig.Unbound == "" {
		t.Errorf("unbound credential: %+v", sig)
	}

	// the manifest gone -> invalid, not a panic.
	_ = os.Remove(manifestPath)
	c2paVerify = func(context.Context, string, []byte, string) (c2pa.Report, error) {
		return c2pa.Report{SignatureValid: true, State: "Valid"}, nil
	}
	if sig = signatureFor(bodyPath, manifestPath, false, verifyOptions{}); sig == nil || sig.Valid || sig.Unbound == "" {
		t.Errorf("unreadable manifest: %+v", sig)
	}
}

var errVerify = errString("verify blew up")

type errString string

func (e errString) Error() string { return string(e) }

func TestRunVerifyJSON(t *testing.T) {
	day, stem := writeSet(t, "# Title\n\nA grounded sentence about a result.", false)
	var out, errb strings.Builder
	code := runVerifyJSON(filepath.Join(day, "final", stem+"-final.md"), verifyOptions{}, &out, &errb)
	if code != 0 {
		t.Fatalf("exit %d, stderr %s\n%s", code, errb.String(), out.String())
	}
	var rec provenance.VerificationRecord
	if err := json.Unmarshal([]byte(out.String()), &rec); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, out.String())
	}
	if rec.Kind != provenance.RecordKind || !rec.Verified {
		t.Errorf("record = %+v", rec)
	}

	// A tampered set: the JSON record reports verified=false and exits 1.
	body := filepath.Join(day, "source", stem+"-body.md")
	if err := os.WriteFile(body, []byte("# Title\n\nAltered.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errb.Reset()
	if code := runVerifyJSON(body, verifyOptions{}, &out, &errb); code != 1 {
		t.Errorf("tampered exit = %d, want 1", code)
	}
	var rec2 provenance.VerificationRecord
	_ = json.Unmarshal([]byte(out.String()), &rec2)
	if rec2.Verified || rec2.Article.Matches {
		t.Errorf("tampered record should not verify: %+v", rec2)
	}
}

func TestRunVerifyJSONLoadError(t *testing.T) {
	var out, errb strings.Builder
	if code := runVerifyJSON("/no/such/x-final.md", verifyOptions{}, &out, &errb); code != 1 {
		t.Errorf("missing file exit = %d, want 1", code)
	}
}

func TestRunVerifyJSONManifestProblem(t *testing.T) {
	// A tampered/empty manifest yields a report with Problems: the JSON record
	// reports verified=false and no signature is attempted.
	day, stem := writeSet(t, "# Title\n\nA sentence.", true)
	var out, errb strings.Builder
	if code := runVerifyJSON(filepath.Join(day, "final", stem+"-final.md"), verifyOptions{}, &out, &errb); code != 1 {
		t.Fatalf("exit = %d, want 1\n%s", code, out.String())
	}
	var rec provenance.VerificationRecord
	if err := json.Unmarshal([]byte(out.String()), &rec); err != nil {
		t.Fatal(err)
	}
	if rec.Verified || rec.Signature != nil {
		t.Errorf("record with manifest problems should be unverified and skip signature: %+v", rec)
	}
}

func TestRunVerifyWithMockedSignatures(t *testing.T) {
	origA, origV := c2paAvail, c2paVerify
	defer func() { c2paAvail, c2paVerify = origA, origV }()

	day, stem := writeSet(t, "# Title\n\nA grounded sentence about a result.", false)
	manifestPath := filepath.Join(day, "provenance", stem+"-c2pa.json")
	sidecarPath := strings.TrimSuffix(manifestPath, ".json") + ".c2pa"
	if err := os.WriteFile(sidecarPath, []byte("fake-c2pa-signature"), 0o644); err != nil {
		t.Fatal(err)
	}

	finalPath := filepath.Join(day, "final", stem+"-final.md")

	t.Run("c2patool not installed", func(t *testing.T) {
		c2paAvail = func() bool { return false }
		var out, errb strings.Builder
		code := runVerify(finalPath, verifyOptions{}, &out, &errb)
		if code != 0 {
			t.Errorf("exit = %d, want 0", code)
		}
		if !strings.Contains(out.String(), "install c2patool to verify its signature") {
			t.Errorf("missing unchecked message:\n%s", out.String())
		}
		out.Reset()
		errb.Reset()
		code = runVerifyJSON(finalPath, verifyOptions{}, &out, &errb)
		if code != 0 {
			t.Errorf("json exit = %d, want 0", code)
		}
	})

	t.Run("valid and trusted signature", func(t *testing.T) {
		c2paAvail = func() bool { return true }
		c2paVerify = func(context.Context, string, []byte, string) (c2pa.Report, error) {
			return c2pa.Report{SignatureValid: true, Trusted: true, State: "Valid", Assertions: signedAssertions(t, manifestPath)}, nil
		}
		var out, errb strings.Builder
		code := runVerify(finalPath, verifyOptions{}, &out, &errb)
		if code != 0 {
			t.Errorf("exit = %d, want 0", code)
		}
		if !strings.Contains(out.String(), "valid and trusted") {
			t.Errorf("missing valid and trusted message:\n%s", out.String())
		}
		out.Reset()
		errb.Reset()
		code = runVerifyJSON(finalPath, verifyOptions{}, &out, &errb)
		if code != 0 {
			t.Errorf("json exit = %d, want 0", code)
		}
	})

	// c2patool says Valid, but the data hash excludes the article: the
	// exclusion-range attack. The article's own digests still match, so the
	// signature is the only thing that can fail it.
	t.Run("signature over an excluded article", func(t *testing.T) {
		c2paAvail = func() bool { return true }
		c2paVerify = func(context.Context, string, []byte, string) (c2pa.Report, error) {
			return c2pa.Report{State: "Valid", Uncovered: "the credential's data hash excludes 1 byte range(s) of the article"}, nil
		}
		var out, errb strings.Builder
		if code := runVerify(finalPath, verifyOptions{}, &out, &errb); code != 1 || !strings.Contains(out.String(), "INVALID — the credential's data hash excludes") {
			t.Errorf("exit %d\n%s", code, out.String())
		}
		rec := verifyJSON(t, finalPath)
		if rec.Verified || rec.Signature == nil || rec.Signature.Valid || !strings.Contains(rec.Signature.Uncovered, "excludes") {
			t.Errorf("record = %+v, signature %+v", rec, rec.Signature)
		}
	})

	t.Run("valid untrusted signature", func(t *testing.T) {
		c2paAvail = func() bool { return true }
		c2paVerify = func(context.Context, string, []byte, string) (c2pa.Report, error) {
			return c2pa.Report{SignatureValid: true, Trusted: false, State: "Valid", Assertions: signedAssertions(t, manifestPath)}, nil
		}
		var out, errb strings.Builder
		code := runVerify(finalPath, verifyOptions{}, &out, &errb)
		if code != 0 {
			t.Errorf("exit = %d, want 0", code)
		}
		if !strings.Contains(out.String(), "trust list") {
			t.Errorf("missing untrusted message:\n%s", out.String())
		}
	})

	t.Run("invalid signature", func(t *testing.T) {
		c2paAvail = func() bool { return true }
		c2paVerify = func(context.Context, string, []byte, string) (c2pa.Report, error) {
			return c2pa.Report{SignatureValid: false, Trusted: false, State: "Invalid"}, nil
		}
		var out, errb strings.Builder
		code := runVerify(finalPath, verifyOptions{}, &out, &errb)
		if code != 1 {
			t.Errorf("exit = %d, want 1", code)
		}
		if !strings.Contains(out.String(), "INVALID") {
			t.Errorf("missing INVALID message:\n%s", out.String())
		}
		out.Reset()
		errb.Reset()
		code = runVerifyJSON(finalPath, verifyOptions{}, &out, &errb)
		if code != 1 {
			t.Errorf("json exit = %d, want 1", code)
		}
	})

	t.Run("verify returns error", func(t *testing.T) {
		c2paAvail = func() bool { return true }
		c2paVerify = func(context.Context, string, []byte, string) (c2pa.Report, error) {
			return c2pa.Report{}, fmt.Errorf("c2patool failed")
		}
		var out, errb strings.Builder
		code := runVerify(finalPath, verifyOptions{}, &out, &errb)
		if code != 1 {
			t.Errorf("exit = %d, want 1", code)
		}
		out.Reset()
		errb.Reset()
		code = runVerifyJSON(finalPath, verifyOptions{}, &out, &errb)
		if code != 1 {
			t.Errorf("json exit = %d, want 1", code)
		}
	})
}

// signedAssertions returns the assertions of the manifest at path keyed by
// label, as c2patool reports the ones a credential signed.
func signedAssertions(t *testing.T, path string) map[string]json.RawMessage {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Assertions []struct {
			Label string          `json:"label"`
			Data  json.RawMessage `json:"data"`
		} `json:"assertions"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	out := map[string]json.RawMessage{}
	for _, a := range m.Assertions {
		out[a.Label] = a.Data
	}
	return out
}

// A valid signature proves the article bytes are unchanged; the digests of
// the sources and the ledger, and any review, live in the unsigned manifest
// beside it. A credential must vouch for those too, or they could be
// rewritten under a signature that still verifies.
func TestRunVerifyFailsACredentialThatDoesNotVouchForTheManifest(t *testing.T) {
	origA, origV := c2paAvail, c2paVerify
	defer func() { c2paAvail, c2paVerify = origA, origV }()

	cases := map[string]func(t *testing.T, manifestPath string){
		"grounding edited after signing": func(t *testing.T, p string) {
			b, _ := os.ReadFile(p)
			edited := strings.Replace(string(b), `"engine": "claude"`, `"engine": "forged"`, 1)
			if edited == string(b) {
				t.Fatal("fixture is wrong: no engine field to edit")
			}
			_ = os.WriteFile(p, []byte(edited), 0o644)
		},
		"review added after signing": func(t *testing.T, p string) {
			b, _ := os.ReadFile(p)
			body, _ := os.ReadFile(strings.Replace(strings.Replace(p, "provenance", "source", 1), "-c2pa.json", "-body.md", 1))
			updated, _, err := provenance.Attest(b, string(body), "Mallory", time.Unix(0, 0))
			if err != nil {
				t.Fatal(err)
			}
			_ = os.WriteFile(p, updated, 0o644)
		},
	}
	for name, tamper := range cases {
		t.Run(name, func(t *testing.T) {
			day, stem := writeSet(t, "# Title\n\nA grounded sentence about a result.", false)
			manifestPath := filepath.Join(day, "provenance", stem+"-c2pa.json")
			if err := os.WriteFile(strings.TrimSuffix(manifestPath, ".json")+".c2pa", []byte("cred"), 0o644); err != nil {
				t.Fatal(err)
			}
			signed := signedAssertions(t, manifestPath)
			c2paAvail = func() bool { return true }
			c2paVerify = func(context.Context, string, []byte, string) (c2pa.Report, error) {
				return c2pa.Report{SignatureValid: true, Trusted: true, State: "Valid", Assertions: signed}, nil
			}
			finalPath := filepath.Join(day, "final", stem+"-final.md")
			var out, errb strings.Builder
			if code := runVerify(finalPath, verifyOptions{}, &out, &errb); code != 0 {
				t.Fatalf("the untampered set must verify: exit %d\n%s", code, out.String())
			}

			tamper(t, manifestPath)
			out.Reset()
			if code := runVerify(finalPath, verifyOptions{}, &out, &errb); code != 1 {
				t.Errorf("exit = %d, want 1: the credential does not vouch for this manifest\n%s", code, out.String())
			}
			if !strings.Contains(out.String(), "does not vouch") {
				t.Errorf("the report does not say why:\n%s", out.String())
			}
			out.Reset()
			if code := runVerifyJSON(finalPath, verifyOptions{}, &out, &errb); code != 1 || !strings.Contains(out.String(), `"unbound"`) {
				t.Errorf("--json: exit %d, want 1 with an unbound reason:\n%s", code, out.String())
			}
		})
	}
}

// A manifest that records a signed credential, with none beside it, has lost
// its signature: verifying it as an unsigned set would let anyone strip a
// credential that no longer matched and pass. The JSON record says so too.
func TestRunVerifyFailsWhenARecordedCredentialIsMissing(t *testing.T) {
	day, stem := writeSet(t, "# Title\n\nA grounded sentence about a result.", false)
	manifestPath := filepath.Join(day, "provenance", stem+"-c2pa.json")
	b, _ := os.ReadFile(manifestPath)
	marked := strings.Replace(string(b), `"article_sha256"`, `"signed": true, "article_sha256"`, 1)
	if marked == string(b) {
		t.Fatal("fixture is wrong: no grounding to mark")
	}
	if err := os.WriteFile(manifestPath, []byte(marked), 0o644); err != nil {
		t.Fatal(err)
	}
	finalPath := filepath.Join(day, "final", stem+"-final.md")
	var out, errb strings.Builder
	if code := runVerify(finalPath, verifyOptions{}, &out, &errb); code != 1 || !strings.Contains(out.String(), "MISSING") {
		t.Errorf("exit = %d, want 1 and the credential reported missing:\n%s", code, out.String())
	}
	out.Reset()
	if code := runVerifyJSON(finalPath, verifyOptions{}, &out, &errb); code != 1 || !strings.Contains(out.String(), `"expected": true`) {
		t.Errorf("--json: exit %d, want 1 with the credential expected:\n%s", code, out.String())
	}
}

// A program reading --verify --json gets a record on stdout even when the set
// cannot be loaded, so it never has to tell "unverified" from "no output".
func TestRunVerifyJSONRecordsASetThatCannotBeLoaded(t *testing.T) {
	var out, errb strings.Builder
	code := runVerifyJSON(filepath.Join(t.TempDir(), "missing-final.md"), verifyOptions{}, &out, &errb)
	if code != 1 {
		t.Errorf("exit = %d, want 1", code)
	}
	var rec struct {
		Kind     string `json:"kind"`
		Verified bool   `json:"verified"`
		Error    string `json:"error"`
	}
	if err := json.Unmarshal([]byte(out.String()), &rec); err != nil {
		t.Fatalf("stdout is not a record: %v\n%q", err, out.String())
	}
	if rec.Kind != provenance.RecordKind || rec.Verified || rec.Error == "" {
		t.Errorf("record = %+v, want an unverified record with an error", rec)
	}
}

// --require-signature turns --verify into a gate that an unsigned set, or a
// signature that could not be checked, does not pass.
func TestRunVerifyRequireSignature(t *testing.T) {
	origA, origV := c2paAvail, c2paVerify
	defer func() { c2paAvail, c2paVerify = origA, origV }()
	day, stem := writeSet(t, "# Title\n\nA grounded sentence about a result.", false)
	final := filepath.Join(day, "final", stem+"-final.md")
	manifestPath := filepath.Join(day, "provenance", stem+"-c2pa.json")

	if code, out, _ := runCLI(t, "--verify", final); code != 0 {
		t.Fatalf("an unsigned set verifies without the flag: exit %d\n%s", code, out)
	}
	if code, out, _ := runCLI(t, "--verify", final, "--require-signature"); code != 1 || !strings.Contains(out, "--require-signature needs a valid signed credential") {
		t.Errorf("unsigned set: exit %d, want 1\n%s", code, out)
	}
	if code, out, _ := runCLI(t, "--verify", final, "--require-signature", "--json"); code != 1 || !strings.Contains(out, `"required": true`) {
		t.Errorf("unsigned set, --json: exit %d, want 1\n%s", code, out)
	}

	if err := os.WriteFile(strings.TrimSuffix(manifestPath, ".json")+".c2pa", []byte("cred"), 0o644); err != nil {
		t.Fatal(err)
	}
	c2paAvail = func() bool { return false }
	if code, out, _ := runCLI(t, "--verify", final, "--require-signature"); code != 1 || !strings.Contains(out, "needs c2patool") {
		t.Errorf("unchecked credential: exit %d, want 1\n%s", code, out)
	}
	c2paAvail = func() bool { return true }
	c2paVerify = func(context.Context, string, []byte, string) (c2pa.Report, error) {
		return c2pa.Report{SignatureValid: true, State: "Valid", Assertions: signedAssertions(t, manifestPath)}, nil
	}
	if code, out, _ := runCLI(t, "--verify", final, "--require-signature"); code != 0 {
		t.Errorf("valid, bound credential: exit %d, want 0\n%s", code, out)
	}
}

// A run since v0.0.53 binds the manifest to its JSON ledger and leaves a text
// view of it alongside. The view does not match the digest and must not be
// taken for a tampered ledger; a changed JSON ledger must still fail.
func TestRunVerifyChecksTheJSONLedgerBesideItsTextView(t *testing.T) {
	day, stem, _ := writeRichSet(t, "the source text", true, true)
	text := filepath.Join(day, stem+"-verified-claim-ledger.md")
	ledger, err := os.ReadFile(text)
	if err != nil {
		t.Fatal(err)
	}
	json := filepath.Join(day, stem+"-verified-claim-ledger.json")
	if err := os.Rename(text, json); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(text, []byte("# Verified Claim Ledger (text view)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb strings.Builder
	final := filepath.Join(day, "final", stem+"-final.md")
	if code := runVerify(final, verifyOptions{}, &out, &errb); code != 0 || !strings.Contains(out.String(), "matches the verified claims") {
		t.Fatalf("a JSON ledger beside its view should verify, exit %d:\n%s", code, out.String())
	}
	if err := os.WriteFile(json, append(ledger, ' '), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runVerify(final, verifyOptions{}, &out, &errb); code != 1 || !strings.Contains(out.String(), "does not match the recorded digest") {
		t.Errorf("a changed JSON ledger should fail, exit %d:\n%s", code, out.String())
	}
}

// writeDerivingSet is writeSet with one derivation recorded in the manifest.
func writeDerivingSet(t *testing.T, result string) string {
	t.Helper()
	day, stem := writeSet(t, "# Title\n\nOurs beat the base by 0.08.", false)
	saved := "# Title\n\nOurs beat the base by 0.08.\n"
	att := provenance.Attribute(saved, nil)
	man := provenance.NewManifest(provenance.ManifestInput{
		Title: "x", Body: saved, Version: "0.0.58", Engine: "claude", Attribution: &att,
		Derivations: []data.Derivation{{Op: "sub", A: "d1", B: "d2", AValue: "0.82", BValue: "0.74", Result: result}},
	})
	mb, _ := json.MarshalIndent(man, "", "  ")
	p := filepath.Join(day, "provenance", stem+"-c2pa.json")
	if err := os.WriteFile(p, mb, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRunVerifyRecomputesDerivations(t *testing.T) {
	var out, errb strings.Builder
	if code := runVerify(writeDerivingSet(t, "0.08"), verifyOptions{}, &out, &errb); code != 0 || !strings.Contains(out.String(), "1 recomputed and correct (no ledger kept to check their values)") {
		t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
	}
	out.Reset()
	if code := runVerify(writeDerivingSet(t, "0.09"), verifyOptions{}, &out, &errb); code != 1 ||
		!strings.Contains(out.String(), "= 0.08, not 0.09") || !strings.Contains(out.String(), "A number derived from data no longer holds") {
		t.Fatalf("an edited derivation: exit %d:\n%s", code, out.String())
	}
	out.Reset()
	if code := runVerifyJSON(writeDerivingSet(t, "0.09"), verifyOptions{}, &out, &errb); code != 1 || !strings.Contains(out.String(), `"recomputed": 1`) {
		t.Fatalf("JSON record: exit %d:\n%s", code, out.String())
	}
}

// A successful run removes its own ledger, and a failed attempt on the same
// sources leaves one behind under its own run token. The manifest names the
// run's ledger, so the leftover is not this set's and is never compared
// (F53: 5 of 8 resumed articles failed --verify this way).
func TestVerifyIgnoresFailedAttemptLedger(t *testing.T) {
	const own = "2026-09-06-paper.aaaaaaaa" + pipeline.LedgerJSONSuffix
	day, stem, _ := writeRichSetWith(t, "the source text", true, false, own)
	if err := os.Remove(filepath.Join(day, own)); err != nil {
		t.Fatal(err)
	}
	leftover := filepath.Join(day, "2026-09-06-paper.bbbbbbbb"+pipeline.LedgerJSONSuffix)
	if err := os.WriteFile(leftover, []byte(`{"claims":["from the failed attempt"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	final := filepath.Join(day, "final", stem+"-final.md")
	var out, errb strings.Builder
	if code := runVerify(final, verifyOptions{}, &out, &errb); code != 0 || strings.Contains(out.String(), "does not match") {
		t.Fatalf("a failed attempt's ledger failed verification, exit %d:\n%s", code, out.String())
	}

	// The run's own ledger, or its text view, edited is still reported.
	for _, name := range []string{own, strings.TrimSuffix(own, pipeline.LedgerJSONSuffix) + pipeline.LedgerSuffix} {
		path := filepath.Join(day, name)
		if err := os.WriteFile(path, []byte("tampered"), 0o644); err != nil {
			t.Fatal(err)
		}
		out.Reset()
		if code := runVerify(final, verifyOptions{}, &out, &errb); code != 1 || !strings.Contains(out.String(), "does not match the recorded digest") {
			t.Errorf("tampered %s should fail, exit %d:\n%s", name, code, out.String())
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
}
