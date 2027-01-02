// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/internal/pdf"
)

// draft cuts a long source into sections, and 2611.13214 was cut inside the
// sentence that says whose proposal the next one is about (2026-12-31).
func TestWhatStandsBeforeIsReadAcrossSections(t *testing.T) {
	src := newSettings([]pdf.Section{
		{Label: "a.pdf section 1", Body: "Few works do so.\nIn [12], [13], the authors propose to add"},
		{Label: "b.pdf section 1", Body: "Our pumps are quiet."},
		{Label: "a.pdf section 2", Body: "a sensing mechanism before each\ntransmission. The proposal is studied without delay."},
	})
	rec := claims.Record{SourceQuote: "The proposal is studied without delay.", Section: "a.pdf section 2"}
	if s := src.of(rec); !s.others || s.before.SourceQuote != "" || s.alone {
		t.Errorf("read as %+v", s)
	}
}

// The sentence before is quoted from one section, never from the join of two.
func TestTheSentenceBeforeIsInOneSection(t *testing.T) {
	src := newSettings([]pdf.Section{
		{Label: "a.pdf section 1", Body: "The crew was small. Ten sites ran in winter.", FirstPage: 4},
		{Label: "a.pdf section 2", Body: "Most pumps failed. In spring the ten sites ran", FirstPage: 5},
		{Label: "a.pdf section 3", Body: "without a fault. The crews went home.", FirstPage: 6},
	})
	first := src.of(claims.Record{SourceQuote: "Most pumps failed.", Section: "a.pdf section 2"})
	if b := first.before; b.SourceQuote != "Ten sites ran in winter." || b.Section != "a.pdf section 1" || b.Page != 4 || first.alone {
		t.Errorf("at the start of a section: %+v", first)
	}
	if cut := src.of(claims.Record{SourceQuote: "The crews went home.", Section: "a.pdf section 3"}); cut.before.SourceQuote != "" || cut.alone {
		t.Errorf("after a sentence cut in two: %+v", cut)
	}
}

func TestASentenceIsSetByTheOneBefore(t *testing.T) {
	for _, c := range []struct {
		name, body, quote, before string
		alone                     bool
	}{
		{"the sentence before", "Ten sites ran in winter. Most Leeds pumps failed at 1.5 bar.", "Most Leeds pumps failed at 1.5 bar.", "Ten sites ran in winter.", false},
		{"not a point in a figure or a name", "Dr. Lee et al. ran 3.5 bar in Leeds. Most pumps failed.", "Most pumps failed.", "Dr. Lee et al. ran 3.5 bar in Leeds.", false},
		{"a paragraph's first", "Ten sites ran in winter.\n\nPumps in Leeds failed most.", "Pumps in Leeds failed most.", "", true},
		{"the paper's own work", "Ten sites ran in winter. We ran the Leeds pumps at 1.5 bar.", "We ran the Leeds pumps at 1.5 bar.", "Ten sites ran in winter.", true},
		{"its own, with a word for something before", "Ten sites ran in winter. In our trial it is the usual load.", "In our trial it is the usual load.", "Ten sites ran in winter.", false},
		{"a paragraph's first that leans", "Ten sites ran in winter.\n\nAt that site they failed.", "At that site they failed.", "", false},
		{"no whole sentence before", "of the ten sites. Most pumps failed.", "Most pumps failed.", "", false},
		{"one that cannot be printed", "Ten sites [4] ran in winter. Most pumps failed.", "Most pumps failed.", "", false},
		{"one with a word broken at the line's end", "Ten pump-\ndriven sites ran in winter. Most pumps failed.", "Most pumps failed.", "", false},
		{"its own, with a word for something before a comma", "Ten sites ran in winter.\n\nIn our results, it is the best.", "In our results, it is the best.", "", false},
		{"a footnote", "Ten sites ran in winter. 1 At ten sites pumps failed.", "1 At ten sites pumps failed.", "", false},
		{"a heading and its first sentence", "Ten sites ran in winter.\n\nPump care\nLeeds pumps were cleaned in June by the crews of all ten sites.", "Pump care Leeds pumps were cleaned in June by the crews of all ten sites.", "", false},
		{"a name at a line's end", "Ten sites ran in winter.\n\nPumps were cleaned in June by the crews of the ten sites in\nLeeds.", "Pumps were cleaned in June by the crews of the ten sites in Leeds.", "", true},
		{"one with a power put on the line", "It can sign up to 264 messages in winter. Most pumps failed.", "Most pumps failed.", "", false},
		{"a caption", "Ten sites ran in winter. b Pumps by site. Most pumps failed.", "Most pumps failed.", "", false},
		{"a caption's panel", "Ten sites (a) ran; b Pumps failed. Most pumps failed.", "Most pumps failed.", "", false},
		{"a table before", "Ten sites ran in winter. Site Faults\n\n4 of the pumps ran dry. Most pumps failed.", "Most pumps failed.", "", false},
		{"one patient's", "Patient #2 was 40 years old. The drug was stopped in May. The scan showed ten new lesions.", "The scan showed ten new lesions.", "", false},
		{"every patient's", "Patient #2 was 40 years old. The drug was stopped in May. It helped in all three patients.", "It helped in all three patients.", "The drug was stopped in May.", false},
		{"a patient named", "Patient #2 was 40 years old. Patient #3 was the oldest of the group.", "Patient #3 was the oldest of the group.", "Patient #2 was 40 years old.", false},
		{"not in the source", "Ten sites ran in winter.", "Most pumps failed.", "", false},
	} {
		rec := claims.Record{SourceQuote: c.quote, Section: "a.pdf section 1", Page: 3}
		s := newSettings([]pdf.Section{{Label: rec.Section, Body: c.body, FirstPage: 3}}).of(rec)
		if s.before.SourceQuote != c.before || s.alone != c.alone {
			t.Errorf("%s: before %q, alone %v", c.name, s.before.SourceQuote, s.alone)
		}
		if c.before != "" {
			if ok, why := claims.Verify(s.before, c.body); !ok || s.before.Page != 3 {
				t.Errorf("%s: the sentence before is no verified claim: %s, page %d", c.name, why, s.before.Page)
			}
		}
	}
}

