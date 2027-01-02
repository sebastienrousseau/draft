// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import "testing"

// Each entry is from a reference list in the local corpus; the titles were
// read wrong, or not at all, before these rules.
func TestTitleReadsTheCorpusStyles(t *testing.T) {
	cases := map[string]string{
		// Initials first, the title ending at a comma.
		"M. Kassabov, Subspace arrangements and property T, Groups Geom. Dyn. 5 (2011), 445–477.":                                                 "Subspace arrangements and property T",
		"R. J. Eden, P. V. Landshoff, D. I. Olive, and J. C. Polkinghorne, The analytic S-matrix. Cambridge Univ. Press, Cambridge, 1966.":        "The analytic S-matrix",
		"S. Ehret, Public preferences for governing AI technology: Comparative evidence. Journal of European Public Policy 29, 1779–1798 (2022).": "Public preferences for governing AI technology: Comparative evidence",
		"H. Fournier, S. Perifel and R. de Joannis de Verclos, On fixed-polynomial size circuit lower bounds, Inform. and Comput. 240 (2015).":    "On fixed-polynomial size circuit lower bounds",
		"A. Alami, M. Zahedi, N. Ernst, Are You a Real Software Engineer? Best Practices in Online Recruitment, in: Proceedings, 2022.":           "Are You a Real Software Engineer? Best Practices in Online Recruitment",
		"S.-C. Dai, J. Xu, G. Tao, Rethinking the Evaluation of Secure Code Generation, 2025. doi:10.48550/arXiv.2503.15554.":                     "Rethinking the Evaluation of Secure Code Generation",
		// Surname first, the title after the last initials.
		"Holzner, N., Maier, S. & Feuerriegel, S. Generative AI and creativity: A systematic literature review (2025). URL https://arxiv.org/abs/2505.17241.": "Generative AI and creativity: A systematic literature review",
		"Kaplan, J., McCandlish, S., Brown, T. B., and Amodei, D. Scaling laws for neural language models. arXiv preprint arXiv:2001.08361, 2020.":            "Scaling laws for neural language models",
		"Mell, P. & Grance, T. The nist definition of cloud computing (2011).":                                                                                "The nist definition of cloud computing",
		// A corporate author before a colon.
		"Basel Committee on Banking Supervision: Basel III: The liquidity coverage ratio. Tech. Rep. BCBS 238 (Jan 2013)": "Basel III: The liquidity coverage ratio",
		// A tail that is not title.
		"Christina Birkenhake and Herbert Lange. Complex Abelian Varieties, volume 302 of Grundlehren. Springer, 2004.":     "Complex Abelian Varieties",
		"Eike Kiltz and Christian Schaffner. A Concrete Treatment of FiatShamir Signatures, pages 552–586. Springer, 2018.": "A Concrete Treatment of FiatShamir Signatures",
		"Karatzas, I., & Shreve, S. E. (1991). Brownian motion and stochastic calculus (2nd ed., Vol. 113). Springer.":      "Brownian motion and stochastic calculus",
		"Unruh, D.: Quantum references (2024), https://arxiv.org/abs/2105.10914":                                            "Quantum references",
		"Splunk. Boss of the SOC dataset version 1, 2017. URL https://github.com/splunk/botsv1.":                            "Boss of the SOC dataset version 1",
		"Brave. Brave search API documentation, 2026b. URL https://api.search.brave.com.":                                   "Brave search API documentation",
		// A control character a reader left is not a title's start.
		"Stripe completes Bridge acquisition 41. \x07https://www.ecb.europa.eu/press/pr/date/2025/html/ecb. pr250701.html": "",
	}
	for raw, want := range cases {
		if got := fields(raw).Title; got != want {
			t.Errorf("%.60s...\n got %q\nwant %q", raw, got, want)
		}
	}
}

// A full name is not a surname with its initials, and a list that the
// pattern leaves part-way is not taken as ended.
func TestTitleLeavesAuthorListsItCannotEnd(t *testing.T) {
	cases := map[string]string{
		"Waleed Hilal, S. Andrew Gadsden, and John Yawney. Financial Fraud: A Review. Expert Systems, 2022.":  "Financial Fraud: A Review",
		"J. Tang, L. Xia, Z. Li, and C. Huang. Ai-researcher: Autonomous scientific innovation. arXiv, 2025.": "Ai-researcher: Autonomous scientific innovation",
		"Gu, A. and Dao, T. Mamba: Linear-time sequence modeling with selective state spaces. arXiv, 2023.":   "Mamba: Linear-time sequence modeling with selective state spaces",
	}
	for raw, want := range cases {
		if got := fields(raw).Title; got != want {
			t.Errorf("%.60s...\n got %q\nwant %q", raw, got, want)
		}
	}
	if initialsFirstAuthors("J. Tang, L. Xia, and C. Huang. Title.") != 0 || listEnd(surnameFirst, nextSurnameFirst, "Gu, A., Dao, T.") != 0 {
		t.Error("a list that does not end in a comma or title was ended")
	}
}

func TestClauseRefusesWhatIsNotATitle(t *testing.T) {
	for _, s := range []string{"short, x", "https://x.org/a, b", "\x07, x"} {
		if got := clause(s); got != "" {
			t.Errorf("clause(%q) = %q", s, got)
		}
	}
	if got := clause(" A title of note. Venue"); got != "A title of note" {
		t.Errorf("clause = %q", got)
	}
}

// A list that gives initials first can have one name in full.
func TestAFullNameAmongInitials(t *testing.T) {
	got := Parse("[1] A. Raffin, Ashley Hill, A. Gleave, Elena Voss, A. Kanervisto. Reliable Learning Implementations. Journal of Learning, 2021.", "x")[0]
	if got.Title != "Reliable Learning Implementations" {
		t.Errorf("title %q", got.Title)
	}
}
