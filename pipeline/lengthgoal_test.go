// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/rules"
)

func TestADraftOutsideItsRangeIsToldWhatToAimFor(t *testing.T) {
	style := rules.Style{MinWords: 10, MaxWords: 20} // the prompt asks for 10 to 18
	for words, want := range map[int]string{
		9: "about 14 words long: add about 5,", 10: "", 20: "", 21: "about 14 words long: cut about 7",
	} {
		got := strings.Join(lengthGoal(strings.Repeat("word ", words), style), "|")
		if (got == "") != (want == "") || !strings.Contains(got, want) {
			t.Errorf("%d words: %q, want %q", words, got, want)
		}
	}
}

// An online engine writes the article in one go and ends short of the least it
// is asked for; a local one writes it by section, each with its own length.
func TestTheWritingPromptAsksForMoreThanTheMinimum(t *testing.T) {
	for mode, want := range map[string]string{"whole": "between 2475 and 2700 words", "sections": "between 2250 and 2700 words"} {
		eng := okEngine("fake")
		r := NewRunner(testConfig(t), []engine.Engine{eng}, nil)
		style := rules.DefaultStyle()
		r.cfg.Style, r.cfg.WriteMode = style, mode
		records := make([]claims.Record, 40)
		_, got, _, _ := r.compose(context.Background(), records, "LEDGER")
		if !strings.Contains(got, want) {
			t.Errorf("%s: the prompt lacks %q", mode, want)
		}
	}
}
