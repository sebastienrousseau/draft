// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/sebastienrousseau/draft/engine"
)

// ErrBudgetSpent is why a run given a time budget stopped. What it finished
// is kept: the extraction cache holds its sections and the journal its
// writing, so a run with --resume carries on from there.
var ErrBudgetSpent = errors.New("the time budget is spent")

// ErrPowerPaused is why a run paused on a battery floor or thermal limit.
// Like ErrBudgetSpent, finished steps stay in the cache and journal.
var ErrPowerPaused = errors.New("paused for battery or thermal limits")

// budget stops a run between two model calls once its time is up or its power
// gate trips, so no call is paid for and then thrown away.
type budget struct {
	ends    time.Time
	hasEnds bool
	check   func() error
	stop    context.CancelCauseFunc
	// running is held for reading during a call and for writing to stop, so
	// a worker that finds the time spent waits for the others' calls.
	running sync.RWMutex
}

type budgetKey struct{}

// WithBudget gives the runs under ctx d between them, from now. The model
// call under way when it is spent finishes; the next extraction or writing
// call cancels ctx with ErrBudgetSpent instead.
func WithBudget(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	return WithSlicePolicy(ctx, d, nil)
}

// WithSlicePolicy bounds a run by an optional duration d (>0) and an optional
// step-boundary power/thermal check.
func WithSlicePolicy(ctx context.Context, d time.Duration, check func() error) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancelCause(ctx)
	b := &budget{hasEnds: d > 0, check: check, stop: cancel}
	if d > 0 {
		b.ends = timeNow().Add(d)
	}
	return context.WithValue(ctx, budgetKey{}, b), func() { cancel(nil) }
}

func (b *budget) tripped() error {
	if b.hasEnds && !timeNow().Before(b.ends) {
		return ErrBudgetSpent
	}
	if b.check != nil {
		if err := b.check(); err != nil {
			return errors.Join(ErrPowerPaused, err)
		}
	}
	return nil
}

// call is e.Generate within the run's budget, if it has one. A check a run
// may finish without, such as the second gate or a citation's support, is
// never what stops it: cut short, it would let the article through
// unchecked.
func call(ctx context.Context, e engine.Engine, req engine.Request) (engine.Result, error) {
	b, ok := ctx.Value(budgetKey{}).(*budget)
	if !ok || req.Kind == engine.KindEdit {
		return e.Generate(ctx, req)
	}
	if cause := b.tripped(); cause != nil {
		b.running.Lock()
		defer b.running.Unlock()
		b.stop(cause)
		return engine.Result{}, ctx.Err()
	}
	b.running.RLock()
	defer b.running.RUnlock()
	return e.Generate(ctx, req)
}
