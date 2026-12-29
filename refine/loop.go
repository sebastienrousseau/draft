// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refine

import (
	"context"
	"sort"
	"strings"
)

// MaxRounds caps how many critique-and-edit iterations one run may execute.
const MaxRounds = 4

// Edit is one exact find-and-replace change proposed for a refinement round.
type Edit struct {
	Find    string `json:"find"`
	Replace string `json:"replace"`
	Reason  string `json:"reason,omitempty"`
}

// Round records what happened in one critique-and-edit iteration for C2PA
// provenance.
type Round struct {
	Index    int      `json:"round"`
	Issues   []string `json:"issues,omitempty"`
	Proposed int      `json:"proposed"`
	Applied  int      `json:"applied"`
	Accepted bool     `json:"accepted"`
	Reason   string   `json:"reason,omitempty"`
	// Engine and Model wrote the round's edits; the caller sets them.
	Engine string `json:"engine,omitempty"`
	Model  string `json:"model,omitempty"`
}

// StepFunc inspects draft at round (1-based) and returns qualitative issues and
// grounded find-and-replace edits.
type StepFunc func(ctx context.Context, draft string, round int) (issues []string, edits []Edit, err error)

type locatedEdit struct {
	start   int
	end     int
	replace string
}

func editStartsLater(a, b locatedEdit) bool { return a.start > b.start }

// ApplyEdits applies every unique, non-empty, non-noop, non-overlapping edit in
// edits from bottom to top, returning the modified text and applied count.
func ApplyEdits(body string, edits []Edit) (string, int) {
	var candidates []locatedEdit
	for _, e := range edits {
		if e.Find == "" || e.Find == e.Replace || strings.Count(body, e.Find) != 1 {
			continue
		}
		at := strings.Index(body, e.Find)
		candidates = append(candidates, locatedEdit{start: at, end: at + len(e.Find), replace: e.Replace})
	}
	sort.Slice(candidates, func(i, j int) bool {
		return editStartsLater(candidates[i], candidates[j])
	})
	out := body
	applied := 0
	prevStart := len(body)
	for _, c := range candidates {
		if c.end > prevStart {
			continue
		}
		out = out[:c.start] + c.replace + out[c.end:]
		prevStart = c.start
		applied++
	}
	return out, applied
}

// Run executes up to rounds (clamped to MaxRounds) critique-and-edit iterations
// over initial, keeping only rounds that pass Accept.
func Run(ctx context.Context, initial string, rounds int, eval func(string) Metrics, step StepFunc) (string, []Round, error) {
	if rounds <= 0 {
		return initial, nil, nil
	}
	limit := min(rounds, MaxRounds)
	current := initial
	baseline := eval(current)
	history := make([]Round, 0, limit)
	for i := range limit {
		idx := i + 1
		issues, edits, err := step(ctx, current, idx)
		if err != nil {
			return current, history, err
		}
		if len(issues) == 0 || len(edits) == 0 {
			history = append(history, Round{Index: idx, Issues: issues, Proposed: len(edits), Accepted: false, Reason: "no edits proposed"})
			break
		}
		next, rec := evaluateRound(idx, current, baseline, issues, edits, eval)
		history = append(history, rec)
		if rec.Accepted {
			current, baseline = next.text, next.metrics
		}
	}
	return current, history, nil
}

type evaluatedCandidate struct {
	text    string
	metrics Metrics
}

func evaluateRound(idx int, current string, baseline Metrics, issues []string, edits []Edit, eval func(string) Metrics) (evaluatedCandidate, Round) {
	candidate, applied := ApplyEdits(current, edits)
	if applied == 0 {
		return evaluatedCandidate{}, Round{Index: idx, Issues: issues, Proposed: len(edits), Applied: 0, Accepted: false, Reason: "no unique edits matched"}
	}
	after := eval(candidate)
	ok, why := Accept(baseline, after)
	return evaluatedCandidate{text: candidate, metrics: after}, Round{
		Index: idx, Issues: issues, Proposed: len(edits), Applied: applied, Accepted: ok, Reason: why,
	}
}