// pdftotext keeps a page's lines and often not the space between paragraphs:
// rfc9958 had 603 blank lines and seven sentences after one (2026-12-31).
func TestAParagraphIsToldByItsLines(t *testing.T) {
	const full = "The ten pumps of the trial ran all winter at every one of the\nsites, and the crews wrote down each fault on the day it came.\n"
	for before, want := range map[string]bool{
		full + "None was lost.\n": true,
		full + "None of the crews lost a single day in Leeds or Hull.\n": false,
		full + "None was lost. ":         false, // on the same line
		full + "None was lost\n":         false, // the sentence goes on
		full + "3.1. Pumps in Winter\n":  true,
		full + "of pumps, see 4.2 and\n": false,
		"None was lost.\n":               false, // nothing to measure it by
		full + "\n":                      true,
		"":                               true,
	} {
		if got := opensParagraph(before); got != want {
			t.Errorf("after %q: %v", before[max(0, len(before)-60):], got)
		}
	}
}

// The last line is measured by the five lines above it and no others.
func TestAParagraphIsMeasuredByTheLinesJustAbove(t *testing.T) {
	line := func(width int) string { return strings.Repeat("x", width-1) + ".\n" }
	for name, c := range map[string]struct {
		widths []int
		want   bool
	}{
		"shorter than the five above":        {[]int{10, 100, 100, 40, 40, 40, 40}, true},
		"three quarters of them, not less":   {[]int{40, 40, 40, 30}, false},
		"less than three quarters":           {[]int{40, 40, 40, 29}, true},
		"longer than the five, not than six": {[]int{900, 40, 40, 40, 40, 40, 35}, false},
	} {
		var before string
		for _, w := range c.widths {
			before += line(w)
		}
		if got := opensParagraph(before); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestAHeadingIsShorterThanTheLineUnderIt(t *testing.T) {
	first, next := strings.Repeat("a", 30), "B"+strings.Repeat("b", 39)
	for name, c := range map[string]struct {
		text, quote string
		want        bool
	}{
		"three quarters of the next line": {first + "\n" + next, first + " " + next, false},
		"shorter":                         {first[1:] + "\n" + next, first[1:] + " " + next, true},
		"the whole quotation":             {first[1:] + "\n" + next, first[1:], false},
	} {
		if got := gluedHeading(c.text, c.quote); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// A sentence before is printed from four words up to a quotation's most.
func TestTheSentenceBeforeHasAWholeLength(t *testing.T) {
	for words, want := range map[int]bool{3: false, 4: true, maxQuoteWords: true, maxQuoteWords + 1: false} {
		before := "Ten" + strings.Repeat(" sites", words-1) + "."
		src := newSettings([]pdf.Section{{Label: "a.pdf section 1", Body: before + " Most pumps failed.", FirstPage: 1}})
		got := src.of(claims.Record{SourceQuote: "Most pumps failed.", Section: "a.pdf section 1"}).before.SourceQuote
		if (got == before) != want {
			t.Errorf("%d words: %q", words, got)
		}
	}
}

// Each of these was in a digest written on 2026-12-31.
func TestASentenceThatLeansOrIsGarbledIsNotQuoted(t *testing.T) {
	for quote, want := range map[string]bool{
		"More strikingly, 39 servers (32.8%) were flagged by three or more categories.":               false,
		"3, we state our main theoretical result on the risk of every tree.":                          false,
		"B.4 shows that the resulting class still carries the full minimax difficulty.":               false,
		"Example 2.5 A more general version of the category is the one of all spaces.":                false,
		"2026 Pygmy blue whale feeding drives greater nocturnal than diurnal song production.":        false,
		"2026 was a better year for the whales than any of the ten before it.":                        true,
		"Resistance genes and mutations were found with ResFinder21,22, at a 90% threshold.":          false,
		"Reich, H. G. et al. Genomic variation of an endosymbiotic dinoflagellate among close hosts.": false,
		"23063143 details underwater colony pictures, logger data from assays and source code.":       false,
		"The term on the right-hand side of the equation is smaller than the one on its left.":        false,
		"Tolerance varies but lacks structure To elucidate the presence of it, we ran short assays.":  false,
		"The band The Who and the film To Have and Have Not were shown to ten people there.":          true,
		"Fit quality. −(ν/2 + α0 ) log(RSSI /2 + β0 ) favors smaller residual sums of squares.":       false,
		"The loss fell by −0.61 (F(7, 35) = 0.65) when the log of each count was taken first.":        true,
		"4.8 returned prose nonanswers on all 53 grid tasks, without recorded stops.":                 false,
		"4.8 million people were counted in the two towns by the end of the year.":                    true,
		"Fit Subsequently, we can fit the parameter covariance using an objective.":                   false,
		"Paris Saint-Germain, the club from the capital, won all of its games there.":                 true,
		"For example, reducing the energy of flight may force it to stay in poor positions.":          false,
		"4.1, replacing oracle splits with empirical splits preserves the minimax rate.":              false,
		"After that time, the intervention group differed significantly from the control group.":      false,
		"4.1(i), together with completeness, gives that the set is invariant over time.":              false,
		"2.2 and/or the counting convergence task is satisfied by the system in full.":                false,
		"We have now obtained an approximation of h(m) which serves as a candidate.":                  false,
		"We denote the choice of a player with the term xi ∈ 0, 1 in each of the rounds.":             false,
		"A lower approximation is made by bounding σm and the other term of the sum.":                 false,
		"The pulse lasted 20 μm and the TNFα level rose in all of the nine rats there.":               true,
		"Increased liability to type 1 diabetes, primary biliary cholangitis, and asthma.":            false,
		"Reduced serum alkaline phosphatase Reduced glomerular filtration rate in adults.":            false,
		"Increased liability to asthma was linked to a lower weight at birth in the trial.":           true,
		"Table S8A - Weighted estimates exploring the genetic effects on the outcomes.":               false,
		"At least one of the vertices of the graph remains there because m ≥ 2.":                      false,
		"The loss fell in most of the towns where n ≥ 20 and p ≤ 0.05 in the trial.":                  true,
		"The milk of the nine cows held 228.61 ± 24.82 × 103 cells in every litre.":                   false,
		"The milk of the nine cows held 2.1 × 10−6 grams of iron in every litre.":                     false,
		"The view was enlarged × 100 and showed cells in all of the nine cows.":                       true,
		"Consider one receiver in the net and drop the others from the whole sum.":                    false,
		"The memory c no longer decays and carries the missing norm to the end of it.":                false,
		"The pumps ran for 10 h and lost 5 g of oil, a mean of r = 0.5 in the trial.":                 true,
		"The summaries exposed similarities across groups whose orders differed (Fig 4d, 4l).":        false,
		"Values show the mean loss of the pumps and how much better the repaired ones were.":          false,
		"Learning rate reduced by 0.5 on plateau and the loss was lower in all of the runs.":          false,
		"The learning rate of the net had no effect on the loss in any of the nine towns.":            true,
		"Similar results were observed for the diastolic pressure of the patients.":                   false,
		"In Sec. 4 we explore the properties of the method with simple examples.":                     false,
		"We have performed experimental studies to validate such treatment.":                          false,
		"We have performed studies of small systems such as pumps and fans.":                          true,
		"M ODEL -BASED A NALYSIS OF E NERGY E FFICIENCY We first use the model of the paper.":         false,
		"Taking the minimum over target coordinates and maximum over the others proves the claim.":    false,
		"We first validate the scaling laws through the full-range similarity√relationships.":         false,
		"Two-way ANOVA with correction was performed. c Mean precision across thresholds of model.":   false,
		"We then describe the requirements for a unified elastic framework.":                          false,
		"Traits in (a) and (c) were measured 7 days after, whereas (b) was measured at 10 days.":      false,
		"A DDPG agent decides where to offload each task of the user.":                                true,
	} {
		rec := claims.Record{SourceQuote: quote}
		if got := quotable(rec); got != want {
			t.Errorf("%q: %v", quote, got)
		}
	}
}

// "The same trend" is a trend some other sentence told (2505.20535, 2026-12-31).
func TestTheSameTrendDoesNotStandAlone(t *testing.T) {
	for quote, want := range map[string]bool{
		"For two modes, we observe the same overall trend with a slight preference.": false,
		"For two modes, we observe a trend towards the higher frequency modes.":      true,
	} {
		src := newSettings([]pdf.Section{{Label: "a.pdf section 1", Body: "Ten sites ran in winter. " + quote, FirstPage: 1}})
		if got := src.of(claims.Record{SourceQuote: quote, Section: "a.pdf section 1"}).alone; got != want {
			t.Errorf("%q: %v", quote, got)
		}
	}
}

// A reader is told when a quoted result is another paper's.
func TestAResultOfOtherWorkIsSaidToBeOne(t *testing.T) {
	for quote, cited := range map[string]bool{
		"Analysis of 404 genomes identified nine hotspot genes (Agarwal et al., 2024).": true,
		"We analysed 404 genomes with a published method (Agarwal et al., 2024).":       false,
		"Analysis of 157 genomes identified nine hotspot genes.":                        false,
		"Yu et al. (2024) show that MPXV terminal regions are hotspots.":                true,
		"Lum and Sun (2022a) recently reported outbreaks in 12 countries.":              true,
		"Recently, Elde et al. [12] have identified gene gains in 9 viruses.":           true,
		"According to Yu et al. (2024), terminal regions are hotspots.":                 true,
		"Unlike Yu et al. (2024), the analysis finds 3 hotspots in the core.":           false,
		"Our results agree with what Yu et al. (2024) found in 12 genomes.":             false,
		"The present study aligns with findings in large viruses (Yu et al., 2022).":    false,
		"The genome of Yu (2024) is the largest of the 157 genomes.":                    false,
	} {
		rec := claims.Record{SourceQuote: quote, Section: "a.pdf section 1", Type: "result", Strength: "demonstrated"}
		if got := statusOf(rec) == statusCited; got != cited {
			t.Errorf("%q: cited %v", quote, got)
		}
		src := newSettings([]pdf.Section{{Label: "a.pdf section 1", Body: quote, FirstPage: 1}})
		if got := src.of(rec).alone; got == cited {
			t.Errorf("%q: alone %v", quote, got)
		}
	}
}
