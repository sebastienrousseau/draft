// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"slices"
	"strings"
	"testing"
)

// A page and a record set the same title with other dashes, signs and capitals
// (2511.15219, 2611.20300, 2611.10855 and PMC13874579, 2027-01-01).
func TestARecordsTitleIsFoundHoweverThePageSetsIt(t *testing.T) {
	for page, title := range map[string]string{
		"IEEE TRANSACTIONS AND JOURNALS TEMPLATE\n\nRobot Parking by Feedback—\nPart II: Fixed-Time Designs\n": "Robot Parking by Feedback – Part II: Fixed-Time Designs",
		"R EPRESENTING T ENSORS FOR S PARSE DATA\n":                                                            "Representing Tensors for Sparse Data",
		"Ecology and Evolution\n\nDrivers of Flowering:\nA Continental-\u00adScale Analysis\n":                 "Drivers of Flowering: A Continental‐Scale Analysis",
	} {
		if got := readSourceInfo(page).recorded(title, ""); got.Title != title {
			t.Errorf("read %q, want %q", got.Title, title)
		}
	}
	if got := readSourceInfo("Faster χ2 periodogram\n").recorded("Faster χ^2 periodogram", ""); got.Title != "Faster χ2 periodogram" {
		t.Errorf("a sign of the record's own was printed: %q", got.Title)
	}
	// A record can lack the space after a line's end (2611.10641).
	const spaced = "Same Contacts, Different Rooms: Meeting Format"
	if got := readSourceInfo(spaced+"\n").recorded("Same Contacts, Different Rooms:Meeting Format", ""); got.Title != spaced {
		t.Errorf("two words as one: %q", got.Title)
	}
	for page, title := range map[string]string{"ON PUMPS IN TOWNS": "On Pumps in Towns", "A ColeCole model": "A Cole-Cole model", "ON GENOCHAR TABLES": "On GenoChar Tables"} {
		if got := readSourceInfo(page+"\n").recorded(title, ""); got.Title != title {
			t.Errorf("read %q, want %q", got.Title, title)
		}
	}
	// A record's author ends the title that the page runs on into.
	if got := readSourceInfo("On pumps of\nold towns\nY. Sungtaek Ju∗\n").recorded("On pr–umps", "Y. Sungtaek Ju"); got.Title != "On pumps of old towns" || got.Author != "Ju" {
		t.Errorf("read %q by %q", got.Title, got.Author)
	}
	if got := readSourceInfo("Lucie Bracq on pumps\n\n").recorded("", "Lucie Bracq"); got.Title != "Lucie Bracq on pumps" {
		t.Errorf("a title that opens with the name: %q", got.Title)
	}
	if got := readSourceInfo("On pumps\n").recorded("Template – of pumps", ""); got.Title != "On pumps" {
		t.Errorf("a title the page does not have: %q", got.Title)
	}
}

// A page can hold an accent apart from its letter (2611.28217, 2027-01-01).
func TestAnAuthorIsFoundWhereAccentsStandApart(t *testing.T) {
	const page = "WIMPs as FIMPs\nGenevie\u0300ve Be\u0301langer,a Nicola\u0301s Bernal,b\nAlexander Pukhov,d Thomas Reggio\n"
	if got := readSourceInfo(page).recorded("WIMPs as FIMPs", "Geneviève Bélanger; Nicolás Bernal"); got.Author != "Bélanger" {
		t.Errorf("author %q", got.Author)
	}
	// The record wrote the sign without its ring (2612.00174).
	if got := readSourceInfo("Preprint typeset using LATEX style\n\nThe 2175A\u030A Bump\n").recorded("The 2175A Bump", ""); got.Title != "The 2175A Bump" {
		t.Errorf("title %q", got.Title)
	}
	if got := readSourceInfo("Preprint typeset using LATEX style\n\nThe Bump\n"); got.Title != "" {
		t.Errorf("a template's line is the title: %q", got.Title)
	}
}

