// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/rules"
)

type tightSpyEngine struct {
	calls int
	t     *testing.T
}

func (e *tightSpyEngine) Name() string { return "claude" }

func (e *tightSpyEngine) Generate(_ context.Context, req engine.Request) (engine.Result, error) {
	e.calls++
	if n := strings.Count(req.Prompt, "CLAIM:"); n > maxTightClaimsPerCall {
		e.t.Errorf("call %d received %d claims, limit %d", e.calls, n, maxTightClaimsPerCall)
	}
	if e.calls <= 3 {
		return engine.Result{Text: fmt.Sprintf("## Section %d\n\nGrounded prose for section %d.", e.calls, e.calls)}, nil
	}
	return engine.Result{Text: "# Tight Title\n\nLead paragraph.\n\n> Executive summary."}, nil
}

// Under --profile tight, no single model call may receive more than
// maxTightClaimsPerCall claims (plan item P2.25).
func TestTightProfileCapsEachCallToItsSectionShare(t *testing.T) {
	if got := tightSectionGroups(nil); got != nil {
		t.Fatalf("empty records gave %v", got)
	}
	exact := make([]claims.Record, maxTightClaimsPerCall)
	if groups := tightSectionGroups(exact); len(groups) != 1 || len(groups[0]) != maxTightClaimsPerCall {
		t.Fatalf("exact multiple gave %d groups of %v, want 1 group of %d", len(groups), groups, maxTightClaimsPerCall)
	}
	short := []claims.Record{{Claim: "a", SourceQuote: "a"}}
	if got := tightOpeningCap(short); len(got) != 1 {
		t.Fatalf("short opening cap = %d, want 1", len(got))
	}
	if got := tightOpeningCap(exact); len(got) != maxTightClaimsPerCall {
		t.Fatalf("exact opening cap = %d, want %d", len(got), maxTightClaimsPerCall)
	}

	var recs []claims.Record
	for i := range 10 {
		q := fmt.Sprintf("Observation %d measured latency at %d ms.", i+1, (i+1)*10)
		recs = append(recs, claims.Record{Claim: q, SourceQuote: q, Section: "Results"})
	}
	eng := &tightSpyEngine{t: t}
	cfg := testConfig(t)
	cfg.WriteMode = ""
	cfg.Profile = config.ProfileTight
	r := NewRunner(cfg, []engine.Engine{eng}, nil)
	if !r.sectioned() {
		t.Fatal("tight profile must write in bounded sections")
	}
	art, err := r.writeSections(t.Context(), recs, "", rules.DefaultStyle(), 900)
	if err != nil {
		t.Fatalf("writeSections: %v", err)
	}
	if eng.calls != 4 {
		t.Errorf("calls = %d, want 4 (3 sections + 1 opening)", eng.calls)
	}
	if !strings.Contains(art, "## Section 3") {
		t.Errorf("article missing third section:\n%s", art)
	}
}
