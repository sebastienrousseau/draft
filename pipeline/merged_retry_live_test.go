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

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/frontmatter"
	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/validate"
)

// TestCorpusLiveMergedRetry records a real merged run on authored synthetic
// sources. It replaces the unavailable 2026-12-09 PQC ledger for reproducibility;
// it does not measure an outside corpus or change the default word/retry limits.
func TestCorpusLiveMergedRetry(t *testing.T) {
	if os.Getenv("DRAFT_CORPUS_LIVE") == "" {
		t.Skip("set DRAFT_CORPUS_LIVE=1 for the live merged retry check")
	}
	cfg := config.Load(config.Flags{})
	cfg.HomeDir, cfg.DraftsDir = t.TempDir(), t.TempDir()
	cfg.WriteRetries, cfg.Style = config.DefaultWriteRetries, rules.DefaultStyle()
	cfg.NoFallback, cfg.KeepArtifacts = true, true
	cfg.CacheDir = "" // A live check must not reuse an earlier extraction.
	if dir := os.Getenv("DRAFT_CORPUS_RECORD"); dir != "" {
		cfg.DraftsDir = filepath.Join(dir, "drafts")
	}
	if err := engine.Validate(cfg); err != nil {
		t.Fatal(err)
	}
	chain := engine.ChainFor(cfg, engine.KindWrite)
	if len(chain) == 0 {
		t.Fatal("no writing backend available")
	}
	trace := &mergedLiveTrace{Engine: chain[0]}
	done, failure, logs := drain(t, cfg, []engine.Engine{trace}, Job{Sources: []string{"testdata/merged-retry/routing.txt", "testdata/merged-retry/caching.txt"}})
	record := struct {
		Engine                        string
		MaxWords, Retries, WriteCalls int
		Done                          DoneEvent
		Error                         string
		Logs                          []string
		Calls                         []mergedLiveCall
	}{trace.Name(), cfg.Style.MaxWords, cfg.WriteRetries, trace.writes, done, failure, logs, trace.calls}
	if dir := os.Getenv("DRAFT_CORPUS_RECORD"); dir != "" {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		b, err := json.MarshalIndent(record, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "merged-retry.json"), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, line := range logs {
		t.Log(line)
	}
	if failure != "" {
		t.Fatal(failure)
	}
	body, err := os.ReadFile(done.OutputPath)
	if err != nil {
		t.Fatal(err)
	}
	if words := mergedArticleWords(string(body)); words > rules.MaxWords {
		t.Fatalf("%d words exceeds default cap", words)
	}
	t.Logf("engine=%s write calls=%d retry limit=%d word cap=%d output=%s", trace.Name(), trace.writes, cfg.WriteRetries, cfg.Style.MaxWords, done.OutputPath)
}

type mergedLiveCall struct {
	Kind                engine.Kind
	Prompt, Text, Error string
}
type mergedLiveTrace struct {
	engine.Engine
	writes int
	calls  []mergedLiveCall
}

func (e *mergedLiveTrace) Generate(ctx context.Context, req engine.Request) (engine.Result, error) {
	res, err := e.Engine.Generate(ctx, req)
	if req.Kind == engine.KindWrite {
		e.writes++
	}
	failure := ""
	if err != nil {
		failure = err.Error()
	}
	// Extraction can run concurrently. The fixture has two sections, so use
	// the trace only for writes; the retained ledger records extraction.
	if req.Kind == engine.KindWrite {
		e.calls = append(e.calls, mergedLiveCall{req.Kind, req.Prompt, res.Text, strings.TrimSpace(failure)})
	}
	return res, err
}

func TestMergedLiveWordCapMeasuresProseAndStillRejectsLongArticles(t *testing.T) {
	metadata := "---\ndescription: " + strings.Repeat("metadata ", 3001) + "\n---\n"
	article := "# Title\n\nThe router used seven tokens."
	document := metadata + article
	if got := mergedArticleWords(document); got != validate.WordCount(article) {
		t.Fatalf("metadata changed prose count: %d", got)
	}
	if got := mergedArticleWords(metadata + strings.Repeat("prose ", rules.MaxWords+1)); got <= rules.MaxWords {
		t.Fatalf("overlong prose accepted: %d", got)
	}
}

// The fixture has no bibliography. The generated YAML is metadata, not the
// article whose prose the unchanged house word limit constrains.
func mergedArticleWords(document string) int {
	_, body := frontmatter.Split(document)
	return validate.WordCount(body)
}
