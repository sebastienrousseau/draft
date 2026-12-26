// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/sebastienrousseau/draft/engine"
)

// A small local model can loop on one section until Ollama aborts it
// ("token repeat limit reached"). With one engine, treating that as an
// outage demoted the only engine and failed the paper: in the 2026-12-22
// budget runs it ended lfm2.5-thinking:1.2b at section 14 of 19 and
// qwen3.5:2b-q4_K_M at section 8. The abort is a verdict on one prompt,
// so the section is tried once more, then recorded as having no claims.

// loopingEngine answers like okEngine but aborts extraction of the section
// quoting marker, the first `loops` times it is asked.
type loopingEngine struct {
	marker string
	loops  int

	mu    sync.Mutex
	tries int
}

func (e *loopingEngine) Name() string { return "ollama" }

func (e *loopingEngine) Generate(_ context.Context, req engine.Request) (engine.Result, error) {
	switch req.Kind {
	case engine.KindExtract:
		if quotesSection(req.Prompt, e.marker) {
			e.mu.Lock()
			e.tries++
			n := e.tries
			e.mu.Unlock()
			if n <= e.loops {
				return engine.Result{}, fmt.Errorf("prediction aborted, token repeat limit reached: %w", engine.ErrRepeatAbort)
			}
		}
		return engine.Result{Text: extractionFor(req.Prompt)}, nil
	case engine.KindEdit:
		return engine.Result{Text: "[]"}, nil
	}
	return engine.Result{Text: validArticle(".")}, nil
}

func TestALoopingSectionIsTriedAgainThenSkipped(t *testing.T) {
	for _, tc := range []struct {
		name        string
		conc, loops int
		marker      string
		wantTries   int
		wantSkipped bool
	}{
		{"sequential, loops once", 1, 1, laterSectionMarker, 2, false},
		{"sequential, loops always", 1, 99, laterSectionMarker, 2, true},
		{"sequential, first section", 1, 99, firstSectionMarker, 2, true},
		{"parallel, loops always", 4, 99, laterSectionMarker, 2, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := testConfig(t)
			cfg.ExtractConcurrency = tc.conc
			e := &loopingEngine{marker: tc.marker, loops: tc.loops}
			events := make(chan Event, 4096)
			runner := NewRunner(cfg, []engine.Engine{e}, events)

			dones, errs, logs := collect(t, runner, events, Job{Sources: []string{writeMultiSectionSource(t)}})

			if len(errs) != 0 || len(dones) != 1 {
				t.Fatalf("a looping section must not fail the paper: %v", errs)
			}
			if e.tries != tc.wantTries {
				t.Errorf("the section was tried %d times, want %d", e.tries, tc.wantTries)
			}
			if !hasLog(logs, "trying it once more") {
				t.Errorf("the retry should be reported, got %v", logs)
			}
			if got := hasLog(logs, "recorded as having no claims"); got != tc.wantSkipped {
				t.Errorf("skipped reported = %v, want %v: %v", got, tc.wantSkipped, logs)
			}
			if hasLog(logs, "ollama failed") {
				t.Errorf("a loop must not demote the engine, got %v", logs)
			}
		})
	}
}
