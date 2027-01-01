// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package memguard holds a local run to a memory budget. macOS has no
// per-process memory limit to set (no cgroups, and RLIMIT_RSS is not
// enforced), and a local model's memory sits in its server's process, not
// draft's, so the budget is kept by watching: the model server's footprint
// plus the swap the machine has added since the run began, sampled every few
// seconds, and the run stopped the moment the sum passes the budget.
//
// The data is two numbers per sample, Usage, and one at the start, the
// swap baseline; nothing else is kept.
package memguard

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Usage is one sample, in bytes: the model server's memory and the
// machine's swap in use.
type Usage struct{ Process, Swap int64 }

// BreachError is why a run was stopped: what it used against its budget.
type BreachError struct{ Budget, Process, SwapGrowth int64 }

func (e *BreachError) Error() string {
	return fmt.Sprintf("memory guard: the model used %s and swap grew %s, past the %s budget; the run was stopped and the model unloaded (the same command with --resume carries on from the last finished step, and --engine rules makes a digest without a model)",
		GiB(e.Process), GiB(e.SwapGrowth), GiB(e.Budget))
}

// ErrUnmeasurable stops a run whose memory the guard can no longer read.
var ErrUnmeasurable = errors.New("memory guard: cannot measure memory")

// maxFailures is how many samples in a row may fail before the run stops:
// one slow footprint call is noise, three are a guard gone blind.
const maxFailures = 3

// DefaultInterval is how often the guard samples.
const DefaultInterval = 2 * time.Second

// Guard watches a run against Budget bytes; a zero Budget watches nothing.
type Guard struct {
	Budget   int64
	Interval time.Duration
	Sample   func() (Usage, error)
	// OnBreach, if set, runs before the run is stopped, with the cause.
	OnBreach func(error)
}

// Watch samples until ctx ends or the budget is passed, then stops the run
// through stop with the cause.
func (g Guard) Watch(ctx context.Context, stop context.CancelCauseFunc) {
	if g.Budget <= 0 {
		return
	}
	interval := g.Interval
	if interval <= 0 {
		interval = DefaultInterval
	}
	tick := time.NewTicker(interval)
	defer tick.Stop()
	baseline, failures := int64(-1), 0
	for {
		u, err := g.Sample()
		switch {
		case err != nil:
			failures++
			if failures >= maxFailures {
				g.halt(stop, fmt.Errorf("%w: %w", ErrUnmeasurable, err))
				return
			}
		case baseline < 0:
			baseline, failures = u.Swap, 0
		default:
			failures = 0
			if breach := g.check(u, baseline); breach != nil {
				g.halt(stop, breach)
				return
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// check is the breach u makes against the budget, or nil.
func (g Guard) check(u Usage, baseline int64) *BreachError {
	growth := max(u.Swap-baseline, 0)
	if u.Process+growth <= g.Budget {
		return nil
	}
	return &BreachError{Budget: g.Budget, Process: u.Process, SwapGrowth: growth}
}

func (g Guard) halt(stop context.CancelCauseFunc, cause error) {
	if g.OnBreach != nil {
		g.OnBreach(cause)
	}
	stop(cause)
}

// ParseBudget reads a budget: a fraction of total ("1/3") or a size
// ("2.6G", "2600M"); "" is no budget.
func ParseBudget(s string, total int64) (int64, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if s == "" {
		return 0, nil
	}
	if num, den, ok := strings.Cut(s, "/"); ok {
		return fraction(num, den, total)
	}
	return size(s)
}

func fraction(num, den string, total int64) (int64, error) {
	n, err1 := strconv.Atoi(num)
	d, err2 := strconv.Atoi(den)
	if err1 != nil || err2 != nil || n <= 0 || d <= 0 || n >= d {
		return 0, fmt.Errorf("memory budget %s/%s is not a fraction below one, such as 1/3", num, den)
	}
	if total <= 0 {
		return 0, errors.New("memory budget: the machine's memory is unknown, so give a size such as 2.6G")
	}
	return total * int64(n) / int64(d), nil
}

func size(s string) (int64, error) {
	s = strings.TrimSuffix(s, "B")
	units := map[byte]float64{'G': 1 << 30, 'M': 1 << 20}
	unit, ok := units[s[len(s)-1]]
	n, err := strconv.ParseFloat(s[:len(s)-1], 64)
	if !ok || err != nil || n <= 0 {
		return 0, fmt.Errorf("memory budget %q is not a fraction (1/3) or a size (2.6G, 2600M)", s)
	}
	return int64(n * unit), nil
}

// GiB formats bytes for a person.
func GiB(b int64) string { return fmt.Sprintf("%.1f GiB", float64(b)/(1<<30)) }
