// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"slices"
	"strings"
	"testing"
)

// bodyOf joins a document's sections, so a test can ask what reached
// extraction.
func bodyOf(doc Document) string {
	var b strings.Builder
	for _, s := range doc.Sections {
		b.WriteString(s.Body + "\n")
	}
	return b.String()
}

const arxivPaper = `Sparse Routing for Small Models

Abstract
Router-S uses five times fewer FLOPs than the dense baseline [1].

Introduction
Prior routers needed auxiliary losses [2], and later work removed them [3].

References
[1] A. Smith, J. Doe. Dense baselines for language models. In NeurIPS, 2021.
[2] B. Jones. Auxiliary losses for routing. arXiv preprint arXiv:2203.01234, 2022.
[3] C. Lee and D. Kim. Routing without auxiliary losses.
In Proceedings of ICML, pages 1-10, 2023. https://doi.org/10.1234/icml.2023.1
13

Sparse Routing for Small Models

A. Limitations and Future Work
Router-S was only evaluated on English text, and its behaviour on code
remains untested. The router may also overfit when the training set is
small, which the experiments here do not measure.
`

func TestSplitDocumentKeepsTheReferenceListOutOfTheBody(t *testing.T) {
	doc := SplitDocument("paper.pdf", arxivPaper)
	if !strings.HasPrefix(doc.References, "[1] A. Smith") || !strings.Contains(doc.References, "[3] C. Lee") {
		t.Fatalf("references = %q", doc.References)
	}
	body := bodyOf(doc)
	for _, entry := range []string{"Dense baselines for language models", "Auxiliary losses for routing", "References"} {
		if strings.Contains(body, entry) {
			t.Errorf("the body carries %q from the reference list", entry)
		}
	}
	if !strings.Contains(body, "five times fewer FLOPs") {
		t.Error("the body lost its own text")
	}
}

func TestSplitDocumentKeepsAnAppendixWithoutAHeading(t *testing.T) {
	doc := SplitDocument("paper.pdf", arxivPaper)
	if strings.Contains(doc.References, "Limitations") {
		t.Errorf("the list ran into the appendix: %q", doc.References)
	}
	if !strings.Contains(bodyOf(doc), "only evaluated on English text") {
		t.Error("the appendix after the references was dropped")
	}
}

func TestSplitDocumentDropsAHeadedAppendixAfterTheReferences(t *testing.T) {
	text := strings.Replace(arxivPaper, "A. Limitations and Future Work", "Appendix A: Proofs", 1)
	doc := SplitDocument("paper.pdf", text)
	if strings.Contains(bodyOf(doc), "only evaluated on English text") {
		t.Error("a headed appendix reached the body")
	}
	if strings.Contains(doc.References, "only evaluated") {
		t.Errorf("the list ran into the appendix: %q", doc.References)
	}
}

func TestSplitDocumentEndsTheListWhereProseResumes(t *testing.T) {
	// The appendix has no title line at all; its prose ends the list.
	prose := strings.Repeat("The router was trained on one node and evaluated on another one.\n", yearlessRun)
	doc := SplitDocument("paper.pdf", strings.Replace(arxivPaper, "A. Limitations and Future Work\n", prose, 1))
	if strings.Contains(doc.References, "trained on one node") {
		t.Errorf("the list ran into prose: %q", doc.References)
	}
	if !strings.Contains(bodyOf(doc), "trained on one node") {
		t.Error("the prose after the list was dropped")
	}
}

func TestATitleWrappedInsideAnEntryDoesNotEndTheList(t *testing.T) {
	list := "References\n" +
		"[1] A. Smith. Sparse routing. In NeurIPS, 2021.\n" +
		"[2] B. Jones. Dense baselines. In ICML, 2022.\n" +
		"[3] S. Li, Q. Cui, and X. Tao. 2024.\n" +
		"A Novel Federated Transfer Learning Framework\n" +
		"for Smart Manufacturing. In 2024 IEEE WCNC, pages 1-6.\n" +
		"[4] C. Lee. Routing without losses. In ICLR, 2023.\n"
	doc := SplitDocument("paper.pdf", "Introduction\nRouting matters.\n"+list)
	if !strings.Contains(doc.References, "[4] C. Lee") {
		t.Errorf("the list ended inside entry 3: %q", doc.References)
	}
}

func TestSmallCapitalsReferenceHeadingIsFound(t *testing.T) {
	// IEEE templates set the heading in small capitals, which pdftotext
	// splits after the first letter.
	text := strings.Replace(arxivPaper, "\nReferences\n", "\nR EFERENCES\n", 1)
	if doc := SplitDocument("paper.pdf", text); !strings.HasPrefix(doc.References, "[1] A. Smith") {
		t.Errorf("references = %q", doc.References)
	}
}

func TestAReferenceHeadingWithoutEntriesIsNotTheList(t *testing.T) {
	// A contents line or a column fragment says "References" with no
	// entries under it; the real list is the earlier one.
	text := arxivPaper + "\nURLs:\nReferences\nUse of AI Assistants\nNo assistant wrote any text of this paper.\n"
	doc := SplitDocument("paper.pdf", text)
	if !strings.HasPrefix(doc.References, "[1] A. Smith") {
		t.Errorf("references = %q", doc.References)
	}
}

