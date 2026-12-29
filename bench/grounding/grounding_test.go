// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package grounding

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGoldSchemaValidates(t *testing.T) {
	valid := GoldCase{
		ID:     "case-01",
		URL:    "https://arxiv.org/pdf/2604.05018",
		SHA256: strings.Repeat("a", 64),
	}
	if err := ValidateGold(valid); err != nil {
		t.Fatalf("valid GoldCase failed: %v", err)
	}
	for _, bad := range []GoldCase{
		{URL: valid.URL, SHA256: valid.SHA256},
		{ID: "x", SHA256: valid.SHA256},
		{ID: "x", URL: valid.URL, SHA256: "not-hex"},
	} {
		if err := ValidateGold(bad); err == nil {
			t.Errorf("expected error on invalid GoldCase %+v", bad)
		}
	}
}

// TestPrecisionRecallOnGoldenPair pins exact precision 0.5 and recall 0.25 on a
// hand-constructed pair (1 match out of 2 extracted and 4 gold claims, P2.6).
func TestPrecisionRecallOnGoldenPair(t *testing.T) {
	extracted := []string{
		"Router-S cut compute by 5x",
		"Invented claim about memory",
	}
	gold := []string{
		"Router-S cut compute by 5x",
		"Latency dropped by 42%",
		"Evaluated on four shards",
		"English-only limitation",
	}
	prec, rec := PrecisionRecall(extracted, gold)
	if prec != 0.5 || rec != 0.25 {
		t.Fatalf("PrecisionRecall = (%.2f, %.2f), want (0.50, 0.25)", prec, rec)
	}
	if p, r := PrecisionRecall(nil, nil); p != 1 || r != 1 {
		t.Errorf("empty PrecisionRecall = (%.2f, %.2f), want (1, 1)", p, r)
	}
	if p, r := PrecisionRecall([]string{"   "}, gold); p != 0 || r != 0 {
		t.Errorf("whitespace extracted PrecisionRecall = (%.2f, %.2f)", p, r)
	}
}

func TestEvaluateRepositoryCorpusAndLeaderboard(t *testing.T) {
	corpusDir := filepath.Join("..", "..", "claims", "testdata", "corpus")
	cases, err := LoadRepositoryCorpus(corpusDir)
	if err != nil || len(cases) < 12 {
		t.Fatalf("LoadRepositoryCorpus = %d cases, %v", len(cases), err)
	}
	grounded := EvaluateGrounded(cases, "draft-grounded")
	baseline := EvaluateUngatedBaseline(cases, "single-prompt-ungated")
	if grounded.Metrics.QuoteValidity != 1.0 {
		t.Errorf("grounded QuoteValidity = %.2f, want 1.00", grounded.Metrics.QuoteValidity)
	}
	if baseline.Metrics.QuoteValidity >= grounded.Metrics.QuoteValidity {
		t.Errorf("ungated baseline QuoteValidity %.2f should be lower than grounded %.2f",
			baseline.Metrics.QuoteValidity, grounded.Metrics.QuoteValidity)
	}
	md := RenderLeaderboardMarkdown(grounded, baseline)
	if !strings.Contains(md, "draft-grounded") || !strings.Contains(md, "single-prompt-ungated") {
		t.Errorf("unexpected leaderboard:\n%s", md)
	}

	// Cover hedge warning, limitation count, unsupported cap and error paths in LoadRepositoryCorpus.
	syntheticCases := []GoldCase{{
		ID:         "lim-hedge",
		URL:        "https://example.org/x",
		SHA256:     strings.Repeat("b", 64),
		SourceText: "Adaptive batching may cut jitter. Only English was tested.",
		RecordedRaw: "CLAIM: Adaptive batching proves lower jitter\nSOURCE_QUOTE: \"Adaptive batching may cut jitter\"\nTYPE: result\nSTRENGTH: hedged\n---\n" +
			"CLAIM: Only English was tested\nSOURCE_QUOTE: \"Only English was tested\"\nTYPE: limitation\nSTRENGTH: demonstrated\n---\n" +
			"CLAIM: Unverified 999 invention\nSOURCE_QUOTE: \"not in source\"\nTYPE: result\nSTRENGTH: demonstrated\n---",
		ExpectedClaims: []string{"Only English was tested"},
	}}
	// By hand: two of three claims survive the gate, one of them in the gold.
	on, off := EvaluateGrounded(syntheticCases, "on").Metrics, EvaluateUngatedBaseline(syntheticCases, "off").Metrics
	for name, pair := range map[string][2]float64{
		"precision, gate on":  {on.ClaimPrecision, 1.0 / 2},
		"precision, gate off": {off.ClaimPrecision, 1.0 / 3},
		"recall, gate on":     {on.ClaimRecall, 1},
		"validity, gate on":   {on.QuoteValidity, 1},
		"validity, gate off":  {off.QuoteValidity, 2.0 / 3},
		"hedges, gate on":     {on.HedgePreservation, 0},
		"limits, gate on":     {on.LimitationRetention, 1},
	} {
		if pair[0] != pair[1] {
			t.Errorf("%s = %.3f, want %.3f", name, pair[0], pair[1])
		}
	}
	if on.UnsupportedSentenceRate >= off.UnsupportedSentenceRate {
		t.Errorf("unsupported: %.2f with the gate, %.2f without", on.UnsupportedSentenceRate, off.UnsupportedSentenceRate)
	}
	if empty := EvaluateGrounded(nil, "empty"); empty.Cases != 0 {
		t.Errorf("empty Cases = %d", empty.Cases)
	}

	if _, err := LoadRepositoryCorpus(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("expected missing corpus.json error")
	}
	badDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(badDir, "corpus.json"), []byte("{bad"), 0o600)
	if _, err := LoadRepositoryCorpus(badDir); err == nil {
		t.Error("expected corrupt corpus.json error")
	}
	_ = os.WriteFile(filepath.Join(badDir, "corpus.json"), []byte(`{"cases":[{"name":"c1"}]}`), 0o600)
	if _, err := LoadRepositoryCorpus(badDir); err == nil {
		t.Error("expected missing source.md error")
	}
	_ = os.WriteFile(filepath.Join(badDir, "c1.source.md"), []byte("source"), 0o600)
	if _, err := LoadRepositoryCorpus(badDir); err == nil {
		t.Error("expected missing extraction.md error")
	}
	_ = os.WriteFile(filepath.Join(badDir, ""), []byte(""), 0o600)
	_ = os.WriteFile(filepath.Join(badDir, "corpus.json"), []byte(`{"cases":[{"name":""}]}`), 0o600)
	_ = os.WriteFile(filepath.Join(badDir, ".source.md"), []byte("source"), 0o600)
	_ = os.WriteFile(filepath.Join(badDir, ".extraction.md"), []byte("ext"), 0o600)
	if _, err := LoadRepositoryCorpus(badDir); err == nil {
		t.Error("expected ValidateGold empty ID error")
	}
}
