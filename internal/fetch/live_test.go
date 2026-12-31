// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

//go:build live

package fetch_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/internal/fetch"
	"github.com/sebastienrousseau/draft/provenance"
)

// TestLiveFetchVerifies fetches one arXiv identifier and two open-access DOIs
// over HTTPS, binds the fetched PDFs into a C2PA manifest and verifies the
// set end to end with provenance.CheckArticle (plan item P1.43).
func TestLiveFetchVerifies(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	sourcesDir := filepath.Join(t.TempDir(), "sources")
	if err := os.MkdirAll(sourcesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	client := &fetch.Client{UserAgent: "draft/live-test"}

	targets := []string{
		"arxiv:1706.03762",
		"doi:10.48550/arXiv.1706.03762",
		"doi:10.1371/journal.pone.0000308", // PLOS, whose record names no PDF
	}
	var provSources []provenance.Source
	for _, raw := range targets {
		rem, ok := fetch.Parse(raw)
		if !ok {
			t.Fatalf("fetch.Parse(%q) = false", raw)
		}
		var got fetch.Fetched
		var err error
		for attempt := range 2 {
			got, err = client.Fetch(ctx, rem, sourcesDir)
			if err == nil {
				break
			}
			if attempt == 0 {
				time.Sleep(2 * time.Second)
			}
		}
		if err != nil {
			t.Fatalf("Fetch(%q): %v", raw, err)
		}
		if info, statErr := os.Stat(got.Path); statErr != nil || info.Size() < 1024 {
			t.Fatalf("fetched file %s invalid: err=%v", got.Path, statErr)
		}
		provSources = append(provSources, provenance.Source{
			Path:   got.Path,
			SHA256: got.SHA256,
			URL:    got.URL,
		})
	}

	body := "# Live Fetch Verification\n\n**Fetched sources bind by SHA-256.**\n\n## Findings\n\nThe transformer architecture dispensed with recurrence entirely.\n"
	recs := []claims.Record{
		{
			Claim:       "The transformer architecture dispensed with recurrence entirely.",
			SourceQuote: "The transformer architecture dispensed with recurrence entirely.",
			Type:        "result",
			Strength:    "demonstrated",
		},
	}
	att := provenance.Attribute(body, recs)
	man := provenance.NewManifest(provenance.ManifestInput{
		Title:       "Live Fetch Verification",
		Body:        body,
		Version:     "live-test",
		Engine:      "test",
		Model:       "test",
		Reader:      "pdftotext",
		Sources:     provSources,
		Attribution: &att,
	})
	manBytes, err := json.Marshal(man)
	if err != nil {
		t.Fatal(err)
	}

	report := provenance.CheckArticle(body, manBytes, nil, func(p string) (string, bool) {
		raw, err := os.ReadFile(p)
		if err != nil {
			return "", false
		}
		sum := sha256.Sum256(raw)
		return hex.EncodeToString(sum[:]), true
	})
	if !report.OK() || !report.DigestMatches || len(report.Sources) != len(targets) {
		t.Fatalf("CheckArticle failed: ok=%v digest=%v sources=%+v problems=%v",
			report.OK(), report.DigestMatches, report.Sources, report.Problems)
	}
	for _, sc := range report.Sources {
		if !sc.Found || !sc.Matches {
			t.Errorf("source check failed: %+v", sc)
		}
	}
}
