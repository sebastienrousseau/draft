// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"errors"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/pipeline"
)

// checkBudget refuses a --budget the run could not keep: the interactive
// view has no slices, and with no cache there is nothing to carry on from.
func checkBudget(cfg config.Config, o options) error {
	switch {
	case o.budget == 0:
		return nil
	case o.budget < 0:
		return errors.New("--budget needs a time above zero, such as 20m")
	case !o.headless && !o.jsonOut:
		return errors.New("--budget needs --print or --json")
	case cfg.CacheDir == "":
		return errors.New("--budget keeps finished work in the cache; drop --no-cache")
	}
	return nil
}

// withBudget gives the whole queue d, or no limit when d is 0. When it is
// spent, done also unloads the run's Ollama models, so a pause gives the
// memory back.
func withBudget(ctx context.Context, cfg config.Config, d time.Duration, unload func(host, model string) error) (_ context.Context, done func()) {
	if d == 0 {
		return ctx, func() {}
	}
	ctx, cancel := pipeline.WithBudget(ctx, d)
	return ctx, func() {
		if budgetSpent(ctx) {
			for _, m := range guardedModels(cfg) {
				_ = unload(cfg.OllamaHost, m) // the run has stopped either way
			}
		}
		cancel()
	}
}

// budgetSpent reports whether the run on ctx stopped because its time was up.
func budgetSpent(ctx context.Context) bool {
	return errors.Is(context.Cause(ctx), pipeline.ErrBudgetSpent)
}
