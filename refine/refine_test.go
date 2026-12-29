// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refine

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/skeleton"
	"github.com/sebastienrousseau/draft/validate"
)

func TestAcceptPinsEveryGateBoundary(t *testing.T) {
	base := Metrics{
		HardErrors:         1,
		UngroundedNumbers:  1,
		LimitationsCarried: 2,
		HedgeWarnings:      1,
		Attributed:         5,
	}
	// Equal or strictly better on every axis is accepted.
	if ok, why := Accept(base, base); !ok || why != "" {
		t.Fatalf("equal metrics should be accepted: ok=%v why=%q", ok, why)
	}
	better := Metrics{HardErrors: 0, UngroundedNumbers: 0, LimitationsCarried: 3, HedgeWarnings: 0, Attributed: 6}
	if ok, why := Accept(base, better); !ok || why != "" {
		t.Fatalf("improved metrics should be accepted: ok=%v why=%q", ok, why)
	}

	regressions := []struct {
		name  string
		after Metrics
		want  string
	}{
		{"more hard errors", Metrics{HardErrors: 2, UngroundedNumbers: 1, LimitationsCarried: 2, HedgeWarnings: 1, Attributed: 5}, "introduced validation errors"},
		{"more ungrounded numbers", Metrics{HardErrors: 1, UngroundedNumbers: 2, LimitationsCarried: 2, HedgeWarnings: 1, Attributed: 5}, "added ungrounded numbers"},
		{"fewer limitations", Metrics{HardErrors: 1, UngroundedNumbers: 1, LimitationsCarried: 1, HedgeWarnings: 1, Attributed: 5}, "dropped a stated limitation"},
		{"more hedge warnings", Metrics{HardErrors: 1, UngroundedNumbers: 1, LimitationsCarried: 2, HedgeWarnings: 2, Attributed: 5}, "upgraded a hedged claim"},
		{"fewer attributed sentences", Metrics{HardErrors: 1, UngroundedNumbers: 1, LimitationsCarried: 2, HedgeWarnings: 1, Attributed: 4}, "reduced attributed sentences"},
	}
	for _, tc := range regressions {
		ok, why := Accept(base, tc.after)
		if ok || why != tc.want {
			t.Errorf("%s: Accept = (%v, %q), want (false, %q)", tc.name, ok, why, tc.want)
		}
	}
}

func TestApplyEditsUniquenessAndOverlap(t *testing.T) {
	body := "Alpha beta gamma delta. Alpha repeats."
	got, n := ApplyEdits(body, []Edit{
		{Find: "", Replace: "x"},
		{Find: "beta", Replace: "beta"},               // no-op
		{Find: "Alpha", Replace: "First"},             // non-unique (2 matches)
		{Find: "missing", Replace: "none"},            // 0 matches
		{Find: "beta gamma", Replace: "BETA GAMMA"},   // overlaps with "gamma delta" below!
		{Find: "gamma delta", Replace: "GAMMA DELTA"}, // later start wins bottom-to-top
	})
	if n != 1 || got != "Alpha beta GAMMA DELTA. Alpha repeats." {
		t.Fatalf("ApplyEdits = (%q, %d)", got, n)
	}
	// Adjacent non-overlapping edits ("beta" ends right where " gamma" starts: end == prevStart) both apply!
	adj, nAdj := ApplyEdits("one two", []Edit{
		{Find: "one", Replace: "ONE"},
		{Find: " two", Replace: " TWO"},
	})
	if nAdj != 2 || adj != "ONE TWO" {
		t.Fatalf("adjacent edits = (%q, %d), want (\"ONE TWO\", 2)", adj, nAdj)
	}
	// Strict weak ordering: equal start offsets must return false.
	same := locatedEdit{start: 3, end: 5}
	if editStartsLater(same, same) {
		t.Fatal("editStartsLater must be strict on equal starts")
	}
}

func TestMeasureSumsStyleAndFaithfulnessErrors(t *testing.T) {
	recs := []claims.Record{{Claim: "Latency was 10 ms.", SourceQuote: "Latency was 10 ms.", Type: "result", Strength: "demonstrated"}}
	// No H1 heading (style error) + truncated without sentence punctuation + ungrounded metric "perplexity" (faithfulness errors).
	style := rules.DefaultStyle()
	m := Measure("perplexity 99 without terminal punctuation", recs, style, skeleton.Skeleton{}, validate.Options{StrictNumbers: true})
	styleOnly := len(validate.ErrorsWithSkeleton("perplexity 99 without terminal punctuation", style, skeleton.Skeleton{}))
	faithErrs, _ := validate.FaithfulnessWithOptions("perplexity 99 without terminal punctuation", recs, validate.Options{StrictNumbers: true})
	if len(faithErrs) == 0 || styleOnly == 0 || m.HardErrors != styleOnly+len(faithErrs) {
		t.Fatalf("Measure.HardErrors = %d, want %d + %d", m.HardErrors, styleOnly, len(faithErrs))
	}
}

