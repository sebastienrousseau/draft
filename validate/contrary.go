// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"fmt"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/internal/contrast"
	"github.com/sebastienrousseau/draft/provenance"
)

// closeEnough is the share of a sentence's words, in percent, that the claim
// it is compared with holds: under it the two are about different things.
const closeEnough = 50

// contraryToClaims warns about each sentence that says the opposite of the
// claim closest to it, in whatever words. actionPolarity refuses the plain
// cases; this one reads more loosely. In 22 articles by claude it was wrong each
// time it warned, about once in 170 sentences, so it only warns, and only when
// asked for (ADR 0029).
func contraryToClaims(article string, records []claims.Record) []string {
	var said []contrast.Text
	for _, r := range records {
		said = append(said, contrast.Read(r.Claim), contrast.Read(r.SourceQuote))
	}
	var warnings []string
	for _, s := range provenance.Sentences(tagPat.ReplaceAllString(article, "")) {
		if i := closest(contrast.Read(s), said); i >= 0 {
			warnings = append(warnings, fmt.Sprintf("may say the opposite of its claim: %q; the claim: %q", snippet(s, 160), snippet(records[i/2].Claim, 160)))
		}
	}
	return dedupeStrings(warnings)
}

// closest is the index of the text closest to s when s reverses it, or -1.
func closest(s contrast.Text, said []contrast.Text) int {
	at, best := -1, closeEnough-1
	for i, t := range said {
		if n := s.Closeness(t); n > best {
			at, best = i, n
		}
	}
	if at < 0 || !contrast.Reverses(s, said[at]) {
		return -1
	}
	return at
}
