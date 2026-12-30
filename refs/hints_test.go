// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import "testing"

func TestAQuickLookNeverHidesAMatch(t *testing.T) {
	for name, c := range map[string]struct {
		pat   hinted
		texts []string
	}{
		"doi":            {doiPat, []string{"10.1038/x"}},
		"doi with a gap": {doiGap, []string{"10.1038 /x", "10.1038\t/x", "10.1038\n/x", "10.1038\f/x", "10.1038\r/x"}},
		"arXiv":          {arxivPat, []string{"ARXIV:2604.05018", "corr, abs/2604.05018", "CoRR abs/2604.05018", "https://arxiv.org/pdf/2604.05018"}},
		"link":           {urlPat, []string{"https://a.org", "http://a.org"}},
		"retrieval date": {accessed, []string{"Accessed 2 May", "RETRIEVED on 2 May", "visited: 2 May"}},
		"quoted title":   {quotedTitle, []string{`"A title in quotes"`, "“A title in quotes”"}},
		"single quotes":  {singleQuoted, []string{"(2018) 'A longer title', J", "(2018) ‘A longer title’, J"}},
		"quoted opening": {quotedOpening, []string{`A. "Why trust it?": Explaining it`, "A. “Why trust it?”: Explaining it"}},
		"double stop":    {doubleStop, []string{"Lu et al.. A"}},
		"honorific":      {honorific, []string{"Dr. A", "Prof. A"}},
		"ISBN":           {isbnCandidatePat, []string{"isbn 0-201-89685-0", "ISBN: 0201896850", "978-0-306-40615-7", "979-10-90636-07-1"}},
	} {
		for _, text := range c.texts {
			for _, whole := range []string{text, "Before it, " + text + " and after"} {
				if c.pat.MatchString(whole) && !c.pat.in(whole) {
					t.Errorf("%s: %q matches and the quick look says it cannot", name, whole)
				}
			}
			if !c.pat.MatchString(text) {
				t.Errorf("%s: %q does not match, so it shows nothing", name, text)
			}
		}
		if c.pat.in("Lane, P. A plain book") {
			t.Errorf("%s: the quick look finds a hint in a plain entry", name)
		}
	}
}

func TestATextHoldsAHintInAnyLetters(t *testing.T) {
	for text, want := range map[string]bool{"": false, "x": false, "xi": false, "XiV": true, "arxiv": true, "a xi v": false, "é xIv": true} {
		if got := holdsFold(text, "xiv"); got != want {
			t.Errorf("holdsFold(%q) = %v", text, got)
		}
	}
}
