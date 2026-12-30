// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/filelock"
	"github.com/sebastienrousseau/draft/internal/power"
	"github.com/sebastienrousseau/draft/pipeline"
)

// hookEngine is a local model that writes an article, after calling before.
type hookEngine struct {
	stubEngine
	before func(engine.Request) error
}

func (hookEngine) Name() string { return "ollama" }

func (h hookEngine) Generate(ctx context.Context, req engine.Request) (engine.Result, error) {
	if err := h.before(req); err != nil {
		return engine.Result{}, err
	}
	return h.stubEngine.Generate(ctx, req)
}

// queueOf saves a queue of n papers the hook's engine will write, and returns
// its path and the papers'.
func queueOf(t *testing.T, n int, before func(engine.Request) error) (string, []string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("DRAFT_NO_CONFIG", "1")
	t.Setenv("DRAFT_CACHE_DIR", filepath.Join(dir, "cache"))
	t.Setenv("DRAFT_DRAFTS_DIR", filepath.Join(dir, "drafts"))
	t.Setenv("DRAFT_WRITE_MODE", "whole")
	runner, sample, unload := newQueueRunner, livePowerSample, unloadOllama
	t.Cleanup(func() { newQueueRunner, livePowerSample, unloadOllama = runner, sample, unload })
	newQueueRunner = func(cfg config.Config, events chan<- pipeline.Event) *pipeline.Runner {
		return pipeline.NewRunner(cfg, []engine.Engine{hookEngine{before: before}}, events)
	}
	livePowerSample = func() (power.Status, error) { return power.Status{OnAC: true, BatteryPercent: -1}, nil }
	unloadOllama = func(_, _ string) error { return nil }
	path := filepath.Join(dir, "queue.json")
	var papers []string
	q := queueFile{Schema: 1}
	for i := range n {
		paper := filepath.Join(dir, "paper"+strconv.Itoa(i+1)+".txt")
		if err := os.WriteFile(paper, []byte("The system scored 0.5 on the set."), 0o644); err != nil {
			t.Fatal(err)
		}
		papers = append(papers, paper)
	}
	for _, p := range papers {
		q.add([]queueTarget{{sources: []string{p}}})
	}
	if err := saveQueue(path, q); err != nil {
		t.Fatal(err)
	}
	return path, papers
}

