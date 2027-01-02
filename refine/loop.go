// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refine

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/sebastienrousseau/draft/internal/contrast"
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
// over initial. A round that Accept refuses keeps those of its edits that pass
// without the others.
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
	rec := Round{Index: idx, Issues: issues, Proposed: len(edits)}
	edits = slices.DeleteFunc(slices.Clone(edits), Edit.saysMore)
	if len(edits) == 0 {
		rec.Reason = "every edit says more than the text it replaces"
		return evaluatedCandidate{}, rec
	}
	candidate, applied := ApplyEdits(current, edits)
	if applied == 0 {
		rec.Reason = "no unique edits matched"
		return evaluatedCandidate{}, rec
	}
	rec.Applied = applied
	after := eval(candidate)
	if rec.Accepted, rec.Reason = Accept(baseline, after); rec.Accepted {
		return evaluatedCandidate{text: candidate, metrics: after}, rec
	}
	kept, n := keepPassing(current, baseline, edits, eval)
	if n > 0 {
		rec.Applied, rec.Accepted = n, true
		rec.Reason = fmt.Sprintf("left out %d edit(s); with all of them the text %s", applied-n, rec.Reason)
	}
	return kept, rec
}

// keepPassing goes through the edits of a refused round one at a time and keeps
// each that leaves a text Accept takes, so that one bad edit does not cost the
// good ones. The edits that add most go first: cuts can then use up what they
// add before the article is under its least length.
func keepPassing(current string, baseline Metrics, edits []Edit, eval func(string) Metrics) (evaluatedCandidate, int) {
	best := evaluatedCandidate{text: current, metrics: baseline}
	edits = slices.Clone(edits)
	slices.SortStableFunc(edits, func(a, b Edit) int { return cmp.Compare(b.added(), a.added()) })
	var kept []Edit
	for _, e := range edits {
		tried := append(slices.Clone(kept), e)
		text, applied := ApplyEdits(current, tried)
		if applied != len(tried) {
			continue
		}
		metrics := eval(text)
		if ok, _ := Accept(baseline, metrics); ok {
			kept, best = tried, evaluatedCandidate{text: text, metrics: metrics}
		}
	}
	return best, len(kept)
}

// saysMore reports an edit that drops a hedge of the text it replaces, or
// overstates or reverses it. The rules for a whole article miss most of these:
// "appears consistent" became "is consistent" in one they accepted. A sentence
// may still go as a whole.
func (e Edit) saysMore() bool {
	if e.Replace == "" && strings.ContainsAny(lastByte(e.Find), ".!?") {
		return false
	}
	return contrast.Hedges(e.Replace) < contrast.Hedges(e.Find) || contrast.Overstates(e.Replace, e.Find) != "" ||
		contrast.Reverses(contrast.Read(e.Replace), contrast.Read(e.Find))
}

func lastByte(s string) string {
	s = strings.TrimSpace(s)
	return s[max(len(s)-1, 0):]
}

// added is how many bytes the edit adds, less than none for a cut.
func (e Edit) added() int { return len(e.Replace) - len(e.Find) }
