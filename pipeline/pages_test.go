// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
)

// pageExtraction quotes one sentence from each page of three-pages.pdf, the
// last running from its third page to its fourth.
const pageExtraction = `CLAIM: The router reached an accuracy of 0.82.
SOURCE_QUOTE: "The router reached an accuracy of 0.82 on the first page"
TYPE: metric
STRENGTH: demonstrated
---
CLAIM: The baseline reached an accuracy of 0.74.
SOURCE_QUOTE: "The baseline reached an accuracy of 0.74 on the second page"
TYPE: metric
STRENGTH: demonstrated
---
CLAIM: The gap held across all three random seeds.
SOURCE_QUOTE: "The gap between them held across all three random seeds"
TYPE: result
STRENGTH: demonstrated
---`

func TestPdftotextPagesFromFormFeeds(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}
	src := filepath.Join("..", "internal", "pdf", "testdata", "three-pages.pdf")
	eng := &fakeEngine{name: "fake", extractResponse: pageExtraction}
	r := NewRunner(testConfig(t), []engine.Engine{eng}, make(chan Event, 256))
	sections, err := r.sections(context.Background(), []string{src})
	if err != nil {
		t.Fatal(err)
	}
	records, _, err := r.extractRecords(context.Background(), sections, &chainState{engines: []engine.Engine{eng}})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{
		"The router reached an accuracy of 0.82.":     1,
		"The baseline reached an accuracy of 0.74.":   2,
		"The gap held across all three random seeds.": 3,
	}
	if len(records) != len(want) {
		t.Fatalf("records: %+v", records)
	}
	for _, rec := range records {
		if rec.Page != want[rec.Claim] {
			t.Errorf("%q is on page %d, want %d", rec.Claim, rec.Page, want[rec.Claim])
		}
	}
	// And the page survives into the saved ledger.
	path := filepath.Join(t.TempDir(), "ledger.json")
	r.saveLedger(path, records, 0)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got, _, err := claims.ResumeLedger(b, claimSections(sections))
	if err != nil || len(got) != 3 {
		t.Fatalf("resume: %+v, %v", got, err)
	}
	for _, rec := range got {
		if rec.Page != want[rec.Claim] {
			t.Errorf("resumed %q on page %d", rec.Claim, rec.Page)
		}
	}
}