func queueStates(t *testing.T, path string) []string {
	t.Helper()
	q, err := loadQueue(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, it := range q.Items {
		out = append(out, it.Status)
	}
	return out
}

func runTheQueue(path string, args ...string) (int, string) {
	var out, errb strings.Builder
	code := run(append([]string{"queue", "run", "--queue", path, "--engine", "ollama"}, args...), &out, &errb)
	return code, errb.String()
}

// F133: Ctrl-C marked every waiting item failed.
func TestAnInterruptedQueueKeepsItsItems(t *testing.T) {
	stop := context.CancelFunc(nil)
	path, _ := queueOf(t, 3, func(engine.Request) error {
		stop()
		return context.Canceled
	})
	ctx, cancel := context.WithCancel(t.Context())
	stop = cancel
	var out, errb strings.Builder
	cfg := config.Load(config.Flags{Engine: "ollama"})
	if code := workThroughQueue(ctx, cfg, path, &out, &errb); code != 1 {
		t.Errorf("exit = %d, want 1 for an interruption", code)
	}
	if got := queueStates(t, path); !slices.Equal(got, []string{queuePending, queuePending, queuePending}) {
		t.Errorf("after an interruption: %v, want all still waiting", got)
	}
	if !strings.Contains(errb.String(), "stopped") || !strings.Contains(errb.String(), "rerun") {
		t.Errorf("stderr = %q", errb.String())
	}
}

// F133: an item added during a run disappeared; now the run picks it up.
func TestAnItemAddedDuringARunIsWritten(t *testing.T) {
	var path string
	var papers []string
	added := false
	path, papers = queueOf(t, 1, func(engine.Request) error {
		if !added {
			added = true
			extra := filepath.Join(filepath.Dir(papers[0]), "extra.txt")
			_ = os.WriteFile(extra, []byte("The system scored 0.5 on the set."), 0o644)
			var out, errb strings.Builder
			if code := run([]string{"queue", "add", "--queue", path, extra}, &out, &errb); code != 0 {
				t.Errorf("add during a run = %d: %s", code, errb.String())
			}
		}
		return nil
	})
	if code, errs := runTheQueue(path); code != 0 {
		t.Fatalf("run = %d: %s", code, errs)
	}
	if got := queueStates(t, path); !slices.Equal(got, []string{queueOfflineDone, queueOfflineDone}) {
		t.Errorf("states = %v, want both written", got)
	}
}

// F133: two runs at once sent the same document twice.
func TestASecondRunIsRefused(t *testing.T) {
	var path string
	second := -1
	var errs string
	path, _ = queueOf(t, 1, func(engine.Request) error {
		if second < 0 {
			second, errs = runTheQueue(path)
		}
		return nil
	})
	if code, e := runTheQueue(path); code != 0 {
		t.Fatalf("first run = %d: %s", code, e)
	}
	if second != 1 || !strings.Contains(errs, "another run is working through this queue") {
		t.Errorf("second run = %d %q, want it refused", second, errs)
	}
}

// F133: a failed item was never tried again. It is now on request, and one
// that has its offline article goes back to waiting for the online one.
func TestAFailedItemCanBeTriedAgain(t *testing.T) {
	broken := true
	path, papers := queueOf(t, 2, func(engine.Request) error {
		if broken {
			return errors.New("model fell over")
		}
		return nil
	})
	if code, _ := runTheQueue(path); code != 1 {
		t.Errorf("failing run = %d, want 1", code)
	}
	var out, errb strings.Builder
	_ = run([]string{"queue", "list", "--queue", path}, &out, &errb)
	if !strings.Contains(out.String(), "model fell over") {
		t.Errorf("list does not say why an item failed: %q", out.String())
	}
	broken = false
	if code, _ := runTheQueue(path); code != 0 || !slices.Equal(queueStates(t, path), []string{queueFailed, queueFailed}) {
		t.Errorf("a plain run tried failed items again: %v", queueStates(t, path))
	}
	out.Reset()
	if code := run([]string{"queue", "add", "--queue", path, papers[0]}, &out, &errb); code != 0 || !strings.Contains(out.String(), "queued 1 item(s) (2 total)") {
		t.Errorf("adding a failed paper = %d %q, want it waiting again, once", code, out.String())
	}
	if code, e := runTheQueue(path, "--retry-failed"); code != 0 || !slices.Equal(queueStates(t, path), []string{queueOfflineDone, queueOfflineDone}) {
		t.Errorf("--retry-failed = %d %v: %s", code, queueStates(t, path), e)
	}

	it := queueItem{Status: queueFailed, OfflineOutput: "a.md", Error: "network"}
	if it.wait(); it.Status != queueOfflineDone || it.Error != "" {
		t.Errorf("a failed upgrade goes back to %+v, want offline_done", it)
	}
}

// A run that crashed left its item under way; the next run writes it.
func TestARunCarriesOnFromACrash(t *testing.T) {
	path, _ := queueOf(t, 1, func(engine.Request) error { return nil })
	q, _ := loadQueue(path)
	q.Items[0].Status = queueInProgress
	_ = saveQueue(path, q)
	if code, e := runTheQueue(path); code != 0 || !slices.Equal(queueStates(t, path), []string{queueOfflineDone}) {
		t.Errorf("run = %d %v: %s", code, queueStates(t, path), e)
	}
}

func TestChangesFromSeveralProcessesAllLand(t *testing.T) {
	path := filepath.Join(t.TempDir(), "q", "queue.json")
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			if _, err := changeQueue(path, func(q *queueFile) {
				q.add([]queueTarget{{sources: []string{strconv.Itoa(i)}}})
			}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	q, _ := loadQueue(path)
	ids := map[int]bool{}
	for _, it := range q.Items {
		ids[it.ID] = true
	}
	if len(q.Items) != 20 || len(ids) != 20 {
		t.Errorf("%d items with %d IDs, want 20 of each", len(q.Items), len(ids))
	}
}

// F135: the heat check ran only with --min-battery.
func TestAHotMachinePausesTheQueue(t *testing.T) {
	path, _ := queueOf(t, 1, func(engine.Request) error { return nil })
	livePowerSample = func() (power.Status, error) {
		return power.Status{OnAC: true, BatteryPercent: 100, Thermal: power.ThermalSerious}, nil
	}
	code, errs := runTheQueue(path)
	if code != 0 || !strings.Contains(errs, "paused") || !strings.Contains(errs, "thermal pressure (serious)") {
		t.Errorf("run = %d %q, want a pause for heat", code, errs)
	}
	if got := queueStates(t, path); !slices.Equal(got, []string{queuePending}) {
		t.Errorf("states = %v, want still waiting", got)
	}
}

// A queue that cannot be read or saved stops the run; it does not go on
// writing articles it cannot record.
func TestAQueueLostDuringARunStopsIt(t *testing.T) {
	var path string
	calls := 0
	path, _ = queueOf(t, 2, func(engine.Request) error {
		calls++
		return os.WriteFile(path, []byte("{bad"), 0o600)
	})
	if code, errs := runTheQueue(path); code != 1 || !strings.Contains(errs, "could not be saved") {
		t.Errorf("run = %d %q", code, errs)
	}
	var out, errb strings.Builder
	if code := workThroughQueue(t.Context(), config.Config{}, path, &out, &errb); code != 1 {
		t.Errorf("a corrupt queue = %d, want 1", code)
	}
	// Its folder is a file, and its lock a folder.
	if _, err := openQueueRun(filepath.Join(path, "x", "queue.json"), false); err == nil {
		t.Error("opened a queue inside a file")
	}
	taken := filepath.Join(t.TempDir(), "queue.json")
	_ = os.MkdirAll(taken+".run.lock", 0o755)
	if _, err := openQueueRun(taken, false); err == nil || errors.Is(err, filelock.ErrHeld) {
		t.Errorf("openQueueRun with a folder for a lock = %v", err)
	}
	_ = os.MkdirAll(taken+".lock", 0o755)
	if _, err := changeQueue(taken, nil); err == nil {
		t.Error("changed a queue without its lock")
	}
}
