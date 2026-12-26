// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/memguard"
)

const gib = int64(1) << 30

// fakeProbe is an 8 GiB machine whose model server uses proc bytes.
func fakeProbe(proc *int64, mu *sync.Mutex) memguard.Probe {
	return memguard.Probe{GOOS: "darwin", Pattern: "runner", Run: func(name string, args ...string) ([]byte, error) {
		line := name + " " + strings.Join(args, " ")
		switch line {
		case "sysctl -n hw.memsize":
			return []byte("8589934592"), nil
		case "pgrep -f runner":
			return []byte("1"), nil
		case "sysctl vm.swapusage":
			return []byte("used = 100.00M"), nil
		case "ps -o rss= -p 1":
			return []byte("1"), nil
		case "footprint -p 1":
			mu.Lock()
			defer mu.Unlock()
			return []byte("phys_footprint: " + strconv.FormatInt(*proc>>20, 10) + " MB"), nil
		}
		return nil, errors.New("unexpected " + line)
	}}
}

func offlineOllama(budget string) config.Config {
	return config.Config{Offline: true, Engine: config.EngineOllama, OllamaHost: config.OllamaHost,
		OllamaModel: "qwen3.5:4b", ExtractModel: "qwen3.5:4b", EditModel: "qwen3.5:4b", MemoryBudget: budget}
}

func sizes(m map[string]int64, err error) func(string) (map[string]int64, error) {
	return func(string) (map[string]int64, error) { return m, err }
}

func TestAModelLargerThanTheBudgetIsRefusedBeforeAnyWork(t *testing.T) {
	var mu sync.Mutex
	var proc int64
	pulled := map[string]int64{"qwen3.5:4b": 4 * gib, "qwen3.5:0.8b": gib + gib/4, "llama3.2:3b": 2 * gib}
	var out strings.Builder
	if code := checkMemoryBudget(offlineOllama("1/3"), &out, fakeProbe(&proc, &mu), sizes(pulled, nil)); code != 2 {
		t.Fatalf("exit %d", code)
	}
	for _, want := range []string{"qwen3.5:4b is 4.0 GiB", "2.7 GiB budget", "llama3.2:3b, qwen3.5:0.8b"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("%q lacks %q", out.String(), want)
		}
	}
	small := offlineOllama("1/3")
	small.OllamaModel, small.ExtractModel, small.EditModel = "qwen3.5:0.8b", "qwen3.5:0.8b", "qwen3.5:0.8b"
	if code := checkMemoryBudget(small, &out, fakeProbe(&proc, &mu), sizes(pulled, nil)); code != 0 {
		t.Errorf("a model inside the budget: exit %d", code)
	}
}

func TestABudgetCheckThatCannotListModelsLeavesItToTheWatcher(t *testing.T) {
	var mu sync.Mutex
	var proc int64
	var out strings.Builder
	if code := checkMemoryBudget(offlineOllama("1/3"), &out, fakeProbe(&proc, &mu), sizes(nil, errors.New("down"))); code != 0 || !strings.Contains(out.String(), "the guard still watches") {
		t.Errorf("exit %d, %q", code, out.String())
	}
	if code := checkMemoryBudget(offlineOllama("lots"), &out, fakeProbe(&proc, &mu), sizes(nil, nil)); code != 2 {
		t.Errorf("an unreadable budget: exit %d", code)
	}
	if code := checkMemoryBudget(config.Config{}, &out, memguard.Probe{}, nil); code != 0 {
		t.Errorf("no budget: exit %d", code)
	}
	cloud := offlineOllama("1/3")
	cloud.Engine, cloud.Offline = "claude", false
	if code := checkMemoryBudget(cloud, &out, fakeProbe(&proc, &mu), nil); code != 0 {
		t.Errorf("no Ollama model to check: exit %d", code)
	}
}

