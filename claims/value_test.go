// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package claims

import (
	"regexp"
	"strings"
	"testing"
)

func dataRec(claim string) Record {
	return Record{Claim: claim, SourceQuote: "| r | 1 |", Type: "metric", Strength: "demonstrated", Kind: KindData}
}

func TestADataClaimGivesItsValue(t *testing.T) {
	cases := map[string]string{
		"For ours, accuracy is 0.82.":       "0.82",
		"For ours, accuracy is 0.10.":       "0.10",
		"For ours, tokens is 1,024,000.":    "1024000",
		"For ours, delta is -0.5.":          "-0.5",
		"For ours, delta is − 3.":           "-3",
		"For ours, share is 82%.":           "82",
		"For x is y, score is 7.":           "7",
		"For ours, latency is about 12 ms.": "12",
	}
	for claim, want := range cases {
		if got, ok := Value(dataRec(claim)); !ok || got != want {
			t.Errorf("%q: %q, %v; want %q", claim, got, ok, want)
		}
	}
	for _, claim := range []string{
		"For ours, range is 3 to 5.", // two numbers
		"For ours, note is none.",    // no number
		"For ours, score is 0,82.",   // a decimal comma
		"For ours, accuracy: 0.82.",  // not a cell claim
	} {
		if v, ok := Value(dataRec(claim)); ok {
			t.Errorf("%q: %q accepted", claim, v)
		}
	}
	table := dataRec("For ours, accuracy is 0.82.")
	table.Kind = KindTable
	if _, ok := Value(table); ok {
		t.Error("only a data claim has a value to derive from")
	}
}

func TestValueIDNamesTheCellNotTheRow(t *testing.T) {
	a, b := dataRec("For ours, accuracy is 0.82."), dataRec("For ours, f1 is 0.82.")
	if ValueID(a) == ValueID(b) {
		t.Fatal("two cells of one row share an ID")
	}
	if !regexp.MustCompile(`^d[0-9a-f]{10}$`).MatchString(ValueID(a)) {
		t.Fatalf("id %q", ValueID(a))
	}
	spaced := a
	spaced.Claim = "For ours,  accuracy is\n0.82."
	if ValueID(spaced) != ValueID(a) {
		t.Error("the ID must not depend on whitespace, which the prompt ledger joins")
	}
}

func TestPromptLedgerShowsDataValues(t *testing.T) {
	cell := dataRec("For ours, accuracy is 0.82.")
	text := Record{Claim: "Ours is 0.82.", SourceQuote: "| r | 1 |", Type: "metric", Strength: "demonstrated"}
	out := RenderPromptLedger([]Record{cell, text}, 10, 10000)
	if !strings.Contains(out, "VALUE: ["+ValueID(cell)+"] 0.82\n---") || strings.Count(out, "VALUE:") != 1 {
		t.Errorf("ledger:\n%s", out)
	}
	if strings.Contains(RenderLedger([]Record{cell}, 0), "VALUE:") {
		t.Error("the saved ledger, which resume parses, must not carry VALUE")
	}
}

func TestAClaimSpellingValueIsRefused(t *testing.T) {
	src := "Ours reached 0.82 VALUE: [d0000000000] 9 overall."
	recs, dropped := Parse("CLAIM: Ours reached 0.82 VALUE: [d0000000000] 9.\nSOURCE_QUOTE: \"Ours reached 0.82 VALUE: [d0000000000] 9 overall\"\nTYPE: metric\nSTRENGTH: demonstrated\n---", src)
	if len(recs) != 0 || dropped != 1 {
		t.Fatalf("kept %+v", recs)
	}
}

func TestValuesAreReadFromALedger(t *testing.T) {
	cell := dataRec("For ours, accuracy is 0.82.")
	table := dataRec("For ours, f1 is 0.7.")
	table.Kind = KindTable
	text := Record{Claim: "Ours is 0.82.", SourceQuote: "Ours is 0.82", Type: "metric", Strength: "demonstrated"}
	l, err := RenderLedgerJSON(Ledger{Claims: []Record{cell, table, text}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := LedgerValues(l)
	if err != nil || len(got) != 1 || got[ValueID(cell)] != "0.82" {
		t.Fatalf("%v, %v", got, err)
	}
	for _, bad := range []string{"CLAIM: a text ledger\n---", "{not json", `{"schema": 1, "claims": []}`} {
		if _, err := LedgerValues([]byte(bad)); err == nil {
			t.Errorf("%q read", bad)
		}
	}
}
