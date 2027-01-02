// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/frontmatter"
)

// fakeEngine is a deterministic stand-in for a real backend, so the pipeline's
// orchestration is exercised without any LLM call. It is safe for the concurrent
// extraction calls the pipeline makes.
type fakeEngine struct {
	name             string
	failAll          error
	errOnWrite       int    // if >0, the Nth write call returns an error
	failExtractAfter int    // if >0, extract calls beyond this count return an error
	editResponse     string // returned for KindEdit (defaults to "[]")
	extractResponse  string // returned for KindExtract (defaults to extractionResponse)
	failEdit         bool   // if true, KindEdit calls return an error
	onEdit           func() // if set, called on each KindEdit call
	writer           func(call int) (string, bool)

	mu              sync.Mutex
	writeCalls      int
	extractCalls    int
	lastWritePred   int    // NumPredict seen on the most recent write call
	lastEditPrompt  string // prompt seen on the most recent edit call
	lastWritePrompt string // prompt seen on the most recent write call
}

func (f *fakeEngine) Name() string { return f.name }

func (f *fakeEngine) Generate(_ context.Context, req engine.Request) (engine.Result, error) {
	if f.failAll != nil {
		return engine.Result{}, f.failAll
	}
	switch req.Kind {
	case engine.KindExtract:
		f.mu.Lock()
		f.extractCalls++
		n := f.extractCalls
		f.mu.Unlock()
		if f.failExtractAfter > 0 && n > f.failExtractAfter {
			return engine.Result{}, errors.New("extract call failed")
		}
		if f.extractResponse != "" {
			return engine.Result{Text: f.extractResponse}, nil
		}
		return engine.Result{Text: extractionResponse}, nil
	case engine.KindEdit:
		f.mu.Lock()
		f.lastEditPrompt = req.Prompt
		f.mu.Unlock()
		if f.onEdit != nil {
			f.onEdit()
		}
		if f.failEdit {
			return engine.Result{}, errors.New("edit failed")
		}
		if f.editResponse == "" {
			return engine.Result{Text: "[]", Usage: engine.Usage{InputTokens: 10, OutputTokens: 2, Reported: true}}, nil
		}
		return engine.Result{Text: f.editResponse, Usage: engine.Usage{InputTokens: 10, OutputTokens: 5, Reported: true}}, nil
	default:
		f.mu.Lock()
		f.writeCalls++
		n := f.writeCalls
		f.lastWritePred = req.NumPredict
		f.lastWritePrompt = req.Prompt
		f.mu.Unlock()
		if f.errOnWrite > 0 && n == f.errOnWrite {
			return engine.Result{}, errors.New("write call failed")
		}
		text, truncated := f.writer(n)
		return engine.Result{Text: text, Truncated: truncated}, nil
	}
}

var errTest = errors.New("boom")

const source = "The system reached a score of 0.82 on the test set. It used 5x fewer samples than before."

const extractionResponse = `CLAIM: The system reached a score of 0.82 on the test set
SOURCE_QUOTE: "reached a score of 0.82 on the test set"
TYPE: metric
STRENGTH: demonstrated
---`

func validArticle(suffix string) string {
	body := readableProse(54, "The grounded result stands on its own")
	return "# The Result That Holds\n\n" +
		"**A single number tells the story.**\n\n" +
		"<!-- lead-start -->\n" +
		`<aside class="post-lead" aria-label="Article summary">` + "\n" +
		`<p class="post-lead-tldr"><strong>TL;DR.</strong> A grounded look.</p>` + "\n" +
		"</aside>\n<!-- lead-end -->\n\n" +
		"> **Executive Summary**\n>\n> - The system reached a score on the test set.\n\n" +
		"## What the result shows\n\n" + body + suffix
}

// readableProse is n sentences, each lead followed by made-up lowercase
// words of its own, in paragraphs of four with a "### " subheading every six
// paragraphs: the article skeleton's Reader View shape. The made-up words
// keep paragraphs from reading as duplicates, and state no number or name.
// The last paragraph of 54 sentences has two, so a suffix of two more stays
// within the limit.
func readableProse(n int, lead string) string {
	var b strings.Builder
	for i := range n {
		switch {
		case i > 0 && i%24 == 0:
			b.WriteString("\n\n### " + []string{"", "A closer look", "What remains", "Further on"}[i/24%4] + "\n\n")
		case i > 0 && i%4 == 0:
			b.WriteString("\n\n")
		}
		b.WriteString(lead)
		for j := range 3 {
			k := i*3 + j
			b.WriteString(" " + string(rune('a'+k%26)) + string(rune('a'+k/26%26)) + "ve")
		}
		b.WriteString(". ")
	}
	return b.String()
}

func testConfig(t *testing.T) config.Config {
	t.Helper()
	dir := t.TempDir()
	// Whole-article writing: these tests fake one writing call per draft,
	// and sections_test.go covers the sectioned mode an "ollama" fake
	// would otherwise select.
	return config.Config{WriteRetries: 0, MaxContinue: 3, HomeDir: dir, DraftsDir: dir, WriteMode: "whole"}
}

