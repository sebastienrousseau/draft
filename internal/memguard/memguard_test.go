// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package memguard

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

const gib = int64(1) << 30

func TestAMemoryBudgetIsReadOrRefused(t *testing.T) {
	for in, want := range map[string]int64{
		"":      0,
		"1/3":   8 * gib / 3,
		" 1/4 ": 2 * gib,
		"2.5G":  5 * gib / 2,
		"2600M": 2600 << 20,
		"2600m": 2600 << 20,
		"3gb":   3 * gib,
	} {
		got, err := ParseBudget(in, 8*gib)
		if err != nil || got != want {
			t.Errorf("ParseBudget(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, bad := range []string{"half", "0/3", "1/0", "3/2", "-1G", "0G", "1/3/4", "12"} {
		if _, err := ParseBudget(bad, 8*gib); err == nil {
			t.Errorf("ParseBudget(%q) accepted", bad)
		}
	}
	if _, err := ParseBudget("1/3", 0); err == nil {
		t.Error("a fraction of an unknown total was accepted")
	}
}

// samples plays back usages, then repeats the last.
func samples(us ...any) func() (Usage, error) {
	i := 0
	return func() (Usage, error) {
		v := us[min(i, len(us)-1)]
		i++
		if err, ok := v.(error); ok {
			return Usage{}, err
		}
		return v.(Usage), nil
	}
}

func watch(t *testing.T, g Guard) error {
	t.Helper()
	g.Interval = time.Millisecond
	ctx, cancel := context.WithCancelCause(context.Background())
	done := make(chan struct{})
	go func() { g.Watch(ctx, cancel); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		cancel(nil)
		<-done
		return nil
	}
	return context.Cause(ctx)
}

// Swap counts only as it grows during the run: what other apps had
// swapped before it started is not the run's.
func TestTheProcessAndSwapGrowthAreCountedTogether(t *testing.T) {
	g := Guard{Budget: 3 * gib, Sample: samples(
		Usage{Process: 0, Swap: 2 * gib},
		Usage{Process: 2 * gib, Swap: 2 * gib},
		Usage{Process: 2 * gib, Swap: 2*gib + gib/2},
		Usage{Process: 2 * gib, Swap: 3*gib + 1},
	)}
	var breach *BreachError
	if err := watch(t, g); !errors.As(err, &breach) {
		t.Fatalf("cause %v, want a breach", err)
	}
	if breach.Process != 2*gib || breach.SwapGrowth != gib+1 || breach.Budget != 3*gib {
		t.Errorf("breach %+v", breach)
	}
	for _, want := range []string{"2.0 GiB", "1.0 GiB", "3.0 GiB", "--resume"} {
		if !strings.Contains(breach.Error(), want) {
			t.Errorf("%q lacks %q", breach.Error(), want)
		}
	}
}

func TestAShrinkingSwapIsNoCredit(t *testing.T) {
	g := Guard{Budget: 3 * gib, Sample: samples(Usage{Swap: 2 * gib}, Usage{Process: 3 * gib, Swap: gib})}
	if err := watch(t, g); err != nil {
		t.Errorf("a run at its budget with swap freed was stopped: %v", err)
	}
}

// The guard stops a run it cannot measure: it was asked to protect the
// machine, and a guard that goes blind protects nothing.
func TestAGuardThatCannotMeasureStopsTheRun(t *testing.T) {
	boom := errors.New("footprint failed")
	g := Guard{Budget: gib, Sample: samples(Usage{}, boom, boom, boom)}
	if err := watch(t, g); !errors.Is(err, ErrUnmeasurable) || !strings.Contains(err.Error(), "footprint failed") {
		t.Errorf("cause %v", err)
	}
	g = Guard{Budget: gib, Sample: samples(Usage{}, boom, boom, Usage{}, boom, boom, Usage{})}
	if err := watch(t, g); err != nil {
		t.Errorf("two failures between good samples stopped the run: %v", err)
	}
}

func TestOnBreachRunsBeforeTheRunIsStopped(t *testing.T) {
	var called bool
	g := Guard{Budget: gib, Sample: samples(Usage{}, Usage{Process: 2 * gib}), OnBreach: func(err error) { called = err != nil }}
	if err := watch(t, g); err == nil || !called {
		t.Errorf("cause %v, OnBreach called %v", err, called)
	}
}

func TestAGuardWithoutABudgetReturnsAtOnce(t *testing.T) {
	g := Guard{Sample: func() (Usage, error) { t.Error("sampled with no budget"); return Usage{}, nil }}
	if err := watch(t, g); err != nil {
		t.Error(err)
	}
}

// A guard given no interval samples every DefaultInterval; one whose run
// has ended stops after its first sample.
func TestAGuardWithoutAnIntervalUsesTheDefault(t *testing.T) {
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(nil)
	n := 0
	Guard{Budget: gib, Sample: func() (Usage, error) { n++; return Usage{}, nil }}.Watch(ctx, cancel)
	if n != 1 {
		t.Errorf("sampled %d times after the run ended", n)
	}
}
