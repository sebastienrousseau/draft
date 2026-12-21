// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/data"
)

// AcceptDerivations takes the article's recomputed numbers out of each
// sentence's ungrounded figures, and recounts the sentences left with one:
// a derived number is grounded in the values it was computed from.
// Callers must verify operand values and arithmetic before accepting results.
func AcceptDerivations(att *Attribution, derived []data.Derivation) {
	if len(derived) == 0 {
		return
	}
	ok := map[string]bool{}
	for _, result := range derived {
		d := strings.TrimPrefix(result.Result, "-")
		for n := range claims.Numbers(d) {
			ok[n] = true
		}
	}
	att.SentencesWithUngroundedNumbers = 0
	for i := range att.Sentences {
		s := &att.Sentences[i]
		var kept []string
		for _, n := range s.UngroundedNumbers {
			if !ok[n] {
				kept = append(kept, n)
			}
		}
		s.UngroundedNumbers = kept
		if len(kept) > 0 {
			att.SentencesWithUngroundedNumbers++
		}
	}
}
