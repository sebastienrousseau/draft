// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/atomicfile"
	"github.com/sebastienrousseau/draft/internal/fetch"
	"github.com/sebastienrousseau/draft/internal/filelock"
	"github.com/sebastienrousseau/draft/pipeline"
)

const (
	queuePending     = "pending"
	queueInProgress  = "in_progress"
	queueOfflineDone = "offline_done"
	queueDone        = "done"
	queueFailed      = "failed"
)

// queueItem is one persisted entry in `draft queue`.
type queueItem struct {
	ID            int      `json:"id"`
	Sources       []string `json:"sources"`
	Merge         bool     `json:"merge,omitempty"`
	Status        string   `json:"status"`
	OfflineOutput string   `json:"offline_output,omitempty"`
	OnlineOutput  string   `json:"online_output,omitempty"`
	Error         string   `json:"error,omitempty"`
	UpdatedAt     string   `json:"updated_at"`
}

type queueFile struct {
	Schema int         `json:"schema"`
	Items  []queueItem `json:"items"`
}

var newQueueRunner = pipeline.NewRoutedRunner

const queueAddUsage = "usage: draft queue add [--queue FILE] <source-or-dir>..."

func defaultQueuePath(cfg config.Config) string {
	if cfg.CacheDir != "" {
		return filepath.Join(filepath.Dir(cfg.CacheDir), "queue.json")
	}
	return filepath.Join(cfg.HomeDir, ".cache", "draft", "queue.json")
}

func loadQueue(path string) (queueFile, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return queueFile{Schema: 1}, nil
	}
	if err != nil {
		return queueFile{}, err
	}
	var q queueFile
	if err := json.Unmarshal(raw, &q); err != nil {
		return queueFile{}, err
	}
	if q.Schema == 0 {
		q.Schema = 1
	}
	return q, nil
}

func saveQueue(path string, q queueFile) error {
	data, _ := json.MarshalIndent(q, "", "  ")
	return atomicfile.Write(path, append(data, '\n'), 0o600)
}

// changeQueue applies change to the queue as it is on disk now, and saves it,
// so an item another process added or finished meanwhile is kept. It waits for
// another process's change, each of which is one small read and write.
func changeQueue(path string, change func(*queueFile)) (queueFile, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return queueFile{}, err
	}
	unlock, err := filelock.Lock(path+".lock", 10*time.Second)
	if err != nil {
		return queueFile{}, err
	}
	defer unlock()
	q, err := loadQueue(path)
	if err != nil {
		return queueFile{}, err
	}
	change(&q)
	return q, saveQueue(path, q)
}

