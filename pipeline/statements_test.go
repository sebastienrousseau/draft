// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

// The check finds under half of the wrong claims, so what it must hold is a
// floor on those and a ceiling on right claims it warns about. Both are what it
// scored on 2026-12-30. The rules were fixed before they first met these
// sentences and scored the same within one; four faults of reading, found by
// other tests, were corrected afterwards.
func TestTheEntailmentCheckKeepsItsMeasuredScore(t *testing.T) {
	const leastFound, mostFalse = 174, 13
	b, err := os.ReadFile("../internal/contrast/testdata/statements.json")
	if err != nil {
		t.Fatal(err)
	}
	var corpus struct {
		Papers []struct {
			Statements []struct {
				Sentence, Reversed, Overstated string
				Right                          []string
			}
		}
	}
	if err := json.Unmarshal(b, &corpus); err != nil {
		t.Fatal(err)
	}
	wrong, right, found, falsely := 0, 0, 0, 0
	for _, p := range corpus.Papers {
		for _, s := range p.Statements {
			warned := func(claim string) int {
				if EntailmentWarning(claims.Record{Claim: claim, SourceQuote: s.Sentence}) != "" {
					return 1
				}
				return 0
			}
			wrong, found = wrong+2, found+warned(s.Reversed)+warned(s.Overstated)
			for _, claim := range s.Right {
				right, falsely = right+1, falsely+warned(claim)
			}
		}
	}
	t.Logf("%d of %d wrong claims found, %d of %d right ones warned about", found, wrong, falsely, right)
	if found < leastFound || falsely > mostFalse {
		t.Errorf("found %d wrong claims, want at least %d; warned about %d right ones, want at most %d", found, leastFound, falsely, mostFalse)
	}
}
