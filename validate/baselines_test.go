// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"slices"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

var comparative = claims.Record{
	Claim:       "Router-S uses 5x fewer FLOPs than the dense baseline.",
	SourceQuote: "Router-S uses 5x fewer FLOPs than the dense baseline",
	Type:        "result", Strength: "demonstrated",
}

func TestComparativeNumberWithoutItsBaselineWarns(t *testing.T) {
	for _, article := range []string{
		"Router-S uses 5x fewer FLOPs.",
		"Router-S uses 5x fewer FLOPs than GPT-4.",
	} {
		got := Baselines(article, []claims.Record{comparative})
		if len(got) != 1 || !strings.Contains(got[0], `"the dense baseline"`) {
			t.Errorf("%q: warnings = %q", article, got)
		}
	}
}

func TestComparativeNumberWithItsBaselinePasses(t *testing.T) {
	for _, article := range []string{
		"Router-S uses 5x fewer FLOPs than the dense baseline.",
		"Against the dense model, Router-S uses 5x fewer FLOPs.",
	} {
		if got := Baselines(article, []claims.Record{comparative}); len(got) != 0 {
			t.Errorf("%q: warned %q", article, got)
		}
	}
}

func TestSentenceThatIsNotAComparisonIsNotHeldToABaseline(t *testing.T) {
	// The sentence shares the claim's number and words, but compares nothing.
	if got := Baselines("Router-S runs 5x FLOPs per token in its router.", []claims.Record{comparative}); len(got) != 0 {
		t.Errorf("warned on a non-comparative sentence: %q", got)
	}
}

func TestComparisonOfReadsTheBaselineAndItsNumbers(t *testing.T) {
	cases := []struct{ claim, base, nums string }{
		{"Router-S uses 5x fewer FLOPs than the dense baseline.", "the dense baseline", "5"},
		{"Accuracy rose 3.7 points over BERT-large on GLUE.", "BERT-large", "3.7"},
		{"The model is 2x faster compared with the prior release, at 8 GPUs.", "the prior release", "2"},
		{"F1 improved relative to a lexical matcher (Table 2).", "a lexical matcher", "1"},
		{"Latency fell 40% versus GPT-4 while cost held.", "GPT-4", "40"},
		{"Error fell by half against the strongest of the three prior systems.", "the strongest of the three prior systems", ""},
		{"It yields a 3.7% gain and 20.2% lower load variance over static expert rules.", "static expert rules", "20.2 3.7"},
		// Only the clause that makes the comparison: 97.1% is a rate, 67.0% the comparison.
		{"FRA-RF achieves a 97.1% acceptance rate, reducing rejections by 67.0% compared to HHO-GA.", "HHO-GA", "67.0"},
		// With two markers the earlier names the baseline, whichever kind it is.
		{"Accuracy rose 3.7 points over BERT-large, more than RoBERTa managed.", "BERT-large", "3.7"},
		{"It is 2x faster than BERT and shows a gain over GPT-4.", "BERT", "2"},
		{"The method needs more than 40 GPUs.", "", ""},
		{"Results improved over time.", "", ""},
		{"It scored 0.82.", "", ""},
		{"The second sum runs over the prime field Fq.", "", ""},
		{"Gains were larger than the.", "", ""},
	}
	for _, tc := range cases {
		c, ok := comparisonOf(tc.claim)
		if tc.base == "" {
			if ok {
				t.Errorf("comparisonOf(%q) = %+v, want none", tc.claim, c)
			}
			continue
		}
		if !ok || c.base != tc.base || joinedNumbers(c.nums) != tc.nums {
			t.Errorf("comparisonOf(%q) = %q %q, want %q %q", tc.claim, c.base, joinedNumbers(c.nums), tc.base, tc.nums)
		}
	}
}

func joinedNumbers(nums map[string]bool) string {
	list := make([]string, 0, len(nums))
	for n := range nums {
		list = append(list, n)
	}
	slices.Sort(list)
	return strings.Join(list, " ")
}

