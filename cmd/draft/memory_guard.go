// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/memguard"
)

// liveProbe reads this machine's memory, finding the model server by
// DRAFT_MEMORY_PROCESS or as Ollama's runner.
func liveProbe(cfg config.Config) memguard.Probe {
	pattern := cfg.MemoryProcess
	if pattern == "" {
		pattern = memguard.DefaultPattern
	}
	return memguard.Probe{GOOS: runtime.GOOS, Run: commandOutput, Read: os.ReadFile, Pattern: pattern}
}

// memoryBudget is cfg's budget in bytes, 0 for none.
func memoryBudget(cfg config.Config, probe memguard.Probe) (int64, error) {
	if strings.TrimSpace(cfg.MemoryBudget) == "" {
		return 0, nil
	}
	total, err := probe.Total()
	if err != nil {
		total = 0 // a fraction then fails with its own message; a size needs no total
	}
	return memguard.ParseBudget(cfg.MemoryBudget, total)
}

// guardedModels is the Ollama models the run's engine settings load: each
// stage that resolves to Ollama loads its own model.
func guardedModels(cfg config.Config) []string {
	var models []string
	for _, s := range []struct{ engine, model string }{
		{cfg.ExtractEngine, cfg.ExtractModel},
		{cfg.WriteEngine, cfg.OllamaModel},
		{cfg.EditEngine, cfg.EditModel},
	} {
		e := s.engine
		if e == "" {
			e = cfg.Engine
		}
		if e == config.EngineOllama && s.model != "" && !slices.Contains(models, s.model) {
			models = append(models, s.model)
		}
	}
	return models
}

// checkMemoryBudget refuses, before any work, a budget it cannot read and
// an Ollama model whose weights alone are larger than it, naming the pulled
// models that are not. A model that fits on disk can still outgrow the
// budget once loaded; the guard catches that during the run.
func checkMemoryBudget(cfg config.Config, stderr io.Writer, probe memguard.Probe, sizes func(string) (map[string]int64, error)) int {
	budget, err := memoryBudget(cfg, probe)
	if err != nil {
		fmt.Fprintln(stderr, "draft: DRAFT_MEMORY_BUDGET:", err)
		return 2
	}
	models := guardedModels(cfg)
	if budget == 0 || len(models) == 0 {
		return 0
	}
	pulled, err := sizes(cfg.OllamaHost)
	if err != nil {
		fmt.Fprintf(stderr, "draft: warning: the model sizes could not be read (%v); the guard still watches the %s budget\n", err, memguard.GiB(budget))
		return 0
	}
	for _, m := range models {
		if size, ok := pulled[m]; ok && size > budget {
			fmt.Fprintf(stderr, "draft: %s is %s on disk, past the %s budget (DRAFT_MEMORY_BUDGET=%s); pulled models that fit: %s\n",
				m, memguard.GiB(size), memguard.GiB(budget), cfg.MemoryBudget, fitting(pulled, budget))
			return 2
		}
	}
	return 0
}

// fitting names the pulled models no larger than budget, sorted.
func fitting(pulled map[string]int64, budget int64) string {
	var names []string
	for name, size := range pulled {
		if size <= budget {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return "none"
	}
	slices.Sort(names)
	return strings.Join(names, ", ")
}

// guardMemory watches the run on ctx against its budget, if it has one. On
// a breach it says why, unloads the run's Ollama models and stops the run;
// stop ends the run and the guard.
func guardMemory(ctx context.Context, stop context.CancelFunc, cfg config.Config, stderr io.Writer, probe memguard.Probe,
	unload func(host, model string) error, interval time.Duration) (context.Context, context.CancelFunc) {
	budget, err := memoryBudget(cfg, probe)
	if err != nil || budget == 0 {
		return ctx, stop
	}
	guarded, cancel := context.WithCancelCause(ctx)
	g := memguard.Guard{Budget: budget, Interval: interval, Sample: probe.Sample, OnBreach: func(cause error) {
		fmt.Fprintln(stderr, "draft:", cause)
		for _, m := range guardedModels(cfg) {
			_ = unload(cfg.OllamaHost, m) // the run stops either way
		}
	}}
	go g.Watch(guarded, cancel)
	return guarded, func() { cancel(nil); stop() }
}

// unloadOllama is the live unload, through engine.
var unloadOllama = engine.UnloadOllama
