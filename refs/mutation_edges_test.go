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
