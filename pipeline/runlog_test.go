// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/sebastienrousseau/draft/engine"
)

// readRunLog parses every line of the one run log matching pattern under dir.
func readRunLog(t *testing.T, dir, pattern string) (string, []map[string]any) {
	t.Helper()
	paths, _ := filepath.Glob(filepath.Join(dir, "*", pattern))
	if len(paths) != 1 {
		t.Fatalf("run logs matching %s: %v, want one", pattern, paths)
	}
	f, err := os.Open(paths[0])
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var lines []map[string]any
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var rec map[string]any
		if err := json.Unmarshal(sc.Bytes(), &rec); err != nil {
			t.Fatalf("line %q is not JSON: %v", sc.Text(), err)
		}
		lines = append(lines, rec)
	}
	return paths[0], lines
}

func withMsg(lines []map[string]any, msg string) []map[string]any {
	var out []map[string]any
	for _, l := range lines {
		if l["msg"] == msg {
			out = append(out, l)
		}
	}
	return out
}

func TestRunLogRecordsEachPhase(t *testing.T) {
	cfg := testConfig(t)
	done, errText, _ := drain(t, cfg, []engine.Engine{okEngine("fake")}, Job{Sources: []string{writeSource(t)}})
	if errText != "" {
		t.Fatal(errText)
	}
	path, lines := readRunLog(t, filepath.Join(cfg.DraftsDir, "*"), "*-run.jsonl")
	stem := strings.TrimSuffix(filepath.Base(done.OutputPath), "-final.md")
	if filepath.Base(path) != stem+"-run.jsonl" {
		t.Errorf("run log %s does not share the set's stem %s", path, stem)
	}
	phases := withMsg(lines, "phase")
	if len(phases) != NumPhases {
		t.Fatalf("%d phase lines, want %d: %v", len(phases), NumPhases, phases)
	}
	for i, p := range phases {
		if p["draft.phase"] != phaseKeys[i] || p["draft.phase.status"] != "done" || p["draft.engine"] != "fake" {
			t.Errorf("phase line %d = %v", i, p)
		}
		if d, ok := p["duration_ms"].(float64); !ok || d < 0 {
			t.Errorf("phase line %d has no duration: %v", i, p)
		}
	}
	end := withMsg(lines, "run.end")
	if len(end) != 1 || end[0]["draft.outcome"] != "done" || end[0]["draft.words"] != float64(done.Words) {
		t.Errorf("run.end = %v, want one done line with %d words", end, done.Words)
	}
}

// The log is meant to travel with a bug report, so nothing from the
// documents, the claims or the article may reach it.
func TestRunLogHoldsNoDocumentText(t *testing.T) {
	cfg := testConfig(t)
	drain(t, cfg, []engine.Engine{okEngine("fake")}, Job{Sources: []string{writeSource(t)}})
	path, _ := readRunLog(t, filepath.Join(cfg.DraftsDir, "*"), "*-run.jsonl")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	log := strings.ToLower(string(raw))
	for _, text := range []string{source, extractionResponse, validArticle(".")} {
		words := strings.Fields(strings.ToLower(text))
		for i := 0; i+3 <= len(words); i++ {
			if w := strings.Join(words[i:i+3], " "); strings.Contains(log, w) {
				t.Errorf("run log holds document text %q", w)
			}
		}
	}
}

// A failed run is the one most worth a log, and it may hold the engine
// names a user did not mean to share, so it is private like the raw output.
func TestRunLogOnFailure(t *testing.T) {
	cfg := testConfig(t)
	failing := &fakeEngine{name: "fake", errOnWrite: 1, writer: func(int) (string, bool) { return validArticle("."), false }}
	_, errText, _ := drain(t, cfg, []engine.Engine{failing}, Job{Sources: []string{writeSource(t)}})
	if errText == "" {
		t.Fatal("the run should have failed")
	}
	path, lines := readRunLog(t, cfg.DraftsDir, "*-failed-run.jsonl")
	if runtime.GOOS != "windows" {
		if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0o600 {
			t.Errorf("failed run log mode = %v, %v; want 0600", fi.Mode().Perm(), err)
		}
	}
	end := withMsg(lines, "run.end")
	if len(end) != 1 || end[0]["draft.outcome"] != "failed" {
		t.Errorf("run.end = %v, want one failed line", end)
	}
	if strings.Contains(strings.ToLower(errText), "write call failed") {
		raw, _ := os.ReadFile(path)
		if strings.Contains(string(raw), "write call failed") {
			t.Error("the failure's message reached the log; only its class may")
		}
	}
}

