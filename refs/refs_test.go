// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import (
	"slices"
	"strings"
	"testing"
)

// The entries below are written in the house style of each family of
// venues, as pdftotext renders them: line breaks inside entries, a page
// number between pages, links broken across lines.

func TestParseReadsEachStyle(t *testing.T) {
	cases := []struct {
		style, list                      string
		label, author, title, doi, arxiv string
		year                             int
	}{
		{style: "IEEE", list: `[1] D. He, “Digitalization of cross-border payments,” China Economic
Journal, vol. 14, no. 1, pp. 26–38, 2021.
[2] U. Bindseil and G. Pantelopoulos, “Towards the holy grail of crossborder payments,” 2022.
[3] Q. Deng, “Application analysis on blockchain,” in ICFIED 2020. Atlantis Press, 2020.`,
			label: "1", author: "He", title: "Digitalization of cross-border payments", year: 2021},
		{style: "ACM", list: `[1] Sahar Abdelnabi and Eugene Bagdasarian. 2026. AI Agents Need Authenticated
Delegation. In Proceedings of CCS. ACM, 1–15. doi:10.1145/3719027.3765001
[2] C.A.R. Hoare. 1969. An axiomatic basis for computer programming. Commun. ACM 12, 10 (Oct. 1969), 576–580.
[3] Dan Boneh and Kevin Lewi. 2013. Key homomorphic PRFs. In CRYPTO. Springer, 410–428.`,
			label: "1", author: "Abdelnabi", title: "AI Agents Need Authenticated Delegation", doi: "10.1145/3719027.3765001", year: 2026},
		{style: "NeurIPS", list: `Lianmin Zheng, Wei-Lin Chiang, Ying Sheng, and Ion Stoica. Judging LLM-as-a-judge with
MT-Bench and Chatbot Arena. In Advances in Neural Information Processing Systems, 2023. URL
https://arxiv.org/abs/2306.05685.
Lianghui Zhu, Xinggang Wang, and Xinlong Wang. JudgeLM: Fine-tuned large language models
are scalable judges. In International Conference on Learning Representations (ICLR), 2025.
Andy Zou, Long Phan, and Sarah Chen. Representation engineering: A top-down approach to AI
transparency. arXiv preprint arXiv:2310.01405, 2023.`,
			author: "Zheng", title: "Judging LLM-as-a-judge with MT-Bench and Chatbot Arena", arxiv: "2306.05685", year: 2023},
		{style: "APA", list: `Aaronson, S., & Rall, P. (2020). Quantum approximate counting, simplified. In Symposium
on Simplicity in Algorithms (pp. 24–32). SIAM.
Kim, J. and I. Yang (2020). Hamilton-Jacobi-Bellman Equations for Maximum Entropy Optimal Control.
Worrell, Tamika. (2024). Yarning about Uncle Chatty Gee. TLN 31(2): 33–36.`,
			author: "Aaronson", title: "Quantum approximate counting, simplified", year: 2020},
		{style: "Nature", list: `1. Mell, P. & Grance, T. The NIST definition of cloud computing. NIST Special Publication
800-145 (2011).
2. Burns, B. et al. Borg, Omega, and Kubernetes. Commun. ACM 59, 50–57 (2016).
3. Jonas, E. et al. Cloud programming simplified. Preprint at https://arxiv.org/abs/1902.03383 (2019).`,
			label: "1", author: "Mell", year: 2011},
		{style: "physics", list: `[1] J. M. Maldacena, “The Large N limit of superconformal field theories and supergravity,”
Adv. Theor. Math. Phys. 2 (1998) 231–252, arXiv:hep-th/9711200.
[2] W. Melton, “Celestial Feynman Rules for Scalars,” arXiv:2109.07462 [hep-th].
[3] E. Witten, “Anti-de Sitter space and holography,” Adv. Theor. Math. Phys. 2 (1998) 253–291.`,
			label: "1", author: "Maldacena", title: "The Large N limit of superconformal field theories and supergravity", arxiv: "hep-th/9711200", year: 1998},
		{style: "alpha labels", list: `[AJMV98] E. Allender, J. Jiao, M. Mahajan, and V. Vinay. Non-commutative arithmetic circuits:
depth reduction and size lower bounds. Theoretical Computer Science, 209(1):47–86, 1998.
[Raz04] Ran Raz. Multi-linear formulas for permanent and determinant are of super-polynomial size. 2004.
[RVW13] Guy N. Rothblum and Avi Wigderson. Interactive proofs of proximity. In STOC, 2013.`,
			label: "AJMV98", author: "Allender", year: 1998},
	}
	for _, tc := range cases {
		got := Parse(tc.list, "paper.pdf")
		if len(got) != 3 {
			t.Errorf("%s: %d entries, want 3: %+v", tc.style, len(got), got)
			continue
		}
		r := got[0]
		if r.Label != tc.label || r.FirstAuthor != tc.author || r.Year != tc.year || r.DOI != tc.doi || r.ArXiv != tc.arxiv {
			t.Errorf("%s: got label %q author %q year %d doi %q arxiv %q", tc.style, r.Label, r.FirstAuthor, r.Year, r.DOI, r.ArXiv)
		}
		if tc.title != "" && r.Title != tc.title {
			t.Errorf("%s: title %q, want %q", tc.style, r.Title, tc.title)
		}
		for _, field := range []string{r.Title, r.FirstAuthor, r.DOI, r.ArXiv, r.URL} {
			if !strings.Contains(r.Raw, field) {
				t.Errorf("%s: field %q is not in the entry %q", tc.style, field, r.Raw)
			}
		}
	}
}

