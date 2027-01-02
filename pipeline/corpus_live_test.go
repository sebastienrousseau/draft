// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
)

// Live recall measurement against the grounding corpus.
//
// claims.TestTheCorpusKeepsAndDropsWhatItSays pins the *gate* using recorded model output, so
// it catches a change to verification. It cannot catch the other half of the
// risk: a reworded extraction prompt that quietly makes the model return
// fewer usable claims. Nothing about that is visible in a diff, and the cost
// only shows up as thinner articles weeks later.
//
// This asks a real backend to extract from the same corpus sources and
// compares what survives against baseline-live.json — a recording of what a
// known-good prompt achieved on the same sources.
//
// It deliberately does NOT compare against the `verified` counts in
// corpus.json. Those describe crafted extractions (paraphrases, invented
// numbers, invalid schema) recorded to pin the gate; a real model given the
// same source produces good output and verifies more, so that comparison
// measures nothing. Getting this wrong once produced a cheerful "189% recall".
//
// It is a measurement, not a gate: model output is not deterministic and
// baselines drift as models change, so a tight threshold would fire on noise.
// It fails only on a collapse — see recallCollapseRatio — which is the shape a
// bad prompt edit actually has.
//
//	DRAFT_CORPUS_LIVE=1 make corpus-live
//
// Skipped by default: it costs one model call per case and needs a backend.
const (
	corpusDir = "../claims/testdata/corpus"
	// A prompt edit that halves recall is a regression whatever the noise.
	recallCollapseRatio = 0.5
)

func TestCorpusLiveRecall(t *testing.T) {
	if os.Getenv("DRAFT_CORPUS_LIVE") == "" {
		t.Skip("set DRAFT_CORPUS_LIVE=1 to measure live recall (costs one model call per case)")
	}

	cases := loadCorpusManifest(t)
	cfg := config.Load(config.Flags{})
	if err := engine.Validate(cfg); err != nil {
		t.Fatalf("engine configuration: %v", err)
	}
	chain := engine.ChainFor(cfg, engine.KindExtract)
	if len(chain) == 0 {
		t.Skip("no extraction backend available")
	}
	backend := chain[0]
	t.Logf("extracting with %s (%s)", backend.Name(), engine.ResolveModel(cfg, backend))

	baselineFile := liveBaselineFile(backend.Name())
	baseline := loadLiveBaseline(t, baselineFile)
	if baseline == nil {
		t.Logf("no %s; this run will report counts without comparing", baselineFile)
	}

	var liveTotal, baselineTotal int
	// Input tokens are logged so the cost of a prompt change is measured
	// with its recall: datamarking adds a mark to every gap in the source.
	var usage engine.Usage
	for _, tc := range cases {
		source, err := os.ReadFile(filepath.Join(corpusDir, tc.Name+".source.md"))
		if err != nil {
			t.Fatalf("case %s: %v", tc.Name, err)
		}

		// The same request the pipeline sends this backend, schema and all,
		// so the run measures the extraction a real draft gets.
		x := newExtraction(string(source), backend, cfg)
		res, err := backend.Generate(context.Background(), x.Request)
		if err != nil {
			t.Fatalf("case %s: extraction failed: %v", tc.Name, err)
		}

		usage.Add(res.Usage)
		records, dropped := claims.Parse(x.claims(res.Text), string(source))
		liveTotal += len(records)

		want, known := baseline[tc.Name]
		baselineTotal += want
		status := "  "
		if known && len(records) < want {
			status = "! "
		}
		t.Logf("%s%-30s live %d verified / %d dropped   baseline %d",
			status, tc.Name, len(records), dropped, want)
	}

	t.Logf("input tokens: %d (reported by the backend: %v)", usage.InputTokens, usage.Reported)

	if baselineTotal == 0 {
		t.Logf("live extraction produced %d verified claim(s); record them in "+
			"%s to make future runs comparable", liveTotal, baselineFile)
		return
	}

	ratio := float64(liveTotal) / float64(baselineTotal)
	t.Logf("live recall: %d verified against a baseline of %d (%.0f%%)",
		liveTotal, baselineTotal, ratio*100)

	if ratio < recallCollapseRatio {
		t.Errorf("live recall collapsed to %.0f%% of the baseline. A prompt or "+
			"model change has cost most of the extractable claims; compare "+
			"prompt.Claim against the version that produced %s "+
			"(engine %s, recorded then).", ratio*100, baselineFile, backend.Name())
	}
}

// liveBaselineFile names the baseline recorded for an engine. A baseline is
// only comparable with the engine that produced it: an 8 GiB local model
// measured against claude's counts would hide its own collapse in the gap
// between the two. claude's baseline keeps the original name.
func liveBaselineFile(engineName string) string {
	if engineName == "claude" {
		return "baseline-live.json"
	}
	return "baseline-live-" + engineName + ".json"
}

// loadLiveBaseline reads the recorded live counts, or nil when there are none.
func loadLiveBaseline(t *testing.T, name string) map[string]int {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(corpusDir, name))
	if err != nil {
		return nil
	}
	var b struct {
		Cases map[string]int `json:"cases"`
	}
	if err := json.Unmarshal(data, &b); err != nil {
		t.Fatalf("parsing %s: %v", name, err)
	}
	return b.Cases
}

// corpusEntry mirrors the manifest claims/corpus_test.go reads. It is
// duplicated rather than exported: the manifest is test data, and giving it a
// public Go type would make a fixture format part of the library's API.
type corpusEntry struct {
	Name     string `json:"name"`
	Verified int    `json:"verified"`
}

func loadCorpusManifest(t *testing.T) []corpusEntry {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(corpusDir, "corpus.json"))
	if err != nil {
		t.Fatalf("reading the corpus manifest: %v", err)
	}
	var m struct {
		Cases []corpusEntry `json:"cases"`
	}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("parsing the corpus manifest: %v", err)
	}
	return m.Cases
}

func TestLiveBaselineIsPerEngine(t *testing.T) {
	for engineName, want := range map[string]string{
		"claude": "baseline-live.json",
		"ollama": "baseline-live-ollama.json",
		"codex":  "baseline-live-codex.json",
	} {
		if got := liveBaselineFile(engineName); got != want {
			t.Errorf("liveBaselineFile(%q) = %q, want %q", engineName, got, want)
		}
	}
	// Every recorded baseline parses and names only cases the corpus has.
	cases := map[string]bool{}
	for _, tc := range loadCorpusManifest(t) {
		cases[tc.Name] = true
	}
	for _, name := range []string{"baseline-live.json", "baseline-live-ollama.json"} {
		for c := range loadLiveBaseline(t, name) {
			if !cases[c] {
				t.Errorf("%s names %s, which is not in the corpus", name, c)
			}
		}
	}
}

// A corpus case referenced by the live harness but missing from disk would
// make the measurement quietly incomplete.
func TestCorpusManifestMatchesDisk(t *testing.T) {
	for _, tc := range loadCorpusManifest(t) {
		for _, suffix := range []string{".source.md", ".extraction.md"} {
			if _, err := os.Stat(filepath.Join(corpusDir, tc.Name+suffix)); err != nil {
				t.Errorf("manifest names %s but %s is missing", tc.Name, suffix)
			}
		}
	}
	entries, err := os.ReadDir(corpusDir)
	if err != nil {
		t.Fatal(err)
	}
	var sources int
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".source.md") {
			sources++
		}
	}
	if got := len(loadCorpusManifest(t)); sources != got {
		t.Errorf("%d source files on disk but %d cases in the manifest; "+
			"a case was added without being registered", sources, got)
	}
}