// A run that fails before its day folder exists leaves no log, as it
// leaves nothing else.
func TestRunLogNotWrittenWithoutAFolder(t *testing.T) {
	cfg := testConfig(t)
	drain(t, cfg, []engine.Engine{okEngine("fake")}, Job{})
	if logs, _ := filepath.Glob(filepath.Join(cfg.DraftsDir, "*", "*run.jsonl")); len(logs) != 0 {
		t.Errorf("run logs = %v, want none", logs)
	}
}

func TestRunLogRecordsAFailoverByClass(t *testing.T) {
	cfg := testConfig(t)
	signedOut := &fakeEngine{name: "primary", failAll: &engine.HTTPError{Engine: "primary", StatusCode: http.StatusUnauthorized}}
	drain(t, cfg, []engine.Engine{signedOut, okEngine("fallback")}, Job{Sources: []string{writeSource(t)}})
	_, lines := readRunLog(t, filepath.Join(cfg.DraftsDir, "*"), "*-run.jsonl")
	fails := withMsg(lines, "engine.failure")
	if len(fails) == 0 || fails[0]["draft.engine"] != "primary" || fails[0]["error.type"] != "auth" {
		t.Errorf("engine.failure = %v, want primary with error.type auth", fails)
	}
	switches := withMsg(lines, "engine.switch")
	if len(switches) == 0 || switches[len(switches)-1]["draft.engine"] != "fallback" {
		t.Errorf("engine.switch = %v, want a switch to fallback", switches)
	}
}

func TestErrorType(t *testing.T) {
	for c, want := range map[engine.Class]string{
		engine.Unclassified: "unclassified", engine.Transient: "transient",
		engine.RateLimited: "rate_limited", engine.Auth: "auth", engine.Refused: "refused",
		engine.ModelMissing: "model_missing",
	} {
		if got := errorType(c); got != want {
			t.Errorf("errorType(%v) = %q, want %q", c, got, want)
		}
	}
}

// A Runner used outside Run, as some tests and callers do, has no log.
func TestRunLogIsNilSafe(t *testing.T) {
	var l *runLog
	l.phase(0, "done", 0, "x")
	l.engine("x")
	l.failure("x", engine.Auth)
	l.end("done", 0, endFacts{})
	if l.bytes() != nil {
		t.Error("a nil run log has bytes")
	}
}

// blipOnce fails its first call with a 503, then answers as inner does.
type blipOnce struct {
	*fakeEngine
	blipped atomic.Bool
}

func (b *blipOnce) Generate(ctx context.Context, req engine.Request) (engine.Result, error) {
	if b.blipped.CompareAndSwap(false, true) {
		return engine.Result{}, &engine.HTTPError{Engine: b.name, StatusCode: http.StatusServiceUnavailable}
	}
	return b.fakeEngine.Generate(ctx, req)
}

// A retried failure is logged too, though the engine is kept.
func TestRunLogRecordsARetriedFailure(t *testing.T) {
	recordWaits(t, nil)
	cfg := testConfig(t)
	drain(t, cfg, []engine.Engine{&blipOnce{fakeEngine: okEngine("fake")}}, Job{Sources: []string{writeSource(t)}})
	_, lines := readRunLog(t, filepath.Join(cfg.DraftsDir, "*"), "*-run.jsonl")
	fails := withMsg(lines, "engine.failure")
	if len(fails) != 1 || fails[0]["error.type"] != "transient" {
		t.Errorf("engine.failure = %v, want one transient", fails)
	}
}

// Saving the log cannot fail the job; it says why it could not.
func TestRunLogSaveFailuresWarn(t *testing.T) {
	events := make(chan Event, 8)
	r := NewRunner(testConfig(t), []engine.Engine{okEngine("fake")}, events)
	r.runLog = newRunLog()
	missing := filepath.Join(t.TempDir(), "gone")
	r.stem = "x"
	r.saveRunLog(missing)
	r.outputDir = missing
	r.saveFailedRunLog()
	close(events)
	var warns int
	for e := range events {
		if w, ok := e.(WarnEvent); ok && strings.Contains(string(w), "could not save") {
			warns++
		}
	}
	if warns != 2 {
		t.Errorf("%d warnings, want 2", warns)
	}
}
