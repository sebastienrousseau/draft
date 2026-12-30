// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refine

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/data"
	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/skeleton"
	"github.com/sebastienrousseau/draft/validate"
)

func TestAcceptPinsEveryGateBoundary(t *testing.T) {
	base := func() Metrics {
		return Metrics{
			Errors: []string{"old"}, Cited: []string{"r1", "r2"}, Unsupported: []string{"Framing."},
			UngroundedNumbers: 1, LimitationsCarried: 2, HedgeWarnings: 1, Attributed: 5,
		}
	}
	for _, tc := range []struct {
		name   string
		change func(*Metrics)
		want   string // "" is accepted
	}{
		{"the same", func(*Metrics) {}, ""},
		{"better on every axis", func(m *Metrics) {
			*m = Metrics{Cited: []string{"r2", "r1", "r3"}, LimitationsCarried: 3, Attributed: 6}
		}, ""},
		{"another error", func(m *Metrics) { m.Errors = []string{"old", "new"} }, "breaks a rule: new"},
		{"one error for another", func(m *Metrics) { m.Errors = []string{"new"} }, "breaks a rule: new"},
		{"a citation less", func(m *Metrics) { m.Cited = []string{"r1", "r1"} }, "dropped the citation r2"},
		{"one unsupported sentence for another", func(m *Metrics) { m.Unsupported = []string{"Invented."} }, "added a sentence no claim supports: Invented."},
		{"more ungrounded numbers", func(m *Metrics) { m.UngroundedNumbers = 2 }, "added ungrounded numbers"},
		{"fewer limitations", func(m *Metrics) { m.LimitationsCarried = 1 }, "dropped a stated limitation"},
		{"more hedge warnings", func(m *Metrics) { m.HedgeWarnings = 2 }, "upgraded a hedged claim"},
		{"fewer attributed sentences", func(m *Metrics) { m.Attributed = 4 }, "reduced attributed sentences"},
	} {
		after := base()
		tc.change(&after)
		if ok, why := Accept(base(), after); ok != (tc.want == "") || why != tc.want {
			t.Errorf("%s: Accept = (%v, %q), want %q", tc.name, ok, why, tc.want)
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

func TestMeasureReadsWhatEachSentenceRestsOn(t *testing.T) {
	recs := []claims.Record{{Claim: "Router latency was 10 ms on shards.", SourceQuote: "Router latency was 10 ms on shards."}}
	m := Measure(Inspection{
		Prose:  "Router latency was 10 ms on shards. Trains were 7 minutes late. Boats sank 9 times.",
		Errors: []string{"e"}, Warnings: []string{"possible hedge upgrade: x", "other"}, Cited: []string{"r1"},
		Derived: []data.Derivation{{Result: "7"}}, Limitations: 3,
	}, recs)
	want := Metrics{
		Errors: []string{"e"}, Cited: []string{"r1"}, Unsupported: []string{"Trains were 7 minutes late.", "Boats sank 9 times."},
		UngroundedNumbers: 1, LimitationsCarried: 3, HedgeWarnings: 1, Attributed: 1,
	}
	if !reflect.DeepEqual(m, want) {
		t.Errorf("Measure = %+v, want %+v", m, want)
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
		errs := validate.ErrorsWithSkeleton(doc, style, sk)
		facts, warnings := validate.FaithfulnessWithOptions(doc, recs, validate.Options{})
		_, carried := validate.LimitationCounts(doc, recs)
		return Measure(Inspection{Prose: doc, Errors: append(errs, facts...), Warnings: warnings, Limitations: carried}, recs)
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
				Replace: "Router-S reduced latency across four shards.",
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
	if history[1].Accepted || history[1].Reason != "every edit says more than the text it replaces" {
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

// Over three articles of 2026-12-30 every one of six rounds was refused whole
// for one of its edits, so --refine changed nothing.
func TestOneBadEditDoesNotCostTheGoodOnes(t *testing.T) {
	const doc = "one bad two bad three"
	eval := func(text string) Metrics {
		var m Metrics
		if strings.Contains(text, "WORSE") {
			m.Errors = []string{"says WORSE"}
		}
		if len(text) < len(doc) {
			m.Errors = append(m.Errors, "is too short")
		}
		return m
	}
	propose := func(edits ...Edit) StepFunc {
		return func(context.Context, string, int) ([]string, []Edit, error) { return []string{"i"}, edits, nil }
	}
	for _, tc := range []struct {
		name, want string
		edits      []Edit
		applied    int
		accepted   bool
		reason     string
	}{
		{"all pass", "ONE bad TWO bad three", []Edit{{Find: "one", Replace: "ONE"}, {Find: "two", Replace: "TWO"}}, 2, true, ""},
		{"one is refused", "ONE bad two bad THREE", []Edit{{Find: "one", Replace: "ONE"}, {Find: "two", Replace: "WORSE"}, {Find: "three", Replace: "THREE"}}, 2, true,
			"left out 1 edit(s); with all of them the text breaks a rule: says WORSE"},
		{"what is added pays for a cut", "one bad bad three and more", []Edit{{Find: "two ", Replace: ""}, {Find: "three", Replace: "three and more"}, {Find: "one", Replace: "WORSE"}}, 2, true,
			"left out 1 edit(s); with all of them the text breaks a rule: says WORSE"},
		{"a long cut waits for a short addition", "one and bad two three", []Edit{{Find: "o bad three", Replace: "o three"}, {Find: "bad tw", Replace: "WORSE"}, {Find: "one", Replace: "one and"}}, 2, true,
			"left out 1 edit(s); with all of them the text breaks a rule: says WORSE"},
		{"an edit that no longer applies", "ONE bad two bad three", []Edit{{Find: "one", Replace: "ONE"}, {Find: "one bad", Replace: "one"}, {Find: "three", Replace: "WORSE"}}, 1, true,
			"left out 1 edit(s); with all of them the text breaks a rule: says WORSE"},
		{"none passes", doc, []Edit{{Find: "one", Replace: "WORSE"}, {Find: "two", Replace: "WORSE"}}, 2, false, "breaks a rule: says WORSE"},
	} {
		got, history, err := Run(t.Context(), doc, 1, eval, propose(tc.edits...))
		if err != nil || got != tc.want {
			t.Errorf("%s: %q, %v; want %q", tc.name, got, err, tc.want)
		}
		if r := history[0]; r.Applied != tc.applied || r.Accepted != tc.accepted || r.Reason != tc.reason || r.Proposed != len(tc.edits) {
			t.Errorf("%s: %+v", tc.name, r)
		}
	}
}

// What a round kept is what the next one is compared with.
func TestTheNextRoundStartsFromWhatWasKept(t *testing.T) {
	eval := func(text string) Metrics { return Metrics{Attributed: strings.Count(text, "x")} }
	got, history, _ := Run(t.Context(), "x a b", 2, eval, func(_ context.Context, draft string, round int) ([]string, []Edit, error) {
		if round == 1 {
			return []string{"i"}, []Edit{{Find: "a", Replace: "xx"}, {Find: "x a b", Replace: ""}, {Find: "b", Replace: "c"}}, nil
		}
		return []string{"i"}, []Edit{{Find: draft, Replace: "x x"}}, nil
	})
	if got != "x xx c" || !history[0].Accepted || history[1].Accepted || history[1].Reason != "reduced attributed sentences" {
		t.Errorf("%q, %+v", got, history)
	}
}

func TestAnEditMayNotSayMoreThanItReplaces(t *testing.T) {
	const doc = "The setting appears consistent. The cached pump is faster than the plain pump on cold days. It is slow."
	for _, tc := range []struct {
		name, find, replace string
		refused             bool
	}{
		{"a dropped hedge", "The setting appears consistent.", "The setting is consistent.", true},
		{"a hedge cut out", "appears", "", true},
		{"a comparison turned round", "The cached pump is faster than the plain pump on cold days.", "The cached pump is slower than the plain pump on cold days.", true},
		{"a stronger word", "It is slow.", "It is always slow.", true},
		{"another hedge", "The setting appears consistent.", "The setting seems consistent.", false},
		{"a hedged sentence cut whole", "The setting appears consistent. ", "", false},
		{"fewer words", "It is slow.", "It lags.", false},
	} {
		_, history, err := Run(t.Context(), doc, 1, func(string) Metrics { return Metrics{} }, func(context.Context, string, int) ([]string, []Edit, error) {
			return []string{"i"}, []Edit{{Find: tc.find, Replace: tc.replace}}, nil
		})
		if err != nil || history[0].Accepted == tc.refused || history[0].Proposed != 1 {
			t.Errorf("%s: %+v, %v", tc.name, history[0], err)
		}
		if tc.refused && history[0].Reason != "every edit says more than the text it replaces" {
			t.Errorf("%s: %q", tc.name, history[0].Reason)
		}
	}
}
