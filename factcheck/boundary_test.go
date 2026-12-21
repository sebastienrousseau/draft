// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package factcheck

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

func TestFactcheckAcceptsExactlySixtyFourAdjacentCorrections(t *testing.T) {
	var before, after strings.Builder
	edits := make([]Edit, 64)
	for i := range edits {
		old, replacement := fmt.Sprintf("span%02d;", i), fmt.Sprintf("span%02d:", i)
		before.WriteString(old)
		after.WriteString(replacement)
		edits[i] = Edit{Old: old, New: replacement, Category: "correction", SourceSupport: sourceQuote}
	}
	encoded, err := json.Marshal(edits)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := Parse(string(encoded))
	if err != nil || len(parsed) != 64 {
		t.Fatalf("maximum edit array rejected: %d %v", len(parsed), err)
	}
	got, changes, err := Apply(before.String(), parsed, evidence(), nil)
	if err != nil || got != after.String() || len(changes) != 64 {
		t.Fatalf("adjacent edits rejected: %q %d %v", got, len(changes), err)
	}
}

func TestFactcheckAcceptsInclusiveByteLimits(t *testing.T) {
	if edits, err := Parse("[]" + strings.Repeat(" ", (1<<20)-2)); err != nil || len(edits) != 0 {
		t.Fatalf("one MiB no-op rejected: %v", err)
	}
	e := Edit{Old: "before", New: "after", Category: strings.Repeat("a", 16384), SourceSupport: sourceQuote}
	if got, _, err := Apply(e.Old, []Edit{e}, evidence(), nil); err != nil || got != e.New {
		t.Fatalf("maximum field length rejected: %v", err)
	}
}

func TestFactcheckReportsTheOneBasedFailedEditWithoutPartialChanges(t *testing.T) {
	a := Edit{Old: "before", New: "after", Category: "correction", SourceSupport: sourceQuote}
	b := a
	b.Old = "absent"
	got, changes, err := Apply("before", []Edit{a, b}, evidence(), nil)
	if err == nil || !strings.HasPrefix(err.Error(), "edit 2:") || got != "before" || len(changes) != 0 {
		t.Fatalf("incorrect failure diagnostic or partial change: %q %v %v", got, changes, err)
	}
}

func TestFactcheckShortDataSupportMustMatchTheVerifiedCell(t *testing.T) {
	records := []claims.Record{{Kind: claims.KindData, Claim: "count is 8.", SourceQuote: "8"}}
	e := Edit{Old: "before", New: "after", Category: "correction", SourceSupport: "9"}
	if _, _, err := Apply(e.Old, []Edit{e}, records, nil); err == nil {
		t.Fatal("fabricated short data support accepted")
	}
	e.SourceSupport = "8"
	if got, _, err := Apply(e.Old, []Edit{e}, records, nil); err != nil || got != e.New {
		t.Fatalf("real short data support rejected: %v", err)
	}
}
