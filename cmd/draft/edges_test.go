// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/pdf"
	"github.com/sebastienrousseau/draft/pipeline"
	"github.com/sebastienrousseau/draft/provenance"
)

// A configuration problem recovered from is still reported on --attest, so a
// reviewer signing off is not working from a configuration they did not mean.
func TestAttestReportsConfigurationWarnings(t *testing.T) {
	hermeticAttest(t)
	t.Setenv("DRAFT_NUM_CTX", "lots")
	day, stem := writeSet(t, "# Title\n\nA sentence.", false)
	code, _, errs := runCLI(t, "--attest", filepath.Join(day, "source", stem+"-body.md"), "--reviewed-by", "Ada")
	if code != 0 || !strings.Contains(errs, "draft: warning:") || !strings.Contains(errs, "DRAFT_NUM_CTX") {
		t.Errorf("exit %d: %q", code, errs)
	}
}

// signReview refuses a manifest it cannot mark as signed rather than signing
// a credential the manifest would not admit to.
func TestSignReviewRefusesAnUnreadableManifest(t *testing.T) {
	orig := c2paAvail
	t.Cleanup(func() { c2paAvail = orig })
	c2paAvail = func() bool { return true }
	cfg := config.Config{SignCert: "/certs/cert.pem", SignKey: "/certs/key.pem"}
	if m, cred, err := signReview(cfg, "body.md", "paper-c2pa.json", []byte("not json")); err == nil || m != nil || cred != nil || !strings.Contains(err.Error(), "not a draft manifest") {
		t.Errorf("signReview = %q, %q, %v", m, cred, err)
	}
}

// The doctor's olmOCR probe asks the server which models it serves.
func TestDefaultProbesAskTheOCRServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"data":[{"id":"olmocr"}]}`)
	}))
	defer srv.Close()
	probe := defaultProbes().ocrServed
	if err := probe(pdf.OCRServer{URL: srv.URL, Model: "olmocr"}); err != nil {
		t.Errorf("a served model: %v", err)
	}
	if err := probe(pdf.OCRServer{URL: srv.URL, Model: "other"}); err == nil || !strings.Contains(err.Error(), "does not serve other") {
		t.Errorf("a model not served: %v", err)
	}
}

func TestPrintPlanShowsTheStyle(t *testing.T) {
	var out strings.Builder
	cfg := config.Config{StylePath: "house.md"}
	cfg.Style.MinWords, cfg.Style.MaxWords = 800, 1200
	printPlan(&out, cfg, pipeline.DryRunReport{Engines: map[engine.Kind]string{}})
	if !strings.Contains(out.String(), "Style            house.md (800-1200 words)") {
		t.Errorf("plan:\n%s", out.String())
	}
}

// A job that wrote no provenance has none in its record, rather than an
// object of empty paths a consumer would try to open.
func TestProvenanceForAJobThatWroteNone(t *testing.T) {
	if p := provenanceFor(pipeline.DoneEvent{}); p != nil {
		t.Errorf("provenanceFor = %+v", p)
	}
	if p := provenanceFor(pipeline.DoneEvent{ManifestPath: "m.json", Sentences: 3}); p == nil || p.Manifest != "m.json" || p.Sentences != 3 {
		t.Errorf("provenanceFor = %+v", p)
	}
}

// A record that cannot be written is reported on stderr, and the job's own
// outcome is still counted as it was.
func TestRunHeadlessJSONReportsARecordItCannotWrite(t *testing.T) {
	cfg, full := sourceFile(t, "paper.txt")
	var errb strings.Builder
	jobs := []pipeline.Job{{Sources: []string{full}}}
	if failures := runHeadlessJSON(context.Background(), cfg, pipeline.NewRunner(cfg, []engine.Engine{stubEngine{}}, nil), jobs, failingWriter{}, &errb); failures != 0 {
		t.Errorf("failures = %d", failures)
	}
	if !strings.Contains(errb.String(), "draft: closed") {
		t.Errorf("stderr:\n%s", errb.String())
	}
}

func TestHelpLinesOfAnUnknownSection(t *testing.T) {
	if got := helpLines("No such section"); got != nil {
		t.Errorf("helpLines = %q", got)
	}
}

func TestStatsReportsJSONItCannotWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "runs.json")
	if err := os.WriteFile(path, []byte(recordedRuns), 0o600); err != nil {
		t.Fatal(err)
	}
	var errb strings.Builder
	if code := runStats([]string{path}, true, failingWriter{}, &errb); code != 1 || !strings.Contains(errb.String(), "draft: closed") {
		t.Errorf("exit %d: %q", code, errb.String())
	}
}

// findLedger passes over a candidate it cannot read, and over another
// paper's ledger, to the one named for the article.
func TestFindLedgerSkipsWhatItCannotReadOrDoesNotOwn(t *testing.T) {
	day := t.TempDir()
	if err := os.Mkdir(filepath.Join(day, "a-directory"+pipeline.LedgerJSONSuffix), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(day, "another-paper"+pipeline.LedgerSuffix), "theirs")
	man := provenance.NewManifest(provenance.ManifestInput{Title: "x", Body: "A sentence.\n", Version: "0.0.58", Engine: "claude", LedgerSHA256: strings.Repeat("0", 64)})
	mb, err := json.Marshal(man)
	if err != nil {
		t.Fatal(err)
	}
	if got := findLedger(day, "paper", mb); got != nil {
		t.Errorf("a ledger with no owner was taken: %q", got)
	}
	writeFile(t, filepath.Join(day, "paper"+pipeline.LedgerSuffix), "ours")
	if got := findLedger(day, "paper", mb); string(got) != "ours" {
		t.Errorf("findLedger = %q, want the article's own", got)
	}
}

// A derivation that no longer holds is reported alone: saying the rest were
// recomputed and correct beside it would read as a pass. Derivations whose
// values were checked against the ledger say so.
func TestABrokenDerivationIsReportedAlone(t *testing.T) {
	var rows []string
	row := func(status, label, detail string) { rows = append(rows, status+" "+label+" "+detail) }
	printDerivations(row, provenance.CheckReport{Derivations: 2, DerivationProblems: []string{"d1 - d2 = 0.08, not 0.09"}})
	if len(rows) != 1 || rows[0] != "!! derivation d1 - d2 = 0.08, not 0.09" {
		t.Errorf("rows %q", rows)
	}
	rows = nil
	printDerivations(row, provenance.CheckReport{Derivations: 2, DerivationValuesChecked: true})
	if len(rows) != 1 || rows[0] != "ok derivations 2 recomputed and correct; their values match the claim ledger" {
		t.Errorf("rows %q", rows)
	}
}

// A source that opens but cannot be read is as good as absent: nothing about
// it can be confirmed, and nothing about it is wrong either.
func TestDigestSourceTreatsAFailedReadAsAbsent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "paper.pdf")
	writeFile(t, path, "the source")
	orig := openSource
	t.Cleanup(func() { openSource = orig })
	openSource = func(string) (io.ReadCloser, error) {
		return io.NopCloser(iotest.ErrReader(errors.New("input/output error"))), nil
	}
	if sum, found, err := digestSource(path); found || sum != "" || err != nil {
		t.Errorf("digestSource = %q, %v, %v", sum, found, err)
	}
}
