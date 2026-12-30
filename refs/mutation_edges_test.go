// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import (
	"reflect"
	"strings"
	"testing"
)

func TestReferenceFieldExtractionKeepsEveryCandidate(t *testing.T) {
	if got := firstLink("https://doi.org/10.1234/example https://arxiv.org/abs/1234.5678 https://example.org/paper"); got != "https://example.org/paper" {
		t.Fatal(got)
	}
	if title("ordinary text without an author list") != "" {
		t.Fatal("unstructured prose became a title")
	}
	for _, read := range []func(string) string{clause, sentence} {
		if got := read("Evidence"); got != "Evidence" {
			t.Fatalf("eight-byte title %q", got)
		}
	}
	if firstAuthor("(2025). Evidence") != "" {
		t.Fatal("a year became an author")
	}
	if got := firstAuthor("A.B.C. de Smith"); got != "Smith" {
		t.Fatalf("initials in surname %q", got)
	}
	if isInitials("-") {
		t.Fatal("punctuation became initials")
	}
	if got := firstAuthor("X. Smith. Evidence."); got != "Smith" {
		t.Fatal(got)
	}
	if got := title("Smith. Evidence."); got != "Evidence." {
		t.Fatal(got)
	}
	ref := Complete(Reference{Raw: "Smith. Evidence. 2025."}, "", "Evidence", "")
	if ref.Title != "Evidence" {
		t.Fatal(ref)
	}
}

func TestRepeatedAuthorYearAndLatexCitationsAreAllRead(t *testing.T) {
	for _, text := range []string{"(Smith, 2024) and (Jones, 2025)", `\cite{first} and \cite{second}`} {
		if got := Markers(text); len(got) != 2 {
			t.Fatalf("%q => %+v", text, got)
		}
	}
	if got := Markers("(data collected in 2024)"); len(got) != 0 {
		t.Fatalf("date note became a citation: %+v", got)
	}
}

func TestCitationRangeEndpointsAndLimit(t *testing.T) {
	if got := expandLabels("3, 5-7"); !reflect.DeepEqual(got, []string{"3", "5", "6", "7"}) {
		t.Fatal(got)
	}
	if got := expandLabels("7-7"); !reflect.DeepEqual(got, []string{"7"}) {
		t.Fatal(got)
	}
	got := expandLabels("1-51")
	if len(got) != 51 || got[0] != "1" || got[50] != "51" {
		t.Fatal(got)
	}
	if got := expandLabels("1-52"); !reflect.DeepEqual(got, []string{"1-52"}) {
		t.Fatal(got)
	}
}

func TestReferenceSplitHelpersDoNotCreateEmptyEntries(t *testing.T) {
	lines := []string{"- Smith. A first title. 2024.", "- Jones. A second title. 2025.", "- Lee. A third title. 2026."}
	entries, ok := splitBullets(lines)
	if !ok || len(entries) != 3 || strings.HasPrefix(entries[0].text, " ") || entries[0].text == "" {
		t.Fatalf("%+v %v", entries, ok)
	}
	if got := splitAuthorYear(nil); len(got) != 0 {
		t.Fatal(got)
	}
	if got := fold([]string{"First", "second"}); got != "First second" {
		t.Fatal(got)
	}
	if got := fold([]string{"https:", "//example.org/paper"}); got != "https://example.org/paper" {
		t.Fatal(got)
	}
}

func TestEveryNarrativeCitationIsRead(t *testing.T) {
	got := Markers("Smith (2024) and Lee (2023) report results.")
	if len(got) != 2 || got[0].Cites[0].Author != "Smith" || got[1].Cites[0].Author != "Lee" {
		t.Fatalf("narrative citations = %+v", got)
	}
}

func TestAnArXivIDIsReadFromItsHTMLPage(t *testing.T) {
	list := Parse("[Quantum Interference in Programmable Structures - arXiv](https://arxiv.org/html/2499.87654v1)", "refs.md")
	if len(list) != 1 || list[0].ArXiv != "2499.87654v1" {
		t.Errorf("%+v", list)
	}
}

func TestHonorificsAndPublishersAreNoTitles(t *testing.T) {
	list := Parse("Dr. Ida Kane, Prof. Leo Moss. Tracking Lake Levels with Sparse Sensors. KDD. 2023", "refs.md")
	if len(list) != 1 || list[0].Title != "Tracking Lake Levels with Sparse Sensors" || list[0].FirstAuthor != "Kane" {
		t.Errorf("%+v", list)
	}
	list = Parse("Ida Kane, Leo Moss. Tracking Lake Levels with Sparse Sensors. Findings of KDD. 2021. Oxford University Press", "refs.md")
	if len(list) != 1 || list[0].Title != "Tracking Lake Levels with Sparse Sensors" {
		t.Errorf("%+v", list)
	}
}

func TestADecadeIsNoYear(t *testing.T) {
	list := Parse("[The idea of exchange forces in the 1930s](https://link.example.org/article/10.1140/s13129-024-00078-3)", "refs.md")
	if len(list) != 1 || list[0].Title != "The idea of exchange forces in the 1930s" || list[0].Year == 1930 {
		t.Errorf("%+v", list)
	}
	list = Parse("Ida Kane, Leo Moss. Tracking Lake Levels with Sparse Sensors. Lake Research. 2023. Science Publishing Group", "refs.md")
	if len(list) != 1 || list[0].Title != "Tracking Lake Levels with Sparse Sensors" {
		t.Errorf("%+v", list)
	}
}

func TestAQuotedWordInsideATitle(t *testing.T) {
	for raw, want := range map[string]string{
		`Ida Kane, Leo Moss. Speech for Lakes: The "Ethiopian" System for Rivers. Lake Research. 2021`: `Speech for Lakes: The "Ethiopian" System for Rivers`,
		`I. Kane and L. Moss, "Tracking lake levels with sensors," Lake Research, vol. 4, 2021`:        "Tracking lake levels with sensors",
		`Kane I, et al. "Tracking lake levels with sensors". Lake Research. 2021`:                      "Tracking lake levels with sensors",
	} {
		if list := Parse("\\bibitem{b} "+raw, "refs.tex"); len(list) != 1 || list[0].Title != want {
			t.Errorf("%s: %+v", raw, list)
		}
	}
}
