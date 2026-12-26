// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package prompt

import (
	"regexp"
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

// On 2026-12-24 a 4B model copied the example marker from the rules into an
// article, where it named no reference, and spent both retries keeping it. A
// prompt describes a marker; the only ones it shows are the CITES lines'.
func TestNoPromptShowsAMarkerThatNamesNothing(t *testing.T) {
	marker := regexp.MustCompile(`\[r[0-9a-f]{10}\]`)
	st, sk := rules.DefaultStyle(), skeleton.Article()
	for name, p := range map[string]string{
		"writing":  WritingWithSkeleton("", sectionLedger, st, sk),
		"section":  SectionWriting("", sectionLedger, st, sk, 500, true),
		"opening":  Opening("", sectionLedger, "## A\n\nLead.", st, sk, 300),
		"shorten":  ShortenSection("## A\n\nText.", sectionLedger, 300),
		"retry":    Retry("base", "# T", []string{"a rule"}),
		"revision": RetryPart("base", "## A", []string{"a rule"}, false),
	} {
		if m := marker.FindString(p); m != "" {
			t.Errorf("the %s prompt shows %s, which no claim gives", name, m)
		}
	}
}

// Told to count its words, a 4B model counted them in the answer, and the
// count went into the article (2026-12-24).
func TestNoSectionPromptAsksForACount(t *testing.T) {
	st, sk := rules.DefaultStyle(), skeleton.Article()
	for name, p := range map[string]string{
		"section": SectionWriting("", sectionLedger, st, sk, 500, false),
		"opening": Opening("", sectionLedger, "## A\n\nLead.", st, sk, 300),
		"shorten": ShortenSection("## A\n\nText.", sectionLedger, 300),
	} {
		if strings.Contains(strings.ToLower(p), "count them") {
			t.Errorf("the %s prompt asks the model to count its words", name)
		}
	}
}
