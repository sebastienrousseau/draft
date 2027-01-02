// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"errors"
	"os"
	"runtime"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/power"
	"github.com/sebastienrousseau/draft/pipeline"
)

// livePowerSample reads battery and thermal state on this host.
var livePowerSample = func() (power.Status, error) {
	return power.Probe{GOOS: runtime.GOOS, Run: commandOutput, Read: os.ReadFile}.Sample()
}

// checkBudget refuses a --budget or --min-battery the run could not keep: the
// interactive view has no slices, and with no cache there is nothing to carry
// on from.
func checkBudget(cfg config.Config, o options) error {
	if o.budget < 0 {
		return errors.New("--budget needs a time above zero, such as 20m")
	}
	if o.minBattery < 0 || o.minBattery > 100 {
		return errors.New("--min-battery must be between 0 and 100")
	}
	if o.budget == 0 && o.minBattery == 0 {
		return nil
	}
	flagName := "--budget"
	if o.budget == 0 {
		flagName = "--min-battery"
	}
	if !o.headless && !o.jsonOut {
		return errors.New(flagName + " needs --print or --json")
	}
	if cfg.CacheDir == "" {
		return errors.New(flagName + " keeps finished work in the cache; drop --no-cache")
	}
	return nil
}

// withBudget gives the whole queue d, or no limit when d is 0. When it is
// spent, done also unloads the run's Ollama models, so a pause gives the
// memory back.
func withBudget(ctx context.Context, cfg config.Config, d time.Duration, unload func(host, model string) error) (_ context.Context, done func()) {
	return withSlicePolicy(ctx, cfg, d, 0, nil, unload)
}

// sampleFor is how a run reads battery and heat, or nil for one that was given
// neither a budget nor a battery floor: not asked to pause, it does not.
func sampleFor(budget time.Duration, minBattery int) func() (power.Status, error) {
	if budget == 0 && minBattery == 0 {
		return nil
	}
	return livePowerSample
}

// withSlicePolicy bounds a run by duration d and, given a sample, by heat and
// by a battery floor when minBattery is above 0.
func withSlicePolicy(ctx context.Context, cfg config.Config, d time.Duration, minBattery int, sample func() (power.Status, error), unload func(host, model string) error) (_ context.Context, done func()) {
	var check func() error
	if sample != nil {
		g := power.Gate{MinBattery: minBattery, Sample: sample}
		check = g.Check
	}
	if d == 0 && check == nil {
		return ctx, func() {}
	}
	ctx, cancel := pipeline.WithSlicePolicy(ctx, d, check)
	return ctx, func() {
		if budgetSpent(ctx) {
			for _, m := range guardedModels(cfg) {
				_ = unload(cfg.OllamaHost, m) // the run has stopped either way
			}
		}
		cancel()
	}
}

// budgetSpent reports whether the run on ctx paused cleanly on a slice policy
// (either its time budget or a battery/thermal floor).
func budgetSpent(ctx context.Context) bool {
	cause := context.Cause(ctx)
	return errors.Is(cause, pipeline.ErrBudgetSpent) || errors.Is(cause, pipeline.ErrPowerPaused)
}