func TestEveryFieldIsAStretchOfTheEntry(t *testing.T) {
	// The quote gate's principle: nothing is read that the entry does not say.
	list := "[1] A. Smith, “Routing,” in NeurIPS, 2021, doi: 10.1234/abc.5.\n[2] B. Jones. 2022. Scaling. arXiv:2201.00001.\n[3] C. Lee. Sparsity. https://example.org/x, 2023."
	for _, r := range Parse(list, "p") {
		for _, field := range []string{r.Title, r.FirstAuthor, r.DOI, r.ArXiv, r.URL} {
			if !strings.Contains(r.Raw, field) {
				t.Errorf("field %q is not in %q", field, r.Raw)
			}
		}
	}
}

func TestYearIgnoresIdentifiersAndAccessDates(t *testing.T) {
	cases := map[string]int{
		"EBA Clearing. RT1, 2024. URL https://www.ebaclearing.eu/services/rt1. Accessed: 2025-07-06.": 2024,
		"European Payments Council. 2021 SEPA Rulebook. Technical report, 2022.":                      2022,
		"W. Melton, “Celestial Feynman Rules,” arXiv:2109.07462 [hep-th].":                            0,
		"Proc. Natl. Acad. Sci. U.S.A. 112, 2395–2400 (2015).":                                        2015,
		"A. Author. Title. doi:10.1145/2019.2020.":                                                    0,
	}
	for text, want := range cases {
		if got, _ := year(text); got != want {
			t.Errorf("year(%q) = %d, want %d", text, got, want)
		}
	}
	for text, want := range map[string]string{
		"J. Tang. Ai-researcher. arXiv preprint arXiv:2505.18705, 2025a.": "a",
		"Tang, J. (2025b). Ai-researcher.":                                "b",
		"Lu, C. (2024). The AI scientist.":                                "",
		"Lu, C. The AI scientist. 2024c. Online.":                         "c",
	} {
		if _, got := year(text); got != want {
			t.Errorf("year(%q) letter = %q, want %q", text, got, want)
		}
	}
}

func TestAYearLetterTellsTwoWorksApart(t *testing.T) {
	list := Parse("J. Tang, L. Xia. Ai-researcher. arXiv, 2025a.\nJ. Tang, C. Huang. Graph agents. ACL, 2025b.\nB. Lee. Routing. 2024.", "p")
	a, b := list[0].ID, list[1].ID
	for text, want := range map[string]string{
		"AI-Researcher (Tang et al., 2025a)":         a,
		"graphs (Tang et al., 2025b)":                b,
		"Tang et al. (2025b) show":                   b,
		"both (Tang et al., 2025a; Lee, 2024)":       a + " " + list[2].ID,
		"no letter (Tang et al., 2025) is ambiguous": "",
	} {
		if got := strings.Join(Cited(text, list), " "); got != want {
			t.Errorf("%q cites %q, want %q", text, got, want)
		}
	}
}

func TestAYearIsNotAnEntryNumber(t *testing.T) {
	// "2023. URL ..." then "2024. URL ..." count up, but they are years.
	list := `Ethan Perez and Sam Bowman. Discovering language model behaviors. 2023. URL
https://arxiv.org/abs/2212.09251.
2024. URL https://arxiv.org/abs/2310.17884.
Mahdi Naeini and Milos Hauskrecht. Obtaining well calibrated probabilities. In AAAI, 2015.
2025. URL https://arxiv.org/abs/2406.12624.
Katherine Tian and Christopher Manning. Just ask for calibration. In EMNLP, 2023.`
	for _, r := range Parse(list, "p") {
		if r.Label != "" {
			t.Errorf("entry labelled %q: %q", r.Label, r.Raw)
		}
	}
}

