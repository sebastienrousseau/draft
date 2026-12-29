// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

func TestComparisonDirections(t *testing.T) {
	recs := []claims.Record{
		{
			Claim:       "Method A recorded a 28.7% failure rate against 35.4% for Method B.",
			SourceQuote: "Method A recorded a 28.7% failure rate against 35.4% for Method B.",
		},
		{
			Claim:       "Router-S reached 1.05 s latency compared with 4.20 s for the baseline.",
			SourceQuote: "Router-S reached 1.05 s latency compared with 4.20 s for the baseline.",
		},
	}

	bad := []string{
		"Method A performed at a 28.7% failure rate, worse than Method B at 35.4%.",
		"Method B had a 35.4% error rate, better than Method A at 28.7%.",
		"A 28.7% share is higher than 35.4% across the benchmark.",
		"A 35.4% share is lower than 28.7% across the benchmark.",
		"Router-S ran at 1.05 s latency, slower than the baseline at 4.20 s.",
		"The baseline ran at 4.20 s latency, faster than Router-S at 1.05 s.",
	}
	for _, article := range bad {
		errs, _ := Faithfulness(article, recs)
		if !containsSubstring(errs, "inverts") {
			t.Errorf("expected direction error for %q, got %v", article, errs)
		}
	}

	good := []string{
		"Method A recorded a 28.7% failure rate, better than Method B at 35.4%.",
		"A 35.4% share is higher than 28.7% across the benchmark.",
		"Router-S ran at 1.05 s latency, faster than the baseline at 4.20 s.",
		"A 28.7% share is not higher than 35.4%.",
		"Equal numbers 28.7% is higher than 28.7% are ignored.",
		"Unrelated claims 28.7 is higher than 1.05 across different units.",
		"Throughput was 28.7% higher than 35.4% in an unlinked delta.",
	}
	for _, article := range good {
		errs := comparisonDirections(article, recs)
		if len(errs) != 0 {
			t.Errorf("unexpected direction error for %q: %v", article, errs)
		}
	}
	if errs := comparisonDirections("Nothing compared here.", recs); errs != nil {
		t.Errorf("expected nil without 'than', got %v", errs)
	}
}
