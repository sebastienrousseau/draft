// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import "testing"

// The entries are made up in the shapes that eight journal papers nobody had
// read before set theirs in (2026-12-31).

// A DOI cut at the end of a line was called fabricated.
func TestADOIIsReadOverTheLastLineOfItsEntry(t *testing.T) {
	for cut, want := range map[string]string{
		"https://doi.org/10.2174/1573403X1\n1309020008.":           "10.2174/1573403X11309020008",
		"https://doi.org/10.1016/j.cpca.2024.102\n675.":            "10.1016/j.cpca.2024.102675",
		"https://doi.org/10.5152/akd.2014.573\n1 .":                "10.5152/akd.2014.5731",
		"doi: 10.1039/D5FO0\n3349G":                                "10.1039/D5FO03349G",
		"https://doi.org/10\n.1002/ehf2.14907.":                    "10.1002/ehf2.14907",
		"https://doi\n.org/10.1002/ejhf.21":                        "10.1002/ejhf.21",
		"https://doi.org/10.12659/msm.89\n8103.\nPublisher's note": "10.12659/msm.898103",
		"https://doi.org/10.1145/3632903\n10–18":                   "10.1145/3632903",
		"https://doi.org/10.1145/3632903\n16/20":                   "10.1145/3632903",
		// What follows a whole DOI is not part of it.
		"https://doi.org/10.1002/ejhf.21\n2019.":           "10.1002/ejhf.21",
		"https://doi.org/10.1002/ejhf.21\n[CrossRef]":      "10.1002/ejhf.21",
		"https://doi.org/10.1002/ejhf.21\naccessed":        "10.1002/ejhf.21",
		"https://doi.org/10.1002/ejhf.21\n12 pages in all": "10.1002/ejhf.21",
	} {
		if got := Parse("1. Kane I, Moss L. Lake levels in winter. Lake Res. 2013;9:1. "+cut, "x")[0].DOI; got != want {
			t.Errorf("%q: DOI %q, want %q", cut, got, want)
		}
	}
}

func TestADOIKeepsTheBracketsOfAnOldJournal(t *testing.T) {
	for printed, want := range map[string]string{
		"10.1002/(SICI)1097-0061(199905)\n15:7<601::AID-YEA390>3.0.CO;2-N": "10.1002/(SICI)1097-0061(199905)15:7<601::AID-YEA390>3.0.CO;2-N",
		"10.1890/0012-9615(2001)071%5B0137:CDPOPA%5D2.0.CO;2)":             "10.1890/0012-9615(2001)071[0137:CDPOPA]2.0.CO;2",
		"10.1000/half%5":                     "10.1000/half%5",
		"10.1000/a1<https://example.org/a1>": "10.1000/a1",
	} {
		if got := Parse("1. Kane I, Moss L. Lake levels in winter. Lake Res. 1999;9:1. doi:"+printed, "x")[0].DOI; got != want {
			t.Errorf("%q: DOI %q, want %q", printed, got, want)
		}
	}
}

func TestAnAuthorNameBrokenByASoftHyphenOpensAnEntry(t *testing.T) {
	const list = "Kane I, Holt B. 2013. Lakes in winter. Lake Research 9:1–4. DOI: https://doi.org/10.1000/a1, PMID: 11\n" +
		"Moss L, Reyes-\u00adHolt A. 2015. Lakes in spring. Lake Research 11:5–9. DOI: https://doi.org/10.1000/a2, PMID: 12\n" +
		"Reyes-\u00adHolt A, Kane I. 2016. Lakes in summer. Lake Research 12:1–3. DOI: https://doi.org/10.1000/a3\n" +
		"Stone P, van der Holt B, Kane I. 2017. Lakes in autumn. Lake Research 13:1–3. DOI: https://doi.org/10.1000/a4\n"
	got := Parse(list, "x")
	if len(got) != 4 {
		t.Fatalf("%d entries of 4: %+v", len(got), got)
	}
	for i, want := range []string{"Lakes in winter", "Lakes in spring", "Lakes in summer", "Lakes in autumn"} {
		if got[i].Title != want || got[i].DOI != "10.1000/a"+string(rune('1'+i)) {
			t.Errorf("entry %d: %q, %s", i, got[i].Title, got[i].DOI)
		}
	}
	if got[2].FirstAuthor != "Reyes-Holt" {
		t.Errorf("first author %q", got[2].FirstAuthor)
	}
}