func TestAContinuationLineDoesNotStartAnEntry(t *testing.T) {
	list := `Andy Zou and Zico Kolter. Universal and transferable adversarial attacks on aligned language models.
In Proceedings of ICML, 2023.
Rusheb Shah and Soroush Pour. Scalable and transferable black-box jailbreaks. arXiv preprint
arXiv:2311.03348, 2023.
Jiahao Yu and Xinyu Xing. Gptfuzzer: Red teaming large language models. 2023.`
	got := Parse(list, "p")
	if len(got) != 3 {
		for _, r := range got {
			t.Log(r.Raw)
		}
		t.Fatalf("%d entries, want 3", len(got))
	}
	if !strings.Contains(got[0].Raw, "In Proceedings of ICML") {
		t.Errorf("the venue line left its entry: %q", got[0].Raw)
	}
}

func TestNumberedListsCountUp(t *testing.T) {
	// "[2]" opening a continuation line is not entry 2 when entry 2 is past.
	list := "[1] A. Smith. Routing. 2021.\n[2] B. Jones. Scaling. 2022.\n[3] C. Lee. Sparsity. Table\n[2] reports it. 2023.\n[4] D. Kim. Depth. 2024."
	got := Parse(list, "p")
	labels := make([]string, 0, len(got))
	for _, r := range got {
		labels = append(labels, r.Label)
	}
	if !slices.Equal(labels, []string{"1", "2", "3", "4"}) {
		t.Errorf("labels = %q", labels)
	}
}

func TestLinksBrokenAcrossLinesAreJoined(t *testing.T) {
	list := "[1] A. Smith. Routing. 2021. URL https:\n//arxiv.org/abs/2101.00001.\n[2] B. Jones. Scaling. 2022. https://doi.org/10.1145/\n2499370.2462164\n[3] C. Lee. Sparsity. 2023."
	got := Parse(list, "p")
	if got[0].ArXiv != "2101.00001" || got[1].DOI != "10.1145/2499370.2462164" {
		t.Errorf("arxiv %q doi %q", got[0].ArXiv, got[1].DOI)
	}
}

func TestBulletAndBibitemLists(t *testing.T) {
	bullets := "- A. Smith. Routing. 2021.\n- B. Jones. Scaling. 2022.\n- C. Lee. Sparsity. 2023."
	if got := Parse(bullets, "p"); len(got) != 3 || got[1].FirstAuthor != "Jones" {
		t.Errorf("bullets: %+v", got)
	}
	tex := "\\bibitem{smith21} A.~Smith.\n\\newblock {\\em Routing}.\n\\newblock NeurIPS, 2021.\n\\bibitem[Jones(2022)]{jones22} B.~Jones. Scaling. 2022."
	got := Parse(tex, "p.tex")
	if len(got) != 2 || got[0].Key != "smith21" || got[1].Key != "jones22" || got[0].Year != 2021 {
		t.Fatalf("bibitems: %+v", got)
	}
	if strings.Contains(got[0].Raw, `\newblock`) || strings.Contains(got[0].Raw, "{") {
		t.Errorf("markup left in %q", got[0].Raw)
	}
}

func TestEntryIDIgnoresLayout(t *testing.T) {
	a := EntryID("A. Smith.  Routing,\nNeurIPS 2021.")
	if a != EntryID("a. smith. routing, neurips 2021.") || !strings.HasPrefix(a, "r") || len(a) != 11 {
		t.Errorf("EntryID = %q", a)
	}
	if a == EntryID("A. Smith. Routing, NeurIPS 2022.") {
		t.Error("two entries share an ID")
	}
}

func TestAnEntryWithoutTextIsDropped(t *testing.T) {
	// A label whose text a two-column layout put elsewhere.
	list := "[1] A. Smith. Routing. 2021.\n[2]\n[3] C. Lee. Sparsity. 2023.\n[4] D. Kim. Depth. 2024."
	for _, r := range Parse(list, "p") {
		if r.Raw == "" {
			t.Errorf("empty entry %+v", r)
		}
	}
}

func FuzzReferenceList(f *testing.F) {
	f.Add("[1] A. Smith, “Routing,” 2021.\n[2] B. 2022.\n[3] C. 2023.")
	f.Add("Aaronson, S. (2020). Counting. SIAM.\nKim, J. (2021). Control.")
	f.Add("\\bibitem{a} A. 2021.\\bibitem{b} B.")
	f.Fuzz(func(t *testing.T, list string) {
		for _, r := range Parse(list, "f") {
			for _, field := range []string{r.Title, r.FirstAuthor, r.DOI, r.ArXiv, r.URL} {
				if !strings.Contains(r.Raw, field) {
					t.Fatalf("field %q is not in %q", field, r.Raw)
				}
			}
			if r.ID != EntryID(r.Raw) {
				t.Fatalf("ID %q is not the entry's", r.ID)
			}
		}
	})
}

