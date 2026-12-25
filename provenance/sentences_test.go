// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"slices"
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
