// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestReadSourceInfoFromAFirstPage(t *testing.T) {
	cases := []struct {
		page                string
		title, author, year string
		names               string
	}{
		{"PaperOrchestra: A Multi-Agent Framework\nfor Automated AI Research Paper Writing\nYiwen Song1 , Yale Song1 , Tomas Pfister1 and Jinsung Yoon1\n\narXiv:2604.05018v1 [cs.AI] 6 Apr 2026\n\n1 Google\nAbstract text from 2019.",
			"PaperOrchestra: A Multi-Agent Framework for Automated AI Research Paper Writing", "Song", "2026", "Song PaperOrchestra"},
		{"AUTO S YNTHESIS: An agentic system for automated\nmeta-analysis\nMoein Taherinezhad1 , Sebastian Maier2,3 , Gerardo Vitagliano4\n\narXiv:2607.15247v1 [cs.AI] 16 Jul 2026",
			"AUTO S YNTHESIS: An agentic system for automated meta-analysis", "Taherinezhad", "2026", "Taherinezhad"},
		{"Towards Efficient Routing\n\nA report, 2023.", "Towards Efficient Routing", "", "2023", ""},
		{"Scaling Laws\nJohn Smith and Ann Lee\nno year here", "Scaling Laws", "Smith", "", "Smith"},
		{"Journal of Pumps\nARTICLE | In Press\n\nPump cooling for cold\nand hot sites\nAnn Mary Lee1 · Bo Ek2\nReceived 2026", "Pump cooling for cold and hot sites", "Lee", "2026", "Lee"},
		{"Journal of Pumps\n\nOpen Access · Research Article\n2026", "Journal of Pumps", "", "2026", "Journal"},
		{"Journal of Pumps\n\nAnn Lee · Bo Ek\n2026", "Journal of Pumps", "", "2026", "Journal"},
		{"", "", "", "", ""},
	}
	for _, c := range cases {
		got := readSourceInfo(c.page)
		if got.Title != c.title || got.Author != c.author || got.Year != c.year || strings.Join(got.names(), " ") != c.names {
			t.Errorf("%.30q: %+v names %q", c.page, got, got.names())
		}
	}
	long := strings.Repeat("A title line\n", 2) + strings.Repeat("x", 4000) + " 1999"
	if got := readSourceInfo(long); got.Year != "" || got.Title != "A title line A title line "+strings.Repeat("x", 2974) {
		t.Errorf("only the first page is read: %+v", got.Year)
	}
	four := readSourceInfo("One\nTwo\nThree\nFour\n")
	if four.Title != "One Two Three" {
		t.Errorf("title %q", four.Title)
	}
}

func TestTheTitleIsReadUnderABanner(t *testing.T) {
	const names = "Ann Mary Lee · Bo Ek"
	for _, c := range []struct {
		page, title string
	}{
		{"Pump cooling\n" + names, ""}, // the first block may be the banner
		{"Banner\n\nOne\nTwo\nThree\nFour\n" + names, "Two Three Four"},
		{"Banner\n\n" + names, ""},
	} {
		if title, _ := underBanner(strings.Split(c.page, "\n")); title != c.title {
			t.Errorf("%q: %q", c.page, title)
		}
	}
}

// PMC13710198 was called "What the Source Reports" and named by its file
// (2027-01-01): Scientific Reports sets its authors with commas.
func TestATitleUnderAWebAddressIsRead(t *testing.T) {
	const names = "Khanyisa Mahonisi1, Joshua Mbanga1,2 , Arshad Ismail3,4 & Sabiha Y. Essack1,5\n"
	for _, c := range []struct{ page, title, author string }{
		{"www.nature.com/scientificreports\n\nOPEN\n\nCommunity and clinical resistomes\nand mobilomes: a comparative\ngenomic snapshot of Escherichia\ncoli and Klebsiella pneumoniae\n" + names, "Community and clinical resistomes and mobilomes: a comparative genomic snapshot of Escherichia coli and Klebsiella pneumoniae", "Mahonisi"},
		{"www.nature.com/scientificreports\n\nOPEN\n\n" + names, "", ""},
		{"Banner\n\nOPEN\n\nPump trials\n" + names, "", ""},
		{"www.example.org\n\nPump trials in Leeds1, Hull2 and York\n", "", ""},
	} {
		if title, author := underBanner(strings.Split(c.page, "\n")); title != c.title || author != c.author {
			t.Errorf("%q: %q by %q", c.page, title, author)
		}
	}
}

func TestDescribeASource(t *testing.T) {
	if got := (sourceInfo{Title: "PaperOrchestra", Author: "Song", Year: "2026"}).describe(); got != "“PaperOrchestra”, Song et al., 2026" {
		t.Errorf("describe = %q", got)
	}
	if (sourceInfo{}).describe() != "" {
		t.Error("an empty source described")
	}
}

