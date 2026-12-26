// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/rules"
)

// The first lines are ones qwen3.5:4b left in articles on 2026-12-24 and 25.
func TestTextCopiedFromThePromptIsFound(t *testing.T) {
	for _, line := range []string{
		"## GROUNDING",
		"# Compact Verified Claims For Writing",
		"Included records: 7 of 7",
		"CLAIM: SLH-DSA builds upon established foundations.",
		`SOURCE_QUOTE: "It builds upon established foundations"`,
		"The agent degrades least [s41598-026-81521-x.pdf section 2].",
		"FN-DSA needs floating-point support, as noted in rfc9958.pdf section 16.",
		"The rate fell (see notes.md section 3).",
		"**CLAIMS**",
		"STRENGTH: demonstrated",
		"The compact verified claims confirm that SLH-DSA builds upon foundations.",
	} {
		if got := PromptEcho("## A\n\nProse.\n\n" + line + "\n\nMore."); got != line {
			t.Errorf("%q: found %q", line, got)
		}
	}
	errs := strings.Join(ErrorsWithStyle(styledArticle("Prose.\n\n## GROUNDING"), rules.DefaultStyle()), "\n")
	if !strings.Contains(errs, `text from the writing prompt is in the article: "## GROUNDING"`) {
		t.Errorf("the article's errors do not name the line:\n%s", errs)
	}
}

func TestProseIsNotAPromptEcho(t *testing.T) {
	for _, line := range []string{
		"## Grounding",
		"## Claims",
		"Claim: the scheme is safe.",
		"The CLAIM: a phrase in mid-sentence.",
		"## STYLE GUIDES COMPARED",
		"Verified claims are compact in this format.",
		"See section 2 of report.pdf.",
		"SLH-DSA [SLH-DSA] is stateless, as section 10 of [RFC8554] says.",
		"",
	} {
		if got := PromptEcho(line); got != "" {
			t.Errorf("%q is prose, but found %q", line, got)
		}
	}
}
