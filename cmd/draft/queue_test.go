// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/power"
	"github.com/sebastienrousseau/draft/pipeline"
)

func TestQueueAddListOfflineRunPauseAndOnlineUpgrade(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("DRAFT_NO_CONFIG", "1")
	t.Setenv("DRAFT_CACHE_DIR", filepath.Join(dir, "cache", "extract"))
	t.Setenv("DRAFT_DRAFTS_DIR", filepath.Join(dir, "drafts"))
	t.Setenv("DRAFT_SOURCES_DIR", filepath.Join(dir, "sources"))
	t.Setenv("DRAFT_WRITE_MODE", "whole")
	if err := os.MkdirAll(filepath.Join(dir, "sources"), 0o755); err != nil {
		t.Fatal(err)
	}

	paper1 := filepath.Join(dir, "sources", "paper1.txt")
	paper2 := filepath.Join(dir, "sources", "paper2.txt")
	body := "The system scored 0.5 on the set."
	if err := os.WriteFile(paper1, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(paper2, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	topicDir := filepath.Join(dir, "topic")
	if err := os.MkdirAll(topicDir, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(topicDir, "a.txt"), []byte(body), 0o644)
	_ = os.WriteFile(filepath.Join(topicDir, "b.txt"), []byte(body), 0o644)

	qFile := filepath.Join(dir, "queue.json")
	var out, errb strings.Builder

	// Add paper1, topic folder, remote ID, and duplicate paper1 (deduplicated).
	if code := run([]string{"queue", "add", "--queue", qFile, "paper1.txt", topicDir, "2604.05018", "paper1.txt"}, &out, &errb); code != 0 {
		t.Fatalf("queue add code=%d err=%s", code, errb.String())
	}
	if !strings.Contains(out.String(), "queued 3 item(s)") {
		t.Errorf("unexpected add output: %s", out.String())
	}
	// Second add onto existing queue advances nextID past existing items.
	if code := run([]string{"queue", "add", "--queue", qFile, "paper2.txt"}, &out, &errb); code != 0 {
		t.Fatalf("second queue add code=%d err=%s", code, errb.String())
	}

	// List human and JSON.
	out.Reset()
	if code := run([]string{"queue", "list", "--queue", qFile}, &out, &errb); code != 0 || !strings.Contains(out.String(), "pending") {
		t.Fatalf("queue list code=%d out=%s", code, out.String())
	}
	out.Reset()
	if code := run([]string{"queue", "list", "--queue", qFile, "--json"}, &out, &errb); code != 0 {
		t.Fatalf("queue list --json code=%d", code)
	}

	// Rewrite queue with just paper1 and paper2 for fast deterministic execution.
	qFile2 := filepath.Join(dir, "run-queue.json")
	out.Reset()
	if code := run([]string{"queue", "add", "--queue", qFile2, paper1, paper2}, &out, &errb); code != 0 {
		t.Fatalf("queue add 2: %d %s", code, errb.String())
	}

	// Swap runner and power probe: first run pauses on battery floor before any step!
	origRunner := newQueueRunner
	origSample := livePowerSample
	origUnload := unloadOllama
	t.Cleanup(func() {
		newQueueRunner = origRunner
		livePowerSample = origSample
		unloadOllama = origUnload
	})
	unloadOllama = func(_, _ string) error { return nil }

	engineName := "ollama"
	newQueueRunner = func(cfg config.Config, events chan<- pipeline.Event) *pipeline.Runner {
		return pipeline.NewRunner(cfg, []engine.Engine{namedQueueEngine{name: engineName}}, events)
	}

	livePowerSample = func() (power.Status, error) {
		return power.Status{OnAC: false, BatteryPercent: 20}, nil
	}
	out.Reset()
	errb.Reset()
	if code := run([]string{"queue", "run", "--queue", qFile2, "--engine", "ollama", "--min-battery", "40"}, &out, &errb); code != 0 {
		t.Fatalf("battery pause should exit 0, got %d: %s", code, errb.String())
	}
	if !strings.Contains(errb.String(), "paused") {
		t.Errorf("expected paused message, got %s", errb.String())
	}

	// Restore AC power and run with ollama -> items move to offline_done.
	livePowerSample = func() (power.Status, error) {
		return power.Status{OnAC: true, BatteryPercent: 90}, nil
	}
	out.Reset()
	errb.Reset()
	if code := run([]string{"queue", "run", "--queue", qFile2, "--engine", "ollama"}, &out, &errb); code != 0 {
		t.Fatalf("offline run failed (%d): %s", code, errb.String())
	}
	qState, err := loadQueue(qFile2)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range qState.Items {
		if it.Status != queueOfflineDone || it.OfflineOutput == "" {
			t.Errorf("item %+v want offline_done", it)
		}
	}

	// Running again on ollama skips already offline_done items.
	out.Reset()
	if code := run([]string{"queue", "run", "--queue", qFile2, "--engine", "ollama"}, &out, &errb); code != 0 || out.String() != "" {
		t.Errorf("second local run should skip offline_done, got code=%d out=%q", code, out.String())
	}

	// Online upgrade with a session provider upgrades offline_done -> done while keeping OfflineOutput!
	// Pause mid-upgrade first to cover prevStatus == queueOfflineDone restoration.
	engineName = "claude"
	binDir := filepath.Join(dir, "bin")
	_ = os.MkdirAll(binDir, 0o755)
	_ = os.WriteFile(filepath.Join(binDir, "claude"), []byte("#!/bin/sh\nexit 0\n"), 0o755)
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	livePowerSample = func() (power.Status, error) {
		return power.Status{OnAC: false, BatteryPercent: 15}, nil
	}
	if code := run([]string{"queue", "run", "--queue", qFile2, "--min-battery", "40"}, &out, &errb); code != 0 {
		t.Fatalf("paused online upgrade code=%d: %s", code, errb.String())
	}
	qState, _ = loadQueue(qFile2)
	if qState.Items[0].Status != queueOfflineDone {
		t.Errorf("paused upgrade lost offline_done status: %s", qState.Items[0].Status)
	}

	// Now complete online upgrade on AC power!
	livePowerSample = func() (power.Status, error) {
		return power.Status{OnAC: true, BatteryPercent: 100}, nil
	}
	out.Reset()
	errb.Reset()
	if code := run([]string{"queue", "run", "--queue", qFile2}, &out, &errb); code != 0 {
		t.Fatalf("online upgrade failed (%d): %s", code, errb.String())
	}
	qState, _ = loadQueue(qFile2)
	for _, it := range qState.Items {
		if it.Status != queueDone || it.OnlineOutput == "" || it.OfflineOutput == "" {
			t.Errorf("upgraded item missing outputs: %+v", it)
		}
	}
}

type namedQueueEngine struct {
	stubEngine
	name string
}

func (n namedQueueEngine) Name() string { return n.name }

func TestQueueErrorsAndUsage(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("DRAFT_NO_CONFIG", "1")
	t.Setenv("DRAFT_CACHE_DIR", "")

	var out, errb strings.Builder
	for _, argv := range [][]string{
		{"queue"},
		{"queue", "bogus"},
		{"queue", "add"},
		{"queue", "add", "--bad-flag"},
		{"queue", "add", filepath.Join(dir, "missing.pdf")},
		{"queue", "list", "--bad-flag"},
		{"queue", "run", "--bad-flag"},
		{"queue", "run", "--min-battery", "150"},
		{"queue", "run", "--profile", "bogus"},
		{"--profile", "bogus", "paper.pdf"},
	} {
		errb.Reset()
		if code := run(argv, &out, &errb); code != 2 {
			t.Errorf("run(%v) = %d, want 2 (%s)", argv, code, errb.String())
		}
	}

	// Empty directory error on queue add.
	emptyDir := filepath.Join(dir, "empty")
	_ = os.MkdirAll(emptyDir, 0o755)
	if code := run([]string{"queue", "add", emptyDir}, &out, &errb); code != 2 {
		t.Errorf("empty dir code = %d, want 2", code)
	}

	// Corrupt queue JSON file returns exit 1 on add/list/run.
	corrupt := filepath.Join(dir, "corrupt.json")
	_ = os.WriteFile(corrupt, []byte("{bad"), 0o600)
	for _, sub := range [][]string{
		{"queue", "add", "--queue", corrupt, emptyDir},
		{"queue", "list", "--queue", corrupt},
		{"queue", "run", "--queue", corrupt},
	} {
		if code := run(sub, &out, &errb); code != 1 {
			t.Errorf("corrupt %v = %d, want 1", sub, code)
		}
	}

	// defaultQueuePath when CacheDir is empty falls back to HomeDir/.cache/draft/queue.json.
	if got := defaultQueuePath(config.Config{HomeDir: dir}); !strings.HasSuffix(got, filepath.Join(".cache", "draft", "queue.json")) {
		t.Errorf("defaultQueuePath = %q", got)
	}
	// Schema 0 in saved JSON normalises to 1.
	zeroSchema := filepath.Join(dir, "zero.json")
	_ = os.WriteFile(zeroSchema, []byte(`{"items":[{"id":1,"sources":["https://example.com/a.pdf"],"status":"pending"}]}`), 0o600)
	q, err := loadQueue(zeroSchema)
	if err != nil || q.Schema != 1 {
		t.Errorf("loadQueue zero schema = %+v, %v", q, err)
	}

	// loadQueue error on a directory (EISDIR != ErrNotExist).
	if _, err := loadQueue(emptyDir); err == nil {
		t.Error("expected loadQueue on directory to fail")
	}
	if runtime.GOOS != "windows" { // where a folder's mode does not stop a write
		roDir := filepath.Join(dir, "readonly")
		_ = os.MkdirAll(roDir, 0o500)
		t.Cleanup(func() { _ = os.Chmod(roDir, 0o700) })
		if code := run([]string{"queue", "add", "--queue", filepath.Join(roDir, "q.json"), "2604.05018"}, &out, &errb); code != 1 {
			t.Errorf("read-only saveQueue code = %d, want 1", code)
		}
	}
	// Forcing an uninstalled provider fails CheckInstalled with exit 2.
	t.Setenv("PATH", emptyDir)
	if code := run([]string{"queue", "run", "--engine", "grok"}, &out, &errb); code != 2 {
		t.Errorf("uninstalled forced provider code = %d, want 2", code)
	}
	blocker := filepath.Join(dir, "file")
	_ = os.WriteFile(blocker, []byte("x"), 0o600)
	if code := run([]string{"queue", "add", "--queue", filepath.Join(blocker, "q.json"), "2604.05018"}, &out, &errb); code != 1 {
		t.Errorf("unwritable saveQueue code = %d, want 1", code)
	}
	if err := saveQueue(filepath.Join(blocker, "q.json"), queueFile{Schema: 1}); err == nil {
		t.Error("expected saveQueue under regular file parent to fail")
	}
	if _, _, err := resolveQueueDir(blocker); err == nil {
		t.Error("expected resolveQueueDir error on non-directory")
	}

	// Queue run failure when locateSources fails (--offline with remote ID) and when runner emits ErrEvent.
	failQ := filepath.Join(dir, "fail.json")
	_ = saveQueue(failQ, queueFile{Schema: 1, Items: []queueItem{
		{ID: 1, Sources: []string{"2604.05018"}, Status: queuePending},
	}})
	if code := run([]string{"queue", "run", "--queue", failQ, "--offline"}, &out, &errb); code == 0 {
		t.Error("expected non-zero when offline queue item needs remote download or sandbox")
	}
	// Test runOneQueued failure directly with missing source and with failing engine.
	cfg := config.Config{HomeDir: dir, DraftsDir: filepath.Join(dir, "d"), SourcesDir: dir, Engine: "ollama"}
	q1 := queueFile{Schema: 1, Items: []queueItem{{ID: 1, Sources: []string{"missing.txt"}, Status: queuePending}}}
	if _, ok := runOneQueued(t.Context(), cfg, &q1.Items[0], filepath.Join(dir, "q1.json"), &q1, &out, &errb); ok || q1.Items[0].Status != queueFailed {
		t.Errorf("missing source should mark item failed: %+v", q1.Items[0])
	}

	srcFile := filepath.Join(dir, "ok.txt")
	_ = os.WriteFile(srcFile, []byte("no matching quote here"), 0o644)
	origRunner := newQueueRunner
	t.Cleanup(func() { newQueueRunner = origRunner })
	newQueueRunner = func(c config.Config, events chan<- pipeline.Event) *pipeline.Runner {
		return pipeline.NewRunner(c, []engine.Engine{stubEngine{}}, events)
	}
	q2 := queueFile{Schema: 1, Items: []queueItem{{ID: 1, Sources: []string{srcFile}, Status: queuePending}}}
	if code := processQueue(cfg, queueRunOpts{}, filepath.Join(dir, "q2.json"), &q2, &out, &errb); code != 1 || q2.Items[0].Status != queueFailed {
		t.Errorf("failing runner should exit 1 and mark failed: code=%d item=%+v", code, q2.Items[0])
	}
}
