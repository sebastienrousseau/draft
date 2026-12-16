// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/data"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/factcheck"
	"github.com/sebastienrousseau/draft/prompt"
	"github.com/sebastienrousseau/draft/validate"
)

// FactcheckResult is a validated proposal, not a published article or human
// attestation. Model is the configured/display model, which a session provider
// may resolve internally. Usage includes extraction and editing calls.
type FactcheckResult struct {
	Body                                 string
	Changes                              []factcheck.Change
	Records                              []claims.Record
	Derivations                          []data.Derivation
	Engine                               string
	Model                                string
	Usage                                engine.Usage
	Duration                             time.Duration
	Reader, ReaderModel                  string
	LimitationsGiven, LimitationsCarried int
}

// ProposeFactcheck re-reads the job's sources through the normal claim gate,
// validates corrections and checks introduced house-rule/grounding violations.
// It does not publish files. The caller owns source pinning, provenance and
// transactional publication; a Runner must not execute concurrent jobs.
func (r *Runner) ProposeFactcheck(ctx context.Context, job Job, body string, derived []data.Derivation) (FactcheckResult, error) {
	r.startRun(ctx, job)
	if len(body) > prompt.MaxDraftChars {
		return FactcheckResult{}, fmt.Errorf("article exceeds fact-check context limit")
	}
	work, err := os.MkdirTemp("", "draft-factcheck-*")
	if err != nil {
		return FactcheckResult{}, err
	}
	defer os.RemoveAll(work)
	sections, err := r.readSections(ctx, job.Sources)
	if err != nil {
		return FactcheckResult{}, err
	}
	records, ledger, err := r.groundClaims(ctx, job, sections, work)
	if err != nil {
		return FactcheckResult{}, err
	}
	if _, _, err := factcheck.Apply(body, nil, records, derived); err != nil {
		return FactcheckResult{}, err
	}
	encoded, _ := json.Marshal(derived) // Derivation contains only strings.
	res, err := r.generate(ctx, engine.Request{Kind: engine.KindEdit, Prompt: prompt.Factcheck(body, ledger, string(encoded)), Temperature: editTemperature})
	if err != nil {
		return FactcheckResult{}, err
	}
	if res.Truncated {
		return FactcheckResult{}, fmt.Errorf("fact-check response was truncated")
	}
	return r.checkedFactcheck(work, body, res.Text, records, derived)
}

func (r *Runner) checkedFactcheck(work, body, raw string, records []claims.Record, derived []data.Derivation) (FactcheckResult, error) {
	edits, err := factcheck.Parse(raw)
	if err != nil {
		return FactcheckResult{}, err
	}
	corrected, changes, err := factcheck.Apply(body, edits, records, derived)
	if err != nil {
		return FactcheckResult{}, err
	}
	r.derived = append([]data.Derivation(nil), derived...)
	if err := r.reviewGate(work, body, corrected, records); err != nil {
		return FactcheckResult{}, err
	}
	e := r.answeredWith
	model := engine.ResolveModel(r.cfg, e)
	if e.Name() == "ollama" {
		model = r.cfg.EditModel
	}
	reader, readerModel := r.readerUsed()
	given, carried := validate.LimitationCounts(corrected, writerLedger(records))
	return FactcheckResult{Body: corrected, Changes: changes, Records: records,
		Derivations: r.derived, Engine: e.Name(), Model: model,
		Usage: r.currentUsage(), Duration: time.Since(r.started), Reader: reader, ReaderModel: readerModel,
		LimitationsGiven: given, LimitationsCarried: carried}, nil
}
