// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package factcheck

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/data"
)

const sourceQuote = "The system reached a score of 0.82 on the held-out test set."

func evidence() []claims.Record {
	return []claims.Record{{Claim: sourceQuote, SourceQuote: sourceQuote}}
}

func TestFactcheckAppliesAUniqueSourceBackedCorrection(t *testing.T) {
	old := "The score was 0.70."
	edit := Edit{Old: old, New: "The score was 0.82.", Category: "correction", SourceSupport: sourceQuote}
	got, applied, err := Apply("# Results\n\n"+old+"\n", []Edit{edit}, evidence(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != "# Results\n\nThe score was 0.82.\n" || len(applied) != 1 || applied[0].Offset != len("# Results\n\n") {
		t.Fatalf("unexpected correction: %q %+v", got, applied)
	}
}

func TestFactcheckRejectsEditWithNumberNotInSource(t *testing.T) {
	old := "The score was 0.70."
	edit := Edit{Old: old, New: "The score was 9,400.", Category: "correction", SourceSupport: sourceQuote}
	if _, _, err := Apply(old, []Edit{edit}, evidence(), nil); err == nil {
		t.Fatal("invented number accepted")
	}
}

func TestFactcheckRejectsFabricatedSupportAndAmbiguousTargets(t *testing.T) {
	old := "The score was 0.70."
	base := Edit{Old: old, New: "The score was 0.82.", Category: "correction", SourceSupport: sourceQuote}
	fabricated := base
	fabricated.SourceSupport = "The experiment measured a score of 0.82 on a private dataset."
	for _, tc := range []struct {
		body  string
		edits []Edit
	}{{old, []Edit{fabricated}}, {old + " " + old, []Edit{base}}, {"no target", []Edit{base}}, {old, []Edit{base, base}}} {
		if _, _, err := Apply(tc.body, tc.edits, evidence(), nil); err == nil {
			t.Errorf("unverifiable or overlapping edit accepted: %+v", tc)
		}
	}
}

func TestFactcheckRequiresDerivationsToUseCurrentVerifiedValues(t *testing.T) {
	a := claims.Record{Claim: "baseline count is 8.", Kind: claims.KindData, SourceQuote: "baseline,8"}
	b := claims.Record{Claim: "current count is 2.", Kind: claims.KindData, SourceQuote: "current,2"}
	d := data.Derivation{Op: "ratio", A: claims.ValueID(a), B: claims.ValueID(b), AValue: "8", BValue: "2", Result: "4"}
	edit := Edit{Old: "The ratio was 3.", New: "The ratio was 4.", Category: "correction", SourceSupport: a.SourceQuote}
	got, _, err := Apply(edit.Old, []Edit{edit}, []claims.Record{a, b}, []data.Derivation{d})
	if err != nil || got != edit.New {
		t.Fatalf("checked derivation rejected: %q %v", got, err)
	}
	d.AValue = "12"
	d.Result = "6"
	edit.New = "The ratio was 6."
	if _, _, err := Apply(edit.Old, []Edit{edit}, []claims.Record{a, b}, []data.Derivation{d}); err == nil {
		t.Fatal("manifest-only values were trusted")
	}
}

func TestFactcheckParserRejectsUnboundedOrUnknownInstructions(t *testing.T) {
	for _, text := range []string{"null", "{}", "[] {}", `[{"old":"x","new":"y","tools":true}]`, strings.Repeat("x", (1<<20)+1)} {
		if _, err := Parse(text); err == nil {
			t.Errorf("invalid response accepted: %.80s", text)
		}
	}
	if got, err := Parse("[]"); err != nil || len(got) != 0 {
		t.Fatalf("no-op response: %v %v", got, err)
	}
}