// What a journal prints over a title is no part of it, and is no title.
func TestALineOverTheTitleIsNotTheTitle(t *testing.T) {
	for page, want := range map[string][2]string{
		"Zhang et al. BMC Genomics\n\nRESEARCH\n\nOpen Access\n\nDynamic methylation during\nbovine differentiation\nDianqi Zhang1†, Jiawei Du1†, Ni Gao1\n":                                                                      {"Dynamic methylation during bovine differentiation", "Zhang"},
		"arXiv:2611.28404v1 [physics.comp-ph] 20 Nov 2026\n\nUncertainty in burning of\nrocket engines\nY. Sungtaek Ju∗\n\nAbstract\n":                                                                                            {"Uncertainty in burning of rocket engines Y. Sungtaek Ju∗", ""},
		"Astronomy & Astrophysics manuscript no. main\nNovember 24, 2026\n\nFaster periodogram\n":                                                                                                                                 {"", ""},
		"Correction\nCite this article: Mak MHC, Horner A. 2026\nCorrection to: A report\n":                                                                                                                                       {"", ""},
		"RESEARCH ARTICLE\n\nGeometric grammar reveals high-\nthroughput boundaries\nShuyu Zhong\n\n*\n\nAbstract\n\nCitation: Zhong S (2026) Geometric grammar reveals high-\nthroughput boundaries. PLoS Comput Biol\n22(12)\n": {"Geometric grammar reveals high-throughput boundaries", "Zhong"},
		"OPEN ACCESS\n\nA gel delays discomfort: a\ncontrolled trial\nYang Liu1 ,2 ,* , Ling Li2 ,* ,\nJingjin Li1, Feng Feng1, Haoran Wang1\n":                                                                                   {"OPEN ACCESS", ""},
		"SIGraDi 2026 | Santiago, Chile\n18-20 November 2026\n\nSpatial Precedent as Resource: A\nFloor Plan Design: Camilo Cruz\nGambardella 1, Wanchao Su 1\n\nCamilo Cruz Gambardella1, Wanchao Su2, Victor Calixto3\n":        {"Spatial Precedent as Resource: A Floor Plan Design", "Gambardella"},
	} {
		if got := readSourceInfo(page); got.Title != want[0] || got.Author != want[1] {
			t.Errorf("read %q by %q, want %q", got.Title, got.Author, want)
		}
	}
}

// A title told by its place has three words or more, and no more than a title.
func TestATitleOverNumberedNamesHasATitlesLength(t *testing.T) {
	const names = "\nCamilo Cruz Gambardella1, Wanchao Su2, Victor Calixto3\n"
	long := strings.TrimSpace(strings.Repeat("word ", maxTitleWords))
	for page, want := range map[string]string{"On old pumps" + names: "Gambardella", "Two words" + names: "", "Banner\n\n" + long + names: "Gambardella", "Banner\n\n" + long + " more" + names: "", names: ""} {
		if got := readSourceInfo(page); got.Author != want {
			t.Errorf("%.30q: author %q, want %q", page, got.Author, want)
		}
	}
}

// "(Anders, 2022)" in the text is the year of another work (2611.27998).
func TestAYearInTheTextIsNotTheSources(t *testing.T) {
	for page, want := range map[string]string{
		"On pumps\nBrent Lee, PhD\n\nAbstract\nPumps are old.\n\nIntroduction\nThey leak (Anders, 2022).\n": "",
		"On pumps\n4 May 2024\n\nAbstract\nThey leak (Anders, 2022).\n":                                     "2024",
		"On pumps\n1 October 2024\n\nAbstract\nPumps leak.\n\nLee et al. eLife 2025;14:RP105333.\n":         "2025",
		"On pumps\n\nAbstract\nPumps are old (Anders, 2022). © 2026 The Authors\n":                          "2026",
	} {
		if got := readSourceInfo(page).Year; got != want {
			t.Errorf("year %q, want %q", got, want)
		}
	}
}

// "Microbial Potential Is Associated" and "2,4-Di-tert-butylphenol Contributes"
// (PMC13907738 and PMC13908050, 2027-01-01) were titles cut before "with" and
// "to". Only a subtitle can go.
func TestATitleLosesOnlyItsSubtitle(t *testing.T) {
	for title, want := range map[string][]string{
		"Butylphenol Contributes to the Activity of a Strain": {"Butylphenol Contributes to the Activity of a Strain"},
		"The Loss of Pumps in Towns: A Trial: Part 2":         {"The Loss of Pumps in Towns: A Trial: Part 2", "The Loss of Pumps in Towns"},
	} {
		if got := shorterTitles(title); !slices.Equal(got, want) {
			t.Errorf("%q: %q, want %q", title, got, want)
		}
	}
}

// eLife marks its authors with signs under its banner (PMC13719166), and a
// record writes TeX's dashes (PMC13907499, 2027-01-01).
func TestATitleIsReadAboveMarkedNamesAndWithItsDashes(t *testing.T) {
	const page = "RESEARCH ARTICLE\n\nLoose coupling between channels\nand release sensors\nGrit Bornschein†, Max Schwarze†, Antonia Brunner,\nCarl Ludwig Institute\n"
	if got := readSourceInfo(page); got.Title != "Loose coupling between channels and release sensors" || got.Author != "Bornschein" {
		t.Errorf("%q by %q", got.Title, got.Author)
	}
	got := readSourceInfo("Plates of Polyether–Ether—Ketone\nYang Liu1, Ling Li2\n").recorded("Plates of Polyether--Ether---Ketone", "Yang Liu; Ling Li")
	if got.Title != "Plates of Polyether–Ether—Ketone" {
		t.Errorf("title %q", got.Title)
	}
}

