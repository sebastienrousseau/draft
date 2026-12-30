// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/power"
	"github.com/sebastienrousseau/draft/pipeline"
)

func TestABudgetTheRunCannotKeepIsRefused(t *testing.T) {
	cached := config.Config{CacheDir: "x"}
	for _, tc := range []struct {
		cfg  config.Config
		o    options
		want string
	}{
		{config.Config{}, options{}, ""},
		{cached, options{budget: time.Minute, headless: true}, ""},
		{cached, options{budget: time.Minute, jsonOut: true}, ""},
		{cached, options{budget: -time.Minute, headless: true}, "above zero"},
		{config.Config{}, options{}, ""},
		{cached, options{budget: time.Minute}, "--print or --json"},
		{config.Config{}, options{budget: time.Minute, headless: true}, "--no-cache"},
		{cached, options{minBattery: -1, headless: true}, "between 0 and 100"},
		{cached, options{minBattery: 101, headless: true}, "between 0 and 100"},
		{cached, options{minBattery: 40}, "--min-battery needs --print or --json"},
		{config.Config{}, options{minBattery: 40, headless: true}, "--min-battery keeps finished work"},
		{cached, options{minBattery: 40, headless: true}, ""},
	} {
		err := checkBudget(tc.cfg, tc.o)
		if (err == nil) != (tc.want == "") || (err != nil && !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%+v: %v, want %q", tc.o, err, tc.want)
		}
	}
	var errb strings.Builder
	if code := run([]string{"--budget", "20m", "paper.pdf"}, &errb, &errb); code != 2 || !strings.Contains(errb.String(), "--print or --json") {
		t.Errorf("exit %d: %s", code, errb.String())
	}
}

// A spent budget ends the queue without failing it: the job says how to
// carry on, the next is not begun, and the local model is unloaded.
func TestASpentBudgetEndsTheQueueCleanly(t *testing.T) {
	cfg, full := sourceFile(t, "paper.txt")
	cfg.Engine, cfg.OllamaModel = config.EngineOllama, "m"
	jobs := []pipeline.Job{{Sources: []string{full}}, {Sources: []string{full}}}
	for name, runQueue := range map[string]func(context.Context, *strings.Builder, *strings.Builder) int{
		"print": func(ctx context.Context, out, errb *strings.Builder) int {
			return runHeadless(ctx, cfg, pipeline.NewRunner(cfg, []engine.Engine{stubEngine{}}, nil), jobs, out, errb)
		},
		"json": func(ctx context.Context, out, errb *strings.Builder) int {
			return runHeadlessJSON(ctx, cfg, pipeline.NewRunner(cfg, []engine.Engine{stubEngine{}}, nil), jobs, out, errb)
		},
	} {
		var unloaded []string
		ctx, done := withBudget(context.Background(), cfg, time.Nanosecond, func(_, model string) error {
			unloaded = append(unloaded, model)
			return nil
		})
		var out, errb strings.Builder
		failures := runQueue(ctx, &out, &errb)
		done()
		if failures != 0 || strings.Contains(errb.String(), "[2/2]") || !strings.Contains(out.String()+errb.String(), "with --resume carries on") {
			t.Errorf("%s: %d failure(s)\n%s%s", name, failures, out.String(), errb.String())
		}
		if strings.Join(unloaded, " ") != "m" {
			t.Errorf("%s: unloaded %q", name, unloaded)
		}
	}
	ctx, done := withBudget(context.Background(), cfg, 0, nil)
	if done(); ctx != context.Background() {
		t.Error("no budget still changed the run")
	}
	_, done = withBudget(context.Background(), cfg, time.Hour, nil)
	done() // unspent: nil unload must not be called

	// Power gate pause also unloads Ollama models and exits 0 failures.
	var powerUnloaded []string
	pctx, pdone := withSlicePolicy(context.Background(), cfg, 0, 40, func() (power.Status, error) {
		return power.Status{OnAC: false, BatteryPercent: 25}, nil
	}, func(_, model string) error {
		powerUnloaded = append(powerUnloaded, model)
		return nil
	})
	var out, errb strings.Builder
	failures := runHeadless(pctx, cfg, pipeline.NewRunner(cfg, []engine.Engine{stubEngine{}}, nil), jobs, &out, &errb)
	pdone()
	if failures != 0 || strings.Join(powerUnloaded, " ") != "m" || !strings.Contains(errb.String(), "--resume carries on") {
		t.Errorf("power pause: failures=%d unloaded=%v err=%s", failures, powerUnloaded, errb.String())
	}
	// livePowerSample runs without panicking.
	_, _ = livePowerSample()
}

// A run reads battery and heat only when it was asked to pause.
func TestOnlyARunAskedToPauseReadsTheBattery(t *testing.T) {
	for _, c := range []struct {
		budget     time.Duration
		minBattery int
		want       bool
	}{{0, 0, false}, {time.Hour, 0, true}, {0, 20, true}, {time.Hour, 20, true}} {
		if got := sampleFor(c.budget, c.minBattery) != nil; got != c.want {
			t.Errorf("budget %v, floor %d: reads it %v, want %v", c.budget, c.minBattery, got, c.want)
		}
	}
}
