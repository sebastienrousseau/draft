// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/pipeline"
)

func TestBatchArchiveKeepsManifestOrderForSameNamedSources(t *testing.T) {
	root := t.TempDir()
	var inputs []string
	contents := []string{"The first paper reports 12 observations.", "The second paper reports 34 observations."}
	for i, folder := range []string{"right", "left"} {
		dir := filepath.Join(root, folder)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "paper.txt")
		if err := os.WriteFile(path, []byte(contents[i]), 0600); err != nil {
			t.Fatal(err)
		}
		inputs = append(inputs, path)
	}
	archive, snapshots, err := stageBatchSources(filepath.Join(root, "archive"), inputs, 1024)
	if err != nil || len(snapshots) != 2 {
		t.Fatalf("stage sources: %v, %v", snapshots, err)
	}
	for i, name := range []string{"001-paper.txt", "002-paper.txt"} {
		snapshot := snapshots[i]
		if snapshot.path != filepath.Join(archive, name) || snapshot.original != inputs[i] {
			t.Fatalf("manifest source %d lost its archive position: %+v", i+1, snapshot)
		}
		for _, path := range []string{snapshot.path, inputs[i]} {
			data, err := os.ReadFile(path)
			if err != nil || string(data) != contents[i] {
				t.Fatalf("source bytes changed at %s: %q, %v", path, data, err)
			}
		}
	}
}

func TestBatchDirectoryAcceptsItsExactBudgetAndSortsStrictly(t *testing.T) {
	root := t.TempDir()
	if entries, err := batchDirectory(root, 0); err != nil || len(entries) != 0 {
		t.Fatalf("empty directory at zero budget: %v, %v", entries, err)
	}
	for _, name := range []string{"zeta.txt", "alpha.txt"} {
		if err := os.WriteFile(filepath.Join(root, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := batchDirectory(root, 2)
	if err != nil || len(entries) != 2 {
		t.Fatalf("exact directory budget: %v, %v", entries, err)
	}
	if entries[0].Name() != "alpha.txt" || entries[1].Name() != "zeta.txt" {
		t.Fatalf("sources lost lexical order: %v", entries)
	}
	if batchEntryLess(entries[0], entries[0]) || batchEntryLess(entries[1], entries[0]) {
		t.Fatal("directory comparator must be a strict ascending order")
	}
	if _, err := batchDirectory(root, 1); err == nil {
		t.Fatal("directory above its budget was accepted")
	}
}

func TestBatchSourceBudgetsAcceptTheirExactMaximum(t *testing.T) {
	root := t.TempDir()
	var paths []string
	for i := 0; i <= config.MaxBatchSources; i++ {
		path := filepath.Join(root, fmt.Sprintf("source-%04d.txt", i))
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	allowed := paths[:config.MaxBatchSources]
	if _, snapshots, err := stageBatchSources(filepath.Join(root, "allowed"), allowed, 0); err != nil || len(snapshots) != len(allowed) {
		t.Fatalf("exact source-count and zero-byte budgets: %d, %v", len(snapshots), err)
	}
	blocked := filepath.Join(root, "blocked")
	if _, _, err := stageBatchSources(blocked, paths, 0); err == nil || !strings.Contains(err.Error(), "requires 1 to") {
		t.Fatalf("source above the count budget was not refused at entry: %v", err)
	}
	if _, err := os.Stat(blocked); !os.IsNotExist(err) {
		t.Fatal("over-budget staging created an archive")
	}
	job := plannedBatchJob{BatchJob: config.BatchJob{Name: "exact", Sources: allowed}}
	if _, err := checkedBatchJobs([]plannedBatchJob{job}, root); err != nil {
		t.Fatalf("planner refused the exact source maximum: %v", err)
	}
	job.Sources = paths
	if _, err := checkedBatchJobs([]plannedBatchJob{job}, root); err == nil {
		t.Fatal("planner accepted too many sources")
	}
}

func TestBatchPlanningSharesTheJobBudgetWithTopics(t *testing.T) {
	root := t.TempDir()
	b := config.Batch{Topics: "topics", Archive: "archive"}
	for i := 0; i < config.MaxBatchJobs-1; i++ {
		b.Jobs = append(b.Jobs, config.BatchJob{Name: fmt.Sprint(i), Sources: []string{fmt.Sprintf("manifest-%04d.txt", i)}})
	}
	for _, topic := range []string{"first", "second"} {
		dir := filepath.Join(root, "topics", topic)
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"one.txt", "two.txt"} {
			if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
				t.Fatal(err)
			}
		}
		jobs, err := batchJobs(b, root)
		if topic == "first" {
			if err != nil || len(jobs) != config.MaxBatchJobs {
				t.Fatalf("exact shared job budget: %d, %v", len(jobs), err)
			}
		} else if err == nil {
			t.Fatal("topics exceeded the budget remaining after manifest jobs")
		}
	}
}

func TestBatchLogsRetainJobOrderAfterFailures(t *testing.T) {
	cfg, b, root := batchFixture(t)
	var stdout, stderr bytes.Buffer
	process := func(context.Context, pipeline.Job) (pipeline.DoneEvent, []string, error) {
		return pipeline.DoneEvent{}, nil, errors.New("generation failed")
	}
	if code := executeBatch(context.Background(), cfg, b, root, process, &stdout, &stderr); code != 1 {
		t.Fatalf("failed jobs returned %d", code)
	}
	var summary struct{ Logs string }
	if err := json.Unmarshal(stdout.Bytes(), &summary); err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"0001.json", "0002.json", "0003.json"} {
		data, err := os.ReadFile(filepath.Join(summary.Logs, name))
		if err != nil {
			t.Fatal(err)
		}
		var record batchRecord
		if err := json.Unmarshal(data, &record); err != nil || record.Name != b.Jobs[i].Name || record.OK {
			t.Fatalf("job log %s lost its failed job identity: %+v, %v", name, record, err)
		}
	}
}
