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

// budget stops a run between two model calls once its time is up, so no
// call is paid for and then thrown away.
type budget struct {
	ends time.Time
	stop context.CancelCauseFunc
	// running is held for reading during a call and for writing to stop, so
	// a worker that finds the time spent waits for the others' calls.
	running sync.RWMutex
}

type budgetKey struct{}

// WithBudget gives the runs under ctx d between them, from now. The model
// call under way when it is spent finishes; the next extraction or writing
// call cancels ctx with ErrBudgetSpent instead.
func WithBudget(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancelCause(ctx)
	b := &budget{ends: timeNow().Add(d), stop: cancel}
	return context.WithValue(ctx, budgetKey{}, b), func() { cancel(nil) }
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
	if !timeNow().Before(b.ends) {
		b.running.Lock()
		defer b.running.Unlock()
		b.stop(ErrBudgetSpent)
		return engine.Result{}, ctx.Err()
	}
	b.running.RLock()
	defer b.running.RUnlock()
	return e.Generate(ctx, req)
}
