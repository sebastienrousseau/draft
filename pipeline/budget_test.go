// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/rules"
)

// fakeClock replaces the budget's clock until the test ends.
func fakeClock(t *testing.T) *atomic.Int64 {
	t.Helper()
	var minutes atomic.Int64
	was := timeNow
	timeNow = func() time.Time { return time.Unix(minutes.Load()*60, 0) }
	t.Cleanup(func() { timeNow = was })
	return &minutes
}

// slowEngine takes a minute over every call.
type slowEngine struct {
	overshooter
	minutes *atomic.Int64
	calls   int
}

func (s *slowEngine) Generate(ctx context.Context, req engine.Request) (engine.Result, error) {
	s.calls++
	s.minutes.Add(1)
	return s.overshooter.Generate(ctx, req)
}

func TestBudgetStopsAtStepBoundary(t *testing.T) {
	clock := fakeClock(t)
	cfg := journalConfig(t)
	cfg.Resume = true
	write := func(d time.Duration) (string, *slowEngine, error) {
		eng := &slowEngine{overshooter: overshooter{name: "ollama"}, minutes: clock}
		r := NewRunner(cfg, []engine.Engine{eng}, make(chan Event, 512))
		r.journal = r.openJournal()
		ctx, cancel := WithBudget(context.Background(), d)
		defer cancel()
		got, err := r.writeSections(ctx, bandRecords(24), "", rules.DefaultStyle(), 1200)
		if err != nil && !errors.Is(context.Cause(ctx), ErrBudgetSpent) {
			t.Fatalf("stopped by %v, not the budget", context.Cause(ctx))
		}
		return got, eng, err
	}
	// The second call runs from 1:00 to 2:00, over the 1:30 budget, and is
	// finished; no third is made.
	if _, eng, err := write(90 * time.Second); !errors.Is(err, context.Canceled) || eng.calls != 2 {
		t.Fatalf("err = %v after %d calls, want a stop after the second", err, eng.calls)
	}
	whole, eng, err := write(time.Hour)
	if err != nil || !strings.HasPrefix(whole, "# Title") {
		t.Fatalf("the resumed run: %v, %.80q", err, whole)
	}
	resumed := eng.calls
	r := NewRunner(cfg, []engine.Engine{eng}, make(chan Event, 512))
	r.cfg.Resume = false
	r.journal = r.openJournal()
	eng.calls = 0
	if _, err := r.writeSections(context.Background(), bandRecords(24), "", rules.DefaultStyle(), 1200); err != nil {
		t.Fatal(err)
	}
	if resumed != eng.calls-2 {
		t.Errorf("the resumed run made %d calls and a fresh one %d; the two finished steps were not both reused", resumed, eng.calls)
	}
}

func TestACheckIsNotCutShortByTheBudget(t *testing.T) {
	clock := fakeClock(t)
	ctx, cancel := WithBudget(context.Background(), time.Minute)
	defer cancel()
	clock.Store(5)
	if _, err := call(ctx, &fakeEngine{name: "x"}, engine.Request{Kind: engine.KindEdit}); err != nil || ctx.Err() != nil {
		t.Errorf("a check stopped the run: %v, %v", err, ctx.Err())
	}
	if _, err := call(ctx, &fakeEngine{name: "x"}, engine.Request{Kind: engine.KindExtract}); !errors.Is(err, context.Canceled) {
		t.Errorf("an extraction ran on a spent budget: %v", err)
	}
}

// gatedEngine answers once released, and fails if its run is cancelled.
type gatedEngine struct{ entered, release chan struct{} }

func (g gatedEngine) Name() string { return "gated" }
func (g gatedEngine) Generate(ctx context.Context, _ engine.Request) (engine.Result, error) {
	close(g.entered)
	<-g.release
	return engine.Result{Text: "answer"}, ctx.Err()
}

func TestASpentBudgetWaitsForCallsUnderWay(t *testing.T) {
	clock := fakeClock(t)
	ctx, cancel := WithBudget(context.Background(), time.Minute)
	defer cancel()
	g := gatedEngine{make(chan struct{}), make(chan struct{})}
	first, second := make(chan error, 1), make(chan error, 1)
	go func() { _, err := call(ctx, g, engine.Request{Kind: engine.KindExtract}); first <- err }()
	<-g.entered
	clock.Store(1)
	go func() { _, err := call(ctx, g, engine.Request{Kind: engine.KindExtract}); second <- err }()
	select {
	case <-ctx.Done():
		t.Error("the run was stopped during another worker's call")
	case <-time.After(50 * time.Millisecond):
	}
	close(g.release)
	if err := <-first; err != nil {
		t.Errorf("the call under way was lost: %v", err)
	}
	if err := <-second; !errors.Is(err, context.Canceled) {
		t.Errorf("a call began on a spent budget: %v", err)
	}
}

func TestAStoppedRunSavesNoLedger(t *testing.T) {
	r := NewRunner(testConfig(t), nil, make(chan Event, 16))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	path := t.TempDir() + "/ledger.json"
	if _, _, err := r.finishLedger(ctx, path, []claims.Record{{Claim: "c", SourceQuote: "c"}}, 0); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v; --resume would take a ledger its gates never finished", err)
	}
}

// Parallel workers call their engine past the chain, so they need the
// budget of their own.
func TestABudgetHoldsForParallelExtraction(t *testing.T) {
	clock := fakeClock(t)
	ctx, cancel := WithBudget(context.Background(), time.Minute)
	defer cancel()
	clock.Store(5)
	eng := &slowEngine{overshooter: overshooter{name: "claude"}, minutes: clock}
	r := NewRunner(testConfig(t), []engine.Engine{eng}, make(chan Event, 16))
	if _, err := r.extractCall(ctx, engine.Request{Kind: engine.KindExtract}, eng, nil); !errors.Is(err, context.Canceled) || eng.calls != 0 {
		t.Errorf("err = %v after %d call(s) on a spent budget", err, eng.calls)
	}
}

func TestPowerGateStopsAtStepBoundary(t *testing.T) {
	calls := 0
	ctx, cancel := WithSlicePolicy(context.Background(), 0, func() error {
		calls++
		if calls > 1 {
			return errors.New("35% < 40% on battery")
		}
		return nil
	})
	defer cancel()
	if _, err := call(ctx, &fakeEngine{name: "x"}, engine.Request{Kind: engine.KindExtract}); err != nil {
		t.Fatalf("first call under floor should succeed: %v", err)
	}
	if _, err := call(ctx, &fakeEngine{name: "x"}, engine.Request{Kind: engine.KindExtract}); !errors.Is(err, context.Canceled) {
		t.Fatalf("second call should cancel on power floor, got %v", err)
	}
	if !errors.Is(context.Cause(ctx), ErrPowerPaused) {
		t.Errorf("cause = %v, want ErrPowerPaused", context.Cause(ctx))
	}
}
