// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"slices"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

// The sentences are close to RFC 9958's and s41598-026-81521-x's. Their
// digests led on the first and left out the second and third.
func TestWhatASourceFoundWeighsMost(t *testing.T) {
	for _, c := range []struct {
		quote, kind string
		opening     bool
		want        int
	}{
		{"Considerable research efforts and enormous corporate funding are currently being invested", "metric", false, 0},
		{"Any asymmetric algorithm based on integer factorization will be vulnerable to attacks", "definition", false, 2},
		{"None of the learning methods outperforms Greedy on latency or failure rate", "result", false, 3},
		{"The agent cuts device energy by 32% under nominal conditions", "limitation", true, 4},
		{"We use two search engines to collect candidate servers", "method", false, -2},
		{"For example, a break in one scheme will affect the others", "method", false, 0},
	} {
		if got := weightOf(claims.Record{SourceQuote: c.quote, Type: c.kind}, c.opening); got != c.want {
			t.Errorf("%q weighs %d, want %d", c.quote, got, c.want)
		}
	}
}

func TestCentralKeepsTheSourcesOrderWithinAWeight(t *testing.T) {
	records := siteRecords(4)
	records[0].Section = "trial.pdf section 1"
	records[1].Type = "method"
	want := []claims.Record{records[0], records[2], records[3], records[1]}
	if got := central(records); !slices.Equal(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestEachSourceIsShownToPickFrom(t *testing.T) {
	records := append(siteRecords(18), siteRecords(18)...)
	for i := range records[18:] {
		records[18+i].Section = "other.pdf section 1"
	}
	got := toPickFrom(records)
	other := slices.IndexFunc(got, func(r claims.Record) bool { return r.Section == "other.pdf section 1" })
	if len(got) != shownToPick || other != shownToPick/2 {
		t.Errorf("%d shown, the second source from %d", len(got), other)
	}
}

func TestOneFigureIsNotTwoFindings(t *testing.T) {
	rec := func(q string) claims.Record { return claims.Record{SourceQuote: q} }
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"the lowest mean latency (1.027 s)", "a latency of 1.027 s, a failure rate of 5.30%", true},
		{"5.30% of tasks fail and take 1.027 s", "0.700 s for Greedy, 1.027 s for the agent", true},
		{"We identify 7,973 servers", "we find 7,973 validated ones", true},
		{"97 of 119 servers", "115 of 119 servers", false},
		{"no figure", "none here", false},
	} {
		if got := sameFigure(rec(c.a), rec(c.b)); got != c.want {
			t.Errorf("%q, %q: %v", c.a, c.b, got)
		}
	}
	records := siteRecords(3)
	for i := range 2 {
		records[i].SourceQuote += " at 1.027 bar"
	}
	got, _, err := digestRunner(t, &quoter{}).restateFirst(context.Background(), records, 3)
	if err != nil || len(got) != 2 || got[1].rec != records[2] {
		t.Errorf("%v, %v", got, err)
	}
}

func TestCentralBoostsHeadlineFiguresAndLimitations(t *testing.T) {
	recs := []claims.Record{
		{SourceQuote: "Background context in 2026 without findings.", Section: "p.pdf section 1", Type: "method"},
		{SourceQuote: "A plain note on 15 samples in one section.", Section: "p.pdf section 2", Type: "result"},
		{SourceQuote: "One key limitation is that evaluation stays restricted to English.", Section: "p.pdf section 2", Type: "method"},
		{SourceQuote: "Stale commits dropped to 1.58% across shards.", Section: "p.pdf section 2", Type: "result"},
		{SourceQuote: "Table cell 1.58%", Section: "p.pdf section 2", Kind: claims.KindTable},
		{SourceQuote: "Evaluation in 2026 confirmed 1.58% stale commits.", Section: "p.pdf section 3", Type: "metric"},
		{SourceQuote: "Summary in 2026 reiterated 1.58% stale commits.", Section: "p.pdf section 4", Type: "metric"},
	}
	ordered := central(recs)
	if ordered[0].SourceQuote != "Stale commits dropped to 1.58% across shards." {
		t.Errorf("expected 3-section headline figure first, got %q", ordered[0].SourceQuote)
	}
}
