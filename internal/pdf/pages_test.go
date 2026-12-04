// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"os/exec"
	"strings"
	"testing"
)

func TestSectionsKnowTheirFirstPage(t *testing.T) {
	// A section per heading; pages break inside the first and between the
	// second and third.
	text := "Introduction\nPage one starts here.\fPage two continues it.\n\n" +
		"Method\nStill page two.\f\fPage four, after a blank page.\n\n" +
		"Results\nPage four again."
	got := SplitDocument("p.pdf", text).Sections
	want := []int{1, 2, 4}
	if len(got) != len(want) {
		t.Fatalf("sections: %+v", got)
	}
	for i, s := range got {
		if s.FirstPage != want[i] {
			t.Errorf("%s starts on page %d, want %d", s.Label, s.FirstPage, want[i])
		}
	}
	for _, s := range SplitDocument("p.md", "Introduction\nNo pages here.\n\nResults\nNone.").Sections {
		if s.FirstPage != 0 {
			t.Errorf("a text with no page breaks has no pages: %+v", s)
		}
	}
}

func TestFixtureSectionsKnowTheirPages(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}
	text, err := Extract(context.Background(), "testdata/three-pages.pdf")
	if err != nil {
		t.Fatal(err)
	}
	secs := SplitDocument("three-pages.pdf", text).Sections
	if len(secs) != 1 || secs[0].FirstPage != 1 || strings.Count(secs[0].Body, "\f") != 3 {
		t.Fatalf("sections: %+v", secs)
	}
}

// A first page with no text, a cover image say, leaves the text starting
// with a form feed. Trimming it would number every later page one too low.
func TestALeadingBlankPageKeepsItsNumber(t *testing.T) {
	text := NormaliseSpace("\f \nIntroduction\nThe body starts on page two.\fAnd runs onto page three.\n\f")
	if !strings.HasPrefix(text, "\f") || strings.HasSuffix(text, "\f") {
		t.Fatalf("normalised = %q, want the leading form feed kept and the trailing one trimmed", text)
	}
	if s := SplitDocument("p.pdf", text).Sections; len(s) == 0 || s[0].FirstPage != 2 {
		t.Errorf("sections = %+v, want the first on page 2", s)
	}
}
