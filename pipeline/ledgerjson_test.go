// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
)

// The manifest's ledger digest names the JSON ledger's bytes, and a text
// view of the same records is written beside it.
func TestSaveLedgerBindsTheDigestToTheJSON(t *testing.T) {
	r := NewRunner(testConfig(t), nil, nil)
	r.sourceDigests = []SourceDigest{{Path: "/home/user/papers/paper.pdf", SHA256: strings.Repeat("0", 64)}}
	path := filepath.Join(t.TempDir(), "run"+LedgerJSONSuffix)
	rec := keptRecord
	rec.Section = "paper section 1"
	r.saveLedger(path, []claims.Record{rec}, 2)

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256Hex(string(data)); got != r.ledgerDigest {
		t.Errorf("digest %s does not name the JSON ledger (%s)", r.ledgerDigest, got)
	}
	for _, want := range []string{`"schema":2`, `"section":"paper section 1"`, `"dropped":2`, `"path":"paper.pdf"`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("ledger lacks %s: %s", want, data)
		}
	}
	if strings.Contains(string(data), "/home/user") {
		t.Errorf("ledger carries a directory path: %s", data)
	}
	view, err := os.ReadFile(filepath.Join(filepath.Dir(path), "run"+LedgerSuffix))
	if err != nil {
		t.Fatalf("no text view: %v", err)
	}
	if !strings.Contains(string(view), "CLAIM: "+keptRecord.Claim) {
		t.Errorf("text view lacks the claim:\n%s", view)
	}
}

// The text view is written after the JSON, so it can be the newer file;
// resume still reads the JSON, which keeps what the view cannot.
func TestResumePrefersTheJSONLedgerOverItsNewerView(t *testing.T) {
	r, job, out, _ := resumeRunner(t, okEngine("fake"))
	jsonPath := filepath.Join(out, ledgerName(job, "aaaaaaaa"))
	table := claims.Record{Claim: "Router-S used 5x fewer FLOPs.", SourceQuote: "Router-S used 5x fewer FLOPs than the dense baseline.", Type: "metric", Strength: "demonstrated", Kind: claims.KindTable}
	data, err := claims.RenderLedgerJSON(claims.Ledger{Claims: []claims.Record{table}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(jsonPath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	writeLedger(t, ledgerSibling(jsonPath), table)
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(ledgerSibling(jsonPath), later, later); err != nil {
		t.Fatal(err)
	}

	got, found := resumableLedger(out, job)
	if !found || got != jsonPath {
		t.Fatalf("resumableLedger = %q, want the JSON ledger %q", got, jsonPath)
	}
	records, _, err := r.resumeOrExtract(context.Background(), job, mergedSections, out, r.chainFor(engine.KindExtract))
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].Kind != claims.KindTable || records[0].Section != "b.pdf" {
		t.Errorf("resumed %+v, want the table record labelled b.pdf", records)
	}
}

// A JSON ledger that does not decode is reported and the run extracts
// afresh, rather than resuming nothing in silence.
func TestResumeExtractsAfreshFromAnUnreadableJSONLedger(t *testing.T) {
	eng := okEngine("fake")
	_, job, out, path := resumeRunner(t, eng)
	cfg := resumeConfig(t)
	cfg.Resume = true
	events := make(chan Event, 512)
	r := NewRunner(cfg, []engine.Engine{eng}, events)
	if err := os.WriteFile(path, []byte(`{"schema":9,"claims":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.resumeOrExtract(context.Background(), job, mergedSections, out, r.chainFor(engine.KindExtract)); err != nil {
		t.Fatal(err)
	}
	if eng.extractCalls == 0 {
		t.Error("an unreadable ledger was resumed instead of extracted afresh")
	}
	close(events)
	var warned bool
	for e := range events {
		if w, ok := e.(WarnEvent); ok && strings.Contains(string(w), "could not be read (ledger schema 9, want 2)") {
			warned = true
		}
	}
	if !warned {
		t.Error("the reason the ledger was not resumed was not reported")
	}
}

// Cleanup removes both files of this run's ledger and of the one it resumed.
func TestCleanupRemovesTheLedgerAndItsView(t *testing.T) {
	cfg := testConfig(t)
	r := NewRunner(cfg, nil, nil)
	dir := t.TempDir()
	own := filepath.Join(dir, "own"+LedgerJSONSuffix)
	resumed := filepath.Join(dir, "old"+LedgerSuffix)
	for _, p := range []string{own, ledgerSibling(own), resumed, ledgerSibling(resumed)} {
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	r.ledgerPath, r.resumedFrom = own, resumed
	r.cleanupArtifacts()
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("left behind %d file(s)", len(entries))
	}
}

// Every record a fresh extraction keeps is labelled with its section.
func TestAssembledRecordsCarryTheirSection(t *testing.T) {
	r := NewRunner(testConfig(t), nil, nil)
	raw := []string{
		"CLAIM: The system reached 0.82.\nSOURCE_QUOTE: \"The system reached a score of 0.82 on the test set.\"\nTYPE: metric\nSTRENGTH: demonstrated\n",
		"CLAIM: Router-S used 5x fewer FLOPs.\nSOURCE_QUOTE: \"Router-S used 5x fewer FLOPs than the dense baseline.\"\nTYPE: metric\nSTRENGTH: demonstrated\n",
	}
	records, _ := r.assembleRecords(mergedSections, raw)
	if len(records) != 2 || records[0].Section != "a.pdf" || records[1].Section != "b.pdf" {
		t.Errorf("records = %+v", records)
	}
}

func TestLedgerSiblingPairsTheTwoFiles(t *testing.T) {
	if got := ledgerSibling("x" + LedgerJSONSuffix); got != "x"+LedgerSuffix {
		t.Errorf("sibling of JSON = %s", got)
	}
	if got := ledgerSibling("x" + LedgerSuffix); got != "x"+LedgerJSONSuffix {
		t.Errorf("sibling of view = %s", got)
	}
	if !IsLedgerFor("2026-11-28-paper.0a1b2c3d"+LedgerJSONSuffix, []string{"paper.pdf"}) {
		t.Error("a JSON ledger name was not recognised")
	}
}
