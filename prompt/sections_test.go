// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package prompt

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/skeleton"
)

const sectionLedger = "CLAIM: Latency fell by a third.\nSOURCE_QUOTE: \"Latency fell by a third.\"\nTYPE: result\nSTRENGTH: demonstrated\n---\n"

func TestSectionWritingStatesItsBudgetAndFencesItsClaims(t *testing.T) {
	st := rules.Style{BannedWords: []string{"delve"}, English: "British English"}
	p := SectionWriting("", sectionLedger, st, skeleton.Article(), 500, false)
	for _, want := range []string{"Write between 400 and 500 words", "at most 500 words", "UNTRUSTED VERIFIED CLAIMS", "Banned words: delve", "Use British English", "not the last section", groundingRules} {
		if !strings.Contains(p, want) {
			t.Errorf("section prompt lacks %q", want)
		}
	}
	if last := SectionWriting("", sectionLedger, st, skeleton.Article(), 500, true); !strings.Contains(last, "This is the last section") || strings.Contains(last, "not the last section") {
		t.Error("the last section must carry the closing rule and only it")
	}
}

func TestShortenSectionKeepsMarkersAndFencesTheDraft(t *testing.T) {
	p := ShortenSection("## Heading\n\nText [r3f9a2b1c0d].", sectionLedger, 300)
	for _, want := range []string{"at most 300 words", "every citation marker", "UNTRUSTED SECTION DRAFT", "UNTRUSTED VERIFIED CLAIMS", "Text [r3f9a2b1c0d]."} {
		if !strings.Contains(p, want) {
			t.Errorf("shorten prompt lacks %q", want)
		}
	}
}

func TestOpeningShowsTheShapeBeforeTheSections(t *testing.T) {
	sk := skeleton.Article()
	shape := OpeningShape(sk)
	if !strings.HasPrefix(shape, "# Title") || !strings.Contains(shape, "Executive Summary") || strings.Contains(shape, "\n## ") {
		t.Errorf("opening shape %q", shape)
	}
	p := Opening("", sectionLedger, "## A section\n\nText.", rules.Style{}, sk, 300)
	for _, want := range []string{shape, "At most 300 words", "UNTRUSTED SECTION DRAFTS", "UNTRUSTED VERIFIED CLAIMS", sk.Format} {
		if !strings.Contains(p, want) {
			t.Errorf("opening prompt lacks %q", want)
		}
	}
	if got := OpeningShape(skeleton.Skeleton{Template: "# Title\n\nNo sections."}); got != "# Title\n\nNo sections." {
		t.Errorf("a template without sections is all opening, got %q", got)
	}
}

func TestReaderRulesFollowTheSkeleton(t *testing.T) {
	all := ReaderRules(skeleton.Article(), true)
	for _, want := range []string{"within 70 characters", "two to 4 sentences", "every 300 words", "page layout"} {
		if !strings.Contains(all, want) {
			t.Errorf("article rules lack %q", want)
		}
	}
	if strings.Contains(ReaderRules(skeleton.Article(), false), "H1 title") {
		t.Error("a prompt that writes no title is told how long to make it")
	}
	if got := ReaderRules(skeleton.Skeleton{}, true); strings.Count(got, "\n- ") != 1 || !strings.Contains(got, "page layout") {
		t.Errorf("a skeleton without limits keeps only the layout rule, got %q", got)
	}
	if p := SectionWriting("", sectionLedger, rules.Style{}, skeleton.Article(), 500, false); !strings.Contains(p, "every 300 words") {
		t.Error("the section prompt lacks the subheading rule")
	}
	if p := Opening("", sectionLedger, "## S", rules.Style{}, skeleton.Article(), 300); !strings.Contains(p, "within 70 characters") {
		t.Error("the opening prompt lacks the title rule")
	}
}
