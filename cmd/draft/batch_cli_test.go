// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/pipeline"
	"github.com/sebastienrousseau/draft/provenance"
)

func TestBatchCommandUsesTheRealPipelineAndVerifiableSnapshots(t *testing.T) {
	cfg, _, base := batchFixture(t)
	manifest := filepath.Join(base, "batch.conf")
	text := "archive = Archives\nout = Drafts\njob.1.source = a.txt\n"
	if err := os.WriteFile(manifest, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	original := newBatchRunner
	t.Cleanup(func() { newBatchRunner = original })
	newBatchRunner = func(c config.Config, _ chan<- pipeline.Event) *pipeline.Runner {
		c.Style = cfg.Style
		return pipeline.NewRunner(c, []engine.Engine{stubEngine{}}, nil)
	}
	t.Setenv("DRAFT_NO_CONFIG", "1")
	t.Setenv("DRAFT_ENGINE", "auto")
	var out, stderr bytes.Buffer
	if code := run([]string{"run", manifest}, &out, &stderr); code != 0 {
		t.Fatalf("exit %d: %s / %s", code, out.String(), stderr.String())
	}
	finals, err := filepath.Glob(filepath.Join(cfg.DraftsDir, "*", "final", "*-final.md"))
	if err != nil || len(finals) != 1 {
		t.Fatalf("outputs %v / %v", finals, err)
	}
	if _, err := os.Stat(strings.TrimSuffix(finals[0], ".md") + ".pdf"); err != nil {
		t.Errorf("no PDF beside the article: %v", err)
	}
	out.Reset()
	stderr.Reset()
	if code := run([]string{"--json", "--verify", finals[0]}, &out, &stderr); code != 0 {
		t.Fatalf("archived source broke verification: %s %s", out.String(), stderr.String())
	}
	var verification provenance.VerificationRecord
	if err := json.Unmarshal(out.Bytes(), &verification); err != nil {
		t.Fatal(err)
	}
	if !verification.Verified {
		t.Fatalf("not verified: %s", out.String())
	}
	files, err := filepath.Glob(filepath.Join(cfg.DraftsDir, "batch-logs", "run-*", "*.json"))
	if err != nil || len(files) != 1 {
		t.Fatalf("logs: %v %v", files, err)
	}
	records, err := readJobRecords(files[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || !records[0].OK || records[0].Engine != "stub" || records[0].Manifest == nil {
		t.Fatalf("batch log cannot feed native stats: %+v", records)
	}

}

func TestBatchDryRunAndInvalidArgumentsHaveNoSideEffects(t *testing.T) {
	_, _, base := batchFixture(t)
	manifest := filepath.Join(base, "batch.conf")
	if err := os.WriteFile(manifest, []byte("archive=Archives\nout=Drafts\njob.1.source=a.txt\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if code := run([]string{"run", "--dry-run", manifest}, &out, &out); code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	for _, dir := range []string{"Archives", "Drafts"} {
		if _, err := os.Stat(filepath.Join(base, dir)); !os.IsNotExist(err) {
			t.Fatalf("dry run created %s", dir)
		}
	}
	for _, args := range [][]string{{"run"}, {"run", "--unknown"}, {"run", manifest, manifest}, {"run", filepath.Join(base, "missing")}} {
		if code := run(args, &out, &out); code == 0 {
			t.Fatalf("invalid arguments accepted: %v", args)
		}
	}
}

func TestBatchCLIRejectsUnavailableConfigurationBeforeWriting(t *testing.T) {
	_, _, base := batchFixture(t)
	manifest := filepath.Join(base, "batch.conf")
	if err := os.WriteFile(manifest, []byte("archive=Archives\nout=Drafts\njob.1.source=a.txt\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DRAFT_NO_CONFIG", "1")
	var sink bytes.Buffer
	t.Setenv("DRAFT_ENGINE", "unknown-provider")
	if runBatch([]string{manifest}, &sink, &sink) != 2 {
		t.Fatal("unknown engine accepted")
	}
	t.Setenv("DRAFT_ENGINE", "claude")
	t.Setenv("PATH", t.TempDir())
	if runBatch([]string{manifest}, &sink, &sink) != 2 {
		t.Fatal("missing engine accepted")
	}
	saved := batchAbsolute
	t.Cleanup(func() { batchAbsolute = saved })
	batchAbsolute = func(string) (string, error) { return "", errors.New("working directory unavailable") }
	if runBatch([]string{manifest}, &sink, &sink) != 2 {
		t.Fatal("unresolvable manifest accepted")
	}
	if describeBatch(config.Batch{Topics: "missing"}, base, &sink, &sink) != 1 {
		t.Fatal("missing topics described as valid")
	}
	if describeBatch(config.Batch{}, base, batchFailWriter{}, &sink) != 1 {
		t.Fatal("description write failure lost")
	}
	cfg := config.Config{DraftsDir: filepath.Join(base, "Drafts")}
	runner := pipeline.NewRunner(cfg, nil, nil)
	if _, _, err := batchGenerate(runner)(context.Background(), pipeline.Job{}); err == nil {
		t.Fatal("pipeline failure swallowed")
	}
}

func TestBatchDryRunReportsIncompleteTopics(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "empty-topic"), 0700); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if code := describeBatch(config.Batch{Topics: root, Archive: filepath.Join(root, "Archives")}, root, &out, &out); code != 1 {
		t.Fatalf("invalid topic described as runnable: %d %s", code, out.String())
	}
	if !bytes.Contains(out.Bytes(), []byte(`"error":`)) {
		t.Fatal("dry run hid the topic failure", out.String())
	}
}

type batchAuthEngine struct{}

func (batchAuthEngine) Name() string { return "signed-out" }
func (batchAuthEngine) Generate(context.Context, engine.Request) (engine.Result, error) {
	return engine.Result{}, &engine.HTTPError{StatusCode: 401, Engine: "signed-out"}
}

func TestBatchLogsExposeDegradedProviderSuccess(t *testing.T) {
	cfg, _, base := batchFixture(t)
	path := filepath.Join(base, "batch.conf")
	if err := os.WriteFile(path, []byte("archive=Archives\nout=Drafts\njob.1.source=a.txt\n"), 0600); err != nil {
		t.Fatal(err)
	}
	saved := newBatchRunner
	t.Cleanup(func() { newBatchRunner = saved })
	newBatchRunner = func(c config.Config, _ chan<- pipeline.Event) *pipeline.Runner {
		c.Style = cfg.Style
		return pipeline.NewRunner(c, []engine.Engine{batchAuthEngine{}, stubEngine{}}, nil)
	}
	t.Setenv("DRAFT_NO_CONFIG", "1")
	t.Setenv("DRAFT_ENGINE", "auto")
	var out, stderr bytes.Buffer
	if code := runBatch([]string{path}, &out, &stderr); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	files, _ := filepath.Glob(filepath.Join(cfg.DraftsDir, "batch-logs", "run-*", "*.json"))
	if len(files) != 1 {
		t.Fatal("job log missing")
	}
	records, err := readJobRecords(files[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].Engine != "stub" || len(records[0].Warnings) == 0 {
		t.Fatalf("degraded success hidden: %+v", records)
	}
	if !bytes.Contains(stderr.Bytes(), []byte(records[0].Warnings[0])) {
		t.Fatal("provider warning is absent from terminal progress", stderr.String())
	}
}

func TestBatchNoFallbackKeepsAProviderFailureVisible(t *testing.T) {
	cfg, _, base := batchFixture(t)
	path := filepath.Join(base, "batch.conf")
	if err := os.WriteFile(path, []byte("archive=Archives\nout=Drafts\njob.1.source=a.txt\n"), 0600); err != nil {
		t.Fatal(err)
	}
	saved := newBatchRunner
	t.Cleanup(func() { newBatchRunner = saved })
	newBatchRunner = func(c config.Config, _ chan<- pipeline.Event) *pipeline.Runner {
		if !c.NoFallback {
			t.Fatal("batch discarded --no-fallback")
		}
		c.Style = cfg.Style
		// Match ChainFor: NoFallback selects only the first engine.
		return pipeline.NewRunner(c, []engine.Engine{batchAuthEngine{}}, nil)
	}
	t.Setenv("DRAFT_NO_CONFIG", "1")
	t.Setenv("DRAFT_ENGINE", "auto")
	var out, stderr bytes.Buffer
	if code := runBatch([]string{"--no-fallback", path}, &out, &stderr); code != 1 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(base, "a.txt")); err != nil {
		t.Fatal("failed provider consumed its source")
	}
}