func TestRunRejectsLimitationDropHedgeUpgradeAndAcceptsCleanEdit(t *testing.T) {
	recs := []claims.Record{
		{
			Claim:       "Router-S reduced latency by 42% across four shards.",
			SourceQuote: "Router-S reduced latency by 42% across four shards.",
			Type:        "result",
			Strength:    "demonstrated",
		},
		{
			Claim:       "Evaluation remained restricted to English benchmarks.",
			SourceQuote: "Evaluation remained restricted to English benchmarks.",
			Type:        "limitation",
			Strength:    "demonstrated",
		},
		{
			Claim:       "Adaptive batching may reduce tail jitter under bursty traffic.",
			SourceQuote: "Adaptive batching may reduce tail jitter under bursty traffic.",
			Type:        "result",
			Strength:    "hedged",
		},
	}
	style := rules.DefaultStyle()
	style.MinWords = 20
	style.MaxWords = 400
	sk, _ := skeleton.Load("brief", "")

	initial := "# Router-S Latency Study\n\n**Fast shard routing.**\n\n## Findings\n\n" +
		"Router-S reduced latency by 42% across four shards in the trial. " +
		"Adaptive batching may reduce tail jitter under bursty traffic. " +
		"Evaluation remained restricted to English benchmarks.\n"

	eval := func(doc string) Metrics {
		return Measure(doc, recs, style, sk, validate.Options{})
	}

	// Round 1: tries to drop the limitation -> rejected!
	// Round 2: tries to upgrade the hedged claim ("proves") -> rejected!
	// Round 3: non-matching edit -> skipped!
	// Round 4: improves wording cleanly while preserving attribution, limitation, and hedge -> accepted!
	out, history, err := Run(context.Background(), initial, 9, eval, func(_ context.Context, draft string, round int) ([]string, []Edit, error) {
		switch round {
		case 1:
			return []string{"trim caveat"}, []Edit{{
				Find:    "Evaluation remained restricted to English benchmarks.",
				Replace: "Generalisation was broad.",
			}}, nil
		case 2:
			return []string{"strengthen claim"}, []Edit{{
				Find:    "Adaptive batching may reduce tail jitter under bursty traffic.",
				Replace: "Adaptive batching proves reduced tail jitter under bursty traffic.",
			}}, nil
		case 3:
			return []string{"stale target"}, []Edit{{
				Find:    "sentence not in draft",
				Replace: "replacement",
			}}, nil
		default:
			return []string{"tighten phrasing"}, []Edit{{
				Find:    "Router-S reduced latency by 42% across four shards in the trial.",
				Replace: "Router-S reduced latency by 42% across four shards.",
			}}, nil
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	// Clamped to MaxRounds == 4.
	if len(history) != 4 || history[0].Index != 1 || history[3].Index != 4 {
		t.Fatalf("history = %+v, want 4 rounds 1..4", history)
	}
	if history[0].Accepted || history[0].Reason != "dropped a stated limitation" {
		t.Errorf("round 1 = %+v, want limitation rejection", history[0])
	}
	if history[1].Accepted || history[1].Reason != "upgraded a hedged claim" {
		t.Errorf("round 2 = %+v, want hedge-upgrade rejection", history[1])
	}
	if history[2].Accepted || history[2].Applied != 0 {
		t.Errorf("round 3 = %+v, want 0 applied", history[2])
	}
	if !history[3].Accepted || !strings.Contains(out, "Router-S reduced latency by 42% across four shards.") {
		t.Errorf("round 4 = %+v, out=%s", history[3], out)
	}
	if !strings.Contains(out, "Evaluation remained restricted to English benchmarks.") {
		t.Error("final article lost the limitation")
	}
}

func TestRunZeroRoundsEarlyStopAndStepError(t *testing.T) {
	eval := func(string) Metrics { return Metrics{} }
	if out, hist, err := Run(context.Background(), "doc", 0, eval, nil); err != nil || out != "doc" || hist != nil {
		t.Errorf("zero rounds = (%q, %v, %v)", out, hist, err)
	}
	if out, hist, err := Run(context.Background(), "doc", -1, eval, nil); err != nil || out != "doc" || hist != nil {
		t.Errorf("negative rounds = (%q, %v, %v)", out, hist, err)
	}
	// Exact MaxRounds (4) vs > MaxRounds boundary: 2 rounds runs 2 rounds, 4 runs 4.
	calls := 0
	_, hist2, err := Run(context.Background(), "a b", 2, eval, func(_ context.Context, draft string, r int) ([]string, []Edit, error) {
		calls++
		if r == 1 {
			return []string{"i"}, []Edit{{Find: "a", Replace: "A"}}, nil
		}
		return nil, nil, nil
	})
	if err != nil || calls != 2 || len(hist2) != 2 || !hist2[0].Accepted || hist2[1].Accepted {
		t.Errorf("early stop = calls:%d hist:%+v err:%v", calls, hist2, err)
	}
	// Empty edits with non-empty issues also stops early.
	_, histEmptyEdits, _ := Run(context.Background(), "doc", 2, eval, func(context.Context, string, int) ([]string, []Edit, error) {
		return []string{"issue without edit"}, nil, nil
	})
	if len(histEmptyEdits) != 1 || histEmptyEdits[0].Accepted {
		t.Errorf("empty edits = %+v", histEmptyEdits)
	}
	// Step error returns current draft and partial history.
	wantErr := errors.New("engine down")
	got, histErr, err := Run(context.Background(), "a", 2, eval, func(_ context.Context, _ string, r int) ([]string, []Edit, error) {
		if r == 1 {
			return []string{"ok"}, []Edit{{Find: "a", Replace: "b"}}, nil
		}
		return nil, nil, wantErr
	})
	if !errors.Is(err, wantErr) || got != "b" || len(histErr) != 1 {
		t.Errorf("step error = (%q, %+v, %v)", got, histErr, err)
	}
}