// runQueue dispatches `draft queue <add|list|run>`.
func runQueue(argv []string, stdout, stderr io.Writer) int {
	if len(argv) == 0 {
		fmt.Fprintln(stderr, "usage: draft queue <add|list|run> [flags]")
		return 2
	}
	switch argv[0] {
	case "add":
		return runQueueAdd(argv[1:], stdout, stderr)
	case "list":
		return runQueueList(argv[1:], stdout, stderr)
	case "run":
		return runQueueRun(argv[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "draft queue: unknown subcommand %q (want add, list or run)\n", argv[0])
		return 2
	}
}

func runQueueAdd(argv []string, stdout, stderr io.Writer) int {
	fs := commandFlags("draft queue add", queueAddUsage, stderr)
	qPath := fs.String("queue", "", "queue state file")
	sourcesDir := fs.String("sources-dir", "", "directory bare filenames resolve against")
	if code, stop := parseFlags(fs, argv); stop {
		return code
	}
	if fs.NArg() == 0 {
		fmt.Fprintln(stderr, queueAddUsage)
		return 2
	}
	cfg := config.Load(config.Flags{SourcesDir: *sourcesDir})
	path := firstQueuePath(*qPath, cfg)
	targets, err := resolveQueueTargets(cfg, fs.Args())
	if err != nil {
		fmt.Fprintln(stderr, "draft queue add:", err)
		return 2
	}
	added := 0
	q, err := changeQueue(path, func(q *queueFile) {
		added = q.add(targets)
	})
	if err != nil {
		fmt.Fprintln(stderr, "draft queue add:", err)
		return 1
	}
	fmt.Fprintf(stdout, "queued %d item(s) (%d total)\n", added, len(q.Items))
	return 0
}

// queueTarget is one article to queue: a source, or a folder of them.
type queueTarget struct {
	sources []string
	merge   bool
}

func resolveQueueTargets(cfg config.Config, args []string) ([]queueTarget, error) {
	var out []queueTarget
	for _, arg := range args {
		sources, merge, err := resolveQueueTarget(cfg, arg)
		if err != nil {
			return nil, err
		}
		out = append(out, queueTarget{sources: sources, merge: merge})
	}
	return out, nil
}

// add queues the targets the queue does not hold, and gives one that failed
// another try. It returns how many are now waiting that were not.
func (q *queueFile) add(targets []queueTarget) int {
	added, nextID := 0, 1
	for _, it := range q.Items {
		nextID = max(nextID, it.ID+1)
	}
	for _, t := range targets {
		i := slices.IndexFunc(q.Items, func(it queueItem) bool { return slices.Equal(it.Sources, t.sources) })
		if i == -1 {
			q.Items = append(q.Items, queueItem{ID: nextID, Sources: t.sources, Merge: t.merge, Status: queuePending, UpdatedAt: queueNow()})
			nextID++
			added++
		} else if q.Items[i].Status == queueFailed {
			q.Items[i].wait()
			added++
		}
	}
	return added
}

func queueNow() string { return time.Now().UTC().Format(time.RFC3339) }

// wait puts an item back where it was before it was tried: still to be
// written, or written offline and still to be written online.
func (it *queueItem) wait() {
	it.Status, it.Error, it.UpdatedAt = queuePending, "", queueNow()
	if it.OfflineOutput != "" {
		it.Status = queueOfflineDone
	}
}

func resolveQueueTarget(cfg config.Config, arg string) ([]string, bool, error) {
	if info, err := os.Stat(arg); err == nil && info.IsDir() {
		return resolveQueueDir(arg)
	}
	if path, err := resolveSource(cfg, arg); err == nil {
		return []string{path}, false, nil
	}
	if _, ok := fetch.Parse(arg); ok {
		return []string{arg}, false, nil
	}
	return nil, false, fmt.Errorf("source not found: %s", arg)
}

func resolveQueueDir(dir string) ([]string, bool, error) {
	abs, _ := filepath.Abs(dir)
	entries, err := batchDirectory(abs, config.MaxBatchSources)
	if err != nil {
		return nil, false, err
	}
	var sources []string
	for _, e := range entries {
		if e.Type().IsRegular() && !strings.HasPrefix(e.Name(), ".") && !strings.HasPrefix(e.Name(), "_") {
			sources = append(sources, filepath.Join(abs, e.Name()))
		}
	}
	if len(sources) == 0 {
		return nil, false, fmt.Errorf("directory %s has no source files", dir)
	}
	return sources, len(sources) > 1, nil
}

func runQueueList(argv []string, stdout, stderr io.Writer) int {
	fs := commandFlags("draft queue list", "usage: draft queue list [--queue FILE]", stderr)
	qPath := fs.String("queue", "", "queue state file")
	jsonOut := fs.Bool("json", false, "write the queue as JSON")
	if code, stop := parseFlags(fs, argv); stop {
		return code
	}
	q, err := loadQueue(firstQueuePath(*qPath, config.Load(config.Flags{})))
	if err != nil {
		fmt.Fprintln(stderr, "draft queue list:", err)
		return 1
	}
	if *jsonOut {
		_ = json.NewEncoder(stdout).Encode(q)
		return 0
	}
	for _, it := range q.Items {
		why := ""
		if it.Error != "" {
			why = "\t(" + it.Error + ")"
		}
		fmt.Fprintf(stdout, "#%d\t%-12s\t%s%s\n", it.ID, it.Status, strings.Join(it.Sources, ", "), why)
	}
	return 0
}

type queueRunOpts struct {
	flags      config.Flags
	queuePath  string
	budget     time.Duration
	minBattery int
	retry      bool
}

func runQueueRun(argv []string, stdout, stderr io.Writer) int {
	var o queueRunOpts
	fs := newQueueRunFlags(&o, stderr)
	if code, stop := parseFlags(fs, argv); stop {
		return code
	}
	if o.budget < 0 || o.minBattery < 0 || o.minBattery > 100 {
		fmt.Fprintln(stderr, "draft queue run: invalid --budget or --min-battery")
		return 2
	}
	o.flags.Resume = true
	cfg := config.Load(o.flags)
	cfg.Version = version
	if code := checkConfig(cfg, stderr); code != 0 {
		return code
	}
	if err := engine.CheckInstalled(cfg); err != nil {
		fmt.Fprintln(stderr, "draft queue run:", err)
		return 2
	}
	path := firstQueuePath(o.queuePath, cfg)
	unlock, err := openQueueRun(path, o.retry)
	if err != nil {
		fmt.Fprintln(stderr, "draft queue run:", err)
		return 1
	}
	defer unlock()
	return processQueue(cfg, o, path, stdout, stderr)
}

// openQueueRun makes this the only run on the queue, so no document is sent
// twice, and puts back what a run that crashed left under way.
func openQueueRun(path string, retryFailed bool) (unlock func(), err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	unlock, err = filelock.TryLock(path + ".run.lock")
	if errors.Is(err, filelock.ErrHeld) {
		return nil, errors.New("another run is working through this queue; items added now are picked up by it")
	}
	if err != nil {
		return nil, err
	}
	_, err = changeQueue(path, func(q *queueFile) {
		for i := range q.Items {
			it := &q.Items[i]
			if it.Status == queueInProgress || (retryFailed && it.Status == queueFailed) {
				it.wait()
			}
		}
	})
	if err != nil {
		unlock()
		return nil, err
	}
	return unlock, nil
}

func newQueueRunFlags(o *queueRunOpts, stderr io.Writer) *flag.FlagSet {
	fs := commandFlags("draft queue run", "usage: draft queue run [flags]", stderr)
	addProviderFlags(fs, &o.flags)
	fs.StringVar(&o.flags.DraftsDir, "out", "", "directory to write drafts into")
	fs.StringVar(&o.flags.SourcesDir, "sources-dir", "", "directory bare filenames resolve against")
	fs.StringVar(&o.flags.Skeleton, "skeleton", "", "article shape")
	fs.StringVar(&o.queuePath, "queue", "", "queue state file")
	fs.DurationVar(&o.budget, "budget", 0, "stop between model calls once this long has passed, e.g. 30m")
	fs.IntVar(&o.minBattery, "min-battery", 0, "pause between model calls when battery on DC falls below pct")
	fs.BoolVar(&o.retry, "retry-failed", false, "try the items that failed before again")
	return fs
}

// processQueue works through the queue, reading it again before each item, so
// one added meanwhile is not missed.
func processQueue(cfg config.Config, o queueRunOpts, path string, stdout, stderr io.Writer) int {
	ctx, stop := jobContext(cfg, stderr)
	defer stop()
	ctx, done := withSlicePolicy(ctx, cfg, o.budget, o.minBattery, livePowerSample, unloadOllama)
	defer done()
	return workThroughQueue(ctx, cfg, path, stdout, stderr)
}

func workThroughQueue(ctx context.Context, cfg config.Config, path string, stdout, stderr io.Writer) int {
	code, tried := 0, map[int]bool{}
	for {
		it, ok, err := startNextQueued(path, cfg, tried)
		if err != nil {
			fmt.Fprintln(stderr, "draft queue run:", err)
			return 1
		}
		if !ok {
			return code
		}
		tried[it.ID] = true
		output, runErr := writeQueued(ctx, cfg, &it)
		if ctx.Err() != nil && runErr != nil {
			it.wait() // stopped, not failed: the next run carries on with it
		}
		if err := finishQueued(path, it); err != nil {
			fmt.Fprintf(stderr, "draft queue run: #%d: the queue could not be saved: %v\n", it.ID, err)
			return 1
		}
		if runErr == nil {
			fmt.Fprintln(stdout, output)
		} else if ctx.Err() == nil {
			fmt.Fprintf(stderr, "draft queue run: #%d: %v\n", it.ID, runErr)
			code = 1
		}
		if ctx.Err() != nil {
			return queueStopped(ctx, code, stderr)
		}
	}
}

// queueStopped reports why the run ended early: 0 for a pause it was asked
// for, 1 for an interruption.
func queueStopped(ctx context.Context, code int, stderr io.Writer) int {
	word := "paused"
	if !budgetSpent(ctx) {
		word, code = "stopped", 1
	}
	fmt.Fprintf(stderr, "draft queue run: %s (%v); rerun `draft queue run` to carry on\n", word, context.Cause(ctx))
	return code
}

// startNextQueued marks the next item under way and returns it as it was, or
// false when none is left that this run has not tried.
func startNextQueued(path string, cfg config.Config, tried map[int]bool) (queueItem, bool, error) {
	var next queueItem
	found := false
	_, err := changeQueue(path, func(q *queueFile) {
		for i := range q.Items {
			if it := &q.Items[i]; !tried[it.ID] && queueEligible(*it, cfg) {
				next, found = *it, true
				it.Status, it.UpdatedAt = queueInProgress, queueNow()
				return
			}
		}
	})
	return next, found, err
}

// finishQueued saves one item, leaving the others as they are now.
func finishQueued(path string, done queueItem) error {
	_, err := changeQueue(path, func(q *queueFile) {
		for i := range q.Items {
			if q.Items[i].ID == done.ID {
				q.Items[i] = done
			}
		}
	})
	return err
}

func queueEligible(it queueItem, cfg config.Config) bool {
	if it.Status == queuePending {
		return true
	}
	return it.Status == queueOfflineDone && !cfg.Offline && !isLocalEngine(cfg.Engine)
}

func isLocalEngine(name string) bool {
	return name == config.EngineOllama || name == config.EngineLocal || name == config.EngineRules
}

// writeQueued writes one item's article, records the outcome in it, and
// returns the article's path or why there is none.
func writeQueued(ctx context.Context, cfg config.Config, it *queueItem) (string, error) {
	cfg.Merge = it.Merge
	if it.Status == queueOfflineDone {
		cfg.ForceNew = true
	}
	sources, origins, err := locateSources(cfg, it.Sources)
	if err == nil {
		runner := newQueueRunner(cfg, nil)
		defer func() { _ = runner.Close() }()
		var ev pipeline.DoneEvent
		jobs := []pipeline.Job{{Sources: sources, Origins: origins}}
		applyFormats(jobs, defaultFormats())
		ev, _, err = batchGenerate(runner)(ctx, jobs[0])
		if ev.OutputPath != "" { // even if the run was stopped just after
			recordQueueSuccess(it, cfg, ev)
			return ev.OutputPath, nil
		}
	}
	err = cmp.Or(err, errors.New("the run ended without a draft"))
	it.Status, it.Error, it.UpdatedAt = queueFailed, err.Error(), queueNow()
	return "", err
}

func recordQueueSuccess(it *queueItem, cfg config.Config, ev pipeline.DoneEvent) {
	it.Error = ""
	it.UpdatedAt = queueNow()
	if cfg.Offline || isLocalEngine(ev.Engine) {
		it.Status = queueOfflineDone
		it.OfflineOutput = ev.OutputPath
		return
	}
	it.Status = queueDone
	it.OnlineOutput = ev.OutputPath
}

func firstQueuePath(flagPath string, cfg config.Config) string {
	if strings.TrimSpace(flagPath) != "" {
		return flagPath
	}
	return defaultQueuePath(cfg)
}
