// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package factcheck

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/data"
)

func TestFactcheckInvalidEditsPreserveTheEntireInput(t *testing.T) {
	body := "The score was 0.70."
	base := Edit{Old: body, New: "The score was 0.82.", Category: "correction", SourceSupport: sourceQuote}
	variants := []Edit{base, base, base, base, base, base}
	variants[0].Old = ""
	variants[1].New = body
	variants[2].Category = " "
	variants[3].SourceSupport = ""
	variants[4].New = string([]byte{255})
	variants[5].New = strings.Repeat("x", 16385)
	for _, edit := range variants {
		got, applied, err := Apply(body, []Edit{edit}, evidence(), nil)
		if err == nil || got != body || len(applied) != 0 {
			t.Fatalf("partial or invalid edit: %q %v %v", got, applied, err)
		}
	}
	if got, _, err := Apply(body, make([]Edit, 65), evidence(), nil); err == nil || got != body {
		t.Fatal("edit count limit ignored")
	}
	if got, applied, err := Apply(body, nil, nil, nil); err != nil || got != body || len(applied) != 0 {
		t.Fatal("no-op changed the article")
	}
}

func TestFactcheckKeepsOriginalOffsetsWhenApplyingReorderedEdits(t *testing.T) {
	body := "# Résumé\n\nA scored 0.70. B scored 0.60."
	a := Edit{Old: "A scored 0.70.", New: "A scored 0.82.", Category: "correction", SourceSupport: sourceQuote}
	b := Edit{Old: "B scored 0.60.", New: "B scored 0.82.", Category: "correction", SourceSupport: sourceQuote}
	got, changes, err := Apply(body, []Edit{b, a}, evidence(), nil)
	if err != nil || got != "# Résumé\n\nA scored 0.82. B scored 0.82." || len(changes) != 2 {
		t.Fatalf("bad edit application: %q %+v %v", got, changes, err)
	}
	if changes[0].Offset != strings.Index(body, a.Old) || changes[1].Offset != strings.Index(body, b.Old) {
		t.Fatal("offsets refer to mutated text")
	}
}

func TestFactcheckRejectsWrongArithmeticEvenWithRealOperands(t *testing.T) {
	a := claims.Record{Kind: claims.KindData, Claim: "baseline count is 8.", SourceQuote: "baseline,8"}
	b := claims.Record{Kind: claims.KindData, Claim: "current count is 2.", SourceQuote: "current,2"}
	d := data.Derivation{Op: "ratio", A: claims.ValueID(a), B: claims.ValueID(b), AValue: "8", BValue: "2", Result: "5"}
	edit := Edit{Old: "The ratio was 3.", New: "The ratio was 5.", Category: "correction", SourceSupport: a.SourceQuote}
	if got, _, err := Apply(edit.Old, []Edit{edit}, []claims.Record{a, b}, []data.Derivation{d}); err == nil || got != edit.Old {
		t.Fatal("wrong arithmetic accepted")
	}
}

func TestFactcheckParserHandlesOneCanonicalArray(t *testing.T) {
	edits := []Edit{{Old: "before", New: "after", Category: "correction", SourceSupport: sourceQuote}}
	encoded, err := json.Marshal(edits)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := Parse(string(encoded))
	if err != nil || len(parsed) != 1 || parsed[0] != edits[0] {
		t.Fatal(parsed, err)
	}
	if _, err := Parse("["); err == nil {
		t.Fatal("truncated JSON accepted")
	}
	encoded, err = json.Marshal(make([]Edit, 65))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(string(encoded)); err == nil {
		t.Fatal("unbounded array accepted")
	}
}
