// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	bench "github.com/sebastienrousseau/draft/bench/check"
	nativecheck "github.com/sebastienrousseau/draft/check"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func file(t *testing.T, path string, data []byte) string {
	t.Helper()
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
func fixtureCatalogue(t *testing.T) (settings, string) {
	t.Helper()
	dir := t.TempDir()
	inputs := filepath.Join(dir, "inputs")
	if err := os.Mkdir(inputs, 0700); err != nil {
		t.Fatal(err)
	}
	revision := strings.Repeat("a", 40)
	resource := func(name, data string) bench.Resource {
		sum := fmt.Sprintf("%x", sha256.Sum256([]byte(data)))
		file(t, filepath.Join(inputs, sum+".bin"), []byte(data))
		return bench.Resource{URL: "https://example.org/" + revision + "/" + name, SHA256: sum}
	}
	source := bench.Source{Name: "support", Revision: revision, Format: "citecheck-support", Licence: "MIT", Scope: "authored adapter fixture", Attribution: "authored test", Data: resource("data", `{"statement":"The router used 7 tokens.","quote":"The router used 7 tokens.","label":1}`), Permission: resource("permission", "MIT fixture permission")}
	blocked := source
	blocked.Name = "blocked"
	blocked.Blocked = "no permission"
	data, err := json.Marshal([]bench.Source{source, blocked})
	if err != nil {
		t.Fatal(err)
	}
	path := file(t, filepath.Join(dir, "sources.json"), data)
	return settings{sources: path, cache: dir, limit: 1}, dir
}
func invoke(args ...string) (int, string, string) {
	var out, err bytes.Buffer
	code := run(context.Background(), args, &out, &err)
	return code, out.String(), err.String()
}
func TestPrepareAndRunUsePinnedInputsAndPreserveBlockedSources(t *testing.T) {
	o, dir := fixtureCatalogue(t)
	manifest := filepath.Join(dir, "cases.jsonl")
	if code, _, err := invoke("prepare", "-sources", o.sources, "-cache", dir, "-out", manifest); code != 0 || !strings.Contains(err, "blocked") {
		t.Fatal(code, err)
	}
	cases, err := readFile(manifest)
	if err != nil || strings.Contains(string(cases), "The router") {
		t.Fatal("source text redistributed", err)
	}
	if code, out, err := invoke("run", "-registry", "live", "-cases", manifest, "-cache", dir); code != 0 || !strings.Contains(out, "true_negative") {
		t.Fatal(code, out, err)
	}
	if _, err := prepare(context.Background(), settings{sources: o.sources, cache: dir, limit: -1}, &bytes.Buffer{}); err == nil {
		t.Fatal("negative sample")
	}
	var catalog []bench.Source
	raw, _ := readFile(o.sources)
	if err := json.Unmarshal(raw, &catalog); err != nil {
		t.Fatal(err)
	}
	raw, _ = json.Marshal(catalog[1:])
	file(t, o.sources, raw)
	if _, err := prepare(context.Background(), o, &bytes.Buffer{}); err == nil {
		t.Fatal("empty campaign")
	}
}
func TestCLIReportsInvalidArgumentsAndUnavailableInputs(t *testing.T) {
	for _, args := range [][]string{nil, {"run", "-unknown"}, {"run", "extra"}, {"run", "-timeout", "0s"}, {"run", "-timeout", "46m"}, {"unknown"}, {"run", "-registry", "unknown"}, {"run", "-backend", "unknown"}, {"run", "-cases", "missing"}} {
		if code, _, _ := invoke(args...); code == 0 {
			t.Fatal(args)
		}
	}
	if code, _, _ := invoke("run", "-help"); code != 0 {
		t.Fatal(code)
	}
	dir := t.TempDir()
	bad := file(t, filepath.Join(dir, "bad.jsonl"), []byte("bad"))
	if code, _, _ := invoke("run", "-cases", bad); code == 0 {
		t.Fatal("bad cases")
	}
	if _, err := prepare(context.Background(), settings{sources: "missing"}, &bytes.Buffer{}); err == nil {
		t.Fatal("missing catalogue")
	}
	if _, err := prepare(context.Background(), settings{sources: bad}, &bytes.Buffer{}); err == nil {
		t.Fatal("bad catalogue")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := prepare(ctx, settings{}, &bytes.Buffer{}); err == nil {
		t.Fatal("cancelled preparation")
	}
	if _, err := measure(ctx, settings{registry: "synthetic", backend: "verbatim"}); err == nil {
		t.Fatal("cancelled measurement")
	}
	if _, err := registry(settings{registry: "live"}, bench.Synthetic()[:1]); err == nil {
		t.Fatal("synthetic reference sent outside")
	}
	if _, err := registry(settings{registry: "synthetic"}, []bench.Case{{Source: "external@1"}}); err == nil {
		t.Fatal("external gold measured on synthetic registry")
	}
	external := []bench.Case{{Source: "external@1"}}
	if _, err := registry(settings{registry: "live", record: true}, external); err == nil || !strings.Contains(err.Error(), "-record needs -openalex") {
		t.Fatalf("recording with nowhere to record: %v", err)
	}
	if _, err := registry(settings{registry: "synthetic", openAlex: t.TempDir()}, bench.Synthetic()[:1]); err == nil || !strings.Contains(err.Error(), "-registry live") {
		t.Fatalf("OpenAlex recordings on the synthetic registry: %v", err)
	}
	options, err := registry(settings{registry: "live", openAlex: t.TempDir()}, external)
	if err != nil {
		t.Fatal(err)
	}
	asked := 0
	for _, l := range options.Lookups {
		if _, ok := l.(*resolve.OpenAlex); !ok {
			continue // the others would reach their registries
		}
		asked++
		_, _, err = l.Find(context.Background(), refs.Reference{DOI: "10.1234/x"})
		if err == nil || !strings.Contains(err.Error(), "not recorded") {
			t.Fatalf("a live run with -openalex reached past its recordings: %v", err)
		}
	}
	if asked != 1 {
		t.Fatalf("%d OpenAlex lookups, want 1", asked)
	}
}
func TestCLIComparisonRejectsRealPredictionRegression(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer
	if run(context.Background(), []string{"run"}, &out, &bytes.Buffer{}) != 0 {
		t.Fatal("measurement")
	}
	baseline := file(t, filepath.Join(dir, "baseline.json"), out.Bytes())
	current := file(t, filepath.Join(dir, "current.json"), out.Bytes())
	if code, _, err := invoke("compare", "-baseline", baseline, "-current", current); code != 0 {
		t.Fatal(code, err)
	}
	var report bench.SuiteReport
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	options := bench.SyntheticOptions()
	options.DOIExists = func(context.Context, string) (bool, error) { return true, nil }
	report, err := bench.Run(context.Background(), bench.Synthetic(), options, nil, report.Backend)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(report)
	file(t, current, raw)
	if code, _, _ := invoke("compare", "-baseline", baseline, "-current", current); code == 0 {
		t.Fatal("regression accepted")
	}
	if err := compare(settings{baseline: "missing"}); err == nil {
		t.Fatal("missing baseline")
	}
	if err := compare(settings{baseline: baseline, current: "missing"}); err == nil {
		t.Fatal("missing current")
	}
	for _, raw := range []string{"{", "{} {}", `{"unknown":1}`} {
		file(t, current, []byte(raw))
		if _, err := readReport(current); err == nil {
			t.Fatal(raw)
		}
	}
	report.Tasks[bench.Fabrication] = bench.TaskReport{Report: bench.Report{Overall: bench.Metrics{Precision: bench.Estimate{Value: math.NaN()}}}}
	if _, err := encodeReport(report); err == nil {
		t.Fatal("nonfinite report encoded")
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }
func TestCommandIOAndMainFailures(t *testing.T) {
	if run(context.Background(), []string{"run"}, brokenWriter{}, &bytes.Buffer{}) == 0 {
		t.Fatal("write failure")
	}
	dir := t.TempDir()
	large := filepath.Join(dir, "large")
	f, err := os.Create(large)
	if err != nil {
		t.Fatal(err)
	}
	if err = f.Truncate(33 << 20); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := readFile(large); err == nil {
		t.Fatal("unbounded input")
	}
	if _, err := readFile(dir); err == nil {
		t.Fatal("directory accepted")
	}
	if err := writeOutput(&bytes.Buffer{}, dir, []byte("x")); err == nil {
		t.Fatal("failed atomic output")
	}
	original, args := exit, os.Args
	t.Cleanup(func() { exit = original; os.Args = args })
	code := -1
	exit = func(c int) { code = c }
	os.Args = []string{"draftbench", "unknown"}
	main()
	if code != 1 {
		t.Fatal(code)
	}
}
func TestExplicitBackendNeverFallsBack(t *testing.T) {
	var options nativecheck.Options
	for _, name := range []string{"", "auto", "unknown"} {
		if _, err := setSupporter(&options, name); err == nil {
			t.Fatal(name)
		}
	}
	t.Setenv("DRAFT_MODEL_SESSION", "")
	t.Setenv("DRAFT_EXTRACT_ENGINE", "")
	t.Setenv("DRAFT_WRITE_ENGINE", "")
	if name, err := setSupporter(&options, "ollama"); err != nil || !strings.Contains(name, "ollama/") {
		t.Fatal(name, err)
	}
	t.Setenv("PATH", t.TempDir())
	if _, err := setSupporter(&options, "codex"); err == nil {
		t.Fatal("missing provider")
	}
	// Provider construction requires only a registered executable. No generation
	// is performed by this test, so it never invokes credentials or a real model.
	executable := filepath.Join(t.TempDir(), "codex")
	if err := os.WriteFile(executable, []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	file(t, executable+".exe", []byte("not executed"))
	t.Setenv("PATH", filepath.Dir(executable))
	t.Setenv("DRAFT_MODEL_SESSION", "test-model")
	if name, err := setSupporter(&options, "codex"); err != nil || name != "codex/test-model" {
		t.Fatal(name, err)
	}
	t.Setenv("DRAFT_MODEL_SESSION", "")
	if name, err := setSupporter(&options, "codex"); err != nil || name != "codex/session-default" {
		t.Fatal(name, err)
	}

	corpusDir := filepath.Join("..", "..", "claims", "testdata", "corpus")
	if code, out, errStr := invoke("grounding", "-cases", corpusDir); code != 0 || !strings.Contains(out, "draft.grounding-leaderboard/v1") || !strings.Contains(out, "No model ran") {
		t.Fatalf("draftbench grounding failed (%d): %s\n%s", code, out, errStr)
	}
	if _, err := measureGrounding(settings{}); err == nil {
		t.Fatal("expected missing relative corpus error from cmd/draftbench working directory")
	}
}
