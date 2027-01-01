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

// How the work was done and what was known before it stand under headings of
// their own. Word lists let "A second glass slide was placed over the sample
// to create a sandwich" (PMC13855384) and "Restorative biomaterials generally
// fall into distinct classes" (PMC13907496) through, both 2027-01-01.
func TestAResultIsNotTakenFromTheMethods(t *testing.T) {
	got := besideResults([]pdf.Section{
		{Label: "a.pdf section 1", Body: "Abstract\nMethods\nWe asked.\nResults\nLoss fell."},
		{Label: "a.pdf section 2", Body: "1. Introduction\nPumps are old.\nWe show that repairs help."},
		{Label: "a.pdf section 3", Body: "2. Materials and Methods\n2.1. Sample Preparation\nSlides were seen by\n60 people in the ten towns\nand stretched."},
		{Label: "a.pdf section 4", Body: "3. Results\nNoise fell."},
		{Label: "a.pdf section 5", Body: "3.1 Statistical analysis\nMeans were reported.\n4 A wider view\nTowns gained."},
		{Label: "a.pdf section 6", Body: "Appendix B\nA proof."},
		{Label: "b.pdf section 1", Body: "Fans turn."},
		{Label: "b.pdf section 2", Body: "2   |   Materials and Methods\nBlades were cut.\n3   |   Results\nDust rose.\nMethod\nAir slowed.\nAppendix A\nA lemma."},
	})
	for s, want := range map[string]bool{
		"We asked.": true, "Loss fell.": false, "Pumps are old.": true, "We show that repairs help.": false, "and stretched.": true,
		"Noise fell.": false, "Means were reported.": true, "Towns gained.": false, "A proof.": true, "Fans turn.": false, "Blades were cut.": true, "Dust rose.": false, "Air slowed.": false, "A lemma.": true,
	} {
		if strings.Contains(got, s) != want {
			t.Errorf("%q beside the results: %v, want %v", s, !want, want)
		}
	}
}

func TestADigestWithoutAModelLeavesTheMethodsOut(t *testing.T) {
	r := digestRunner(t, engine.Rules{})
	rec := claims.Record{SourceQuote: "We found that the noise of the pumps fell in\nevery town."}
	r.beside = "We found that the noise of the pumps fell in every town. "
	if r.worthQuoting(rec) {
		t.Error("a sentence of the methods is quoted")
	}
	r = digestRunner(t, &localQuoter{quoter{}})
	r.beside = quoteOf(rec)
	if !r.worthQuoting(rec) {
		t.Error("a model's pick is judged by where it stands")
	}
}

// The number of a page stands on a line of its own, and a sentence that runs
// over the page was printed from it on: "15 receiver reaches back to the age"
// (2611.13146, 2027-01-01).
func TestAPageNumberOpensNoSentence(t *testing.T) {
	for body, want := range map[string]bool{
		"The spread is physical, so a\n\n15\nreceiver reaches back to the age of the net.": false,
		"The spread is physical.\n\n15 receivers reach back to the age of the net.":        true,
	} {
		quote := body[strings.Index(body, "15"):]
		if got := closesSentence(quote, body); got != want {
			t.Errorf("%q: %v, want %v", quote, got, want)
		}
	}
}

// Two sentences that differ in their figures alone are of two things neither
// names: the species shared in milk and in faeces (PMC13918381, 2027-01-01).
func TestSentencesThatDifferInFiguresAloneAreLeftOut(t *testing.T) {
	rec := func(q string) claims.Record { return claims.Record{SourceQuote: q} }
	milk, other, faeces := rec("A total of 1,012 shared species made 41.58% of all."), rec("The loss fell by 3%."), rec("A total of 982 shared species\nmade 79.13% of all.")
	if got := withoutTwins([]claims.Record{milk, other, faeces}); !slices.Equal(got, []claims.Record{other}) {
		t.Errorf("kept %v", got)
	}
}

// An abstract opens on what everybody knows, until its authors speak
// (PMC13920198, 2027-01-01). A figure or a past tense is of a result.
func TestAnAbstractsOpeningIsBackground(t *testing.T) {
	summary := "Towns have a higher loss of water than farms. Loss was higher in May. Farms are 3% better. Here we ask why. Pumps are better than wells."
	for q, want := range map[string]bool{
		"Towns have a higher loss of water than farms.": true, "Loss was higher in May.": false, "Farms are 3% better.": false, "Pumps are better than wells.": false,
	} {
		if got := setsTheScene(q, summary); got != want {
			t.Errorf("%q: %v, want %v", q, got, want)
		}
	}
	if setsTheScene("Towns have a higher loss.", "Towns have a higher loss. Farms have less.") {
		t.Error("an abstract that never names its authors lost its first sentence")
	}
}
