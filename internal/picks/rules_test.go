// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package picks

import (
	"regexp"
	"slices"
	"testing"
)

var measured = regexp.MustCompile(`\p{Nd}\s?%|\b\d+[.,]\d+\b|\b\d+ of \d+\b`)

// kindOf is what the rules together make of a sentence, or "" when they leave
// it out.
func kindOf(s string) string {
	switch {
	case FieldGap(s), Aside(s):
		return ""
	case ownLimit.MatchString(s):
		return "limitation"
	case TellsMethod(s):
		return ""
	case cameOut(s) || measured.MatchString(s):
		return "result"
	case demands.MatchString(s) || shared.MatchString(s):
		return "definition"
	}
	return ""
}

// Sentences of PMC13852273, PMC13901081 and PMC13710198, 2027-01-01.
func TestASentenceIsOfferedForWhatItStates(t *testing.T) {
	for s, want := range map[string]string{
		"Objectively defined ideas evoked smaller N400 amplitudes than others.":                         "result",
		"The difference was not modulated by perceptual context.":                                       "result",
		"The prevalence was 20% among clinical isolates.":                                               "result",
		"Servers MUST refuse the key.":                                                                  "definition",
		"Over the past two decades, numerous studies have found that pumps fail in 20% of towns.":       "",
		"Recently, research has shown that pumps fail.":                                                 "",
		"We first report the analysis of all trials and then the second half.":                          "",
		"The study first trained two researchers in annotation, then sampled 10% of the texts.":         "",
		"The recruited sample ranged in age from 20 to 55 years.":                                       "",
		"The online version contains supplementary material available at the journal.":                  "",
		"Shaded bands are 95% bootstrap intervals on the median.":                                       "",
		"We give a brief overview of pumps before describing ours.":                                     "",
		"Participants in the redesigned condition reported higher scores on the item sets.":             "result",
		"Specifically, we aimed to identify predictors of death.":                                       "",
		"This study aims to describe the patterns of 20.5% of patients.":                                "",
		"We evaluate each scoring method along two axes of 1.5 m.":                                      "",
		"We varied the number of parameters, and found that 2.5% were lost.":                            "result",
		"We plan to rectify the weaknesses in future work.":                                             "",
		"In the next section we put the method in context.":                                             "",
		"We thank anonymous referees for 2.5 helpful comments.":                                         "",
		"The inset image shows a magnified view of the gap.":                                            "",
		"Genes were identified using a 90% threshold of identity.":                                      "",
		"Genes were identified in 90% of the isolates using a screen.":                                  "result",
		"The study ﬁrst trained two researchers, then sampled 10% of the texts.":                        "",
		"The dosages found in the scan are set to 0.2, and updates are performed for 10 epochs.":        "",
		"When the threshold is set to 0.2, recall increased to 91%.":                                    "result",
		"The samples were dried, and then the growth was suppressed.":                                   "result",
		"The abundance of PTX3 in clinical samples was detected by IHC.":                                "",
		"Across the families, we varied clarity from vague to explicit.":                                "",
		"The loss varied from town to town.":                                                            "result",
		"Whether a shortfall can be accepted remains unresolved.":                                       "",
		"How is the loss related to age, and how much higher is it in old towns?":                       "",
		"Odds ratios with 95% confidence intervals were reported.":                                      "",
		"Higher losses with wide confidence intervals were reported in old towns.":                      "result",
		"For each mask of degree greater than one, form every exchange and look up the lower degree.":   "",
		"The search enumerates every mask and retains the lower count after each step.":                 "",
		"The search found a lower count in nine of the ten towns.":                                      "result",
		"Our work looks at pumps.":                                                                      "definition",
		"Pumps are found in most towns.":                                                                "",
		"Light was provided using 165 W LEDs.":                                                          "",
		"Global analysis was used to identify variants that differed among locations.":                  "",
		"To test whether variability differed between colonies, we calculated the absolute difference.": "",
		"To test whether it holds, we compared both and found no difference.":                           "result",
		"Informed Consent Statement: Informed consent was obtained from all subjects.":                  "",
		"Data are available from the authors, who found 12.5 GB of them.":                               "",
		"There is a paucity of data on pumps, which limits our understanding.":                          "",
		"Some of the limitations of this study were the small sample and short period.":                 "limitation",
		"This comparison should be interpreted with caution.":                                           "limitation",
		"We did not test the pumps in winter.":                                                          "limitation",
	} {
		if got := kindOf(s); got != want {
			t.Errorf("%q: %q, want %q", s, got, want)
		}
	}
}

// "Results:" over an abstract's part is its heading, on the sentence's line.
func TestAnAbstractsLabelIsNoPartOfASentence(t *testing.T) {
	got := Sentences("Methods: We asked 15 novices to weave a basket.\nResults: Participants in the new condition reported higher scores on both.\nConclusion The new condition is the better one of the two.")
	want := []string{"We asked 15 novices to weave a basket.", "Participants in the new condition reported higher scores on both.", "The new condition is the better one of the two."}
	if !slices.Equal(got, want) {
		t.Errorf("sentences: %q", got)
	}
}

// "Sect." and "App." end no sentence, as "Sec." does not (2605.11841).
func TestASectionsAbbreviationEndsNoSentence(t *testing.T) {
	const one = "In App. B, we study a class, and in Sect. 3, we state the main result of it."
	if got := Sentences(one); !slices.Equal(got, []string{one}) {
		t.Errorf("sentences: %q", got)
	}
}

func TestWhatASourceFoundIsToldFromWhatItDid(t *testing.T) {
	for s, want := range map[string]bool{
		"We found that bleaching fell.":             true,
		"Our study is limited to one town.":         true,
		"A service MUST log every call it refuses.": true,
		"We propose a score without a threshold.":   true,
		"The pumps stand in ten towns.":             false,
	} {
		if got := Finds(s); got != want {
			t.Errorf("%q: %v", s, got)
		}
	}
}
