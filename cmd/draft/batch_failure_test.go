// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/pipeline"
)

func TestBatchPreservesSourcesEditedDuringGeneration(t *testing.T) {
	cfg, b, base := batchFixture(t)
	b.Jobs = b.Jobs[:1]
	processor := func(_ context.Context, job pipeline.Job) (pipeline.DoneEvent, []string, error) {
		if err := os.WriteFile(filepath.Join(base, "a.txt"), []byte("A new edit"), 0600); err != nil {
			t.Fatal(err)
		}
		return pipeline.DoneEvent{OutputPath: "saved", ManifestPath: "manifest"}, nil, nil
	}
	var out bytes.Buffer
	if executeBatch(context.Background(), cfg, b, base, processor, &out, &out) != 1 {
		t.Fatal("changed input accepted")
	}
	current, err := os.ReadFile(filepath.Join(base, "a.txt"))
	if err != nil || string(current) != "A new edit" {
		t.Fatal("new edit destroyed")
	}
	snapshots, _ := filepath.Glob(filepath.Join(b.Archive, "job-*", "*a.txt"))
	if len(snapshots) != 1 {
		t.Fatal("successful article's immutable input was removed")
	}
	if !strings.Contains(out.String(), "source changed") {
		t.Fatal(out.String())
	}
}

func TestBatchSnapshotBudgetAndRejectedFilesLeaveOriginals(t *testing.T) {
	_, b, base := batchFixture(t)
	source := filepath.Join(base, "a.txt")
	for _, paths := range [][]string{nil, {source, source}, {base}, {filepath.Join(base, "missing")}} {
		if _, _, err := stageBatchSources(b.Archive, paths, 1024); err == nil {
			t.Fatalf("accepted %v", paths)
		}
	}
	if _, _, err := stageBatchSources(b.Archive, []string{source}, 2); err == nil {
		t.Fatal("size cap ignored")
	}
	if _, _, err := stageBatchSources(source, []string{source}, 1024); err == nil {
		t.Fatal("archive is a file")
	}
	link := filepath.Join(base, "link.txt")
	if err := os.Symlink(source, link); err == nil {
		if _, _, err := stageBatchSources(b.Archive, []string{link}, 1024); err == nil {
			t.Fatal("followed source symlink")
		}
	}
	entries, err := os.ReadDir(b.Archive)
	if err != nil || len(entries) != 0 {
		t.Fatalf("failed stages remain: %v %v", entries, err)
	}
}

type batchReadFailure struct{}

func (batchReadFailure) Read([]byte) (int, error) { return 0, errors.New("disk read failed") }
func (batchReadFailure) Close() error             { return nil }

func TestBatchSnapshotReadFailuresAndGrowthAreBounded(t *testing.T) {
	_, _, base := batchFixture(t)
	path := filepath.Join(base, "a.txt")
	saved := batchOpenSource
	t.Cleanup(func() { batchOpenSource = saved })
	batchOpenSource = func(string) (io.ReadCloser, error) { return nil, errors.New("open denied") }
	if _, err := batchSource(path, 1024); err == nil {
		t.Fatal("open failure lost")
	}
	batchOpenSource = func(string) (io.ReadCloser, error) { return batchReadFailure{}, nil }
	if _, err := batchSource(path, 1024); err == nil {
		t.Fatal("read failure lost")
	}
	batchOpenSource = func(string) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader(strings.Repeat("x", 2048))), nil
	}
	if _, err := batchSource(path, 1024); err == nil {
		t.Fatal("growing file escaped cap")
	}
}

