// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import "testing"

func TestEveryBracketedAuthorAndYearIsACitation(t *testing.T) {
	if got := enclosed("One way [Smith, 2020] and another [Jones, 2021]."); len(got) != 2 {
		t.Errorf("enclosed = %v, want two citations", got)
	}
}

func TestAYearAfterTheFirstIsAYearAndNotALetter(t *testing.T) {
	got := furtherYears(AuthorYear{Author: "smith", Year: 2020}, "2022, 2023b, c")
	want := []AuthorYear{{"smith", 2022, ""}, {"smith", 2023, "b"}, {"smith", 2023, "c"}}
	if len(got) != len(want) {
		t.Fatalf("furtherYears = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("year %d = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestALabelStartsWithADigitFromZeroToNine(t *testing.T) {
	for s, want := range map[string]bool{"0a": true, "9a": true, "/": false, ":": false, "a": false} {
		if startsWithDigit(s) != want {
			t.Errorf("startsWithDigit(%q) = %v, want %v", s, !want, want)
		}
	}
}

func TestEverySuperscriptOfASentenceIsRead(t *testing.T) {
	if got := Superscripts("We studied genotypes5 and phenotypes8."); len(got) != 2 {
		t.Errorf("Superscripts = %v, want two labels", got)
	}
}

func TestAuthorTypographyMatchesAcrossHyphensAndApostrophes(t *testing.T) {
	list := []Reference{
		{ID: "r1", FirstAuthor: "Shamsi-goushki", Year: 2026},
		{ID: "r2", FirstAuthor: "O'Brien", Year: 2025},
	}
	got := Cited("Trials (Shamsi\u2011goushki et al., 2026) and (O\u2019Brien, 2025).", list)
	if len(got) != 2 || got[0] != "r1" || got[1] != "r2" {
		t.Errorf("Cited = %v, want [r1 r2]", got)
	}
}
