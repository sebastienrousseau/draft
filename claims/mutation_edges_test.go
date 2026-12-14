// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package claims

import (
	"github.com/sebastienrousseau/draft/rules"
	"strings"
	"testing"
)

func TestPromptLedgerFitsItsActualRenderedBudget(t *testing.T) {
	records := []Record{{Claim: "A result.", SourceQuote: "A result from a source.", Type: "result", Strength: "demonstrated"}, {Claim: "Another result.", SourceQuote: "Another result from a source.", Type: "result", Strength: "demonstrated"}}
	for budget := 80; budget < 500; budget++ {
		text := RenderPromptLedger(records, 2, budget)
		if len(text) > budget {
			t.Fatalf("rendered %d bytes into budget %d: %s", len(text), budget, text)
		}
	}
}

func TestRaggedTableRowsStopAtEitherEdge(t *testing.T) {
	for _, tc := range []struct {
		header []string
		row    string
	}{
		{[]string{"Model", "Score", "Extra"}, "| router-baseline | 7 |"},
		{[]string{"Model", "Score"}, "| router-baseline | 7 | 8 |"},
	} {
		got := rowClaims(tc.header, tc.row, tc.row)
		if len(got) != 1 || got[0].Claim != "For router-baseline, Score is 7." {
			t.Fatal(got)
		}
	}
}

func TestRepairRejectsAQuoteThatCanonicalisesToNothing(t *testing.T) {
	rec := Record{SourceQuote: "\u200b"}
	if got := repair(rec, "A source sentence that should never replace an empty quote."); got != rec {
		t.Fatalf("repaired an empty comparison needle: %+v", got)
	}
}

func TestQuoteNormalisationAtTextBoundaries(t *testing.T) {
	for input, want := range map[string]string{"-\nword": "word", "0-\nword": "0- word", "word-\n0": "word- 0", "word---": "word---", "\\nword": "word", "\nlong-\nword": "longword", "long-\nword and oth-\ner": "longword and other", "word-\n": "word", "ﬁ": "fi"} {
		if got := canonical(input); got != want {
			t.Errorf("%q: got %q want %q", input, got, want)
		}
	}
	for input, want := range map[string]string{"0-x": "0-x", "x-0": "x-0", "x-": "x", "--": "", "word---": "word", "0--word": "0--word"} {
		if got := stripDashes(input); got != want {
			t.Errorf("dash run %q: got%q want%q", input, got, want)
		}
	}
	for _, c := range []byte{'0', '9'} {
		if !isASCIIDigit(c) {
			t.Fatalf("digit %q rejected", c)
		}
	}
	for _, c := range []byte{'/', ';'} {
		if isASCIIDigit(c) {
			t.Fatalf("non-digit %q accepted", c)
		}
	}
}

func TestQuoteRepairLengthBoundaries(t *testing.T) {
	if needsRepair(strings.Repeat("a", rules.MinQuoteChars)) || !needsRepair(strings.Repeat("a", rules.MinQuoteChars-1)) {
		t.Fatal("minimum quote boundary")
	}
	exact := strings.Repeat("a", maxRepairExtension-4) + " and"
	if !needsRepair(exact) || needsRepair("a"+exact) {
		t.Fatal("maximum extension boundary")
	}
}

func TestValueDoesNotReadDigitsFromTheColumnName(t *testing.T) {
	if value, ok := Value(dataRec("For ours, metric2 is 7.")); !ok || value != "7" {
		t.Fatalf("%q %v", value, ok)
	}
}

func TestMergedSelectionNeverExceedsItsClaimCap(t *testing.T) {
	records := sourceRecords("paper", 12, "demonstrated")
	records[10].Type, records[11].Type = "limitation", "limitation"
	got := SelectMerged(records, 5, 5, 1<<20)
	if len(got) != 5 || countType(got, "limitation") != 1 {
		t.Fatalf("selection %+v", got)
	}
}

func TestStoredSectionOrderingIsAPermutation(t *testing.T) {
	sections := []Section{{Label: "one"}, {Label: "two"}, {Label: "three"}}
	got := storedFirst(sections, "two")
	if len(got) != 3 || got[0].Label != "two" || got[1].Label != "one" || got[2].Label != "three" {
		t.Fatal(got)
	}
	if sections[0].Label != "one" {
		t.Fatal("reordered the stored input")
	}
	if SourceOf(" section 1") != "" {
		t.Fatal("section-only label gained a source")
	}
}

func TestTextSectionLedgerMayStartWithItsFirstClaim(t *testing.T) {
	ledger := `CLAIM: The model reached a val_bpb of 0.82
SOURCE_QUOTE: "reached a val_bpb of 0.82 on the held-out set"
TYPE: metric
STRENGTH: demonstrated
---`
	records, dropped := ParseLedgerSections(ledger, []string{source})
	if len(records) != 1 || dropped != 0 {
		t.Fatalf("%+v dropped%d", records, dropped)
	}
}

func TestMergedQuotaDoesNotWalkUnusedCapacity(t *testing.T) {
	// Only three claims exist. An arbitrarily large per-source allowance
	// must not become an iteration bound when the total budget is two.
	got := quotas([]int{1, 1, 1}, int(^uint(0)>>1), 2)
	for i, want := range []int{1, 1, 0} {
		if got[i] != want {
			t.Fatalf("quota %d = %d, want %d", i, got[i], want)
		}
	}
}
