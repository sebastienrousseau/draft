// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/sebastienrousseau/draft/engine"
)

// How long one retry waits. A gateway error usually clears within seconds.
// A rate limit says how long itself; without a Retry-After the wait is a
// guess, and a server asking for more than a minute is out for longer than
// one call should hold the queue, so the chain falls back instead.
const (
	transientWait        = 2 * time.Second
	defaultRateLimitWait = 10 * time.Second
	maxRateLimitWait     = time.Minute
)

// sleep waits d or until ctx ends. It is a variable so tests need not wait.
var sleep = func(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// tryWithRetry is tryEngine, tried once more when the failure says waiting
// may help. Only one retry: a backend still failing after it is left to the
// chain's fall back.
func (r *Runner) tryWithRetry(ctx context.Context, req engine.Request, e engine.Engine) (engine.Result, error) {
	res, err := r.tryEngine(ctx, req, e)
	if err == nil {
		return res, nil
	}
	wait, ok := retryWait(err)
	if !ok {
		return res, err
	}
	r.warn(fmt.Sprintf("%s: %v (%s); trying it again in %s", e.Name(), err, engine.Classify(err), wait))
	r.runLog.failure(e.Name(), engine.Classify(err))
	if sleep(ctx, wait) != nil {
		return res, err
	}
	return r.tryEngine(ctx, req, e)
}

// retryWait reports how long to wait before retrying after err, and whether
// to retry at all.
func retryWait(err error) (time.Duration, bool) {
	switch engine.Classify(err) {
	case engine.Transient:
		return transientWait, true
	case engine.RateLimited:
		// An ACP agent reports its limit with no HTTP answer behind it.
		var he *engine.HTTPError
		switch {
		case !errors.As(err, &he) || he.RetryAfter == 0:
			return defaultRateLimitWait, true
		case he.RetryAfter > maxRateLimitWait:
			return 0, false
		}
		return he.RetryAfter, true
	}
	return 0, false
}
