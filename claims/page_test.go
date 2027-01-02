// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package claims

import (
	"strings"
	"testing"
)

func TestAQuoteHasThePageItStartsOn(t *testing.T) {
	body := "The router reached 0.82 on the first page.\fThe baseline reached 0.74 on the next page.\f" +
		"The gap held across all three\frandom seeds we tried."
	cases := map[string]int{
		"The router reached 0.82 on the first page":  3,
		"The baseline reached 0.74 on the next page": 4,
		// A quote crossing a break is on the page it starts on.
		"The gap held across all three random seeds": 5,
		"random seeds we tried":                      6,
		"not in the section at all":                  0,
	}
	for quote, want := range cases {
		if got := PageOf(quote, body, 3); got != want {
			t.Errorf("%q: page %d, want %d", quote, got, want)
		}
	}
	if got := PageOf("The router reached 0.82 on the first page", body, 0); got != 0 {
		t.Errorf("a section with no pages gave page %d", got)
	}
}

func TestResumedRecordsTakeTheirPage(t *testing.T) {
	sections := []Section{
		{Label: "a section 1", Body: "Nothing to see.", FirstPage: 1},
		{Label: "a section 2", Body: "Page two text.\fThe system reached a score of 0.82 on the test set.", FirstPage: 2},
	}
	rec := Record{Claim: "The system reached a score of 0.82 on the test set.", SourceQuote: "The system reached a score of 0.82 on the test set", Type: "metric", Strength: "demonstrated", Section: "a section 2", Page: 3}
	l, err := RenderLedgerJSON(Ledger{Claims: []Record{rec}})
	if err != nil {
		t.Fatal(err)
	}
	got, _, err := ResumeLedger(l, sections)
	if err != nil || len(got) != 1 || got[0].Page != 3 {
		t.Fatalf("JSON resume: %+v, %v", got, err)
	}
	got, _, _ = ResumeLedger([]byte(RenderLedger([]Record{rec}, 0)), sections)
	if len(got) != 1 || got[0].Page != 3 {
		t.Fatalf("text resume: %+v", got)
	}
	// The page is derived afresh, never trusted from the file.
	forged := rec
	forged.Page = 40
	l, _ = RenderLedgerJSON(Ledger{Claims: []Record{forged}})
	if got, _, _ := ResumeLedger(l, sections); len(got) != 1 || got[0].Page != 3 {
		t.Fatalf("a forged page survived: %+v", got)
	}
}

func TestLedgerJSONCarriesThePageOnlyWhenKnown(t *testing.T) {
	rec := Record{Claim: "c is 1.", SourceQuote: "a quote long enough", Type: "metric", Strength: "demonstrated", Page: 7}
	l, _ := RenderLedgerJSON(Ledger{Claims: []Record{rec}})
	if !strings.Contains(string(l), `"page":7`) {
		t.Errorf("no page: %s", l)
	}
	rec.Page = 0
	l, _ = RenderLedgerJSON(Ledger{Claims: []Record{rec}})
	if strings.Contains(string(l), `"page"`) {
		t.Errorf("an unknown page was written: %s", l)
	}
}
