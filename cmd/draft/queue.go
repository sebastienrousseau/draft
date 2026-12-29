// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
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
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, _ := json.MarshalIndent(q, "", "  ")
	return atomicfile.Write(path, append(data, '\n'), 0o600)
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
	fs := flag.NewFlagSet("draft queue add", flag.ContinueOnError)
	fs.SetOutput(stderr)
	qPath := fs.String("queue", "", "queue state file")
	sourcesDir := fs.String("sources-dir", "", "directory bare filenames resolve against")
	if code, stop := parseFlags(fs, argv); stop {
		return code
	}
	if fs.NArg() == 0 {
		fmt.Fprintln(stderr, "usage: draft queue add [--queue FILE] <source-or-dir>...")
		return 2
	}
	cfg := config.Load(config.Flags{SourcesDir: *sourcesDir})
	path := firstQueuePath(*qPath, cfg)
	q, err := loadQueue(path)
	if err != nil {
		fmt.Fprintln(stderr, "draft queue add:", err)
		return 1
	}
	added, err := appendQueueArgs(&q, cfg, fs.Args())
	if err != nil {
		fmt.Fprintln(stderr, "draft queue add:", err)
		return 2
	}
	if err := saveQueue(path, q); err != nil {
		fmt.Fprintln(stderr, "draft queue add:", err)
		return 1
	}
	fmt.Fprintf(stdout, "queued %d item(s) (%d total)\n", added, len(q.Items))
	return 0
}

func appendQueueArgs(q *queueFile, cfg config.Config, args []string) (int, error) {
	added := 0
	nextID := len(q.Items) + 1
	for _, it := range q.Items {
		nextID = max(nextID, it.ID+1)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for _, arg := range args {
		sources, merge, err := resolveQueueTarget(cfg, arg)
		if err != nil {
			return 0, err
		}
		if queueContainsActive(q.Items, sources) {
			continue
		}
		q.Items = append(q.Items, queueItem{
			ID:        nextID,
			Sources:   sources,
			Merge:     merge,
			Status:    queuePending,
			UpdatedAt: now,
		})
		nextID++
		added++
	}
	return added, nil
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

func queueContainsActive(items []queueItem, sources []string) bool {
	for _, it := range items {
		if it.Status != queueFailed && slices.Equal(it.Sources, sources) {
			return true
		}
	}
	return false
}

func runQueueList(argv []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("draft queue list", flag.ContinueOnError)
	fs.SetOutput(stderr)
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
		fmt.Fprintf(stdout, "#%d\t%-12s\t%s\n", it.ID, it.Status, strings.Join(it.Sources, ", "))
	}
	return 0
}

type queueRunOpts struct {
	flags      config.Flags
	queuePath  string
	budget     time.Duration
	minBattery int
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
	q, err := loadQueue(path)
	if err != nil {
		fmt.Fprintln(stderr, "draft queue run:", err)
		return 1
	}
	return processQueue(cfg, o, path, &q, stdout, stderr)
}

func newQueueRunFlags(o *queueRunOpts, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet("draft queue run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	addProviderFlags(fs, &o.flags)
	fs.StringVar(&o.flags.DraftsDir, "out", "", "directory to write drafts into")
	fs.StringVar(&o.flags.SourcesDir, "sources-dir", "", "directory bare filenames resolve against")
	fs.StringVar(&o.flags.Skeleton, "skeleton", "", "article shape")
	fs.StringVar(&o.queuePath, "queue", "", "queue state file")
	fs.DurationVar(&o.budget, "budget", 0, "stop between model calls once this long has passed, e.g. 30m")
	fs.IntVar(&o.minBattery, "min-battery", 0, "pause between model calls when battery on DC falls below pct")
	return fs
}

func processQueue(cfg config.Config, o queueRunOpts, path string, q *queueFile, stdout, stderr io.Writer) int {
	ctx, stop := jobContext(cfg, stderr)
	defer stop()
	ctx, done := withSlicePolicy(ctx, cfg, o.budget, o.minBattery, livePowerSample, unloadOllama)
	defer done()

	failures := 0
	for i := range q.Items {
		it := &q.Items[i]
		if !queueEligible(*it, cfg) {
			continue
		}
		itemCfg := cfg
		if it.Status == queueOfflineDone {
			itemCfg.ForceNew = true
		}
		if paused, ok := runOneQueued(ctx, itemCfg, it, path, q, stdout, stderr); paused {
			return 0
		} else if !ok {
			failures++
		}
	}
	if failures > 0 {
		return 1
	}
	return 0
}

func queueEligible(it queueItem, cfg config.Config) bool {
	if it.Status == queuePending || it.Status == queueInProgress {
		return true
	}
	return it.Status == queueOfflineDone && !cfg.Offline && !isLocalEngine(cfg.Engine)
}

func isLocalEngine(name string) bool {
	return name == config.EngineOllama || name == config.EngineLocal
}

func runOneQueued(ctx context.Context, cfg config.Config, it *queueItem, path string, q *queueFile, stdout, stderr io.Writer) (paused, ok bool) {
	prevStatus := it.Status
	sources, origins, err := locateSources(cfg, it.Sources)
	if err != nil {
		markQueueFailed(it, err.Error())
		_ = saveQueue(path, *q)
		fmt.Fprintf(stderr, "draft queue run: #%d: %v\n", it.ID, err)
		return false, false
	}
	it.Status = queueInProgress
	it.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	_ = saveQueue(path, *q)

	itemCfg := cfg
	itemCfg.Merge = it.Merge
	runner := newQueueRunner(itemCfg, nil)
	defer func() { _ = runner.Close() }()
	ev, _, runErr := batchGenerate(runner)(ctx, pipeline.Job{Sources: sources, Origins: origins})
	if budgetSpent(ctx) {
		if prevStatus == queueOfflineDone {
			it.Status = queueOfflineDone
		}
		it.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		_ = saveQueue(path, *q)
		fmt.Fprintf(stderr, "draft queue run: paused (%v); rerun `draft queue run` to carry on\n", context.Cause(ctx))
		return true, true
	}
	if runErr != nil || ev.OutputPath == "" {
		msg := "the run ended without a draft"
		if runErr != nil {
			msg = runErr.Error()
		}
		markQueueFailed(it, msg)
		_ = saveQueue(path, *q)
		fmt.Fprintf(stderr, "draft queue run: #%d: %s\n", it.ID, msg)
		return false, false
	}
	recordQueueSuccess(it, cfg, ev)
	_ = saveQueue(path, *q)
	fmt.Fprintln(stdout, ev.OutputPath)
	return false, true
}

func markQueueFailed(it *queueItem, msg string) {
	it.Status = queueFailed
	it.Error = msg
	it.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
}

func recordQueueSuccess(it *queueItem, cfg config.Config, ev pipeline.DoneEvent) {
	it.Error = ""
	it.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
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
