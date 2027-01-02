// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/atomicfile"
	"github.com/sebastienrousseau/draft/pipeline"
)

type batchProcessor func(context.Context, pipeline.Job) (pipeline.DoneEvent, []string, error)
type batchRecord struct {
	jobRecord
	Name    string   `json:"name"`
	Sources []string `json:"sources"`
	Date    string   `json:"date,omitempty"`
	Archive string   `json:"archive,omitempty"`
}

func executeBatch(ctx context.Context, cfg config.Config, b config.Batch, base string, process batchProcessor, stdout, stderr io.Writer) int {
	jobs, err := batchJobs(b, base)
	if err != nil {
		fmt.Fprintln(stderr, "draft run:", err)
		return 1
	}
	if len(jobs) == 0 {
		fmt.Fprintln(stderr, "draft run: no jobs or eligible topic folders")
		return 1
	}
	logs, err := newBatchLogs(cfg.DraftsDir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	b.Archive = batchPath(base, b.Archive)
	done, failed := 0, 0
	date := time.Now()
	for i, j := range jobs {
		record := batchOne(ctx, cfg, b.Archive, base, j, date, process)
		reportBatchRecord(stderr, record)
		if record.OK {
			done++
		} else {
			failed++
		}
		if record.Date != "" {
			date, _ = time.ParseInLocation("2006-01-02", record.Date, time.Local)
			date = date.AddDate(0, 0, 1)
		}
		if err := writeBatchRecord(filepath.Join(logs, fmt.Sprintf("%04d.json", i+1)), record); err != nil {
			fmt.Fprintln(stderr, "draft run: recording job:", err)
			return 1
		}
	}
	if err := json.NewEncoder(stdout).Encode(struct {
		Done   int    `json:"done"`
		Failed int    `json:"failed"`
		Logs   string `json:"logs"`
	}{done, failed, logs}); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if failed > 0 {
		return 1
	}
	return 0
}

func batchOne(ctx context.Context, cfg config.Config, archive, base string, j plannedBatchJob, start time.Time, process batchProcessor) (record batchRecord) {
	record = batchRecord{jobRecord: jobRecord{Schema: jobRecordSchema, Source: strings.Join(j.Sources, ",")}, Name: j.Name, Sources: j.Sources}
	if err := ctx.Err(); err != nil {
		record.Error = err.Error()
		return record
	}
	if j.Problem != "" {
		record.Error = j.Problem
		return record
	}
	sources, origins, err := batchLocate(cfg, base, j.Sources)
	if err != nil {
		record.Error = err.Error()
		return record
	}
	date, lock, err := reserveBatchDay(cfg.DraftsDir, start, 3660)
	if err != nil {
		record.Error = err.Error()
		return record
	}
	defer func() { _ = os.Remove(lock) }()
	record.Date = date.Format("2006-01-02")
	snapshotsDir, snapshots, err := stageBatchSources(archive, sources, batchSnapshotLimit)
	if err != nil {
		record.Error = err.Error()
		return record
	}
	result, warnings, err := runArchivedBatchJob(ctx, process, date, snapshots, origins)
	fillJobRecord(&record.jobRecord, result)
	record.Warnings = warnings
	if err != nil {
		if result.OutputPath == "" {
			err = errors.Join(err, os.RemoveAll(snapshotsDir))
		} else {
			record.Archive = snapshotsDir
		}
		record.Error = err.Error()
		return record
	}
	record.Archive = snapshotsDir
	if err := finishBatchArchive(snapshots); err != nil {
		record.Error = err.Error()
		return record
	}
	record.OK = true
	return record
}

func batchLocate(cfg config.Config, base string, args []string) ([]string, map[string]string, error) {
	resolved := make([]string, 0, len(args))
	for _, arg := range args {
		resolved = append(resolved, batchInputPath(base, arg))
	}
	return locateSources(cfg, resolved)
}

func writeBatchRecord(path string, record batchRecord) error {
	data, err := json.Marshal(record)
	if err != nil {
		return err
	}
	return atomicfile.Write(path, append(data, '\n'), 0600)
}

func newBatchLogs(root string) (string, error) {
	dir := filepath.Join(root, "batch-logs")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	return batchTempDir(dir, "run-")
}

func batchStatus(record batchRecord) string {
	if record.OK {
		return record.Output
	}
	return record.Error
}

func runArchivedBatchJob(ctx context.Context, process batchProcessor, date time.Time, snapshots []batchSnapshot, origins map[string]string) (pipeline.DoneEvent, []string, error) {
	jobs := []pipeline.Job{{PublishDate: date, Origins: map[string]string{}}}
	applyFormats(jobs, defaultFormats())
	job := jobs[0]
	for _, s := range snapshots {
		job.Sources = append(job.Sources, s.path)
		if origin := origins[s.original]; origin != "" {
			job.Origins[s.path] = origin
		}
	}
	result, warnings, err := process(ctx, job)
	if err == nil && (result.OutputPath == "" || result.ManifestPath == "") {
		err = fmt.Errorf("job did not produce an article with provenance")
	}
	return result, warnings, err
}

func reportBatchRecord(stderr io.Writer, record batchRecord) {
	safe := terminalWriter{stderr}
	fmt.Fprintf(safe, "draft run: %s: %s\n", record.Name, batchStatus(record))
	for _, warning := range record.Warnings {
		fmt.Fprintf(safe, "draft run: %s: warning: %s\n", record.Name, warning)
	}
}
