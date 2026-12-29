// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/data"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/skeleton"
)

type refineFakeEngine struct {
	replies []string
	err     error
	idx     int
}

func (*refineFakeEngine) Name() string { return "fake" }

func (f *refineFakeEngine) Generate(_ context.Context, _ engine.Request) (engine.Result, error) {
	if f.err != nil {
		return engine.Result{}, f.err
	}
	if f.idx >= len(f.replies) {
		return engine.Result{Text: `[]`}, nil
	}
	out := f.replies[f.idx]
	f.idx++
	return engine.Result{Text: out}, nil
}

func TestRefineDraftIntegratesGatesAndRecordsRounds(t *testing.T) {
	cfg := testConfig(t)
	cfg.Refine = 2
	style := rules.DefaultStyle()
	style.MinWords, style.MaxWords = 10, 400

	recs := []claims.Record{
		{Claim: "Router-S reduced latency by 42% across four shards.", SourceQuote: "Router-S reduced latency by 42% across four shards.", Type: "result", Strength: "demonstrated"},
	}
	r := NewRunner(cfg, nil, make(chan Event, 32))
	r.cfg.Skeleton = skeleton.Skeleton{Name: "custom"}
	draft := "# Router-S Trial\n\n**Fast shard routing.**\n\n## Findings\n\nRouter-S reduced latency by 42% across four shards in our trial.\n"

	fe := &refineFakeEngine{
		replies: []string{
			`[{"find":"Router-S reduced latency by 42% across four shards in our trial.","replace":"Router-S reduced latency by 42% across four shards.","reason":""}]`,
			`not json`,
		},
	}
	r.chains[engine.KindEdit] = &chainState{engines: []engine.Engine{fe}}
	r.derived = []data.Derivation{{Result: "42"}}
	out := r.refineDraft(context.Background(), draft, recs, style)
	if !strings.Contains(out, "Router-S reduced latency by 42% across four shards.") {
		t.Errorf("expected accepted refinement in output:\n%s", out)
	}
	if len(r.refineRounds) != 2 || !r.refineRounds[0].Accepted || r.refineRounds[1].Accepted {
		t.Errorf("unexpected refineRounds: %+v", r.refineRounds)
	}

	// Engine error falls back cleanly to prior draft with a warning.
	errRunner := NewRunner(cfg, []engine.Engine{&refineFakeEngine{err: errors.New("boom")}}, make(chan Event, 32))
	if kept := errRunner.refineDraft(context.Background(), draft, recs, style); kept != draft {
		t.Errorf("expected prior draft preserved on error, got %q", kept)
	}
	if toManifestRefineRounds(nil) != nil {
		t.Error("expected nil conversion on empty slice")
	}
}
