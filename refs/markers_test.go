// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import (
	"slices"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/refs/bibtex"
)

var numbered = Parse(`[1] A. Smith. Routing. 2021.
[2] B. Jones. Scaling. 2022.
[3] C. Lee. Sparsity. 2023.
[4] D. Kim. Depth. 2024.
[5] E. Park. Width. 2025.`, "p")

var authorYear = Parse(`Lu, C., Lange, R. (2024). The AI scientist. arXiv preprint arXiv:2408.06292.
Yamada, Y. (2025). The AI scientist v2. arXiv preprint arXiv:2504.08066.
Technion-Kishony Lab. (2024). data-to-paper. https://github.com/Technion-Kishony-lab/data-to-paper.
Smith, A. (2023a). Routing. NeurIPS.
Smith, A. (2023b). Scaling. ICML.`, "p")

func ids(list []Reference, pick ...int) []string {
	out := make([]string, 0, len(pick))
	for _, i := range pick {
		out = append(out, list[i].ID)
	}
	return out
}

func TestCitedReadsNumberedMarkers(t *testing.T) {
	cases := map[string][]int{
		"as shown in [2].":                  {1},
		"prior routers [1, 3] did not.":     {0, 2},
		"several works [2–4] report it.":    {1, 2, 3},
		"several works [2-4, 1] report it.": {1, 2, 3, 0},
		"no citation here, 2021.":           nil,
		"an entry the list lacks [9].":      nil,
	}
	for text, want := range cases {
		if got := Cited(text, numbered); !slices.Equal(got, ids(numbered, want...)) {
			t.Errorf("Cited(%q) = %q, want %q", text, got, ids(numbered, want...))
		}
	}
}

func TestCitedReadsAuthorYearMarkers(t *testing.T) {
	cases := map[string][]int{
		"The AI Scientist-v1 (Lu et al., 2024) introduced drafting.":                    {0},
		"v2 (Yamada et al., 2025) increases autonomy.":                                  {1},
		"(Lu et al., 2024; Yamada et al., 2025) automate research.":                     {0, 1},
		"data-to-paper (Technion-Kishony Lab, 2024) translates results.":                {2},
		"As Lu et al. (2024) show, templates help.":                                     {0},
		"Two papers by Smith (Smith, 2023) cannot be told apart, so neither is linked.": nil,
		"A year alone (2024) is not a citation.":                                        nil,
		"A table reference (see Table 2, 2024) is not one either.":                      nil,
	}
	for text, want := range cases {
		if got := Cited(text, authorYear); !slices.Equal(got, ids(authorYear, want...)) {
			t.Errorf("Cited(%q) = %q, want %q", text, got, ids(authorYear, want...))
		}
	}
}

func TestCitedReadsTeXKeys(t *testing.T) {
	list := FromBibTeX(mustParseBib(t, `@article{smith21, author={Smith, A.}, title={Routing}, year=2021}
@misc{jones22, author={B. Jones}, title={Scaling}, year={2022}}`), "refs.bib")
	if got := Cited(`Routing \cite{smith21} and scaling \citep[p.~3]{jones22,missing}.`, list); !slices.Equal(got, ids(list, 0, 1)) {
		t.Errorf("Cited = %q", got)
	}
}

func TestCitedNamesEachReferenceOnce(t *testing.T) {
	if got := Cited("[1] and again [1, 2].", numbered); !slices.Equal(got, ids(numbered, 0, 1)) {
		t.Errorf("Cited = %q", got)
	}
}

func TestARangeIsCapped(t *testing.T) {
	if got := expandLabels("1-9999"); len(got) != 1 {
		t.Errorf("a garbled range expanded to %d labels", len(got))
	}
	if got := expandLabels("5-3"); !slices.Equal(got, []string{"5-3"}) {
		t.Errorf("a backwards range = %q", got)
	}
}

func FuzzMarkers(f *testing.F) {
	f.Add("(Lu et al., 2024; Yamada, 2025) and [1, 3-5] and \\cite{a,b}")
	f.Fuzz(func(t *testing.T, text string) {
		for _, m := range Markers(text) {
			if len(m.Labels) > maxRange*20 {
				t.Fatalf("%d labels from %q", len(m.Labels), m.Text)
			}
		}
		_ = Cited(text, numbered)
	})
}

func mustParseBib(t *testing.T, src string) []bibtex.Entry {
	t.Helper()
	e, err := bibtex.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestMarkerEdgeCases(t *testing.T) {
	if got := leadAuthor("Smith & Jones"); got != "Smith" {
		t.Errorf("leadAuthor = %q", got)
	}
	if got := lastWord("  "); got != "" {
		t.Errorf("lastWord = %q", got)
	}
	if _, _, ok := numberRange("x-3"); ok {
		t.Error("numberRange read a range from text")
	}
	if got := expandLabels("RVW13, 2"); !slices.Equal(got, []string{"RVW13", "2"}) {
		t.Errorf("expandLabels = %q", got)
	}
	// A part of a parenthetical that is not a citation leaves the others.
	if got := authorYears("Lu et al., 2024; see the appendix"); len(got) != 1 || got[0].Author != "Lu" {
		t.Errorf("authorYears = %+v", got)
	}
}

func TestFromBibTeXForms(t *testing.T) {
	list := FromBibTeX(mustParseBib(t, `@article{a, author={Dan He and Chen Lee}, title={Routing}, year={2021}, eprinttype={arxiv}, eprint={2101.00001}, doi={https://doi.org/10.1/x}}
@misc{b, title={No author}}`), "refs.bib")
	if a := list[0]; a.FirstAuthor != "He" || a.ArXiv != "2101.00001" || a.DOI != "10.1/x" || a.Year != 2021 {
		t.Errorf("entry a = %+v", a)
	}
	if b := list[1]; b.FirstAuthor != "" || b.Raw != "No author." {
		t.Errorf("entry b = %+v", b)
	}
	if got := firstNonEmpty("", ""); got != "" {
		t.Errorf("firstNonEmpty = %q", got)
	}
}

func TestStripMarkersLeavesTheSentence(t *testing.T) {
	cases := map[string]string{
		"CycleResearcher (Weng et al., 2024) requires a reference list.": "CycleResearcher requires a reference list.",
		"Routing helps [3, 7] , and scales [12] ; it works [4]: well.":   "Routing helps, and scales; it works: well.",
		"No markers at 85% here.": "No markers at 85% here.",
	}
	for in, want := range cases {
		if got := StripMarkers(in); got != want {
			t.Errorf("StripMarkers(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMarkerEntriesAndUnresolvedParts(t *testing.T) {
	list := Parse("[1] Lu, C. (2024). The AI scientist.\n[2] Yamada, Y. (2025). The AI scientist v2.\n[3] Smith, A. (2023). Routing.", "p")
	list[0].Key = "lu24"
	for _, tc := range []struct {
		text       string
		entries    int
		unresolved string
	}{
		{"as shown [1, 2, 9]", 2, "9"},
		{`see \cite{lu24,nope}`, 1, "nope"},
		{"(Lu et al., 2024; Brown, 2020)", 1, "Brown, 2020"},
		{"[3]", 1, ""},
	} {
		m := Markers(tc.text)[0]
		if got := len(m.Entries(list)); got != tc.entries {
			t.Errorf("%q: %d entries", tc.text, got)
		}
		if got := strings.Join(m.Unresolved(list), ";"); got != tc.unresolved {
			t.Errorf("%q: unresolved %q, want %q", tc.text, got, tc.unresolved)
		}
	}
}
