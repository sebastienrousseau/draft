// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"slices"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/pdf"
)

// Authors say what they found in the abstract and the conclusion. The first
// section of a paper is often its title and authors alone (2611.08140,
// 2027-01-01), so the abstract is told by where the introduction begins.
func TestTheSummaryOfASourceIsItsAbstractAndConclusion(t *testing.T) {
	sections := []pdf.Section{
		{Label: "a.pdf section 1", Body: "A title\nAda Example"},
		{Label: "a.pdf section 2", Body: "Abstract\nPumps lose\nwater.\nKeywords: pumps\nFunded by nobody."},
		{Label: "a.pdf section 3", Body: "1. Introduction\nPumps are old."},
		{Label: "a.pdf section 4", Body: "5. Conclusions\nRepairs help."},
		{Label: "a.pdf section 5", Body: "Acknowledgements\nWe thank the towns."},
		{Label: "b.pdf section 1", Body: "Fans turn."},
		{Label: "b.pdf section 2", Body: strings.Repeat("Blades wear. ", summaryChars/13) + "\nRust spreads."},
	}
	got := summaryOf(sections)
	for s, want := range map[string]bool{"Pumps lose water.": true, "Repairs help.": true, "Fans turn.": true, "Blades wear.": true, "Funded": false, "Pumps are old.": false, "thank": false, "Rust spreads.": false} {
		if strings.Contains(got, s) != want {
			t.Errorf("%q in the summary: %v, want %v", s, !want, want)
		}
	}
}

// What the summary says goes before a sentence of equal weight from the middle.
func TestASummarysSentenceIsQuotedFirst(t *testing.T) {
	r := digestRunner(t, &localQuoter{quoter{}})
	r.summary = "We found that the loss fell."
	middle, top := claims.Record{SourceQuote: "We found that the noise fell by 3%."}, claims.Record{SourceQuote: "We found that\nthe loss fell."}
	if got := r.byTitle([]claims.Record{middle, top}); !slices.Equal(got, []claims.Record{top, middle}) {
		t.Errorf("order: %v", got)
	}
}

// Without a model, nothing that only tells of the work or the field is quoted:
// PMC13869605 printed how its participants were recruited, and PMC13890904 led
// on "Heart failure remains a major challenge" (2027-01-01).
func TestADigestWithoutAModelQuotesOnlyWhatCameOut(t *testing.T) {
	rules, model := digestRunner(t, engine.Rules{}), digestRunner(t, &localQuoter{quoter{}})
	for q, want := range map[string]bool{
		"We found that the noise of the pumps fell in every town.":        true,
		"The pumps of every town were weighed on the last day of May.":    false,
		"Noise remains a major challenge in every one of the ten towns.":  false,
		"Informed consent was obtained from all of the people in a town.": false,
	} {
		rec := claims.Record{SourceQuote: q}
		if got := rules.worthQuoting(rec); got != want {
			t.Errorf("without a model, %q: %v", q, got)
		}
		if got, notice := model.worthQuoting(rec), strings.HasPrefix(q, "Informed"); got == notice {
			t.Errorf("with a model, %q: %v", q, got)
		}
	}
}