// A font can name its "ti" as a figure (2612.00303, 2027-01-01).
func TestATitleWithAFigureInsideAWordIsNone(t *testing.T) {
	for title, want := range map[string]string{"Light under deep UV excita8on": "", "Words of word2vec in towns": "Words of word2vec in towns"} {
		if got := readSourceInfo(title + "\nRahul Rao,1* Ryan P. Siebenaller,1,2\n"); got.Title != want {
			t.Errorf("%q: title %q", title, got.Title)
		}
	}
}

// A record can name the author who answers letters, not the first one
// (2510.06454), lose the "&" of a title (2612.00110), and a page number can
// stand over the title of a sole author (2611.28045, 2027-01-01).
func TestACreditTheRecordGetsWrongIsNotTaken(t *testing.T) {
	const many = "Activity of Dots\nDavid Rutherforda, Marketa Barinkova, Jovana Prekodravac Filipovic b*,\n"
	if got := readSourceInfo(many).recorded("", "Jovana Prekodravac"); got.Author == "Prekodravac" {
		t.Errorf("the fifth author is credited: %q", got.Author)
	}
	if got := readSourceInfo("Activity of Dots\nJovana Prekodravac, David Rutherford\n").recorded("", "Jovana Prekodravac"); got.Author != "Prekodravac" {
		t.Errorf("the first author is not credited: %q", got.Author)
	}
	if got := readSourceInfo("IndoorLoc-RTT&RSSI: A Dataset\nMiguel Matey-Sanz† , Sara Martin†\n").recorded("IndoorLoc-RTT   RSSI: A Dataset", "Miguel Matey-Sanz; Sara Martin"); got.Title != "IndoorLoc-RTT&RSSI: A Dataset" {
		t.Errorf("title %q", got.Title)
	}
	if got := readSourceInfo("1\n\nReversal of Dialectics: Qualities in\nPhysics\nElmira. A. Isayeva\nInstitute of Physics, e-mail: a@b.com\n\nAbstract\nWe ask.\n"); got.Title != "Reversal of Dialectics: Qualities in Physics" || got.by() != "Isayeva" {
		t.Errorf("%q by %q", got.Title, got.by())
	}
	for name, page := range map[string]string{
		"two addresses":       "Reversal of Dialectics\nElmira Isayeva\na@b.com\nc@d.com\n",
		"a second name":       "Reversal of Dialectics\nElmira Isayeva\nInstitute of Physics\nYang Liu\n",
		"a line that runs on": "Reversal of Dialectics\nElmira Isayeva,\nInstitute of Physics\n",
	} {
		if got := readSourceInfo(page); got.by() != "Isayeva et al." {
			t.Errorf("%s: by %q", name, got.by())
		}
	}
}

// GenoChar was credited to its last author, who answers letters, and another
// paper to "P." (PMC13816490 and PMC13692775, 2027-01-01).
func TestTheFirstAuthorComesFromThePageWhereTheRecordHasAnother(t *testing.T) {
	for name, c := range map[string]struct{ page, authors, want string }{
		"the last author":     {"GenoChar: a workflow\nof genomes\nJun Won Lee1, Kae Kyoung Kwon1,2 and Yun Jae Kim1,2\n", "Yun Jae Kim", "Lee et al."},
		"a letter for a mark": {"Activity of Dots\nDavid Rutherforda, Marketa Barinkova, Jovana Ek b*,\n", "Jovana Ek", ""},
		"a test of the font":  {"Drive of Pumps\n1234567890():,;\n\nLucie Bracq , Romain Guiet\n", "Lucie Bracq", "Bracq et al."},
		"an initial last":     {"Drive of Pumps\nStephan P. Kaufhold1, Yang Liu2\n", "Kaufhold Stephan P., Liu Yang", "Kaufhold et al."},
		"a title's last line": {"Occupation of Numbers in\nStatistical Physics\nYang Liu1, Ling Li2\n", "", "Liu et al."},
	} {
		got := readSourceInfo(c.page).recorded("", c.authors)
		if (c.want == "") != (got.Author == "") || c.want != "" && got.by() != c.want {
			t.Errorf("%s: by %q", name, got.by())
		}
	}
}

// The first authors can carry signs too, and the list can take two lines: the
// second was taken for its start (PMC13719166, 2027-01-02).
func TestAuthorsWithSignsOverTwoLinesAreCreditedToTheFirst(t *testing.T) {
	const page = "RESEARCH ARTICLE\n\nLoose coupling between channels\nand release sensors\nGrit Bornschein†, Max Schwarze†, Antonia Brunner,\nSimone Brachtendorf, Hartmut Schmidt*\nCarl Ludwig Institute\n"
	if got := readSourceInfo(page); got.Title != "Loose coupling between channels and release sensors" || got.Author != "Bornschein" {
		t.Errorf("%q by %q", got.Title, got.Author)
	}
}
