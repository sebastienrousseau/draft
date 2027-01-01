// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"reflect"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
)

func TestFindingPaginationAndStableTies(t *testing.T) {
	r := Report{Findings: []Finding{{Line: 0}, {Line: 1}, {Line: 3}, {Line: 4}}}
	r.paginate("a\n\fb\nc")
	for i, want := range []int{0, 1, 2, 0} {
		if r.Findings[i].Page != want {
			t.Fatalf("finding %d page = %d, want %d", i, r.Findings[i].Page, want)
		}
	}
	r = Report{Findings: []Finding{{Severity: Warn, Line: 1, Reason: "first"}, {Severity: Warn, Line: 1, Reason: "second"}}}
	r.finish()
	if r.Findings[0].Reason != "first" || r.Findings[1].Reason != "second" {
		t.Fatalf("equal positions reordered: %+v", r.Findings)
	}
}

func TestIdentifierVersionAndUnavailableDOI(t *testing.T) {
	if got := atIdentifier(refs.Reference{}, []resolve.Work{{}}); len(got) != 0 {
		t.Fatalf("empty identifiers matched: %+v", got)
	}
	ref := refs.Reference{ArXiv: "1234.5678v2"}
	if got := atIdentifier(ref, []resolve.Work{{ArXiv: "1234.5678v1"}}); len(got) != 1 {
		t.Fatalf("versions did not match: %+v", got)
	}
	for _, id := range []string{"", "v2", "1234", "1234.5678v", "1234.5678version"} {
		if got := arxivBase(id); got != id {
			t.Errorf("arxivBase(%q) = %q", id, got)
		}
	}
	f := notFound(checkedRef{ref: refs.Reference{DOI: "10.1/example"}})
	if f.Code != RefUnverifiable || !strings.Contains(f.Reason, "DOI system could not be asked") {
		t.Fatalf("unavailable DOI: %+v", f)
	}
}

func TestClipStopsBeforeAnInvalidLeadingSequence(t *testing.T) {
	for _, n := range []int{0, 1} {
		if got := clip(string([]byte{0x80, 0x80, 0x80}), n); got != "…" {
			t.Fatalf("clip invalid bytes at %d = %q", n, got)
		}
	}
}

func TestCitationsExcludeUncitedSentences(t *testing.T) {
	body := []sentence{{1, "No citation here."}, {2, "Evidence [1]."}}
	list := []refs.Reference{{ID: "first", Label: "1"}}
	got := citations(withMarks(body), list)
	if len(got) != 1 || got[0].line != 2 || got[0].refs[0].ID != "first" {
		t.Fatalf("citations = %+v", got)
	}
}

func TestEveryQuotationIsChecked(t *testing.T) {
	got := unsourced(Finding{}, `"one true quotation" and "one false quotation"`, "one true quotation")
	if len(got) != 1 || got[0].Code != QuoteUnsourced || got[0].Evidence != "one false quotation" {
		t.Fatalf("quotations = %+v", got)
	}
}

func TestSentenceComponentsAtTheirBoundaries(t *testing.T) {
	var b sentenceBuilder
	b.add(1, piece{text: "First"})
	if b.cur.String() != "First" {
		t.Fatalf("first piece gained whitespace: %q", b.cur.String())
	}
	if first, last := listLines("References\none", "References\none"); first != 1 || last != 2 {
		t.Fatalf("list at start = %d,%d", first, last)
	}
	cases := map[string][]piece{
		". N":      {{".", true}, {"N", false}},
		". Next":   {{".", true}, {"Next", false}},
		"a? Next!": {{"a?", true}, {"Next!", true}},
		"a? next":  {{"a? next", false}},
		"A. Name":  {{"A. Name", false}},
		"AB. Next": {{"AB.", true}, {"Next", false}},
		"?":        {{"?", true}},
		"ab":       {{"ab", false}},
	}
	for input, want := range cases {
		if got := splitSentences(input); !reflect.DeepEqual(got, want) {
			t.Errorf("splitSentences(%q) = %+v, want %+v", input, got, want)
		}
	}
}

func TestFullTextAtTheMinimumSize(t *testing.T) {
	text := strings.Repeat("x", minFullText)
	if got := enough(text, nil); got != text {
		t.Fatal("exact minimum full text rejected")
	}
	if got := enough(text[1:], nil); got != "" {
		t.Fatal("short full text accepted")
	}
}

func TestPaginatedRunningHeaderIsNotADanglingCitation(t *testing.T) {
	body := []sentence{
		{1, "Liu et al. (2026) 2"},
		{2, "Liu et al. (2026) 3"},
		{3, "Liu et al. (2026) 4"},
		{4, "Liu et al. (2026) 5"},
		{5, "Real dangling (Ghost, 2024)."},
	}
	list := []refs.Reference{{ID: "r1", FirstAuthor: "Smith", Year: 2020}}
	got := danglingCitations(withMarks(body), list)
	if len(got) != 1 || got[0].Line != 5 {
		t.Fatalf("danglingCitations = %+v, want only line 5", got)
	}
}