func TestTheComparisonRuleGetsNamesOnlyForSeveralSources(t *testing.T) {
	r := &Runner{sources: map[string]sourceInfo{"po.pdf": {Title: "PaperOrchestra: x", Author: "Song", Year: "2024"}}}
	if r.validateOptions().SourceNames != nil {
		t.Error("a single source was given names to compare")
	}
	r.sources["cr.pdf"] = sourceInfo{Title: "CycleResearcher", Author: "Weng", Year: "2026"}
	r.sources["bad.pdf"] = sourceInfo{Title: "Other", Author: "Ng", Year: "nope"}
	r.sources["zero.pdf"] = sourceInfo{Title: "Zero", Author: "Li", Year: "0"}
	opts := r.validateOptions()
	got := opts.SourceNames
	if strings.Join(got["po.pdf"], " ") != "Song PaperOrchestra" || strings.Join(got["cr.pdf"], " ") != "Weng CycleResearcher" {
		t.Errorf("names %v", got)
	}
	if opts.SourceYears["po.pdf"] != 2024 || opts.SourceYears["cr.pdf"] != 2026 {
		t.Errorf("years %v", opts.SourceYears)
	}
	if _, ok := opts.SourceYears["bad.pdf"]; ok {
		t.Errorf("non-numeric year stored: %v", opts.SourceYears)
	}
	if _, ok := opts.SourceYears["zero.pdf"]; ok {
		t.Errorf("zero year stored: %v", opts.SourceYears)
	}
	if parseSourceYear("1") != 1 || parseSourceYear("0") != 0 || parseSourceYear("-1") != 0 {
		t.Errorf("parseSourceYear boundaries failed")
	}
	r.sourceDigests = []SourceDigest{
		{Path: "/tmp/po.pdf", SHA256: "aaa"},
		{Path: "https://example.org/cr.pdf", SHA256: "bbb", Year: 2026},
	}
	srcs := r.ledgerSources()
	if len(srcs) != 2 || srcs[0].Year != 2024 || srcs[1].Year != 2026 {
		t.Errorf("ledgerSources = %+v", srcs)
	}
}

// A PDF's own record is used where the first page bears it out.
func TestAPDFsOwnRecord(t *testing.T) {
	page := readSourceInfo("Journal of Pumps\nARTICLE\n\nPumps in Winter: A Trial\nAnn Lee & Bo Ek\n2026")
	for _, c := range []struct{ title, authors, want, by string }{
		{"Pumps in  Winter: A Trial", "Ann Lee; Bo Ek", "Pumps in Winter: A Trial", "Lee et al."},
		{"Pumps in Winter: A Trial", "Ann Lee", "Pumps in Winter: A Trial", "Lee et al."}, // the page names Bo Ek too
		{"Pumps in Winter: A Trial", "Ann Lee and Bo Ek", "Pumps in Winter: A Trial", "Lee et al."},
		{"Microsoft Word - final.docx", "Ann Lee, Bo Ek", "Journal of Pumps ARTICLE", "Lee et al."},
		{"Pumps", "admin", "Journal of Pumps ARTICLE", " et al."},
		{"", "Ann", "Journal of Pumps ARTICLE", " et al."}, // a forename or a surname: it does not say
		{"", "Cy Oz", "Journal of Pumps ARTICLE", " et al."},
	} {
		if got := page.recorded(c.title, c.authors); got.Title != c.want || got.by() != c.by || got.known() != (got.Author != "") {
			t.Errorf("%q by %q: %q by %q", c.title, c.authors, got.Title, got.by())
		}
	}
	if (sourceInfo{Author: "Lee"}).known() {
		t.Error("a source with no title is known")
	}
}

// A DOI on the first page may be a cited work's; an arXiv stamp is not.
func TestASourcesLink(t *testing.T) {
	for doi, want := range map[string]string{arxivDOI + "2607.18538": "https://arxiv.org/abs/2607.18538", "10.1000/xyz": "", "": ""} {
		if got := (sourceInfo{DOI: doi}).link(); got != want {
			t.Errorf("%q: %q", doi, got)
		}
	}
}

