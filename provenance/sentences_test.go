// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"slices"
	"strings"
	"testing"
)

func TestSentencesAreTheOnesAttributeReads(t *testing.T) {
	body := "# Title\n\nOne is 0.82. Two?\n\n- Three\n\n| a | b |\n"
	var want []string
	for _, s := range Attribute(body, nil).Sentences {
		want = append(want, s.Text)
	}
	if got := Sentences(body); len(got) != 3 || !slices.Equal(got, want) {
		t.Errorf("Sentences = %q, Attribute reads %q", got, want)
	}
}

// What a digest says of itself is no statement of the source's.
func TestADigestsFurnitureIsNoSentence(t *testing.T) {
	body := "**AI** · *Content Type: Secondary Digest*\n\n# T\n\n**The pump cools.**\n\nBy A Desk · Published 05 Dec 2026 · Updated 05 Dec 2026 · 3 min read  \n*Source:* T, Lee et al.  \n*Disclosure:* Independent\n\n---\n\n" +
		"> **Key Points**\n>\n> * **Finding:** It hums.\n\n## H\n\n> \"The pump cools the air\"\n>\n> — **Lee et al.**, *T* · p. 4\n\n* **Context:** On the page before, the source says: It is cold.\n* **Evidence status:** Opinion\n\n" +
		"| A | B |\n\n* **Primary source:** Lee et al. (2026)\n* **Verification note:** Quotes checked 5 Dec.\n* **Corrections:** None recorded."
	got := strings.Join(Sentences(body), "|")
	if want := "**The pump cools.**|**Finding:** It hums.|\"The pump cools the air\"|**Context:** On the page before, the source says: It is cold."; got != want {
		t.Errorf("%q", got)
	}
	if got := Sentences("Published 05 Dec 2026 · 3 min read"); len(got) != 0 {
		t.Errorf("a byline with no author: %q", got)
	}
}
