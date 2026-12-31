// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

// Steps of a proof were quoted, and called empirical findings for the number
// of the assumption they rest on (2512.04239, 2026-12-31).
func TestAStepOfAProofIsNotQuoted(t *testing.T) {
	for quote, want := range map[string]bool{
		"Uniqueness then follows from Assumption 2 and the definition of the shift":     false,
		"If (20) is feasible at the start, it remains feasible for all later times":     false,
		"The choice of the bound must be consistent with Assumption 3 of the scheme":    false,
		"The bound on the error is the one that Theorem 1 gives for periodic sets":      false,
		"The definition implies the next claim. ■ \x01 By that the sequence is optimal": false,
		"The definition implies the \x01 claim that the whole sequence is optimal":      false,
		"The assumption of a fixed load holds in 3 of the 4 plants the authors tested":  true,
		"The controller kept the temperature within 2 degrees in all 40 of the trials":  true,
	} {
		if got := quotable(claims.Record{SourceQuote: quote}); got != want {
			t.Errorf("quotable(%q) = %v, want %v", quote, got, want)
		}
	}
}
