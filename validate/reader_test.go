// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/skeleton"
)

var readerSkeleton = skeleton.Skeleton{MaxTitleChars: 70, MaxParagraphSentences: 4, MaxWordsPerHeading: 300}

func joinErrs(errs []string) string { return strings.Join(errs, "\n") }

func TestReaderRulesPassAReadableArticle(t *testing.T) {
	md := "# A short title\n\n**One thesis sentence.**\n\n## Part one\n\n" +
		"First. Second, with 3.5 and e.g. this. Third? Fourth!\n\n" +
		"<aside class=\"post-lead\">\n<p>One. Two. Three. Four. Five.</p>\n</aside>\n\n" +
		"> - Quoted. Lines. Are. Not. Paragraphs.\n\n### Sub\n\n" + strings.Repeat("word ", 290) + "end.\n"
	if errs := readerErrors(md, readerSkeleton); len(errs) != 0 {
		t.Errorf("a readable article was refused: %s", joinErrs(errs))
	}
}

func TestReaderRulesNameEachProblem(t *testing.T) {
	md := "# " + strings.Repeat("t", 71) + "\n\n# A second H1\n\n## Long section\n\n" +
		"One. Two. Three. Four. Five.\n\n" + strings.Repeat("word ", 310) + "end.\n\n" +
		"As the sidebar shows, latency fell.\n"
	got := joinErrs(readerErrors(md, readerSkeleton))
	for _, want := range []string{
		"title is 71 characters",
		"2 H1 headings",
		"1 paragraph(s) run past 4 sentences",
		`section "Long section" runs`,
		`refers to page layout ("sidebar")`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("errors lack %q:\n%s", want, got)
		}
	}
}

// A skeleton that sets none of the limits is held only to the rules every
// shape keeps: one H1 and no layout references.
func TestReaderLimitsAreTheSkeletons(t *testing.T) {
	md := "# " + strings.Repeat("t", 90) + "\n\n## S\n\nOne. Two. Three. Four. Five.\n\n" + strings.Repeat("word ", 400) + "end.\n"
	if errs := readerErrors(md, skeleton.Skeleton{}); len(errs) != 0 {
		t.Errorf("limits applied without the skeleton setting them: %s", joinErrs(errs))
	}
}

func TestLayoutReferencesAreNarrow(t *testing.T) {
	for _, ok := range []string{"The bank is on the right track.", "Policy moved to the left.", "The table below lists them."} {
		if spatialPat.MatchString(ok) {
			t.Errorf("%q flagged as a layout reference", ok)
		}
	}
	for _, bad := range []string{"See the chart on the right.", "In the sidebar, costs fall.", "the box to the left", "shown on the left"} {
		if !spatialPat.MatchString(bad) {
			t.Errorf("%q not flagged", bad)
		}
	}
}

func TestSentenceEndsSkipDecimalsAndAbbreviations(t *testing.T) {
	if got := SentenceEnds("It rose 3.5 points, e.g. in Q3. Then it fell! Did it? \"Yes.\" [r1] Done."); len(got) != 5 {
		t.Errorf("found %d sentence ends, want 5: %v", len(got), got)
	}
}

func TestSplitLongParagraphsKeepsEveryWord(t *testing.T) {
	md := "# T\n\n## S\n\nOne. Two. Three. Four. Five. Six.\n\n- a list. b. c. d. e.\n"
	got, n := SplitLongParagraphs(md, 4)
	want := "# T\n\n## S\n\nOne. Two. Three.\n\nFour. Five. Six.\n\n- a list. b. c. d. e.\n"
	if n != 1 || got != want {
		t.Errorf("split %d:\n%q\nwant\n%q", n, got, want)
	}
	if same, n := SplitLongParagraphs(want, 4); n != 0 || same != want {
		t.Error("a compliant article was changed")
	}
	if same, n := SplitLongParagraphs(md, 0); n != 0 || same != md {
		t.Error("no limit must mean no change")
	}
}

func TestTextThatPointsAtThePageIsTold(t *testing.T) {
	if !RefersToLayout("The term on the right-hand side is smaller.") || RefersToLayout("The term is smaller on the whole.") {
		t.Error("a place on the page is not told from the rest")
	}
}
