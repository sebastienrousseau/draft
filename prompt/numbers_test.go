// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package prompt

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

func TestClaimNumbersNumbersMarksAndFencesTheSource(t *testing.T) {
	p := ClaimNumbers([]string{"The first sentence.", "The second one."})
	for _, want := range []string{"1:^The^first^sentence.\n2:^The^second^one.", "<<<BEGIN UNTRUSTED SOURCE DOCUMENT", "replaced with the character ^.", `{"facts":[`} {
		if !strings.Contains(p, want) {
			t.Errorf("the prompt does not hold %q:\n%s", want, p)
		}
	}
	for _, v := range claims.ClaimTypes {
		if !strings.Contains(Instructions(p), v) {
			t.Errorf("the prompt does not name the kind %q", v)
		}
	}
}

// A source that holds every mark goes fenced without one, and without a
// notice claiming a marking it does not have.
func TestClaimNumbersSaysOnlyWhatItDid(t *testing.T) {
	p := ClaimNumbers([]string{"Both ^ and ˆ are here."})
	if !strings.Contains(p, "1: Both ^ and ˆ are here.") || !strings.Contains(p, "<<<BEGIN") || strings.Contains(p, "has been replaced") {
		t.Errorf("unexpected prompt:\n%s", p)
	}
}

func TestClaimNumbersVersionIsItsOwn(t *testing.T) {
	v := ClaimNumbersVersion()
	if len(v) != 16 || v == ClaimVersion() || v == ClaimJSONVersion() {
		t.Errorf("ClaimNumbersVersion() = %q", v)
	}
}