func TestTitleEndsAtAQuestionMark(t *testing.T) {
	if got := title("A. Vaswani and N. Shazeer. Is attention all you need? In NeurIPS, 2017."); got != "Is attention all you need?" {
		t.Errorf("title = %q", got)
	}
}

func TestTitlesTheVenueOrPagesHid(t *testing.T) {
	for entry, want := range map[string]string{
		"[1] Goswami, P. K. and Deopa, T. (2018) 'Setting of the foreland basin, India', Island Arc, 32(2), pp. 101-118.": "Setting of the foreland basin, India",
		"[1] Kane, B. (2018) ‘What the sailors’ logs say’, Ocean Letters, 3(1), pp. 1-9.":                                 "What the sailors’ logs say",
		"[1] Ana Alvarez, Bo Kane. Measuring Tides in Harbours. ICLR. 2024. 2712-2727":                                    "Measuring Tides in Harbours",
	} {
		if got := Parse(entry, "s")[0].Title; got != want {
			t.Errorf("title %q, want %q", got, want)
		}
	}
}

func TestAVancouverListEndsBeforeTheTitle(t *testing.T) {
	for entry, want := range map[string]string{
		"[1] Lane PCR, Gobet F. Reproducible models of tides. Ocean Letters. 2003;144(1-2):251-263.":       "Reproducible models of tides",
		"[1] de la Cruz M, Kane B, et al. Reproducible models of tides. Ocean Letters. 2003;14(2):25-63.":  "Reproducible models of tides",
		"[1] Ana Alvarez, Bo Kane, et al.. Reproducible models of tides. OceanConf. 2023. 407-427.":        "Reproducible models of tides",
		"[1] Alvarez, A., Kane, B., et al.. Reproducible models of tides. TIDES@OceanConf. 2023. 407-427.": "Reproducible models of tides",
		"[1] Constitutional AI. Harmlessness from feedback. 2022.":                                         "Harmlessness from feedback",
	} {
		if got := Parse(entry, "s")[0].Title; got != want {
			t.Errorf("%s: title %q, want %q", entry, got, want)
		}
	}
}

func TestAYearInTheTitleIsNotTheEntrys(t *testing.T) {
	for entry, want := range map[string]int{
		"[1] Poole DA, Lindsay DS. Uses and abuses of Bull's (1995) data. American Psychologist. 1998;53(6):681-682.": 1998,
		"[1] Kane, B. \"Coastal tides of 2019,\" Ocean Letters.":                                                      2019,
	} {
		if got := Parse(entry, "s")[0].Year; got != want {
			t.Errorf("%s: year %d, want %d", entry, got, want)
		}
	}
}

