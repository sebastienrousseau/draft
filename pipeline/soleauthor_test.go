// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import "testing"

// "Poudel (2026)" stood for a paper by five, and "McAvoy et al." for one by
// one: 12 of 437 papers had it wrong (2027-01-01).
func TestEtAlStandsForMoreThanOneAuthor(t *testing.T) {
	for name, c := range map[string]struct{ page, record, want string }{
		"cited with others":     {"Risks of a plant\nAnil Poudel 1☯\n\nCitation: Poudel A, Adhikari P (2026) Risks.\n", "Anil Poudel", "Poudel et al."},
		"cited alone":           {"Motor code errors\nDavid Williams1,2\n\nCite this article: Williams D. 2026 Motor code errors.\n", "", "Williams"},
		"cited as one":          {"Motor code errors\nDavid Williams1,2\n\nCitation: Williams D (2026) Motor code errors.\n", "", "Williams"},
		"alone in its head":     {"Kang BMC Genomics\n(2026) 27:877\nhttps://doi.org/10.1/x\n\nPalindromes in a mouse genome\nYong-Kook Kang1*\n", "Yong-Kook Kang", "Kang"},
		"a sign between":        {"Implicit adaptation\nTianhe Wang\n\n1,2,3 ☯\n\n* , Tony Lam4☯, Jordan Taylor3\n", "Tianhe Wang", "Wang et al."},
		"and a second":          {"Implicit adaptation\nTianhe Wang1 and Tony Lam\n", "Tianhe Wang", "Wang et al."},
		"cited in the text":     {"Coalescing walks\nAlex McAvoy\n\nSchool of Data\n\nWalks on graphs (Allen, 2017; McAvoy and Allen, 2021).\n", "Alex McAvoy", "McAvoy"},
		"with an address":       {"Coalescing walks\nEviatar Bach1,2\n1 Department of Meteorology\n\nEviatar Bach, Brian Hoskins Building\n", "Eviatar Bach", "Bach"},
		"address then coauthor": {"Coalescing walks\nEviatar Bach, Brian Hoskins Building\n\nEviatar Bach and Jane Doe\n", "Eviatar Bach", "Bach et al."},
		"a second line":         {"Faculty and its tools\nBrent Anders, PhD., American University\nAnait Akopyan, M.A., American University\n", "Brent Anders", "Anders et al."},
		"others in the record":  {"Drive of Pumps\nYang Liu\n\nLing Li\n", "Yang Liu; Ling Li", "Liu et al."},
		"in the running head":   {"Trials\nShamsi‑goushki et al. Trials\n\nEffects of a diet\nAli Shamsi‑goushki1\n", "Ali Shamsi-goushki", "Shamsi-goushki et al."},
		"surname first":         {"Cite this article: Abumalloh RA, Halabi O. 2026 Social corrections.\n\nSocial corrections\nRabab Ali Abumalloh1\n", "Abumalloh Rabab Ali, Halabi Osama", "Abumalloh et al."},
	} {
		if got := readSourceInfo(c.page).recorded("", c.record); got.by() != c.want {
			t.Errorf("%s: by %q, want %q", name, got.by(), c.want)
		}
	}
	if got := readSourceInfo("MNRAS 000, 1–11 (2026)\n\nPreprint\n"); got.Title != "" {
		t.Errorf("a journal's line is the title: %q", got.Title)
	}
}

// "In the region from 2025 to 2050" gave a paper of 2026 its year
// (PMC13710198, 2027-01-01).
func TestTheYearIsTheRunningHeads(t *testing.T) {
	page := "Bacteria in the region\nYang Liu1, Ling Li2\nDeaths in the region from 2025 to 2050 will rise.\n\nScientific Reports |\n(2026) 16:34488\n"
	if got := readSourceInfo(page); got.Year != "2026" {
		t.Errorf("year %q", got.Year)
	}
}
