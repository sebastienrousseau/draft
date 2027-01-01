// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"slices"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/internal/picks"
)

// The first was a "Finding" of PMC13852273 for its figures, and the bag had a
// section of its own (2027-01-01).
func TestWhatWasDoneIsNoFinding(t *testing.T) {
	for quote, method := range map[string]bool{
		"Light was provided using 165 W LEDs (one LED per tank) at 600 µmol photons":           true,
		"Following sampling, fragments were stored in a plastic bag that was kept in a cooler": true,
		"Samples were then briefly centrifuged at 12,000 g for 2 min":                          true,
		"DNA was not extracted from 3 samples":                                                 true,
		"We used Spearman's rank correlation across 48 locations":                              true,
		"We used 3 tanks, and bleaching fell by 20%":                                           false,
		"39 servers were flagged by three or more categories":                                  false,
		"Clusters 2 and 3 were induced upon auxin treatment":                                   false,
		"No late toxicities were noted during follow-up":                                       false,
		"The gene was detected in 10 of 15 isolates":                                           false,
		"A high uniformity was accompanied by consistent assemblages in 6 colonies":            false,
		"Samples were stored for 2 days and mortality was significantly reduced":               false,
		"Patients were treated with 5 mg and 30% died":                                         false,
		"The prevalence was 20% among clinical isolates":                                       false,
		"Assays were run for 7 hours, and we found no difference":                              false,
		"All 32 isolates were susceptible to amikacin":                                         false,
		"ED50s differed by less than 1 °C":                                                     false,
	} {
		rec := claims.Record{SourceQuote: quote, Type: "result", Strength: "demonstrated"}
		if got := picks.TellsMethod(quote); got != method {
			t.Errorf("%q tells a method: %v", quote, got)
		}
		if method && (labelOf(rec) != "Scope" || statusOf(rec) != statusDescription) {
			t.Errorf("%q is a %s, %s", quote, labelOf(rec), statusOf(rec))
		}
	}
}

func TestAMethodIsQuotedLast(t *testing.T) {
	r := digestRunner(t, &localQuoter{quoter{}})
	records := siteRecords(maxFindings + 1)
	records[0].SourceQuote = "The samples were stored in a plastic bag."
	got, err := r.toQuote(nil, records)
	if err != nil || len(got) != maxFindings || got[0].rec != records[1] {
		t.Errorf("%v, %v", got, err)
	}
	got, err = r.toQuote(nil, records[:maxFindings])
	if err != nil || len(got) != maxFindings || got[maxFindings-1].rec != records[0] {
		t.Errorf("with room for it: %v, %v", got, err)
	}
}

// What a field does not know yet was given as what PMC13710198 cannot say,
// which names its small sample and short period (2027-01-01).
func TestAGapInTheFieldIsNoLimitation(t *testing.T) {
	for quote, want := range map[string]string{
		"There is a paucity of genomic data from healthy community dwellers, which limits our understanding": "Scope",
		"There is still a lack of studies that follow colonies without tags":                                 "Scope",
		"However, the underlying drivers remain poorly understood":                                           "Scope",
		"There are few data on children in this study, which limits what it can say":                         "Limitation",
		"There is a lack of power in our study, which may hide an effect":                                    "Limitation",
		"The sample was small, which limits its reach":                                                       "Limitation",
	} {
		rec := claims.Record{SourceQuote: quote, Type: "limitation", Strength: "demonstrated"}
		if got := labelOf(rec); got != want {
			t.Errorf("%q: %s, want %s", quote, got, want)
		}
		if got := tellsLimit(rec); got != (want == "Limitation") {
			t.Errorf("%q tells a limit: %v", quote, got)
		}
	}
}

// What came out goes before background, and that before how it was done
// (PMC13852273: qwen3.5:4b led on "Ocean warming is driving coral bleaching").
func TestWhatCameOutIsQuotedFirst(t *testing.T) {
	rec := func(q string) claims.Record { return claims.Record{SourceQuote: q} }
	method, scene, result := rec("We used 3 tanks."), rec("Warming is a threat to corals."), rec("We found that bleaching fell.")
	if got := resultsThenMethods([]claims.Record{method, scene, result}); !slices.Equal(got, []claims.Record{result, scene, method}) {
		t.Errorf("order: %v", got)
	}
}

// A notice is no part of a local model's digest, whoever picked it.
func TestANoticeIsNotQuoted(t *testing.T) {
	r := digestRunner(t, &localQuoter{quoter{}})
	records := siteRecords(18)
	records[0].SourceQuote = "Informed consent was obtained from all of the people in the trial"
	kept, err := r.digestible(records, siteSections(records))
	if err != nil || len(kept) == 0 || slices.Contains(kept, records[0]) {
		t.Errorf("kept %d, %v", len(kept), err)
	}
}

// A sentence can be whole and still not be the source's own statement: it
// stands in a caption (PMC13714375) or tells of a study the paragraph cites
// (PMC13909384), both 2027-01-01.
func TestACaptionOrACitedStudyIsNotTheSourcesFinding(t *testing.T) {
	const quote = "All herbs lowered the blood pressure of the rats in every group."
	for before, want := range map[string]bool{
		"Figure 8. Average of the rates, with the median as a dotted line. ":                                true,
		"Jardan et al. [53] investigated garden cress in rats. Treatments were given once daily. ":          true,
		"Jardan et al. (2019) investigated garden cress in rats. Treatments were given once daily. ":        true,
		"Jardan et al. [53] investigated garden cress in rats. We gave all three herbs to rats. ":           false,
		"Jardan et al. [53] investigated garden cress in rats.\n\nThe rats were weighed on the last day. ":  false,
		"The rats were kept in cages, as the rules ask (Jardan et al., 2019). They were weighed each day. ": false,
		"Figure 8. Average of the rates.\n\nThe rats were weighed on the last day, before they were fed. ":  false,
	} {
		if got := notOwn(quote, before); got != want {
			t.Errorf("%q: %v", before, got)
		}
	}
	if notOwn("We saw that all herbs lowered the blood pressure.", "Jardan et al. [53] investigated cress. ") {
		t.Error("the authors' own sentence was taken for another's")
	}
}

// Only the last paragraph, and the last study it tells, say whose a sentence
// is.
func TestTheLastStudyOfTheLastParagraphCounts(t *testing.T) {
	const quote = "All herbs lowered the blood pressure."
	for before, want := range map[string]bool{
		"Cress is a herb.\n\nJardan et al. [53] investigated cress.\n\nBasil is a herb too. ":              false,
		"Jardan et al. [53] investigated cress. We grew it as well. Khan et al. [54] investigated basil. ": true,
	} {
		if got := notOwn(quote, before); got != want {
			t.Errorf("after %q: %v, want %v", before, got, want)
		}
	}
}
