// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

// A results file long enough to be cut into several sections still yields
// one data claim per numeric cell: every section keeps its header row, so
// no cell loses the column it is reported under.
func TestEveryNumericCellOfALongResultsFileIsADataClaim(t *testing.T) {
	var b strings.Builder
	b.WriteString("model,accuracy,latency ms,notes\n")
	const rows = 400
	for i := range rows {
		fmt.Fprintf(&b, "model-%03d,0.%03d,%d,run on node %c\n", i, i, 100+i, 'a'+i%26)
	}
	src := filepath.Join(t.TempDir(), "results.csv")
	if err := os.WriteFile(src, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	r := NewRunner(testConfig(t), nil, nil)
	sections, err := r.sections(context.Background(), []string{src})
	if err != nil {
		t.Fatal(err)
	}
	if len(sections) < 3 {
		t.Fatalf("%d sections; the file should be long enough to be cut", len(sections))
	}
	records, _ := r.assembleRecords(sections, make([]string, len(sections)))
	if len(records) != rows*2 {
		t.Fatalf("%d claims, want %d (accuracy and latency for every row)", len(records), rows*2)
	}
	want := "For model-399, latency ms is 499."
	found := false
	for _, rec := range records {
		if rec.Kind != claims.KindData || !strings.HasPrefix(rec.Section, "results.csv section ") {
			t.Fatalf("record %+v", rec)
		}
		found = found || rec.Claim == want
	}
	if !found {
		t.Errorf("no claim %q", want)
	}
}

// A table a reader found in a document stays a table claim.
func TestATableInADocumentIsNotDataClaim(t *testing.T) {
	src := filepath.Join(t.TempDir(), "paper.md")
	if err := os.WriteFile(src, []byte("Results.\n\n| model | acc |\n| --- | --- |\n| ours | 0.82 |\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := NewRunner(testConfig(t), nil, nil)
	sections, err := r.sections(context.Background(), []string{src})
	if err != nil {
		t.Fatal(err)
	}
	records, _ := r.assembleRecords(sections, make([]string, len(sections)))
	if len(records) != 1 || records[0].Kind != claims.KindTable {
		t.Fatalf("records %+v", records)
	}
}