func TestARateInAComparativeClaimIsNotHeldToItsBaseline(t *testing.T) {
	rec := claims.Record{Claim: "FRA-RF achieves a 97.1% acceptance rate, reducing rejections by 67.0% compared to HHO-GA.", SourceQuote: "FRA-RF achieves a 97.1% acceptance rate, reducing rejections by 67.0% compared to HHO-GA", Type: "result", Strength: "demonstrated"}
	if got := Baselines("FRA-RF reaches a 97.1% acceptance rate and reduces rejections.", []claims.Record{rec}); len(got) != 0 {
		t.Errorf("warned about the rate: %q", got)
	}
	if got := Baselines("FRA-RF reduces rejections by 67.0%.", []claims.Record{rec}); len(got) != 1 {
		t.Errorf("did not warn about the comparison: %q", got)
	}
}

func TestBaselineNamedInThePreviousSentenceCounts(t *testing.T) {
	article := "The paper compares Router-S with the dense baseline. Router-S uses 5x fewer FLOPs."
	if got := Baselines(article, []claims.Record{comparative}); len(got) != 0 {
		t.Errorf("warned though the previous sentence names it: %q", got)
	}
}

// The 2026-12-07 article wrote a 3.7-point gain as "3.7%". A difference of
// two percentages is in points; "3.7%" reads as a relative change.
func TestPercentageDifferenceWrittenAsPercentWarns(t *testing.T) {
	stated := claims.Record{Claim: "Accuracy rose by 3.7 points.", SourceQuote: "accuracy rose by 3.7 points", Type: "result", Strength: "demonstrated"}
	pair := claims.Record{Claim: "Accuracy was 45.2% against 41.5% for the baseline.", SourceQuote: "45.2% against 41.5% for the baseline", Type: "result", Strength: "demonstrated"}
	for _, tc := range []struct {
		name    string
		records []claims.Record
	}{{"stated as points", []claims.Record{stated}}, {"two percentages", []claims.Record{pair}}} {
		got := Baselines("The new model gained 3.7% in accuracy.", tc.records)
		if len(got) != 1 || !strings.Contains(got[0], "3.7 points") {
			t.Errorf("%s: warnings = %q", tc.name, got)
		}
		for _, ok := range []string{"The new model gained 3.7 points in accuracy.", "The new model gained 3.7 percentage points.", "Accuracy moved from 41.5% to 45.2%."} {
			if got := Baselines(ok, tc.records); len(got) != 0 {
				t.Errorf("%s: %q warned %q", tc.name, ok, got)
			}
		}
	}
}

func TestPercentTheSourceStatesIsNotAPointsError(t *testing.T) {
	// The source itself reports a relative 3.7% change beside the two rates.
	recs := []claims.Record{
		{Claim: "Accuracy was 45.2% against 41.5%.", SourceQuote: "45.2% against 41.5%", Type: "result", Strength: "demonstrated"},
		{Claim: "Throughput rose 3.7%.", SourceQuote: "throughput rose 3.7%", Type: "result", Strength: "demonstrated"},
	}
	if got := Baselines("Throughput rose 3.7%.", recs); len(got) != 0 {
		t.Errorf("warned on a percentage the source states: %q", got)
	}
}

func TestPercentDifferenceKeepsTheOperandsPrecision(t *testing.T) {
	if got := percentDifferences("10% and 7.25%"); !got[2.75] {
		t.Errorf("differences = %v", got)
	}
	if got := percentDifferences("rates of 12.5% and 12.5%"); len(got) != 0 {
		t.Errorf("a zero difference was recorded: %v", got)
	}
}

func TestStrictNumbersMakesBaselineFindingsErrors(t *testing.T) {
	article := "Router-S uses 5x fewer FLOPs."
	errs, _ := FaithfulnessWithOptions(article, []claims.Record{comparative}, Options{StrictNumbers: true})
	if !containsSubstring(errs, "baseline") {
		t.Errorf("strict: errs = %q", errs)
	}
	_, warnings := FaithfulnessWithOptions(article, []claims.Record{comparative}, Options{})
	if !containsSubstring(warnings, "baseline") {
		t.Errorf("default: warnings = %q", warnings)
	}
}
