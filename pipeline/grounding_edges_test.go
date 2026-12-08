// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/pdf"
)

// Cancelling a run while a source is being read stops the run; it is not
// one more unreadable file to skip past.
func TestSectionsStopsOnCancellation(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}
	src := filepath.Join(t.TempDir(), "paper.pdf")
	if err := os.WriteFile(src, []byte("%PDF-1.4"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	events := make(chan Event, 16)
	r := NewRunner(testConfig(t), nil, events)
	secs, err := r.sections(ctx, []string{src, writeSource(t)})
	if !errors.Is(err, context.Canceled) || secs != nil {
		t.Errorf("sections = %v, %v; want the cancellation", secs, err)
	}
	if w := drainWarnings(events); len(w) != 0 {
		t.Errorf("a cancellation was reported as a skipped file: %q", w)
	}
}

func threeSections() []pdf.Section {
	return []pdf.Section{{Label: "a", Body: "one"}, {Label: "b", Body: "two"}, {Label: "c", Body: "three"}}
}

// A later section that fails on the only engine fails the extraction, in
// sequence or in parallel; the parallel path retries it through the chain
// once before giving up.
func TestALaterSectionThatFailsFailsTheExtraction(t *testing.T) {
	for _, c := range []struct {
		conc, calls int
	}{{1, 2}, {2, 4}} {
		cfg := testConfig(t)
		cfg.ExtractConcurrency = c.conc
		eng := &fakeEngine{name: "fake", failExtractAfter: 1}
		r := NewRunner(cfg, []engine.Engine{eng}, make(chan Event, 64))
		records, _, err := r.extractRecords(context.Background(), threeSections(), r.chainFor(engine.KindExtract))
		if err == nil || !strings.Contains(err.Error(), "claim extraction failed: extract call failed") || records != nil {
			t.Errorf("conc %d: %v, %v", c.conc, records, err)
		}
		if eng.extractCalls != c.calls {
			t.Errorf("conc %d: %d extraction call(s), want %d", c.conc, eng.extractCalls, c.calls)
		}
	}
}

// rest needs an engine to pin; with none it says so rather than panicking.
func TestRestWithoutAnEngineFails(t *testing.T) {
	r := NewRunner(testConfig(t), nil, nil)
	x := sectionExtractor{r: r, ctx: context.Background(), sections: threeSections(), xchain: &chainState{}}
	if _, err := x.rest(make([]string, 3)); err == nil || err.Error() != "no extraction engine available" {
		t.Errorf("rest = %v", err)
	}
}

// An alternate's answer is used even when it cannot be cached: losing the
// reuse costs a later run time, while losing the answer would cost a section.
func TestAnAlternatesAnswerSurvivesAFailedCacheWrite(t *testing.T) {
	cacheDir := filepath.Join(t.TempDir(), "cache")
	cfg := testConfig(t)
	cfg.CacheDir = cacheDir
	refuser := funcEngine{name: "first", gen: func(context.Context, engine.Request) (engine.Result, error) {
		return engine.Result{}, refusal("first")
	}}
	answerer := funcEngine{name: "second", gen: func(context.Context, engine.Request) (engine.Result, error) {
		return engine.Result{Text: "NONE"}, nil
	}}
	events := make(chan Event, 16)
	r := NewRunner(cfg, []engine.Engine{refuser, answerer}, events)
	// A file where the cache's folder was makes every shard unwritable.
	if err := os.RemoveAll(cacheDir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cacheDir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	text, err := r.extractAlternates(context.Background(), "body", refusal("first"), r.chainFor(engine.KindExtract))
	if err != nil || text != "NONE" {
		t.Errorf("extractAlternates = %q, %v", text, err)
	}
	if w := drainWarnings(events); !slicesContainPrefix(w, "could not cache the extraction: ") {
		t.Errorf("warnings %q", w)
	}
}

func slicesContainPrefix(list []string, prefix string) bool {
	for _, s := range list {
		if strings.HasPrefix(s, prefix) {
			return true
		}
	}
	return false
}

// A cancelled run offers a declined prompt to no one: the caller has gone.
func TestTryAlternatesStopsWhenCancelled(t *testing.T) {
	asked := false
	alt := funcEngine{name: "alt", gen: func(context.Context, engine.Request) (engine.Result, error) {
		asked = true
		return engine.Result{Text: "x"}, nil
	}}
	cs := &chainState{engines: []engine.Engine{funcEngine{name: "first"}, alt}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := NewRunner(testConfig(t), nil, nil)
	if _, e, ok := r.tryAlternates(ctx, cs, 0, engine.Request{Kind: engine.KindExtract}); ok || e != nil || asked {
		t.Errorf("tryAlternates answered after cancellation: ok=%v engine=%v asked=%v", ok, e, asked)
	}
}
