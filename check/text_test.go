// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/internal/pdf"
	"github.com/sebastienrousseau/draft/refs"
)

func TestASentenceRunsOverLinesAndPastAnAbbreviation(t *testing.T) {
	text := "The method was\ndescribed in Fig. Three of the paper.\n\nA second one."
	got := bodyLines(text, pdf.Document{}, "")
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
	got := bodyLines("Body text.\n", pdf.Document{References: "[1] A. Smith. Elsewhere."}, "[1] A. Smith. Elsewhere.")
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
	got := danglingCitations(withMarks(body), list)
	if len(got) != 1 || got[0].Line != 3 || got[0].Code != CiteDangling {
		t.Errorf("findings = %+v", got)
	}
}

// The list was read in the order the page was drawn, so its lines stand
// elsewhere in the text: "[7]" at the head of one cites nothing.
func TestBodyLeavesOutTheLinesOfADrawnList(t *testing.T) {
	text := "A claim [1].\n\n[7] A. Smith. Routing. 2024.\n\nAnother claim [7].\n"
	got := bodyLines(text, pdf.Document{}, "[7] A. Smith. Routing. 2024.")
	if len(got) != 2 || got[0].text != "A claim [1]." || got[1].text != "Another claim [7]." {
		t.Errorf("body = %+v", got)
	}
}

func TestCheckReadsTheFullerList(t *testing.T) {
	drawn := "[1] A. Smith. Routing for small models. 2024.\n[2] B. Jones. Caching at scale. 2021.\n[3] C. Brown. The Book of Routing. 1999.\n"
	text := "A claim [1], another [2] and a third [3].\n\nReferences\nother column\n"
	opts := Options{DrawnList: func(context.Context) string { return drawn }}
	if rep := Check(t.Context(), "p.pdf", text, opts); rep.Summary.References != 3 || rep.Summary.Cited != 3 {
		t.Errorf("with the drawn list: %+v", rep.Summary)
	}
	if rep := Check(t.Context(), "p.pdf", text, Options{}); rep.Summary.References != 0 {
		t.Errorf("without it: %+v", rep.Summary)
	}
}

