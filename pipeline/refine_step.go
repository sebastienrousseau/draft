// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"fmt"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/prompt"
	"github.com/sebastienrousseau/draft/provenance"
	"github.com/sebastienrousseau/draft/refine"
	"github.com/sebastienrousseau/draft/rules"
)

// refineDraft runs up to r.cfg.Refine gated critique-and-edit rounds over
// markdown when enabled, recording every round for the C2PA manifest and
// keeping only rounds that regress no gate (plan item P2.7, ADR 0028).
func (r *Runner) refineDraft(ctx context.Context, markdown string, records []claims.Record, style rules.Style) string {
	if r.cfg.Refine <= 0 || r.digests() {
		return markdown
	}
	shown := writerLedger(records)
	ledger := r.promptLedger(shown) + r.referencesBlock(shown)
	valOpts := r.validateOptions()
	eval := func(doc string) refine.Metrics {
		return refine.Measure(doc, shown, style, r.cfg.Skeleton, valOpts)
	}
	refined, history, err := refine.Run(ctx, markdown, r.cfg.Refine, eval, func(ctx context.Context, current string, round int) ([]string, []refine.Edit, error) {
		return r.proposeRefineEdits(ctx, current, ledger, round)
	})
	if err != nil {
		r.warn(fmt.Sprintf("refinement stopped cleanly, keeping prior draft: %v", err))
	}
	r.refineRounds = toManifestRefineRounds(history)
	return refined
}

func (r *Runner) proposeRefineEdits(ctx context.Context, current, ledger string, round int) ([]string, []refine.Edit, error) {
	res, err := r.generate(ctx, engine.Request{
		Kind:        engine.KindEdit,
		Prompt:      prompt.Review(current, ledger),
		Temperature: editTemperature,
	})
	if err != nil {
		return nil, nil, err
	}
	parsed, err := parseSurgicalEdits(res.Text)
	if err != nil || len(parsed) == 0 {
		return nil, nil, nil
	}
	issues := make([]string, 0, len(parsed))
	edits := make([]refine.Edit, 0, len(parsed))
	for _, p := range parsed {
		reason := strings.TrimSpace(p.Reason)
		if reason == "" {
			reason = "surgical refinement"
		}
		issues = append(issues, reason)
		edits = append(edits, refine.Edit{Find: p.Find, Replace: p.Replace, Reason: reason})
	}
	r.log(fmt.Sprintf("refine round %d proposed %d edit(s)", round, len(edits)))
	return issues, edits, nil
}

func toManifestRefineRounds(history []refine.Round) []provenance.RefineRound {
	if len(history) == 0 {
		return nil
	}
	out := make([]provenance.RefineRound, len(history))
	for i, h := range history {
		out[i] = provenance.RefineRound{
			Round:    h.Index,
			Issues:   h.Issues,
			Proposed: h.Proposed,
			Applied:  h.Applied,
			Accepted: h.Accepted,
			Reason:   h.Reason,
		}
	}
	return out
}