func TestFirstAuthorForms(t *testing.T) {
	cases := map[string]string{
		"European Payments Council. 2021 SEPA Rulebook. Technical report, 2022.": "European Payments Council",
		"J.-P. Sartre and S. de Beauvoir. Being. 1943.":                          "Sartre",
		"Lianmin Zheng, Wei-Lin Chiang. Judging. 2023.":                          "Zheng",
		"Aaronson, S., & Rall, P. (2020). Counting.":                             "Aaronson",
		"Lianmin Zheng et al. Judging LLM-as-a-judge. 2023.":                     "Zheng",
		"Smith & Jones (2021). Routing.":                                         "Smith",
		", untitled, 2020.":                                                      "",
	}
	for text, want := range cases {
		if got := firstAuthor(text); got != want {
			t.Errorf("firstAuthor(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestListLinesDropsBlankAndPageNumberLines(t *testing.T) {
	if got := listLines("[1] A.\n\n  14 \n[2] B."); !slices.Equal(got, []string{"[1] A.", "[2] B."}) {
		t.Errorf("listLines = %q", got)
	}
}

func TestEntriesRunTogetherOnOneLineAreSplit(t *testing.T) {
	got := Parse("[1] A. Researcher. Conditional computation. 2024. [2] B. Author. Sparse routing at scale. 2025. [3] C. Scientist. Entropy and capacity. 2026.", "p")
	if len(got) != 3 || got[1].Label != "2" || got[1].FirstAuthor != "Author" || got[2].Year != 2026 {
		t.Errorf("entries = %+v", got)
	}
}

func TestBibFileReadsTheFirstFileAFieldNames(t *testing.T) {
	cases := map[string]string{
		"":             "",
		"papers/x.pdf": "papers/x.pdf",
		" Full Text:files/12/z.pdf:application/pdf;Snapshot:s.html:text/html": "files/12/z.pdf",
		`:C\:\\papers\\x.pdf:PDF`: `C:\papers\x.pdf`,
		`C\:\\papers\\x.pdf`:      `C:\papers\x.pdf`,
		"a:b":                     "a",
	}
	for in, want := range cases {
		if got := bibFile(in); got != want {
			t.Errorf("bibFile(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAnEntryEndsWhereTheNextAuthorListStarts(t *testing.T) {
	list := `Technion-Kishony Lab. data-to-paper, Technion-Kishony-lab/data-to-paper. 2024. URL
https://github.com/
B. Wang, C. Xu, and C. He. Mineru: An open-source solution, 2024. URL https://arxiv.org/abs/2409.18839.
Jeanblanc, M., & Le Cam, Y. (2009). Immersion property and credit risk modelling. In
F. Delbaen, M. Rásonyi, & C. Stricker (Eds.), Optimality and risk (pp. 99–132). Springer.
Karatzas, I., & Shreve, S. E. (1991). Brownian motion and stochastic calculus. Springer.`
	got := Parse(list, "p")
	var heads []string
	for _, r := range got {
		heads = append(heads, r.FirstAuthor)
	}
	if strings.Join(heads, " ") != "Lab Wang Jeanblanc Karatzas" {
		t.Errorf("entries %q", heads)
	}
	if !strings.HasSuffix(got[0].Raw, "https://github.com/") || !strings.Contains(got[2].Raw, "In F. Delbaen") {
		t.Errorf("raws %q / %q", got[0].Raw, got[2].Raw)
	}
}

// People write new-style ids after an archive name, "astro-ph/1602.08745",
// which arXiv never issued; the id is still the entry's.
func TestAnArXivLinkWithAnArchiveBeforeItsID(t *testing.T) {
	for link, want := range map[string]string{
		"https://arxiv.org/pdf/astro-ph/1602.08745.pdf": "1602.08745",
		"https://arxiv.org/abs/1602.08745v2":            "1602.08745v2",
		"https://arxiv.org/abs/hep-th/9901001":          "hep-th/9901001",
	} {
		if got := Parse("[1] A. Smith. A paper. 2016. "+link, "t")[0].ArXiv; got != want {
			t.Errorf("%s: %q, want %q", link, got, want)
		}
	}
}

// A list of one or two entries is still a list when it opens at entry 1; a
// label further on in an unlabelled list is not one.
func TestAShortNumberedListIsSplit(t *testing.T) {
	for list, want := range map[string]string{
		"[1] A. Smith. Routing. 2021.\n[2] B. Jones. Scaling. 2022.": "1 2",
		"1. A. Smith. Routing. 2021.\n2. B. Jones. Scaling. 2022.":   "1 2",
		"[1] A. Smith. Routing. 2021.":                               "1",
		"":                                                           "",
		"[3] Smith, A. Routing. 2021.\nJones, B. Scaling. 2022.":           " ",
		"Smith, A. Routing. 2021. See\n[3] Jones, B. Scaling. 2022.":       "",
		"Smith, A. Routing and\n[1] its uses. 2021.\nJones, B. Two. 2022.": " ",
	} {
		var labels []string
		for _, r := range Parse(list, "p") {
			labels = append(labels, r.Label)
		}
		if got := strings.Join(labels, " "); got != want {
			t.Errorf("%q: labels %q, want %q", list, got, want)
		}
	}
}

// One author alone, as medicine sets it. Only the year and volume at the end
// tell it from a title that ends in "AI".
func TestOneVancouverAuthor(t *testing.T) {
	for raw, want := range map[string][2]string{
		"Estany A. Tides and marshes of two coasts. Ocean Letters. 2013;35(1):9-19.":   {"Estany", "Tides and marshes of two coasts"},
		"D’Abreu P. Tides: marshes of two coasts. Ocean Letters. 2013;16:101-118.":     {"D’Abreu", "Tides: marshes of two coasts"},
		"elsherpiny M. Tides and marshes of two coasts. Ocean Letters. 2013(3):50-52.": {"elsherpiny", "Tides and marshes of two coasts"},
		"Trustworthy AI. Tides and marshes of two coasts. 2013.":                       {"", "Tides and marshes of two coasts"},
	} {
		got := fields(raw)
		if got.Title != want[1] || want[0] != "" && got.FirstAuthor != want[0] {
			t.Errorf("%s: %q by %q", raw, got.Title, got.FirstAuthor)
		}
	}
}
