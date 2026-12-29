// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package refine runs bounded critique-and-edit rounds over an already-grounded
// article draft, rejecting any round whose edits break a house rule or worsen
// attribution, limitation retention or hedging. Acceptance never inspects a
// model-generated quality number.
package refine

import (
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/provenance"
	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/skeleton"
	"github.com/sebastienrousseau/draft/validate"
)

// Metrics holds the deterministic gate counts measured on an article draft.
type Metrics struct {
	HardErrors         int
	UngroundedNumbers  int
	LimitationsCarried int
	HedgeWarnings      int
	Attributed         int
}

// Measure evaluates article against the house style, skeleton, faithfulness
// rules, attribution counts and limitation retention.
func Measure(article string, records []claims.Record, style rules.Style, sk skeleton.Skeleton, opts validate.Options) Metrics {
	styleErrs := validate.ErrorsWithSkeleton(article, style, sk)
	faithErrs, faithWarns := validate.FaithfulnessWithOptions(article, records, opts)
	att := provenance.Attribute(article, records)
	_, limKept := validate.LimitationCounts(article, records)
	return Metrics{
		HardErrors:         len(styleErrs) + len(faithErrs),
		UngroundedNumbers:  att.SentencesWithUngroundedNumbers,
		LimitationsCarried: limKept,
		HedgeWarnings:      countHedgeWarnings(faithWarns),
		Attributed:         att.Attributed,
	}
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

// Accept decides whether an edited candidate may replace the baseline draft.
// Any regression on hard errors, ungrounded numbers, limitation retention,
// hedge warnings or attributed sentence count rejects the round.
func Accept(before, after Metrics) (bool, string) {
	if after.HardErrors > before.HardErrors {
		return false, "introduced validation errors"
	}
	if after.UngroundedNumbers > before.UngroundedNumbers {
		return false, "added ungrounded numbers"
	}
	if after.LimitationsCarried < before.LimitationsCarried {
		return false, "dropped a stated limitation"
	}
	if after.HedgeWarnings > before.HedgeWarnings {
		return false, "upgraded a hedged claim"
	}
	if after.Attributed < before.Attributed {
		return false, "reduced attributed sentences"
	}
	return true, ""
}
