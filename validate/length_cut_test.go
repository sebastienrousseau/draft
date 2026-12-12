// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/rules"
)

// A length error says how far off the draft is, so a retry can cut (or add)
// that much instead of guessing.
func TestLengthErrorNamesWordsToCut(t *testing.T) {
	style := rules.Style{MinWords: 5, MaxWords: 10}
	long := strings.Repeat("word ", 13)
	if got, want := lengthError(long, style), "article is 13 words; maximum is 10: cut at least 3 words"; got != want {
		t.Errorf("long: got %q, want %q", got, want)
	}
	short := "one two four"
	if got, want := lengthError(short, style), "article is 3 words; minimum is 5: add at least 2 words"; got != want {
		t.Errorf("short: got %q, want %q", got, want)
	}
	if got, want := lengthError("one two three four five six", rules.Style{MinWords: 1, MaxWords: 5}), "article is 6 words; maximum is 5: cut at least 1 word"; got != want {
		t.Errorf("one over: got %q, want %q", got, want)
	}
}