func writeSource(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "source.txt")
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func drain(t *testing.T, cfg config.Config, engines []engine.Engine, job Job) (DoneEvent, string, []string) {
	t.Helper()
	events := make(chan Event, 512)
	done := make(chan struct{})
	var result DoneEvent
	var errText string
	var logs []string
	go func() {
		for e := range events {
			switch ev := e.(type) {
			case DoneEvent:
				result = ev
			case ErrEvent:
				errText = string(ev)
			case LogEvent:
				logs = append(logs, string(ev))
			case WarnEvent:
				// Warnings are progress lines too, just severity-tagged, so
				// they belong in the same slice the assertions read.
				logs = append(logs, string(ev))
			}
		}
		close(done)
	}()
	NewRunner(cfg, engines, events).Run(context.Background(), job)
	close(events)
	<-done
	return result, errText, logs
}

func okEngine(name string) *fakeEngine {
	return &fakeEngine{name: name, writer: func(int) (string, bool) { return validArticle("."), false }}
}

func TestRunHappyPathAndCleanup(t *testing.T) {
	cfg := testConfig(t)
	done, errText, _ := drain(t, cfg, []engine.Engine{okEngine("fake")}, Job{Sources: []string{writeSource(t)}})
	if errText != "" {
		t.Fatalf("unexpected error: %s", errText)
	}
	if done.OutputPath == "" || done.Engine != "fake" {
		t.Fatalf("bad done event: %+v", done)
	}
	if _, err := os.Stat(done.OutputPath); err != nil {
		t.Errorf("output file missing: %v", err)
	}
	// Ledger scratch file must be cleaned up by default.
	if ledgers, _ := filepath.Glob(filepath.Join(cfg.DraftsDir, "*", "*-verified-claim-ledger.md")); len(ledgers) != 0 {
		t.Errorf("ledger should have been cleaned up, found: %v", ledgers)
	}
}

// The write prompt asks for a range ending below the hard word limit, so a
// model that overshoots its target still lands inside the limit the
// validator enforces. One claim gives a 500-650 word budget. It begins at the
// middle of that range, as a model mostly ends short of what it is asked for.
func TestRunAsksForLessThanTheHardWordLimit(t *testing.T) {
	cfg := testConfig(t)
	eng := okEngine("fake")
	if _, errText, _ := drain(t, cfg, []engine.Engine{eng}, Job{Sources: []string{writeSource(t)}}); errText != "" {
		t.Fatalf("an article inside the hard limit must pass: %s", errText)
	}
	if !strings.Contains(eng.lastWritePrompt, "between 542 and 585 words") {
		t.Errorf("write prompt should aim below the 650-word limit:\n%s", eng.lastWritePrompt)
	}
}