// A running header stood in the list, so the list is not in the text whole.
func TestBodyLeavesOutAListWithoutItsHeaders(t *testing.T) {
	text := "A claim [1].\n\n[1] A. Smith. Transactions on\nRunning Header 7\nMachine Learning Research (2026).\nShort (2026)\n"
	list := "[1] A. Smith. Transactions on\nMachine Learning Research (2026).\nShort (2026)"
	var got []string
	for _, s := range bodyLines(text, pdf.Document{References: list}, list) {
		got = append(got, s.text)
	}
	// "Short (2026)" is under the length that is looked for.
	if want := []string{"A claim [1].", "Running Header 7", "Short (2026)"}; !reflect.DeepEqual(got, want) {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestANumberedItemIsNoCitation(t *testing.T) {
	text := "Rules follow [1].\n\n[8] Avoid detours.\n\n[9] shows that detours cost.\n\nReferences\n[1] A. Smith. Routing for small models. 2024.\n[2] B. Jones. Caching at scale. 2021.\n[3] C. Brown. The Book of Routing. 1999.\n"
	var got []string
	for _, f := range Check(t.Context(), "p.md", text, Options{}).Findings {
		if f.Code == CiteDangling {
			got = append(got, f.Evidence)
		}
	}
	if !reflect.DeepEqual(got, []string{"[9]"}) {
		t.Errorf("dangling = %q, want only [9]", got)
	}
}

const threeEntries = "\n\nReferences\n[1] A. Smith. Routing for small models. 2024.\n[2] B. Jones. Caching at scale. 2021.\n[3] C. Brown. The Book of Routing. 1999.\n"

// reported is the evidence or entry of each finding of a code, and the notes.
func reported(t *testing.T, text, code string) ([]string, string) {
	t.Helper()
	rep := Check(t.Context(), "p.md", text, Options{})
	var out []string
	for _, f := range rep.Findings {
		if f.Code == code {
			out = append(out, f.Evidence+f.Reference)
		}
	}
	return out, strings.Join(rep.Notes, "; ")
}

func TestSuperscriptsTellWhichEntriesAreCited(t *testing.T) {
	got, notes := reported(t, "Reefs are lost1,3. More are."+threeEntries, RefUncited)
	if len(got) != 0 || !strings.Contains(notes, "no number was found for 1 of 3 entries") {
		t.Errorf("reported %q, notes %q", got, notes)
	}
	if rep := Check(t.Context(), "p.md", "Reefs are lost1,3. More are."+threeEntries, Options{}); rep.Summary.Cited != 2 {
		t.Errorf("%d cited, want the 2 that a raised number names", rep.Summary.Cited)
	}
	// One number on a word is no way of citing.
	got, notes = reported(t, "Reefs are lost [1], as covid19 and wave3 show."+threeEntries, RefUncited)
	if len(got) != 2 || strings.Contains(notes, "superscript") {
		t.Errorf("reported %q, notes %q", got, notes)
	}
}

// A list where every entry is reported as uncited says nothing of the paper.
func TestNoCitationReadIsSaidOnce(t *testing.T) {
	got, notes := reported(t, "Reefs are lost."+threeEntries, RefUncited)
	if len(got) != 0 || !strings.Contains(notes, "no citation of a listed entry was recognised") {
		t.Errorf("reported %q, notes %q", got, notes)
	}
}

func TestARunningHeaderCitesNothing(t *testing.T) {
	line := "Liu et al. (2026), PeerJ\n\n"
	if got, _ := reported(t, "Lost [1].\n\n"+strings.Repeat(line, minRunning)+threeEntries, CiteDangling); len(got) != 0 {
		t.Errorf("reported %q", got)
	}
	if got, _ := reported(t, "Lost [1].\n\n"+strings.Repeat(line, minRunning-1)+threeEntries, CiteDangling); len(got) != minRunning-1 {
		t.Errorf("a line that stands less often: reported %q", got)
	}
}

func TestHiddenDashesAreNotReported(t *testing.T) {
	if got := hiddenFindings([]pdf.Hidden{{Page: 1, Text: "- - - - - - - - - - - -"}}); len(got) != 0 {
		t.Errorf("reported %+v", got)
	}
}

// Only a list read otherwise than the text is looked for line by line. A sentence
// that quotes an entry of a list found whole is still a sentence.
func TestASentenceThatQuotesAnEntryStaysInTheBody(t *testing.T) {
	list := "[1] A. Smith. Routing for small models. 2024."
	got := bodyLines("Routing for small models.\n\nReferences\n"+list+"\n", pdf.Document{References: list}, list)
	if len(got) == 0 || got[0].text != "Routing for small models." {
		t.Errorf("body = %+v", got)
	}
}

func TestOnlyALineOfTwelveLettersIsLookedForInAList(t *testing.T) {
	for line, want := range map[string]bool{"abc def ghi jkl": true, "abc def ghi jk": false, "abc def ghi xyz": false} {
		if got := ofList(line, "zabcdefghijklz"); got != want {
			t.Errorf("ofList(%q) = %v", line, got)
		}
	}
}

func TestANoteOnRaisedNumbersCountsOnlyWhatIsMissing(t *testing.T) {
	list := []refs.Reference{
		{ID: "a", Label: "1", Source: "p", Raw: "A. Smith. 2024.", Year: 2024},
		{ID: "b", Label: "2", Source: "p", Raw: "B. Jones. 2021.", Year: 2021},
		{ID: "c", Label: "3", Source: "p", Raw: "C. Brown. 1999.", Year: 1999},
	}
	for text, want := range map[string]string{"in coral reefs1,2,3.": "", "in coral reefs1,2.": "for 1 of 3 entries"} {
		var rep Report
		rep.addUncited(list, withMarks([]sentence{{line: 1, text: text}}), "p")
		notes := strings.Join(rep.Notes, "\n")
		if !strings.Contains(notes, "superscript numbers") || !strings.Contains(notes, want) || strings.Contains(notes, "no number was found") != (want != "") || len(rep.Findings) != 0 {
			t.Errorf("%q: notes %q, findings %v", text, notes, rep.Findings)
		}
	}
}