// The last number of the pages was taken for the year.
func TestTheYearIsTheOneBeforeTheVolumeAndPages(t *testing.T) {
	for entry, want := range map[string]int{
		"Kane, I.; Moss, L. Lake levels in winter. Eur. J. Lakes 2021, 60, 1863–1874.":     2021,
		"Kane, I.; Moss, L. Lake levels in winter. Int. J. Mol. Sci. 2024, 25, 1823.":      2024,
		"Kane, I.; Moss, L. Lake levels in winter. Lakes 2022, 14 (Suppl. S1), 1901–1910.": 2022,
	} {
		if got := Parse("1. "+entry, "x")[0].Year; got != want {
			t.Errorf("%s: year %d, want %d", entry, got, want)
		}
	}
}

func TestATitleAfterTheJournalsOwnAuthorStyle(t *testing.T) {
	for entry, want := range map[string]string{
		"de Boer, H.J.; Cotin, C. Plants in southeast Asia: A meta-analysis. J. Plants 2014, 151, 747–767.":                "Plants in southeast Asia: A meta-analysis",
		"Van Holt, L.; Pferschy-Wenzig, E.-M.; Bauer, R. Plants and Their Impact: A Systematic Review. Nutrients 2022, 1.": "Plants and Their Impact: A Systematic Review",
		"Khan, H.; Aneva, I.Y.; et al. Plants for diabetes in Iran. Phytother. Res. 2021, 35, 1697–17.":                    "Plants for diabetes in Iran",
		"Yi, K.; Li, J. Tracking with Confidence. In Proceedings of the ECCV 2022; Springer: Cham, Switzerland, 2022.":     "Tracking with Confidence",
		"Möller LM, Double MC. 2020 Movements of blue whales in an upwelling. Sci. Rep. 10, 21165.":                        "Movements of blue whales in an upwelling",
		"Ferreira LC et al. 2023 Exposure of marine animals to threats. Front. Ecol. Evol. 11, 1229803.":                   "Exposure of marine animals to threats",
		"Gill PC. 2002 A blue whale feeding ground. J. Cetacean Res. 4, 179–184. (doi:10.1000/a1)":                         "A blue whale feeding ground",
		"Breiman L. 2001 Random forests. Mach. Learn. 45, 5–32. (doi:10.1023/A:1010933404324)":                             "Random forests",
		"R Core Team. 2022 R: a language for statistics. Vienna, Austria: R Foundation.":                                   "R: a language for statistics",
		"Kane I, Moss L. Yeast HOG1 in the S. cerevisiae genome by deletion. Nature 2002;418(1):387–91.":                   "Yeast HOG1 in the S. cerevisiae genome by deletion",
		// A year that is part of the title stays: the entry has another.
		"Kane I, Moss L. 2020 Census results by county. Stat J. 2021;5(2):1–9.": "2020 Census results by county",
	} {
		if got := Parse("1. "+entry, "x")[0].Title; got != want {
			t.Errorf("%s\n title %q, want %q", entry, got, want)
		}
	}
}

func TestTheOnlyAuthorBeforeABareYearIsTheFirst(t *testing.T) {
	const entry = "1. Hirota Y. 1987 Vertical distribution of krill in the ocean. Bull. Sea Reg. 37, 178–224."
	if got := Parse(entry, "x")[0].FirstAuthor; got != "Hirota" {
		t.Errorf("first author %q, want Hirota", got)
	}
}
