// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/pipeline"
)

func batchFixture(t *testing.T) (config.Config, config.Batch, string) {
	t.Helper()
	root := t.TempDir()
	cfg := config.Config{SourcesDir: root, DraftsDir: filepath.Join(root, "Drafts")}
	for _, name := range []string{"a.txt", "b.txt", "c.txt"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("Research from "+name+". It scored 0.5 on the set."), 0600); err != nil {
			t.Fatal(err)
		}
	}
	b := config.Batch{Archive: filepath.Join(root, "Archives"), Jobs: []config.BatchJob{{Name: "1", Sources: []string{"a.txt"}}, {Name: "2", Sources: []string{"b.txt"}}, {Name: "3", Sources: []string{"c.txt"}}}}
	return cfg, b, root
}

func TestBatchArchivesOnlyOnSuccess(t *testing.T) {
	cfg, b, base := batchFixture(t)
	b.Jobs = b.Jobs[:1]
	var out bytes.Buffer
	processor := func(_ context.Context, job pipeline.Job) (pipeline.DoneEvent, []string, error) {
		if _, err := os.Stat(filepath.Join(base, "a.txt")); err != nil {
			t.Fatal("original moved before success")
		}
		if !strings.HasPrefix(job.Sources[0], b.Archive+string(os.PathSeparator)) {
			t.Fatal("job did not use stable archive snapshot")
		}
		return pipeline.DoneEvent{}, nil, errors.New("model failed")
	}
	if code := executeBatch(context.Background(), cfg, b, base, processor, &out, &out); code != 1 {
		t.Fatalf("exit %d", code)
	}
	if _, err := os.Stat(filepath.Join(base, "a.txt")); err != nil {
		t.Fatal("failed job removed its source")
	}
	entries, err := os.ReadDir(b.Archive)
	if err != nil || len(entries) != 0 {
		t.Fatalf("failed snapshots left behind: %v %v", entries, err)
	}
}

func TestBatchContinuesAfterFailedJob(t *testing.T) {
	cfg, b, base := batchFixture(t)
	var dates []time.Time
	processor := func(_ context.Context, job pipeline.Job) (pipeline.DoneEvent, []string, error) {
		dates = append(dates, job.PublishDate)
		if strings.Contains(filepath.Base(job.Sources[0]), "b.txt") {
			return pipeline.DoneEvent{}, nil, errors.New("middle job failed")
		}
		return pipeline.DoneEvent{OutputPath: "saved.md", ManifestPath: "manifest.json"}, nil, nil
	}
	var out bytes.Buffer
	if code := executeBatch(context.Background(), cfg, b, base, processor, &out, &out); code != 1 {
		t.Fatalf("exit %d, output %s", code, out.String())
	}
	if len(dates) != 3 || !dates[0].Before(dates[1]) || !dates[1].Before(dates[2]) {
		t.Fatalf("missing or unscheduled jobs: %v", dates)
	}
	if !strings.Contains(out.String(), `"done":2`) || !strings.Contains(out.String(), `"failed":1`) {
		t.Fatal(out.String())
	}
	for _, name := range []string{"a.txt", "c.txt"} {
		if _, err := os.Stat(filepath.Join(base, name)); !os.IsNotExist(err) {
			t.Fatalf("successful source %s not archived: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(base, "b.txt")); err != nil {
		t.Fatal("failed source missing")
	}
}

func TestTopicFolderIsOneMergedJob(t *testing.T) {
	cfg, b, base := batchFixture(t)
	b.Jobs = nil
	b.Topics = filepath.Join(base, "Topics")
	for _, name := range []string{"topic/one.txt", "topic/two.txt", "_skip/ignored.txt", "Archives/old.txt"} {
		path := filepath.Join(b.Topics, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	b.Archive = filepath.Join(b.Topics, "Archives")
	jobs, err := batchJobs(b, base)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 1 || !jobs[0].Merge || len(jobs[0].Sources) != 2 {
		t.Fatalf("wrong topic jobs: %+v", jobs)
	}
	processor := func(_ context.Context, job pipeline.Job) (pipeline.DoneEvent, []string, error) {
		if len(job.Sources) != 2 {
			t.Fatalf("topic split into jobs: %v", job.Sources)
		}
		return pipeline.DoneEvent{OutputPath: cfg.DraftsDir, ManifestPath: "manifest"}, nil, nil
	}
	var out bytes.Buffer
	if code := executeBatch(context.Background(), cfg, b, base, processor, &out, &out); code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
}
