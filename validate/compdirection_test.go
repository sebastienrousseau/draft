// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

func TestAComparisonTurnedRoundIsRefused(t *testing.T) {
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
		"Equal numbers 28.7% is lower than 28.7% are ignored.",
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

// Sentences for both sides of the rule, each true or false of its claim. The
// rule refuses an article, so the true ones matter more: it may miss a
// reversal, and must not refuse a correct sentence.
func TestComparisonDirectionsReadsOnlyMeasuredValues(t *testing.T) {
	for _, tc := range []struct{ claim, article string }{
		{"With 4 workers, throughput was higher than with 16 workers.", "With 4 workers, throughput was higher than with 16 workers."},
		{"Throughput fell as load rose from 10% to 50%.", "At 10% load, throughput was higher than at 50% load."},
		{"Throughput fell as load rose from 10% to 50%.", "Throughput at 10% was higher than at 50%."},
		{"Throughput fell as load rose from 10% to 50%.", "A 10% load kept throughput higher than 50%."},
		{"Dropout of 10% beat dropout of 50% on accuracy.", "With 10% dropout, accuracy was higher than with 50% dropout."},
		{"The hybrid had a 2.1% error and the baseline a 3.4% error.", "With a 2.1% error, accuracy was higher than the baseline at 3.4%."},
		{"The 5% model failed more often than the 10% model.", "The 5% model had a failure rate worse than the 10% model."},
		{"Accuracy reached 97% with no loss of speed, against 95% before.", "At 97% accuracy, the loss was better than the earlier 95%."},
		{"The hybrid scored 91.2%, 2.8% above the baseline.", "The hybrid reached 2.8%, higher than the baseline by 91.2%."},
		{"Accuracy rose from 88.4% to 91.2%.", "Accuracy was 88.4% higher than the 91.2% expected."},
		{"The hybrid scored 91.2% and the baseline 88.4%.", "At 91.2%, the hybrid scored higher than the baseline at 88.4%."},
		{"The patch took 51.4 s against 264.0 s for stock nginx.", "Recovery took 51.4 s, 5.1 times faster than stock nginx (264.0 s)."},
		{"The hybrid scored 91.2% and the baseline 88.4%.", "If the baseline at 88.4% scored higher than the hybrid at 91.2%, the result would not hold."},
		{"A 2 s window gave lower delay than a 9 s window.", "With a 2 s window, delay was lower than with a 9 s window."},
		{"The table gives 12% higher than 40% as the odd case.", "The odd case has 12% listed as higher than 40%."},
		{"By the grader's scale a 12% share counts as higher than 40%.", "On that scale a 12% share is ranked higher than 40%."},
		{"The new path took 12 ms and the old 40 ms.", "The new path took 12 ms, better than the old at 40 ms."},
		{"Accuracy was 88.4% on one set and 91.2% on the other.", "The method kept 88.4% accuracy, better than 91.2% latency overhead would suggest."},
	} {
		if errs := comparisonDirections(tc.article, []claims.Record{{Claim: tc.claim, SourceQuote: tc.claim}}); len(errs) != 0 {
			t.Errorf("refused a sentence it cannot judge: %q: %v", tc.article, errs)
		}
	}
	for _, tc := range []struct{ claim, article string }{
		{"The hybrid scored 91.2% and the baseline scored 88.4%.", "At 88.4%, the baseline scored higher than the hybrid at 91.2%."},
		{"The hybrid scored 91.2% and the baseline scored 88.4%.", "The hybrid's 91.2% accuracy was lower than the baseline's 88.4%."},
		{"The hybrid's accuracy was 91.2% and the baseline's 88.4%.", "The hybrid reached 91.2% accuracy, worse than the baseline at 88.4%."},
		{"The patch took 51.4 s against 264.0 s for stock nginx.", "Recovery took 51.4 s, 5.1 times slower than stock nginx (264.0 s)."},
		{"Together they took 50.7 s; the check alone took 56.9 s.", "Together they took 50.7 s, slightly slower than the check alone (56.9 s)."},
		{"PPO failed in 28.7% of runs and DQN in 35.4%.", "PPO's failures, at 28.7%, were still worse than DQN at 35.4%."},
		{"The new path took 12 ms and the old 40 ms.", "The old path took 40 ms, better than the new at 12 ms."},
		{"Median latency was 12 ms on edge nodes and 40 ms in the cloud.", "Latency was 12 ms at the edge, higher than the cloud's 40 ms."},
	} {
		if errs := comparisonDirections(tc.article, []claims.Record{{Claim: tc.claim, SourceQuote: tc.claim}}); len(errs) != 1 {
			t.Errorf("missed a reversal: %q: %v", tc.article, errs)
		}
	}
}