func TestTheGuardStopsTheRunAndUnloadsTheModels(t *testing.T) {
	var mu sync.Mutex
	proc := gib
	var out strings.Builder
	var unloaded []string
	unload := func(host, model string) error { unloaded = append(unloaded, model); return nil }
	ctx, stop := guardMemory(context.Background(), func() {}, offlineOllama("1/3"), &out, fakeProbe(&proc, &mu), unload, time.Millisecond)
	defer stop()
	mu.Lock()
	proc = 3 * gib
	mu.Unlock()
	select {
	case <-ctx.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("the guard did not stop a run past its budget")
	}
	var breach *memguard.BreachError
	if !errors.As(context.Cause(ctx), &breach) || !strings.Contains(out.String(), "memory guard") {
		t.Errorf("cause %v, stderr %q", context.Cause(ctx), out.String())
	}
	if strings.Join(unloaded, ",") != "qwen3.5:4b" {
		t.Errorf("unloaded %v", unloaded)
	}
}

func TestNoBudgetNoGuard(t *testing.T) {
	base, cancel := context.WithCancel(context.Background())
	ctx, stop := guardMemory(base, cancel, config.Config{}, nil, memguard.Probe{}, nil, time.Millisecond)
	if ctx != base {
		t.Error("a run without a budget was wrapped")
	}
	stop()
	if base.Err() == nil {
		t.Error("stop did not stop the run")
	}
}

// A size needs no total, so a machine whose memory cannot be read still
// takes one; and when no pulled model fits, the refusal says so.
func TestASizeBudgetWithoutATotalAndNothingThatFits(t *testing.T) {
	blind := memguard.Probe{GOOS: "plan9"}
	if got, err := memoryBudget(config.Config{MemoryBudget: "2G"}, blind); err != nil || got != 2*gib {
		t.Errorf("memoryBudget = %d, %v", got, err)
	}
	var out strings.Builder
	cfg := offlineOllama("1G")
	if code := checkMemoryBudget(cfg, &out, blind, sizes(map[string]int64{"qwen3.5:4b": 4 * gib}, nil)); code != 2 || !strings.Contains(out.String(), "pulled models that fit: none") {
		t.Errorf("exit %d, %q", code, out.String())
	}
}

// A model exactly the size of the budget fits: it is run, and it is named
// among the models that fit when another is refused.
func TestAModelTheSizeOfTheBudgetFits(t *testing.T) {
	blind := memguard.Probe{GOOS: "plan9"}
	var out strings.Builder
	exact := offlineOllama("2G")
	exact.OllamaModel, exact.ExtractModel, exact.EditModel = "llama3.2:3b", "llama3.2:3b", "llama3.2:3b"
	pulled := map[string]int64{"llama3.2:3b": 2 * gib, "qwen3.5:4b": 4 * gib}
	if code := checkMemoryBudget(exact, &out, blind, sizes(pulled, nil)); code != 0 {
		t.Fatalf("a model of exactly the budget: exit %d, %q", code, out.String())
	}
	if code := checkMemoryBudget(offlineOllama("2G"), &out, blind, sizes(pulled, nil)); code != 2 || !strings.Contains(out.String(), "pulled models that fit: llama3.2:3b") {
		t.Errorf("exit %d, %q", code, out.String())
	}
}

// The guard finds Ollama's runner unless DRAFT_MEMORY_PROCESS names
// another server.
func TestTheLiveProbeWatchesTheNamedServer(t *testing.T) {
	if got := liveProbe(config.Config{}).Pattern; got != memguard.DefaultPattern {
		t.Errorf("default pattern %q", got)
	}
	if got := liveProbe(config.Config{MemoryProcess: "llama-server"}).Pattern; got != "llama-server" {
		t.Errorf("named pattern %q", got)
	}
}

// checkConfig runs the budget check only once the offline check passes, and
// stops on either. A budget it cannot read fails the same on every machine,
// with or without an Ollama to list models from.
func TestConfigStopsOnTheOfflineOrTheBudgetCheck(t *testing.T) {
	online := offlineOllama("lots")
	online.Offline = false
	var out strings.Builder
	if code := checkConfig(online, &out); code != 2 || !strings.Contains(out.String(), "DRAFT_MEMORY_BUDGET") {
		t.Errorf("an unreadable budget: exit %d, %q", code, out.String())
	}
	conflict := offlineOllama("")
	conflict.Engine = "claude"
	out.Reset()
	if code := checkConfig(conflict, &out); code != 2 || !strings.Contains(out.String(), "--offline") {
		t.Errorf("an offline conflict: exit %d, %q", code, out.String())
	}
}
