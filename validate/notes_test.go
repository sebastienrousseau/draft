// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/rules"
)

// Each line is one qwen3.5:4b left in an article on 2026-12-24, when it
// counted its words in the answer; draft passed the article that held some.
func TestWorkingNotesAreFound(t *testing.T) {
	for _, line := range []string{
		"**Wait, I need to check the word count.**",
		"The draft above is roughly 140 words.",
		"Let's try again.",
		"**Word count check:**",
		"**Word Count Check:** 239 words.",
		"- Word count: Original was 84. I need ~95.",
		"**Constraint check:**",
		"**Rules Check:**",
		"Let's count the revised text carefully.",
		"Revised Draft:",
		"- Claims used: All three claims are embedded naturally.",
		"1. The (1) two-edge-server (2) topology (3) is (4) the (5) most (6)",
		"The (1) edge (2) server (3) topology (4)",
		"1. 2611.13214.pdf The article is already complete: it closes with the FAQ, so there is nothing to add.",
		"There is no unfinished sentence or section to continue.",
		"Under (12) reduced (13) uplink (14) conditions, (15) the (16)",
	} {
		if got := WorkingNote("## A\n\nProse.\n\n" + line + "\n\nMore."); got != line {
			t.Errorf("%q: found %q", line, got)
		}
	}
	errs := strings.Join(ErrorsWithStyle(styledArticle("Prose.\n\nLet's try again."), rules.DefaultStyle()), "\n")
	if !strings.Contains(errs, `the model's working notes are in the text: "Let's try again."`) {
		t.Errorf("the article's errors do not name the note:\n%s", errs)
	}
}

func TestProseIsNotAWorkingNote(t *testing.T) {
	for _, line := range []string{
		"The word count of each abstract was capped at 250.",
		"Word counts fell by a third.",
		"Wait times fell to 3 s.",
		"Constraint checking runs at compile time.",
		"Three systems lead: Greedy (1), DQN (2) and DDPG (3).",
		"The scores were 28 (1), 44 (2), 35 (3), 52 (4) and 61 (5).",
		"Let's consider the topology.",
		"The article is now complete, its authors say.",
		"",
	} {
		if got := WorkingNote(line); got != "" {
			t.Errorf("%q is prose, but found %q", line, got)
		}
	}
}
