// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"slices"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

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
