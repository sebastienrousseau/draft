// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"testing"

	"github.com/sebastienrousseau/draft/data"
)

func TestAcceptedDerivationsDoNotHideOtherUngroundedNumbers(t *testing.T) {
	att := Attribution{SentencesWithUngroundedNumbers: 2, Sentences: []Sentence{
		{UngroundedNumbers: []string{"0.08"}},
		{UngroundedNumbers: []string{"0.08", "12"}},
		{},
	}}
	AcceptDerivations(&att, nil)
	if att.SentencesWithUngroundedNumbers != 2 {
		t.Fatal("no computations changed attribution")
	}
	AcceptDerivations(&att, []data.Derivation{{Result: "-0.08"}})
	if att.SentencesWithUngroundedNumbers != 1 || len(att.Sentences[0].UngroundedNumbers) != 0 || len(att.Sentences[1].UngroundedNumbers) != 1 || att.Sentences[1].UngroundedNumbers[0] != "12" {
		t.Fatalf("unrelated ungrounded number disappeared: %+v", att)
	}
}
