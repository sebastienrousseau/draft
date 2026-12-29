// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package refine runs bounded critique-and-edit rounds over an already-grounded
// article draft. A round is kept only when the edited article passes every rule
// a fresh one must, and loses nothing the draft had: no citation, no stated
// limitation, no hedge, no sentence's support. Acceptance never inspects a
// model-generated quality number.
package refine

import (
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/data"
	"github.com/sebastienrousseau/draft/provenance"
)

// Inspection is what the caller's full gate, the one a fresh article passes,
// says about a draft.
type Inspection struct {
	// Prose is the article as the checks read it, without markers.
	Prose string
	// Errors are the rules it breaks, and Warnings what the gate only warns of.
	Errors, Warnings []string
	// Cited are the references it cites.
	Cited []string
	// Derived are the numbers it computes from verified values.
	Derived []data.Derivation
	// Limitations is how many of the source's limitations it states.
	Limitations int
}

// Metrics is what one draft is held to when an edit of it is judged.
type Metrics struct {
	Errors             []string
	Cited              []string
	Unsupported        []string // the sentences that rest on no claim
	UngroundedNumbers  int
	LimitationsCarried int
	HedgeWarnings      int
	Attributed         int
}

// Measure adds to an inspection what each sentence rests on.
func Measure(in Inspection, records []claims.Record) Metrics {
	att := provenance.Attribute(in.Prose, records)
	provenance.AcceptDerivations(&att, in.Derived)
	m := Metrics{
		Errors:             in.Errors,
		Cited:              in.Cited,
		UngroundedNumbers:  att.SentencesWithUngroundedNumbers,
		LimitationsCarried: in.Limitations,
		HedgeWarnings:      countHedgeWarnings(in.Warnings),
		Attributed:         att.Attributed,
	}
	for _, s := range att.Sentences {
		if len(s.Claims) == 0 {
			m.Unsupported = append(m.Unsupported, s.Text)
		}
	}
	return m
}

func countHedgeWarnings(warnings []string) int {
	n := 0
	for _, w := range warnings {
		if strings.HasPrefix(w, "possible hedge upgrade:") {
			n++
		}
	}
	return n
}

// Accept decides whether an edited candidate may replace the draft, and says
// why not. Lists are compared item by item: with counts alone, an edit could
// trade one fault for another.
func Accept(before, after Metrics) (bool, string) {
	if e, ok := firstMissing(after.Errors, before.Errors); ok {
		return false, "breaks a rule: " + e
	}
	if c, ok := firstMissing(before.Cited, after.Cited); ok {
		return false, "dropped the citation " + c
	}
	if s, ok := firstMissing(after.Unsupported, before.Unsupported); ok {
		return false, "added a sentence no claim supports: " + s
	}
	switch {
	case after.UngroundedNumbers > before.UngroundedNumbers:
		return false, "added ungrounded numbers"
	case after.LimitationsCarried < before.LimitationsCarried:
		return false, "dropped a stated limitation"
	case after.HedgeWarnings > before.HedgeWarnings:
		return false, "upgraded a hedged claim"
	case after.Attributed < before.Attributed:
		return false, "reduced attributed sentences"
	}
	return true, ""
}

// firstMissing is the first item of have that is not in from.
func firstMissing(have, from []string) (string, bool) {
	for _, h := range have {
		if !slices.Contains(from, h) {
			return h, true
		}
	}
	return "", false
}
