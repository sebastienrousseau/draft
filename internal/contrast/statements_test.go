// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package contrast

import (
	"encoding/json"
	"os"
	"testing"
)

// verdicts is how many sentences of one kind are reported, and why.
type verdicts struct{ total, reversed, overstated int }

func (v *verdicts) judge(said, source string) {
	v.total++
	if Reverses(Read(said), Read(source)) {
		v.reversed++
	}
	if Overstates(said, source) != "" {
		v.overstated++
	}
}

// The counts are exact, so that no change to a rule or a limit goes unseen. A
// change that finds more, or reports fewer right sentences, may move them.
func TestTheVerdictsOnPublishedSentencesStand(t *testing.T) {
	b, err := os.ReadFile("testdata/statements.json")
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
	var right, reversed, overstated verdicts
	for _, p := range corpus.Papers {
		for _, s := range p.Statements {
			reversed.judge(s.Reversed, s.Sentence)
			overstated.judge(s.Overstated, s.Sentence)
			for _, said := range s.Right {
				right.judge(said, s.Sentence)
			}
		}
	}
	for _, tc := range []struct {
		kind      string
		got, want verdicts
	}{
		{"right", right, verdicts{374, 12, 1}},
		{"reversed", reversed, verdicts{187, 81, 5}},
		{"overstated", overstated, verdicts{187, 5, 86}},
	} {
		if tc.got != tc.want {
			t.Errorf("%s sentences: %+v, want %+v", tc.kind, tc.got, tc.want)
		}
	}
}