func TestASourceIsNamedByItsPDF(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell scripts stand in for Poppler")
	}
	dir := t.TempDir()
	tools := map[string]string{
		"pdftotext": "for last; do :; done\ntext='Journal of Pumps\n\nPumps in Winter\nAnn Lee and Bo Ek\n\nThe pump cools the air in winter.\n'\nif [ \"$last\" = - ]; then printf \"$text\"; else printf \"$text\" > \"$last\"; fi",
		"pdfinfo":   "echo 'Title: Pumps in Winter'\necho 'Author: Ann Lee; Bo Ek'",
	}
	for name, body := range tools {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	src := filepath.Join(dir, "a.pdf")
	if err := os.WriteFile(src, []byte("%PDF-1.4"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := NewRunner(testConfig(t), nil, nil)
	if _, err := r.sections(context.Background(), []string{src}); err != nil {
		t.Fatal(err)
	}
	if got := r.sources["a.pdf"]; got.Title != "Pumps in Winter" || got.by() != "Lee et al." {
		t.Errorf("%+v", got)
	}
}

// PMC13534601 (2026-12-31) prints "Workﬂow" with one letter for "fl", so its
// digest was titled after the journal, and its record names one of six authors.
func TestAJoinedLetterDoesNotHideTheTitle(t *testing.T) {
	const page = "communications biology\nA Nature Portfolio journal\n\nA Single-organoid Workﬂow for\nquantitative Imaging classiFication\n\nLucie Bracq , Romain Guiet , Sandra Offner\n"
	got := readSourceInfo(page).recorded("A Single-organoid Workflow for quantitative Imaging classiFication", "Lucie Bracq")
	if got.Title != "A Single-organoid Workflow for quantitative Imaging classiFication" || got.by() != "Bracq et al." {
		t.Errorf("read as %q by %q", got.Title, got.by())
	}
	alone := readSourceInfo("On Pumps\n\nLucie Bracq\nEPFL, Lausanne\n").recorded("On Pumps", "Lucie Bracq")
	if alone.by() != "Bracq" {
		t.Errorf("a single author is %q", alone.by())
	}
}

// Single-affiliation eLife author lists carry "*" without institute digits
// (eLife 111762), Springer prints journal banners between RESEARCH and Open
// Access (s44147-026-01199-w), and a sole-author Scientific Reports article
// prints no middle dot above Keywords (s41598-026-76405-z, 2027-01-02).
func TestJournalTitlesAndSoleAuthorsUnderBanners(t *testing.T) {
	elife := readSourceInfo("RESEARCH ARTICLE\n\nHippocampal representations\ndifferentiate reactive responses\nChelsey C Damphousse, Olivia L Calvin, A David Redish*\nDepartment of Neuroscience\n2026")
	if elife.Title != "Hippocampal representations differentiate reactive responses" || elife.by() != "Damphousse et al." {
		t.Errorf("elife: %+v", elife)
	}
	wrapped := readSourceInfo("Research Article\n\nNuclear CK1δ as a critical determinant\nof circadian period\nFidel Emmanuel Serrano, Daniela Marzoll,\nMichael Brunner*\n2026")
	if wrapped.Title != "Nuclear CK1δ as a critical determinant of circadian period" || wrapped.by() != "Serrano et al." {
		t.Errorf("wrapped elife: %+v", wrapped)
	}
	if title, author := underKind([]string{"Research Article", "Title", "Fidel Serrano,"}); title != "" || author != "" {
		t.Errorf("trailing comma at end of lines matched: %q by %q", title, author)
	}
	springer := readSourceInfo("RESEARCH\n\n(2026) 73:346\n\nJournal of Engineering\nand Applied Science\n\nOpen Access\n\nChamfer effect in the step\nof the fluidic oscillator\nWaridho Iskandar1, James Julian2*\n")
	if springer.Title != "Chamfer effect in the step of the fluidic oscillator" || springer.by() != "Iskandar et al." {
		t.Errorf("springer: %+v", springer)
	}
	scirep := readSourceInfo("Scientific Reports\nARTICLE | Article in Press\n\nA BERT-based multi-task learning framework\nfor social media opinion mining\nWei-Wei Liu\nReceived: 27 April 2026 / Accepted: 13 October 2026\n© The Author(s) 2026\n\nAbstract\nCompared to single-task models.\nKeywords BERT · Multi-task learning · Text classification\n")
	if scirep.Title != "A BERT-based multi-task learning framework for social media opinion mining" || scirep.by() != "Liu" || scirep.Year != "2026" {
		t.Errorf("scirep sole author: %+v (by %q)", scirep, scirep.by())
	}
	noAuthor := readSourceInfo("Scientific Reports\nARTICLE | Article in Press\n\nAbstract\nSome text here.\nWei-Wei Liu\nReceived: 27 April 2026\nKeywords BERT · Multi-task learning · Text classification\n")
	if noAuthor.Author != "" {
		t.Errorf("text after abstract matched as author: %+v", noAuthor)
	}
	kindAfterAbstract := readSourceInfo("RESEARCH\n\nSome heading\n\nAbstract\nWaridho Iskandar1, James Julian2*\n")
	if kindAfterAbstract.Author != "" {
		t.Errorf("underKind or underHeader scanned past abstract: %+v", kindAfterAbstract)
	}
	if headerAtZero := (sourceInfo{}).underHeader([]string{"Abstract", "A Study of Water Pumps", "Alice Smith1, Bob Lee2"}); headerAtZero.Author != "" || headerAtZero.Title != "" {
		t.Errorf("underHeader scanned when Abstract was line 0: %+v", headerAtZero)
	}
	if title, author := soleUnderBanner([]string{"Banner", "Wei-Wei Liu", "Received: 27 April 2026"}); title != "" || author != "" {
		t.Errorf("soleUnderBanner took banner as title: %q by %q", title, author)
	}
	if title, author := soleUnderBanner([]string{"Banner", "", "Title", "Wei-Wei Liu"}); title != "" || author != "" {
		t.Errorf("soleUnderBanner without date strip matched: %q by %q", title, author)
	}
	if got := readSourceInfo("Abstract\n\nSome heading\nWaridho Iskandar1, James Julian2*\n"); got.Author != "" {
		t.Errorf("underHeader scanned past opening abstract: %+v", got)
	}
}
