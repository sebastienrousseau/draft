// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"slices"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/internal/pdf"
)

// Where no reliable model judged it, what a review tells of a study it cites is
// not its own finding (PMC13865984, 2027-01-01).
func TestWhatACitedStudyFoundIsNotQuotedUnjudged(t *testing.T) {
	const quote = "Loss of water was higher in the nine old towns than in the new ones."
	for body, want := range map[string]bool{
		"Pumps in towns were counted (Yao et al., 2023). " + quote:                 false,
		"Pumps in towns were counted [12]. " + quote:                               false,
		"We counted the pumps in towns as others did (Yao et al., 2023). " + quote: true,
		"Pumps in towns were counted in May. " + quote:                             true,
	} {
		at := newSettings([]pdf.Section{{Label: "a", Body: body}}).of(claims.Record{SourceQuote: quote, Section: "a"})
		if got := at.serves(true); got != want {
			t.Errorf("%q: %v, want %v", body, got, want)
		}
		if !at.serves(false) {
			t.Errorf("%q: refused where a model judged it", body)
		}
	}
	credited := "Loss of water was higher in the nine old towns (Yao et al., 2023)."
	at := newSettings([]pdf.Section{{Label: "a", Body: "Pumps were counted in May. " + credited}}).of(claims.Record{SourceQuote: credited, Section: "a"})
	if at.serves(true) {
		t.Error("a sentence that credits another study was quoted")
	}
}

// "4.3." ends no sentence: what follows is a heading (PMC13906721,
// 2027-01-01). A value at the start of a line is not a section's number.
func TestASectionsNumberEndsNoSentence(t *testing.T) {
	for before, want := range map[string]string{
		"This holds for towns.\n4.3. Loss of Water Between Old and New Towns\nPumps lose more than wells.": "",
		"The mean loss was\n4.3. Loss of water was high in May.":                                           "Loss of water was high in May.",
		"This holds for towns. Pumps lose more than wells.":                                                "Pumps lose more than wells.",
	} {
		if got := lastSentence(before); got != want {
			t.Errorf("%q: %q, want %q", before, got, want)
		}
	}
	const quote = "Loss of Water Between Old and New Towns\nPumps lose more than wells."
	at := newSettings([]pdf.Section{{Label: "a", Body: "This holds for towns.\n4.3. " + quote}}).of(claims.Record{SourceQuote: quote, Section: "a"})
	if at != (setting{}) {
		t.Errorf("a quotation opens on a heading: %+v", at)
	}
}

// A paper's year is the one its journal prints, not the first on the page:
// "held between 2022 and 2024" (PMC13880723, 2027-01-01).
func TestAJournalsYearComesBeforeOthers(t *testing.T) {
	for head, want := range map[string]string{
		"Talks were held in 2022.\nJMIR Form Res 2026 | vol. 10 | e99382 | p. 1": "2026",
		"Talks were held in 2022.\n© 2026 The Authors":                           "2026",
		"Talks were held in 2022.\nPublished: 4 May 2026":                        "2026",
		"Talks were held in 2022.":                                               "2022",
	} {
		if got := printedYear(head, head); got != want {
			t.Errorf("%q: %s, want %s", head, got, want)
		}
	}
}

// A limitation is no headline: where the one finding is too long to be read
// alone, nothing leads, and no claim is lost (PMC13862610, 2027-01-01).
func TestALimitationDoesNotLeadAlone(t *testing.T) {
	long := claims.Record{Type: "result", SourceQuote: "We found that the loss of water was 12% higher in the old towns than in the new ones; the pumps of the old ones were older."}
	limit := claims.Record{Type: "limitation", SourceQuote: "We did not control for the income of the nine towns."}
	if labelOf(long) != "Finding" || labelOf(limit) != "Limitation" {
		t.Fatalf("the claims are a %s and a %s", labelOf(long), labelOf(limit))
	}
	r := digestRunner(t, &localQuoter{})
	lead, rest, err := r.leadOf(context.Background(), []claims.Record{long, limit})
	if err != nil || len(lead) != 0 || !slices.Equal(rest, []claims.Record{long, limit}) {
		t.Errorf("lead %v, rest %v, %v", lead, rest, err)
	}
}
