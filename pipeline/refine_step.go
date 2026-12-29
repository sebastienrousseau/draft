// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/data"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/prompt"
	"github.com/sebastienrousseau/draft/provenance"
	"github.com/sebastienrousseau/draft/refine"
	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/validate"
)

// refineDraft runs up to r.cfg.Refine gated critique-and-edit rounds over
// markdown when enabled, recording every round for the C2PA manifest and
// keeping only rounds that pass the whole gate (plan item P2.7, ADR 0028).
func (r *Runner) refineDraft(ctx context.Context, markdown string, records []claims.Record, style rules.Style) string {
	if r.cfg.Refine <= 0 || r.digests() {
		return markdown
	}
	shown := writerLedger(records)
	ledger := r.promptLedger(shown) + r.referencesBlock(shown)
	style = style.OrDefault()
	// markdown has its derive markers resolved already, so what they computed
	// is carried into each inspection.
	known := r.derived
	inspect := func(doc string) (string, refine.Inspection) {
		return r.inspectRefined(doc, records, style, known)
	}
	eval := func(doc string) refine.Metrics {
		_, in := inspect(doc)
		return refine.Measure(in, records)
	}
	var editors []engine.Engine
	refined, history, err := refine.Run(ctx, markdown, r.cfg.Refine, eval, func(ctx context.Context, current string, round int) ([]string, []refine.Edit, error) {
		issues, edits, err := r.proposeRefineEdits(ctx, current, ledger, round)
		if err == nil {
			editors = append(editors, r.answeredWith)
		}
		return issues, edits, err
	})
	if err != nil {
		r.warn(fmt.Sprintf("refinement stopped cleanly, keeping prior draft: %v", err))
	}
	for i := range history {
		history[i].Engine, history[i].Model = editors[i].Name(), engine.ModelFor(r.cfg, editors[i], engine.KindEdit)
	}
	r.refineRounds = toManifestRefineRounds(history)
	// Judging a refused round left its numbers behind: settle on the kept text.
	refined, _ = inspect(refined)
	return refined
}

// inspectRefined is the inspection a fresh article gets, for one whose
// computed numbers in known no longer have their markers.
func (r *Runner) inspectRefined(doc string, records []claims.Record, style rules.Style, known []data.Derivation) (string, refine.Inspection) {
	f := r.resolved(doc, records)
	for _, d := range known {
		if !slices.Contains(r.derived, d) {
			r.derived = append(r.derived, d)
		}
	}
	r.examine(&f, records, style, r.cfg.Skeleton)
	limErrs, _ := r.limitations(f.prose, records)
	_, carried := validate.LimitationCounts(f.prose, writerLedger(records))
	var cited []string
	for _, m := range citeMarker.FindAllStringSubmatch(f.markdown, -1) {
		cited = append(cited, m[1])
	}
	return f.markdown, refine.Inspection{
		Prose: f.prose, Errors: append(f.errors(), limErrs...), Warnings: f.warnings,
		Cited: cited, Derived: r.derived, Limitations: carried,
	}
}

func (r *Runner) proposeRefineEdits(ctx context.Context, current, ledger string, round int) ([]string, []refine.Edit, error) {
	ask := prompt.Review(current, ledger)
	r.instructions += prompt.Instructions(ask)
	res, err := r.generate(ctx, engine.Request{
		Kind:        engine.KindEdit,
		Prompt:      ask,
		Temperature: editTemperature,
	})
	if err != nil {
		return nil, nil, err
	}
	parsed, err := parseSurgicalEdits(cleanOutput(res.Text))
	if err != nil {
		r.warn(fmt.Sprintf("refine round %d returned no readable edits: %v", round, err))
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
			Engine:   h.Engine,
			Model:    h.Model,
		}
	}
	return out
}