func TestBatchReservesEmptyDaysWithoutReplacingExistingWork(t *testing.T) {
	root := t.TempDir()
	date := time.Date(2030, 1, 2, 0, 0, 0, 0, time.UTC)
	first, lock, err := reserveBatchDay(root, date, 2)
	if err != nil || !first.Equal(date) {
		t.Fatal(first, err)
	}
	second, _, err := reserveBatchDay(root, date, 2)
	if err != nil || !second.Equal(date.AddDate(0, 0, 1)) {
		t.Fatal(second, err)
	}
	if _, _, err := reserveBatchDay(root, date, 2); err == nil {
		t.Fatal("bounded search exhausted without failure")
	}
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	if _, _, err := reserveBatchDay(root, date, 1); err != nil {
		t.Fatal("existing empty folder was skipped", err)
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, []byte("occupied"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := reserveBatchDay(file, date, 1); err == nil {
		t.Fatal("root file accepted")
	}
	root = t.TempDir()
	if err := os.WriteFile(filepath.Join(root, date.Format("2006-01-02")), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := reserveBatchDay(root, date, 1); err == nil {
		t.Fatal("day file accepted")
	}
}

func TestBatchCancellationAndPreparationErrorsDoNotCallTheModel(t *testing.T) {
	cfg, b, base := batchFixture(t)
	processor := func(context.Context, pipeline.Job) (pipeline.DoneEvent, []string, error) {
		t.Fatal("model called")
		return pipeline.DoneEvent{}, nil, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var out bytes.Buffer
	if executeBatch(ctx, cfg, b, base, processor, &out, &out) != 1 {
		t.Fatal("cancellation lost")
	}
	b.Jobs[0].Sources = []string{"missing"}
	b.Jobs = b.Jobs[:1]
	if executeBatch(context.Background(), cfg, b, base, processor, &out, &out) != 1 {
		t.Fatal("missing source accepted")
	}
	cfg.DraftsDir = filepath.Join(base, "a.txt")
	if executeBatch(context.Background(), cfg, b, base, processor, &out, &out) != 1 {
		t.Fatal("bad output accepted")
	}
	b.Topics = "missing-topics"
	if executeBatch(context.Background(), cfg, b, base, processor, &out, &out) != 1 {
		t.Fatal("bad topics accepted")
	}
}

func TestBatchWritesReadableNativeRecordsAndRejectsInvalidUsage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "job.json")
	record := batchRecord{jobRecord: jobRecord{OK: true, Engine: "fixture"}, Name: "topic"}
	if err := writeBatchRecord(path, record); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var got batchRecord
	if err := json.Unmarshal(data, &got); err != nil || !got.OK {
		t.Fatal("invalid record", err)
	}
	record.Usage = &usageRecord{CostUSD: math.NaN()}
	if err := writeBatchRecord(path, record); err == nil {
		t.Fatal("non-finite usage accepted")
	}
	record.Usage = nil
	if err := writeBatchRecord(filepath.Join(path, "child"), record); err == nil {
		t.Fatal("failed log write ignored")
	}
}

func TestBatchPreparationFailurePathsRemainNonDestructive(t *testing.T) {
	cfg, b, base := batchFixture(t)
	unused := func(context.Context, pipeline.Job) (pipeline.DoneEvent, []string, error) {
		t.Fatal("model called")
		return pipeline.DoneEvent{}, nil, nil
	}
	var sink bytes.Buffer
	if executeBatch(context.Background(), cfg, config.Batch{}, base, unused, &sink, &sink) != 1 {
		t.Fatal("empty work accepted")
	}
	b.Topics = base
	b.Archive = base
	if _, err := batchJobs(b, base); err == nil {
		t.Fatal("archive is topics root")
	}
	original := batchTempDir
	t.Cleanup(func() { batchTempDir = original })
	batchTempDir = func(string, string) (string, error) { return "", errors.New("cannot create private folder") }
	b.Topics = ""
	b.Archive = filepath.Join(base, "Archive")
	if _, _, err := stageBatchSources(b.Archive, []string{filepath.Join(base, "a.txt")}, 1024); err == nil {
		t.Fatal("staging failure lost")
	}
	if executeBatch(context.Background(), cfg, b, base, unused, &sink, &sink) != 1 {
		t.Fatal("logging setup failure lost")
	}
	batchTempDir = original
	j := plannedBatchJob{BatchJob: b.Jobs[0], Problem: "topic incomplete"}
	if got := batchOne(context.Background(), cfg, b.Archive, base, j, time.Now(), unused); got.Error == "" {
		t.Fatal("topic failure lost")
	}
	cfg.DraftsDir = filepath.Join(base, "a.txt")
	j.Problem = ""
	if got := batchOne(context.Background(), cfg, b.Archive, base, j, time.Now(), unused); got.Error == "" {
		t.Fatal("day reservation failure lost")
	}
	cfg.DraftsDir = filepath.Join(base, "Drafts")
	if got := batchOne(context.Background(), cfg, filepath.Join(base, "a.txt"), base, j, time.Now(), unused); got.Error == "" {
		t.Fatal("archive setup failure lost")
	}
}

func TestBatchFilesystemFailuresPreserveRecoverableInputs(t *testing.T) {
	_, b, base := batchFixture(t)
	path := filepath.Join(base, "a.txt")
	if err := finishBatchArchive([]batchSnapshot{{original: filepath.Join(base, "missing")}}); err == nil {
		t.Fatal("missing original accepted")
	}
	original := batchOpenSource
	t.Cleanup(func() { batchOpenSource = original })
	batchOpenSource = func(path string) (io.ReadCloser, error) {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		return &batchClosingReader{Reader: bytes.NewReader(data), close: func() { _ = os.RemoveAll(b.Archive) }}, nil
	}
	if _, _, err := stageBatchSources(b.Archive, []string{path}, 1024); err == nil {
		t.Fatal("failed snapshot publication lost")
	}
	batchOpenSource = original
	_, snapshots, err := stageBatchSources(b.Archive, []string{path}, 1024)
	if err != nil {
		t.Fatal(err)
	}
	batchOpenSource = func(path string) (io.ReadCloser, error) {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		return &batchClosingReader{Reader: bytes.NewReader(data), close: func() {
			_ = os.Remove(path)
			_ = os.Mkdir(path, 0700)
			_ = os.WriteFile(filepath.Join(path, "new"), []byte("new user data"), 0600)
		}}, nil
	}
	if err := finishBatchArchive(snapshots); err == nil {
		t.Fatal("failed original removal lost")
	}
	data, err := os.ReadFile(snapshots[0].path)
	if err != nil || len(data) == 0 {
		t.Fatal("archive copy lost")
	}
}

type batchClosingReader struct {
	io.Reader
	close func()
}

func (r *batchClosingReader) Close() error { r.close(); return nil }

type batchFailWriter struct{}

func (batchFailWriter) Write([]byte) (int, error) { return 0, errors.New("output closed") }

func TestBatchReportsLogAndSummaryWriteFailures(t *testing.T) {
	cfg, b, base := batchFixture(t)
	b.Jobs = b.Jobs[:1]
	process := func(context.Context, pipeline.Job) (pipeline.DoneEvent, []string, error) {
		return pipeline.DoneEvent{OutputPath: "saved", ManifestPath: "manifest"}, nil, nil
	}
	var sink bytes.Buffer
	if executeBatch(context.Background(), cfg, b, base, process, batchFailWriter{}, &sink) != 1 {
		t.Fatal("closed output accepted")
	}
	cfg, b, base = batchFixture(t)
	b.Jobs = b.Jobs[:1]
	process = func(context.Context, pipeline.Job) (pipeline.DoneEvent, []string, error) {
		if err := os.RemoveAll(filepath.Join(cfg.DraftsDir, "batch-logs")); err != nil {
			t.Fatal(err)
		}
		return pipeline.DoneEvent{OutputPath: "saved", ManifestPath: "manifest"}, nil, nil
	}
	if executeBatch(context.Background(), cfg, b, base, process, &sink, &sink) != 1 {
		t.Fatal("failed log write accepted")
	}
}

func TestBatchDayReservationRacesAndPermissionFailures(t *testing.T) {
	root := t.TempDir()
	makeDir, claim := batchMakeDir, batchClaimDay
	t.Cleanup(func() { batchMakeDir = makeDir; batchClaimDay = claim })
	batchMakeDir = func(string, os.FileMode) error { return os.ErrPermission }
	if _, _, err := reserveBatchDay(root, time.Now(), 1); err == nil {
		t.Fatal("directory permission error lost")
	}
	batchMakeDir = makeDir
	batchClaimDay = func(string) (io.Closer, error) { return nil, os.ErrExist }
	if _, _, err := reserveBatchDay(root, time.Now(), 1); err == nil {
		t.Fatal("reservation race escaped bounded search")
	}
	batchClaimDay = func(string) (io.Closer, error) { return nil, os.ErrPermission }
	if _, _, err := reserveBatchDay(root, time.Now(), 1); err == nil {
		t.Fatal("lock permission error lost")
	}
}

func TestBatchDirectoryBoundsAndIncompleteTopics(t *testing.T) {
	root := t.TempDir()
	if _, err := topicSources(filepath.Join(root, "missing")); err == nil {
		t.Fatal("missing topic accepted")
	}
	if _, err := topicSources(root); err == nil {
		t.Fatal("empty topic accepted")
	}
	if _, err := batchDirectory(root, -1); err == nil {
		t.Fatal("negative entry budget accepted")
	}
	file := filepath.Join(root, "file")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := batchDirectory(file, 2); err == nil {
		t.Fatal("plain file accepted as directory")
	}
	if _, err := batchDirectory(root, 0); err == nil {
		t.Fatal("entry limit ignored")
	}
	b := config.Batch{Topics: root, Archive: filepath.Join(root, "Archives"), Jobs: make([]config.BatchJob, 1001)}
	if _, err := batchJobs(b, root); err == nil {
		t.Fatal("excess jobs accepted")
	}
}

func TestBatchOriginAndCompletionContract(t *testing.T) {
	cfg, b, base := batchFixture(t)
	original := filepath.Join(base, "a.txt")
	dir, snapshots, err := stageBatchSources(b.Archive, []string{original}, 1024)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	process := func(_ context.Context, j pipeline.Job) (pipeline.DoneEvent, []string, error) {
		if j.Origins[j.Sources[0]] != "https://example.org/paper" {
			t.Fatal("download origin lost")
		}
		return pipeline.DoneEvent{}, nil, nil
	}
	if _, _, err := runArchivedBatchJob(context.Background(), process, time.Now(), snapshots, map[string]string{original: "https://example.org/paper"}); err == nil {
		t.Fatal("missing article/provenance accepted")
	}
	cfg.Offline = true
	if _, _, err := batchLocate(cfg, base, []string{"https://example.org/paper.pdf"}); err == nil {
		t.Fatal("offline batch attempted download")
	}
}

func TestBatchRetainsInputsForAnOutputSavedBeforeInterruption(t *testing.T) {
	cfg, b, base := batchFixture(t)
	b.Jobs = b.Jobs[:1]
	process := func(context.Context, pipeline.Job) (pipeline.DoneEvent, []string, error) {
		return pipeline.DoneEvent{OutputPath: "already-saved.md", ManifestPath: "manifest"}, nil, context.Canceled
	}
	var sink bytes.Buffer
	if executeBatch(context.Background(), cfg, b, base, process, &sink, &sink) != 1 {
		t.Fatal("interrupted finalization reported as success")
	}
	snapshots, _ := filepath.Glob(filepath.Join(b.Archive, "job-*", "*a.txt"))
	if len(snapshots) != 1 {
		t.Fatal("saved output lost the source snapshot its provenance names")
	}
	if _, err := os.Stat(filepath.Join(base, "a.txt")); err != nil {
		t.Fatal("interrupted job removed its original")
	}
}

func TestBatchRejectsSharedLocalSourcesBeforeArchiving(t *testing.T) {
	cfg, b, base := batchFixture(t)
	b.Jobs[1].Sources = []string{"./a.txt"}
	process := func(context.Context, pipeline.Job) (pipeline.DoneEvent, []string, error) {
		t.Fatal("shared input was not rejected before model work")
		return pipeline.DoneEvent{}, nil, nil
	}
	var sink bytes.Buffer
	if executeBatch(context.Background(), cfg, b, base, process, &sink, &sink) != 1 {
		t.Fatal("shared input accepted")
	}
	if _, err := os.Stat(filepath.Join(base, "a.txt")); err != nil {
		t.Fatal("shared input moved")
	}
}
