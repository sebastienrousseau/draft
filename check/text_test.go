// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"reflect"
	"testing"

	"github.com/sebastienrousseau/draft/internal/pdf"
	"github.com/sebastienrousseau/draft/refs"
)

func TestASentenceRunsOverLinesAndPastAnAbbreviation(t *testing.T) {
	text := "The method was\ndescribed in Fig. Three of the paper.\n\nA second one."
	got := bodyLines(text, pdf.Document{})
	want := []sentence{
		{line: 1, text: "The method was described in Fig. Three of the paper."},
		{line: 4, text: "A second one."},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// A reference list the text does not contain (one the reader rebuilt, say)
// cannot be skipped by line, so no line is skipped.
func TestAListNotInTheTextSkipsNoLine(t *testing.T) {
	if from, to := listLines("Body text.\n", "[1] A. Smith. Elsewhere."); from != 0 || to != 0 {
		t.Errorf("listLines = %d, %d", from, to)
	}
	got := bodyLines("Body text.\n", pdf.Document{References: "[1] A. Smith. Elsewhere."})
	if len(got) != 1 || got[0].text != "Body text." {
		t.Errorf("bodyLines = %+v", got)
	}
}

func TestIntervalsAndTemplatesAreNotDanglingCitations(t *testing.T) {
	list := []refs.Reference{{Label: "1", Raw: "[1] A. Smith. Routing. 2024."}}
	body := []sentence{
		{line: 1, text: "The bound holds on [0, 1] here."},
		{line: 2, text: `A template \cite{{key}} is left unfilled.`},
		{line: 3, text: "The method is described elsewhere [9]."},
	}
	got := danglingCitations(body, list)
	if len(got) != 1 || got[0].Line != 3 || got[0].Code != CiteDangling {
		t.Errorf("findings = %+v", got)
	}
}