func TestRunSavesDayFolderSet(t *testing.T) {
	cfg := testConfig(t)
	done, errText, _ := drain(t, cfg, []engine.Engine{okEngine("fake")}, Job{Sources: []string{writeSource(t)}})
	if errText != "" {
		t.Fatalf("unexpected error: %s", errText)
	}

	// The final document lands in final/, with body and yaml siblings in
	// source/ and yaml/ under the same dated directory.
	dayDir := filepath.Dir(filepath.Dir(done.OutputPath))
	if got := filepath.Base(filepath.Dir(done.OutputPath)); got != "final" {
		t.Fatalf("output should be in final/, got %s (%s)", got, done.OutputPath)
	}
	stem := strings.TrimSuffix(filepath.Base(done.OutputPath), "-final.md")
	if _, err := os.Stat(filepath.Join(dayDir, "source", stem+"-body.md")); err != nil {
		t.Errorf("body file missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dayDir, "yaml", stem+"-frontmatter.yaml")); err != nil {
		t.Errorf("frontmatter file missing: %v", err)
	}

	// A second run with the same title must bump the whole trio as a set:
	// pre-existing files in ANY of the three folders may not desync the names.
	done2, errText2, _ := drain(t, cfg, []engine.Engine{okEngine("fake")}, Job{Sources: []string{writeSource(t)}})
	if errText2 != "" {
		t.Fatalf("second run failed: %s", errText2)
	}
	stem2 := strings.TrimSuffix(filepath.Base(done2.OutputPath), "-final.md")
	if stem2 == stem {
		t.Fatalf("second run reused the same stem %q", stem)
	}
	if _, err := os.Stat(filepath.Join(dayDir, "source", stem2+"-body.md")); err != nil {
		t.Errorf("second body file missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dayDir, "yaml", stem2+"-frontmatter.yaml")); err != nil {
		t.Errorf("second frontmatter file missing: %v", err)
	}
}

func TestRunKeepsArtifacts(t *testing.T) {
	cfg := testConfig(t)
	cfg.KeepArtifacts = true
	drain(t, cfg, []engine.Engine{okEngine("fake")}, Job{Sources: []string{writeSource(t)}})
	if ledgers, _ := filepath.Glob(filepath.Join(cfg.DraftsDir, "*", "*-verified-claim-ledger.md")); len(ledgers) == 0 {
		t.Error("ledger should be kept with --keep-artifacts")
	}
}

func TestRunContinuesPastTruncation(t *testing.T) {
	cfg := testConfig(t)
	eng := &fakeEngine{name: "fake", writer: func(call int) (string, bool) {
		if call == 1 {
			return validArticle(" and the story is not yet"), true
		}
		return "done, ending cleanly.", false
	}}
	done, errText, _ := drain(t, cfg, []engine.Engine{eng}, Job{Sources: []string{writeSource(t)}})
	if errText != "" {
		t.Fatalf("unexpected error: %s", errText)
	}
	if eng.writeCalls < 2 {
		t.Errorf("expected a continuation call, got %d", eng.writeCalls)
	}
	data, _ := os.ReadFile(done.OutputPath)
	if !strings.Contains(string(data), "ending cleanly.") {
		t.Error("continuation not stitched into output")
	}
}

func TestRunFallsBackAlongChain(t *testing.T) {
	cfg := testConfig(t)
	primary := &fakeEngine{name: "claude", failAll: errors.New("offline")}
	secondary := &fakeEngine{name: "codex", failAll: errors.New("not logged in")}
	tertiary := okEngine("ollama")
	done, errText, _ := drain(t, cfg, []engine.Engine{primary, secondary, tertiary}, Job{Sources: []string{writeSource(t)}})
	if errText != "" {
		t.Fatalf("unexpected error: %s", errText)
	}
	if done.Engine != "ollama" {
		t.Errorf("engine = %q, want ollama (end of chain)", done.Engine)
	}
}

func TestRunAllEnginesFail(t *testing.T) {
	cfg := testConfig(t)
	a := &fakeEngine{name: "a", failAll: errors.New("nope")}
	b := &fakeEngine{name: "b", failAll: errors.New("nope")}
	_, errText, _ := drain(t, cfg, []engine.Engine{a, b}, Job{Sources: []string{writeSource(t)}})
	if errText == "" {
		t.Fatal("expected terminal error when every engine fails")
	}
}

func TestRunValidationFailureSavesRawAndReview(t *testing.T) {
	cfg := testConfig(t)
	// Return prose that fails structure validation (no H1/aside/etc).
	eng := &fakeEngine{name: "fake", writer: func(int) (string, bool) {
		return "# Untitled\n\n## S\n\njust some prose that is far too short.", false
	}}
	done, errText, _ := drain(t, cfg, []engine.Engine{eng}, Job{Sources: []string{writeSource(t)}})
	if errText == "" {
		t.Fatal("expected validation failure error")
	}
	if done.OutputPath != "" {
		t.Error("no article should be saved on validation failure")
	}
	if !strings.Contains(errText, "failed the rules") {
		t.Errorf("error should mention rule failure: %s", errText)
	}
}

func TestRunNoSources(t *testing.T) {
	_, errText, _ := drain(t, testConfig(t), []engine.Engine{okEngine("fake")}, Job{})
	if errText == "" {
		t.Fatal("expected error for empty job")
	}
}

func TestRunNoEngines(t *testing.T) {
	_, errText, _ := drain(t, testConfig(t), nil, Job{Sources: []string{writeSource(t)}})
	if !strings.Contains(errText, "no generation engine") {
		t.Errorf("expected no-engine error, got %q", errText)
	}
}

func TestMergeMultipleSources(t *testing.T) {
	cfg := testConfig(t)
	s1, s2 := writeSource(t), writeSource(t)
	done, errText, _ := drain(t, cfg, []engine.Engine{okEngine("fake")}, Job{Sources: []string{s1, s2}})
	if errText != "" {
		t.Fatalf("unexpected error: %s", errText)
	}
	if done.OutputPath == "" {
		t.Error("expected a merged draft")
	}
}

// A saved article is published as the configured identity, and as nobody
// when there is none.
func TestRunStampsTheConfiguredSite(t *testing.T) {
	read := func(cfg config.Config) string {
		t.Helper()
		done, errText, _ := drain(t, cfg, []engine.Engine{okEngine("fake")}, Job{Sources: []string{writeSource(t)}})
		if errText != "" {
			t.Fatalf("unexpected error: %s", errText)
		}
		stem := strings.TrimSuffix(filepath.Base(done.OutputPath), "-final.md")
		fm, err := os.ReadFile(filepath.Join(filepath.Dir(filepath.Dir(done.OutputPath)), "yaml", stem+"-frontmatter.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		return string(fm)
	}
	cfg := testConfig(t)
	cfg.Site = frontmatter.Site{BaseURL: "https://example.org", Name: "Ada Example"}
	if fm := read(cfg); !strings.Contains(fm, `name: "Ada Example"`) || !strings.Contains(fm, `permalink: "https://example.org/`) {
		t.Errorf("configured identity not stamped:\n%s", fm)
	}
	if fm := read(testConfig(t)); strings.Contains(fm, "permalink:") || strings.Contains(fm, "author:") {
		t.Errorf("no identity should mean no identity fields:\n%s", fm)
	}
}