func TestPolicyDocumentWithoutReferencesSplitsAsBefore(t *testing.T) {
	text := "Supervisory Statement\n\nFirms should hold capital against operational risk.\n\nFootnote 1: see https://example.org/ss1-23\n"
	doc := SplitDocument("ss.pdf", text)
	if doc.References != "" {
		t.Errorf("found references in a document with none: %q", doc.References)
	}
	if got := SplitSections("ss.pdf", text); !slices.Equal(got, doc.Sections) {
		t.Errorf("SplitSections and SplitDocument disagree: %v against %v", got, doc.Sections)
	}
}

func TestFrontMatterHeadingDoesNotCutTheDocument(t *testing.T) {
	// A report that thanks its authors on page one.
	text := "Global Index Report\n\nAcknowledgements\nThe authors thank the panel.\n\n" +
		strings.Repeat("The index covers 138 countries and every region of the world.\n", 40)
	if body := bodyOf(SplitDocument("report.pdf", text)); !strings.Contains(body, "138 countries") {
		t.Error("an acknowledgements heading on page one cut away the report")
	}
}

func TestTeXBibliographyIsTheList(t *testing.T) {
	tex := "Routing matters \\cite{smith21}.\n\n\\begin{thebibliography}{9}\n" +
		"\\bibitem{smith21} A. Smith. Sparse routing. NeurIPS, 2021.\n" +
		"\\end{thebibliography}\n\nAfter the list.\n"
	doc := SplitDocument("paper.tex", tex)
	if !strings.HasPrefix(doc.References, "\\bibitem{smith21}") {
		t.Errorf("references = %q", doc.References)
	}
	body := bodyOf(doc)
	if strings.Contains(body, "bibitem") || strings.Contains(body, "thebibliography") {
		t.Errorf("the body carries the bibliography: %q", body)
	}
	if !strings.Contains(body, "Routing matters") || !strings.Contains(body, "After the list.") {
		t.Errorf("the body lost its text: %q", body)
	}
}

func TestTeXBibliographyFilesAreNamed(t *testing.T) {
	doc := SplitDocument("paper.tex", "Routing matters.\n\\bibliography{refs, extra.bib}\n")
	if !slices.Equal(doc.BibFiles, []string{"refs", "extra"}) {
		t.Errorf("BibFiles = %q", doc.BibFiles)
	}
	if doc.References != "" {
		t.Errorf("a \\bibliography command is not a list: %q", doc.References)
	}
}

func TestTheListEndsWhereAnAppendixVisiblyStarts(t *testing.T) {
	for _, start := range []string{"A\nEthical Considerations\n", "Supplementary Materials\n", "## Benchmark Details\n"} {
		text := "Introduction\nRouting matters.\n\nReferences\n" +
			"[1] A. Smith. Sparse routing. In NeurIPS, 2021.\n" +
			"[2] B. Jones. Dense baselines. In ICML, 2022.\n" +
			"[3] C. Lee. Routing without losses. In ICLR, 2023.\n" +
			start + "We discuss the ethics of routing here.\n"
		doc := SplitDocument("paper.pdf", text)
		if strings.Contains(doc.References, "ethics of routing") {
			t.Errorf("%q: the list ran into the appendix: %q", start, doc.References)
		}
		if !strings.Contains(bodyOf(doc), "ethics of routing") {
			t.Errorf("%q: the appendix was dropped", start)
		}
	}
}

func TestNoSectionJoinsTheTextEitherSideOfTheList(t *testing.T) {
	// Short enough that a single section would hold the text before the
	// list and the appendix after it, if they were ever joined.
	doc := SplitDocument("paper.pdf", arxivPaper)
	norm := NormaliseSpace(arxivPaper)
	for _, s := range doc.Sections {
		if !strings.Contains(norm, s.Body) {
			t.Errorf("section %q is not a stretch of the source", s.Body)
		}
	}
}

// FuzzSplitDocument holds the property quote verification rests on: every
// section, and the reference list, is a stretch of the normalised source,
// so a quote found in one is a quote of the document.
func FuzzSplitDocument(f *testing.F) {
	f.Add(arxivPaper)
	f.Add("References\n[1] A. 2021.\n[2] B. 2022.\n[3] C. 2023.\nA\nAppendix text.")
	f.Add("\\begin{thebibliography}{1}\\bibitem{a} A, 2021.\\end{thebibliography}")
	f.Fuzz(func(t *testing.T, text string) {
		norm := NormaliseSpace(text)
		doc := SplitDocument("f", text)
		for _, s := range doc.Sections {
			if s.Body == "" || !strings.Contains(norm, s.Body) {
				t.Fatalf("section %q is not a stretch of the source", s.Body)
			}
		}
		if !strings.Contains(norm, doc.References) {
			t.Fatalf("references %q are not a stretch of the source", doc.References)
		}
	})
}

func TestAListRunTogetherOnOneLineIsFound(t *testing.T) {
	// xpdf's pdftotext, on Windows runners: a form feed opens the heading's
	// line and the entries share one line.
	text := "Introduction\nRouting matters in every test we ran.\n\n\fReferences\n[1] A. Researcher. Conditional computation. 2024. [2] B. Author. Sparse routing at scale. 2025. [3] C. Scientist. Entropy and capacity. 2026.\n"
	doc := SplitDocument("paper.pdf", text)
	if !strings.Contains(doc.References, "Sparse routing at scale") || strings.Contains(bodyOf(doc), "Sparse routing") {
		t.Errorf("references %q, body %q", doc.References, bodyOf(doc))
	}
}
