// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/data"
)

func dataClaim(row, col, value string) claims.Record {
	return claims.Record{
		Claim: "For " + row + ", " + col + " is " + value + ".", SourceQuote: "| " + row + " | " + value + " |",
		Type: "metric", Strength: "demonstrated", Kind: claims.KindData,
	}
}

var (
	ours, base = dataClaim("ours", "accuracy", "0.82"), dataClaim("base", "accuracy", "0.74")
	goodSub    = data.Derivation{Op: "sub", A: claims.ValueID(ours), B: claims.ValueID(base), AValue: "0.82", BValue: "0.74", Result: "0.08"}
)

// deriving is a manifest recording ds over a body, and the JSON ledger of
// recs it binds to.
func deriving(t *testing.T, recs []claims.Record, ds ...data.Derivation) (manifest, ledger []byte) {
	t.Helper()
	ledger, err := claims.RenderLedgerJSON(claims.Ledger{Claims: recs})
	if err != nil {
		t.Fatal(err)
	}
	m := NewManifest(ManifestInput{Title: "t", Body: "b", LedgerSHA256: sha256Hex(ledger), Derivations: ds})
	manifest, err = json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return manifest, ledger
}

func TestVerifyRecomputesEachDerivation(t *testing.T) {
	m, _ := deriving(t, nil, goodSub)
	r := CheckArticle("b", m, nil, nil)
	if !r.OK() || r.Derivations != 1 || r.DerivationValuesChecked || r.DerivationProblems != nil {
		t.Fatalf("a correct derivation, no ledger kept: %+v", r)
	}

	wrong := goodSub
	wrong.Result = "0.09"
	m, _ = deriving(t, nil, wrong)
	r = CheckArticle("b", m, nil, nil)
	if r.OK() || len(r.DerivationProblems) != 1 || !strings.Contains(r.DerivationProblems[0], "= 0.08, not 0.09") {
		t.Fatalf("an edited result must fail verification: %+v", r)
	}
}

func TestVerifyBindsDerivationsToTheKeptLedger(t *testing.T) {
	m, l := deriving(t, []claims.Record{ours, base}, goodSub)
	r := CheckArticle("b", m, l, nil)
	if !r.OK() || !r.DerivationValuesChecked || r.DerivationProblems != nil {
		t.Fatalf("values that match the ledger: %+v", r)
	}

	// The arithmetic holds, but on values the source never gave.
	moved := goodSub
	moved.AValue, moved.BValue, moved.Result = "0.92", "0.84", "0.08"
	m, l = deriving(t, []claims.Record{ours, base}, moved)
	r = CheckArticle("b", m, l, nil)
	if r.OK() || len(r.DerivationProblems) != 2 || !strings.Contains(r.DerivationProblems[0], "the ledger gives "+goodSub.A+" as 0.82, not 0.92") {
		t.Fatalf("values the ledger contradicts: %+v", r.DerivationProblems)
	}

	unknown := goodSub
	unknown.B = "d0000000000"
	m, l = deriving(t, []claims.Record{ours, base}, unknown)
	if r := CheckArticle("b", m, l, nil); r.OK() || len(r.DerivationProblems) != 1 || !strings.Contains(r.DerivationProblems[0], "no value d0000000000") {
		t.Fatalf("an ID the ledger lacks: %+v", r.DerivationProblems)
	}

	// A ledger that does not match its digest proves nothing about values:
	// it fails on its own, and the values are not checked against it.
	// The other ledger here is well formed and holds the same values: only
	// its digest says it is not the ledger the article was written from.
	m, _ = deriving(t, []claims.Record{ours, base}, goodSub)
	_, other := deriving(t, []claims.Record{base, ours, dataClaim("x", "y", "1")})
	if r := CheckArticle("b", m, other, nil); r.OK() || !r.LedgerChecked || r.LedgerMatches || r.DerivationValuesChecked {
		t.Fatalf("a mismatched ledger: %+v", r)
	}
}

func TestVerificationRecordCarriesDerivations(t *testing.T) {
	wrong := goodSub
	wrong.Result = "0.09"
	m, _ := deriving(t, nil, wrong)
	rec := NewVerificationRecord(CheckArticle("b", m, nil, nil), nil)
	if rec.Verified || rec.Derivations == nil || rec.Derivations.Recomputed != 1 || len(rec.Derivations.Problems) != 1 {
		t.Fatalf("record = %+v", rec.Derivations)
	}
	m, _ = deriving(t, nil)
	if rec := NewVerificationRecord(CheckArticle("b", m, nil, nil), nil); rec.Derivations != nil {
		t.Errorf("no derivations, yet %+v", rec.Derivations)
	}
}
