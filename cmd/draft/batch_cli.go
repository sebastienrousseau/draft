// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/pipeline"
)

var newBatchRunner = pipeline.NewRoutedRunner
var batchAbsolute = filepath.Abs

func runBatch(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("draft run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var flags config.Flags
	addProviderFlags(fs, &flags)
	dry := fs.Bool("dry-run", false, "describe the batch without fetching, drafting or moving files")
	if code, stop := parseFlags(fs, args); stop {
		return code
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: draft run [--dry-run] batch.conf")
		return 2
	}
	path, err := batchAbsolute(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	b, err := loadBatch(path)
	if err != nil {
		fmt.Fprintln(stderr, "draft run:", err)
		return 2
	}
	base := filepath.Dir(path)
	if *dry {
		return describeBatch(b, base, stdout, stderr)
	}
	flags.DraftsDir = batchPath(base, b.Out)
	flags.Skeleton = b.Skeleton
	cfg := config.Load(flags)
	cfg.Version = version
	if code := checkConfig(cfg, stderr); code != 0 {
		return code
	}
	if err := engine.CheckInstalled(cfg); err != nil {
		fmt.Fprintln(stderr, "draft run:", err)
		return 2
	}
	ctx, stop := jobContext(cfg, stderr)
	defer stop()
	runner := newBatchRunner(cfg, nil)
	defer func() { _ = runner.Close() }()
	return executeBatch(ctx, cfg, b, base, batchGenerate(runner), stdout, terminalWriter{stderr})
}

func loadBatch(path string) (config.Batch, error) {
	f, err := os.Open(path)
	if err != nil {
		return config.Batch{}, err
	}
	defer func() { _ = f.Close() }()
	return config.ParseBatch(f)
}

func describeBatch(b config.Batch, base string, stdout, stderr io.Writer) int {
	jobs, err := batchJobs(b, base)
	if err == nil {
		err = json.NewEncoder(stdout).Encode(jobs)
	}
	if err != nil {
		fmt.Fprintln(stderr, "draft run:", err)
		return 1
	}
	for _, job := range jobs {
		if job.Problem != "" {
			return 1
		}
	}
	return 0
}

func batchGenerate(runner *pipeline.Runner) batchProcessor {
	return func(ctx context.Context, job pipeline.Job) (pipeline.DoneEvent, []string, error) {
		events := make(chan pipeline.Event, 256)
		runner.SetEvents(events)
		go func() { runner.Run(ctx, job); close(events) }()
		var result pipeline.DoneEvent
		var problem error
		var warnings []string
		for event := range events {
			switch e := event.(type) {
			case pipeline.DoneEvent:
				result = e
			case pipeline.WarnEvent:
				warnings = append(warnings, string(e))
			case pipeline.ErrEvent:
				problem = fmt.Errorf("%s", string(e))
			}
		}
		if problem == nil {
			problem = ctx.Err()
		}
		return result, warnings, problem
	}
}
