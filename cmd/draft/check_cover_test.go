// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/sebastienrousseau/draft/check"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/refs/resolve"
)

// An OpenAlex key goes to OpenAlex and to no other service, and is in neither
// the report, the log nor a saved answer.
func TestCheckSendsTheOpenAlexKeyToOpenAlexOnly(t *testing.T) {
	const key = "open-secret"
	var keyed, elsewhere atomic.Int32
	transport := answering{}
	for host, f := range services {
		transport[host] = func(r *http.Request) (int, string) {
			sent := r.Header.Get("Authorization") == "Bearer "+key
			if sent && host == "api.openalex.org" {
				keyed.Add(1)
			}
			if host != "api.openalex.org" && r.Header.Get("Authorization") != "" || strings.Contains(r.URL.String(), key) {
				elsewhere.Add(1)
			}
			return f(r)
		}
	}
	path := checkEnv(t, transport)
	t.Setenv("OPENALEX_API_KEY", key)
	var out, errOut bytes.Buffer
	if code := run([]string{"check", "--no-support", path}, &out, &errOut); code != check.ExitFindings {
		t.Fatalf("exit %d\n%s%s", code, out.String(), errOut.String())
	}
	if keyed.Load() == 0 || elsewhere.Load() != 0 {
		t.Errorf("OpenAlex had the key %d times, others or an address %d times", keyed.Load(), elsewhere.Load())
	}
	saved := out.String() + errOut.String()
	err := filepath.WalkDir(os.Getenv("DRAFT_CACHE_DIR"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		saved += p + string(b)
		return err
	})
	if err != nil || strings.Contains(saved, key) {
		t.Errorf("the key was written down (%v)", err)
	}
}

// A Semantic Scholar key goes only to Semantic Scholar: without it the
// service is not asked at all.
func TestCheckSendsTheSemanticScholarKeyToSemanticScholar(t *testing.T) {
	var keyed atomic.Int32
	transport := answering{"api.semanticscholar.org": func(r *http.Request) (int, string) {
		if r.Header.Get("x-api-key") == "s2-key" {
			keyed.Add(1)
		}
		return http.StatusOK, `{"data":[]}`
	}}
	for host, f := range services {
		transport[host] = f
	}
	path := checkEnv(t, transport)
	t.Setenv("SEMANTIC_SCHOLAR_API_KEY", "s2-key")
	var out, errOut bytes.Buffer
	if code := run([]string{"check", "--no-support", path}, &out, &errOut); code != check.ExitFindings {
		t.Fatalf("exit %d\n%s%s", code, out.String(), errOut.String())
	}
	if keyed.Load() == 0 {
		t.Error("Semantic Scholar was not asked with the configured key")
	}
}

// A .bib with no entry in it is refused: vouching for nothing would let the
// check pass every reference unexamined.
func TestCheckRefusesABibWithNoEntries(t *testing.T) {
	path := checkEnv(t, answering{})
	bib := filepath.Join(t.TempDir(), "refs.bib")
	if err := os.WriteFile(bib, []byte("@book{brown99, title={unterminated"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"check", "--offline", "--no-support", "--bib", bib, path}, &out, &errOut); code != check.ExitUsage || !strings.Contains(errOut.String(), "refs.bib") {
		t.Errorf("exit %d: %s", code, errOut.String())
	}
}

// A report that cannot be written is a usage failure, never a clean exit a
// CI job would read as a pass.
func TestCheckFailsWhenTheReportCannotBeWritten(t *testing.T) {
	path := checkEnv(t, answering{})
	for _, format := range []string{"--json", "--fail-on=any"} {
		var errOut bytes.Buffer
		if code := runCheck([]string{"--offline", "--no-support", format, path}, failingWriter{}, &errOut); code != check.ExitUsage || !strings.Contains(errOut.String(), "closed") {
			t.Errorf("%s: exit %d: %s", format, code, errOut.String())
		}
	}
}

// Without --no-support the check asks the edit chain, whose last resort is
// always Ollama, so a check is never left without a model to ask.
func TestCheckSetupAsksTheEditChain(t *testing.T) {
	cfg := config.Config{Engine: config.EngineOllama}
	opts, err := checkSetup(context.Background(), cfg, checkOptions{offline: true})
	if err != nil {
		t.Fatal(err)
	}
	chain, ok := opts.Supporter.(chainSupporter)
	if !ok || len(chain) != 1 || chain[0].Name() != "ollama" {
		t.Errorf("supporter %#v", opts.Supporter)
	}
}

// failingEngine refuses every request, under its own name.
type failingEngine string

func (e failingEngine) Name() string { return string(e) }
func (failingEngine) Generate(context.Context, engine.Request) (engine.Result, error) {
	return engine.Result{}, errors.New("not running")
}

// answerEngine answers every request with the same text.
type answerEngine string

func (answerEngine) Name() string { return "answer" }
func (e answerEngine) Generate(context.Context, engine.Request) (engine.Result, error) {
	return engine.Result{Text: string(e)}, nil
}

func TestChainSupporterFallsThroughToAnEngineThatAnswers(t *testing.T) {
	got, err := chainSupporter{failingEngine("first"), answerEngine("SUPPORTED")}.Support(context.Background(), "a claim", []string{"a passage"})
	if err != nil || got != "SUPPORTED" {
		t.Errorf("Support = %q, %v", got, err)
	}
	// When none answers, every engine's failure is named, so the user can
	// tell which one to start.
	_, err = chainSupporter{failingEngine("first"), failingEngine("second")}.Support(context.Background(), "a claim", nil)
	if err == nil || !strings.Contains(err.Error(), "first: not running") || !strings.Contains(err.Error(), "second: not running") {
		t.Errorf("all failing: %v", err)
	}
}

// The downloader reads a cited work's PDF as text, and passes a failed
// download on rather than reading an error page as the work.
func TestDownloaderReadsAFetchedPDF(t *testing.T) {
	pdfBytes, err := os.ReadFile(filepath.Join("..", "..", "internal", "pdf", "testdata", "three-pages.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	transport := answering{"papers.test": func(r *http.Request) (int, string) {
		if r.URL.Path == "/paper.pdf" {
			return http.StatusOK, string(pdfBytes)
		}
		return http.StatusInternalServerError, ""
	}}
	get := downloader(&resolve.Fetcher{Client: &http.Client{Transport: transport}, Attempts: 1})
	text, err := get(context.Background(), "https://papers.test/paper.pdf")
	if err != nil || !strings.Contains(text, "The router reached an accuracy of 0.82") {
		t.Errorf("text %q, %v", text, err)
	}
	if text, err := get(context.Background(), "https://papers.test/broken.pdf"); err == nil || text != "" {
		t.Errorf("a failed download read as %q, %v", text, err)
	}
}
