// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import (
	"slices"
	"strings"
	"testing"
)

// parsed is a list's entries as "label|author|year|title", which is what the
// tests below compare. The lists are cut from published papers.
func parsed(list string) []string {
	var out []string
	for _, r := range Parse(list, "") {
		out = append(out, strings.Join([]string{r.Label, r.FirstAuthor, itoa(r.Year), r.Title}, "|"))
	}
	return out
}

func itoa(n int) string {
	if n == 0 {
		return ""
	}
	return string([]byte{byte('0' + n/1000%10), byte('0' + n/100%10), byte('0' + n/10%10), byte('0' + n%10)})
}

func wantEntries(t *testing.T, list string, want ...string) {
	t.Helper()
	got := parsed(list)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("read\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

const natureHead = `23. Luo, L. et al. Large effective magnetic fields in halides. Science 382, 698 (2023).
24. Davies, C. S. et al. Phononic switching of magnetization. Nature 628, 540 (2024).
25. Basini, M. et al. Terahertz electric-field-driven dynamics. Nature 628, 534 (2024).
`

// A page's footer ran into the label of entry 26, and every entry after it was
// lost: 31 of a paper's 56.
func TestALabelHiddenByAFooterLosesNoEntry(t *testing.T) {
	head := []string{"23|Luo|2023|Large effective magnetic fields in halides", "24|Davies|2024|Phononic switching of magnetization", "25|Basini|2024|Terahertz electric-field-driven dynamics"}
	wantEntries(t, natureHead+`Nature Communications|(2026)17:11818 826. Sivadas, N. & Xiao, D.
Magnetic ground state of monolayers. Phys. Rev. B 91, 235425 (2015).
27. Takano, Y. et al. Magnetic properties and specific heat. J. Magn. 272, 593 (2004).
`, append(head, "26|Sivadas|2015|Magnetic ground state of monolayers", "27|Takano|2004|Magnetic properties and specific heat")...)
	// Two hidden labels in a row, and one the text does not hold at all.
	wantEntries(t, natureHead+`x 26. Sivadas, N. Magnetic ground state. Phys. Rev. 91, 23 (2015).
y 27. Takano, Y. Magnetic properties. J. Magn. 272, 59 (2004).
29. Kang, S. Coherent many-body exciton. Nature 583, 785 (2020).
`, append(head, "26|Sivadas|2015|Magnetic ground state", "27|Takano|2004|Magnetic properties", "29|Kang|2020|Coherent many-body exciton")...)
}

// The number that a line break cuts from a DOI, and one too far ahead, open no
// entry.
func TestANumberInsideAnEntryOpensNone(t *testing.T) {
	head := []string{"23|Luo|2023|Large effective magnetic fields in halides", "24|Davies|2024|Phononic switching of magnetization"}
	list := strings.Join(strings.SplitAfter(natureHead, "\n")[:2], "")
	wantEntries(t, list+"25. Basini, M. Terahertz dynamics. Nature 628,\n27. 534 (2024).\n", append(head, "25|Basini|2024|Terahertz dynamics")...)
	wantEntries(t, list+"25. Basini, M. Terahertz dynamics. Nature 628,\n30. Supplement (2024).\n", append(head, "25|Basini|2024|Terahertz dynamics")...)
	wantEntries(t, list+"25. Basini, M. Terahertz dynamics. Nature 628 (2024).\n29. Kang, S. Coherent exciton. Nature 583 (2020).\n", append(head, "25|Basini|2024|Terahertz dynamics", "29|Kang|2020|Coherent exciton")...)
}

// An APA entry that ends in a DOI has no full stop, and ran into the next.
func TestDatedEntriesEndWhereTheNextOneOpens(t *testing.T) {
	wantEntries(t, `Biamonte, J., Wittek, P., and Lloyd, S. (2017).
Quantum machine learning. Nature 549, 195–202. doi: 10.1038/nature23474
Boyd, R. (1993). Metaphor and theory change. Cambridge, MA: Cambridge
University Press. doi: 10.1017/CBO9781139173865.023
van Bruggen, F., and de Molder, H. (2026). Vacuuming the metaphor.
J. Cult. Cogn. Sci. 1, 41–55. doi: 10.1007/s41809-017-0003-5
Libben, G. (2017). The quantum metaphor and the organization of words.
J. Cult. Cogn. Sci. 1, 41–55.
Save the Children. (2023). Language and learning at home. Save the Children.
`, "|Biamonte|2017|Quantum machine learning", "|Boyd|1993|Metaphor and theory change", "|Bruggen|2026|Vacuuming the metaphor", "|Libben|2017|The quantum metaphor and the organization of words", "|Save the Children|2023|Language and learning at home")
	// PeerJ gives the initials without full stops.
	wantEntries(t, `Bright M, Giere O. 2005. Microbial symbiosis in Annelida. Symbiosis
38:1–45 DOI 10.1007/s002270050722.
Zhou Z, Cui Y, Zhang X. 2024. Amide naphthotube as a sequestration agent.
Theranostics 14:5219–5234 DOI 10.7150/thno.93654.
Lum F-M, Torres-Ruesta A. 2022. Monkeypox immunology. Nature Reviews 22:597
DOI 10.1038/s41577-022-00775-4.
Ribeiro PJ Jr, Diggle PJ. 2024. Analysis of geostatistical data. Technical
report. DOI 10.32614/CRAN.package.geoR.
Lee S. 2025. A trial of a multi-porous catheter. Journal of Clinical
Medicine 14:4215 DOI 10.3390/jcm14124215.
`, "|Bright|2005|Microbial symbiosis in Annelida", "|Zhou|2024|Amide naphthotube as a sequestration agent", "|Lum|2022|Monkeypox immunology", "|Ribeiro|2024|Analysis of geostatistical data", "|Lee|2025|A trial of a multi-porous catheter")
}

// "In" at the end of a line awaits the book's editors, not a new entry.
func TestEditorsOpenNoDatedEntry(t *testing.T) {
	wantEntries(t, `Boyd, R. (1993). Metaphor and theory change. In
Ortony, A., and Smith, B. (Eds.), Metaphor and Thought. Cambridge.
Black, M. (1962). Models and Metaphors in Language. Ithaca.
Hu, Z. (2004). Cognitive Metaphorology of Chinese. Beijing.
`, "|Boyd|1993|Metaphor and theory change", "|Black|1962|Models and Metaphors in Language", "|Hu|2004|Cognitive Metaphorology of Chinese")
}

func TestIdentifiersCutByALineBreak(t *testing.T) {
	for _, tc := range []struct{ first, next, doi, arxiv string }{
		{"doi:10.", "1023/A:1010933404324", "10.1023/A:1010933404324", ""},
		{"https://doi.org/10.1145/3477495.", "3531833", "10.1145/3477495.3531833", ""},
		{"doi:10.5281/zenodo.", "22085303", "10.5281/zenodo.22085303", ""},
		{"https://doi.org/10.1126/", "science.adi9601 (2023).", "10.1126/science.adi9601", ""},
		{"https://doi.org/10.1016/B978-0-44", "4-64032-1.00014-X (2019).", "10.1016/B978-0-444-64032-1.00014-X", ""},
		{"https://arxiv.org/abs/2603.2", "9919.", "", "2603.29919"},
		{"https://arxiv.org/abs/2603.29919", "2026.", "", "2603.29919"},
		// The page's text puts a space, the DOI again, a footer or the page's
		// number against it.
		{"https://doi.org/10.1016", "/j.envint.2025.109416 (2025).", "10.1016/j.envint.2025.109416", ""},
		{"URL: https://doi.org/10.1561/1500000019.doi:10.1561/1500000019.", "", "10.1561/1500000019", ""},
		{"doi: 10.1086/32407110.3389/fpsyg.2026.2020046", "", "10.1086/324071", ""},
		{"DOI 10.1093/molbev/msi105.16/20", "", "10.1093/molbev/msi105", ""},
		{"CoRR, abs/2502.03444, 2025.", "", "", "2502.03444"},
		{"ArXiv, abs/2303.04660, 2023.", "", "", "2303.04660"},
		{"ArXiv DOI 10.48550/arXiv.2404.16490.", "", "10.48550/arXiv.2404.16490", "2404.16490"},
		// These end where the line does.
		{"https://doi.org/10.1145/3477495.", "Accessed 2024.", "10.1145/3477495", ""},
		{"https://doi.org/10.1145/3477495.", "2024. Reprint.", "10.1145/3477495", ""},
		{"https://doi.org/10.1145/3477495", "pages 4-9.", "10.1145/3477495", ""},
	} {
		got := Parse("[1] A. Smith. On the reading of lists. 2023. "+tc.first+"\n"+tc.next+"\n", "")
		if len(got) != 1 || got[0].DOI != tc.doi || got[0].ArXiv != tc.arxiv {
			t.Errorf("%q then %q: read %+v, want DOI %q and arXiv %q", tc.first, tc.next, got, tc.doi, tc.arxiv)
		}
	}
}

func TestTitlesReadWhole(t *testing.T) {
	for _, tc := range []struct{ entry, title string }{
		{"Gechev, A., Kane, N. M. & van der Star, R. Potential risks of iatrogenic complications. Clin. Pract. 1, 62 (2016).", "Potential risks of iatrogenic complications"},
		{"Sundaramoorthy, N. S., Selva Ganesan, S. & Nagarajan, S. Restoring colistin sensitivity. Sci. Rep. 9, 1 (2019).", "Restoring colistin sensitivity"},
		{"Szereday, S. et al. Species-specific retention vs. recovery of coral tolerance. Commun. Biol. 8, 1294 (2025).", "Species-specific retention vs. recovery of coral tolerance"},
		{"Kemp, D. W. et al. Dynamics of Symbiodinium spp. before and after bleaching. Limnol. 59, 788 (2014).", "Dynamics of Symbiodinium spp. before and after bleaching"},
		{"Yamba, K. et al. Carriage of Enterococcus spp. JAC Resist. 5, 12 (2023).", "Carriage of Enterococcus spp"},
		{"Szereday, S. et al. Back-to-back events in Malaysia (2019–2020) selectively affect corals. Mar. Biol. 171, 1 (2024).", "Back-to-back events in Malaysia (2019–2020) selectively affect corals"},
		{"Amir Mohammadi and Eva Zangerle. 2024. Are We Explaining the Same Recommenders? Incorporating Performance for evaluating Explainers. In RecSys ’24.", "Are We Explaining the Same Recommenders? Incorporating Performance for evaluating Explainers"},
		{"Desai, R. H. (2022). Are metaphors embodied? The neural evidence. Psychol. Res. 86, 24.", "Are metaphors embodied? The neural evidence"},
		{"Desai, R. H. (2022). Are metaphors embodied? Journal of experimental psychology. 86, 24.", "Are metaphors embodied?"},
		{"Desai, R. H. (2022). Are metaphors embodied? Nature 86, 24.", "Are metaphors embodied?"},
		{"Marco Ribeiro and Carlos Guestrin. 2016. “Why Should I Trust You?”: Explaining the Predictions of Any Classifier. In KDD.", "“Why Should I Trust You?”: Explaining the Predictions of Any Classifier"},
	} {
		if got := Parse("[1] "+tc.entry, ""); len(got) != 1 || got[0].Title != tc.title {
			t.Errorf("%s\n got %q\nwant %q", tc.entry, got[0].Title, tc.title)
		}
	}
}

func TestFullerKeepsTheListWithMoreWholeEntries(t *testing.T) {
	short := "1.\n2.\n3.\nLuo, L. Magnetic fields in halides. Science 382, 698 (2023).\n"
	if got := Fuller(short, natureHead); got != natureHead {
		t.Errorf("Fuller kept %q", got)
	}
	if got := Fuller(natureHead, short); got != natureHead {
		t.Errorf("Fuller kept %q", got)
	}
	other := strings.ReplaceAll(natureHead, "Nature", "Science")
	if got := Fuller(natureHead, other); got != natureHead {
		t.Error("two readings as full as each other: the first is kept")
	}
	// An entry run into the text around it is not a whole one.
	run := "[1] Luo, L. Magnetic fields. Science 382 (2023). "
	if n := wholeEntries(run + strings.Repeat("x", maxEntryLen-len(run)+4)); n != 1 {
		t.Errorf("an entry of the longest length counts %d", n)
	}
	if n := wholeEntries(run + strings.Repeat("x", maxEntryLen-len(run)+5)); n != 0 {
		t.Errorf("a longer entry counts %d", n)
	}
}

func TestMarkersOfOtherStyles(t *testing.T) {
	list := []Reference{
		{ID: "k", FirstAuthor: "Koza", Year: 1994}, {ID: "m", FirstAuthor: "Mnih", Year: 2015},
		{ID: "l", FirstAuthor: "Li", Year: 2026}, {ID: "la", FirstAuthor: "Li", Year: 2026, YearLetter: "a"},
		{ID: "lb", FirstAuthor: "Li", Year: 2026, YearLetter: "b"},
		{ID: "f1", FirstAuthor: "Fox", Year: 2020}, {ID: "f2", FirstAuthor: "Fox", Year: 2020},
		{ID: "who", FirstAuthor: "WHO", Year: 2023},
		{ID: "meta", FirstAuthor: "Meta", Year: 2025},
	}
	for _, tc := range []struct{ text, cited, unresolved string }{
		{"Search over programs [Koza, 1994, Mnih et al., 2015].", "k m", ""},
		{"Search over programs [Koza, 1994; Mnih et al., 2015].", "k m", ""},
		{"Koza’s (1994) domains and Koza's (1994) rules.", "k", ""},
		{"Skills help (Li, 2026).", "l", ""},
		{"Skills help (Li et al., 2026a).", "la", ""},
		{"Skills help (Li et al., 2025c).", "", "Li, 2025c"},
		{"40th Conference on Neural Information Processing Systems (NeurIPS 2026).", "", ""},
		{"The guidance changed (OpenAI 2026).", "", "OpenAI, 2026"},
		{"See quantum-analogies (Accessed August 28, 2026).", "", ""},
		{"The study ran (March 2023 - February 2024) in full.", "", ""},
		{"Approved (Reference No. BREC 00003640 − 2021).", "", ""},
		{"See Koza [1994] and Mnih and Lee [2015].", "k m", ""},
		{"Search [e.g., Koza, 1994].", "k", ""},
		{"Shifts occur (see Table 2; Koza, Williams & Fisher, 1994).", "k", ""},
		{"Shifts occur (Li et al., 2026a, b).", "la lb", ""},
		{"Shifts occur (Li et al., 2024, 2026b).", "lb", "Li, 2024"},
		// Several fit, so none is linked, and nothing is wrong with the text.
		{"As shown (X. Fox et al., 2020; W. Fox et al., 2020).", "", ""},
		{"The model [Meta AI, 2025] is open.", "meta", ""},
		{"The body (WHO, 2023) is.", "who", ""},
		{"The body [IEEE, 2025] is not.", "", "IEEE, 2025"},
		{"We use [G22] and [3] here.", "", ""},
	} {
		var open []string
		for _, m := range Markers(tc.text) {
			open = append(open, m.Unresolved(list)...)
		}
		if got := strings.Join(Cited(tc.text, list), " "); got != tc.cited || strings.Join(open, ";") != tc.unresolved {
			t.Errorf("%s\ncites %q, unresolved %q; want %q and %q", tc.text, got, open, tc.cited, tc.unresolved)
		}
	}
	numbered := []Reference{{ID: "1", Label: "1"}}
	if got := Markers("As in [2] and [G22].")[0].Unresolved(numbered); len(got) != 1 || got[0] != "2" {
		t.Errorf("[2] in a numbered list: %q", got)
	}
	if got := Markers("As in [G22].")[0].Unresolved(numbered); len(got) != 0 {
		t.Errorf("[G22] in a numbered list: %q", got)
	}
}

func TestRaisedNumbersAreReadAsCitations(t *testing.T) {
	for text, want := range map[string]string{
		"genotypes5,8–10. More.":             "5 8 9 10",
		"on a primary axis1. More":           "1",
		"was corrected.12 More":              "12",
		"coral reefs1,2":                     "1 2",
		"as CD19 and H2O and x2 are no word": "",
		"the year in2024 is too long":        "",
		"covid19x":                           "",
	} {
		if got := strings.Join(Superscripts(text), " "); got != want {
			t.Errorf("Superscripts(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestMentionedCountsEveryEntryThatFits(t *testing.T) {
	list := []Reference{{ID: "f1", FirstAuthor: "Fox", Year: 2020}, {ID: "f2", FirstAuthor: "Fox", Year: 2020}, {ID: "n", FirstAuthor: "Nye", Year: 2020}}
	if got := Markers("As shown (X. Fox et al., 2020).")[0].Mentioned(list); len(got) != 2 || slices.Contains(got, "n") {
		t.Errorf("Mentioned = %v", got)
	}
}
