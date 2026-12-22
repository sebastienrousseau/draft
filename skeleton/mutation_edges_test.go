// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package skeleton

import "testing"

func TestWordBandMayOverrideOneBoundOrSpecifyAnExactCount(t *testing.T) {
	for _, band := range [][2]int{{1000, 0}, {0, 3000}, {500, 500}} {
		s := Article()
		s.MinWords, s.MaxWords = band[0], band[1]
		if err := s.validate(); err != nil {
			t.Fatalf("valid band %v: %v", band, err)
		}
	}
}

func TestTaskPlaceholdersCanStartAtTheFirstByte(t *testing.T) {
	for task, want := range map[string]string{"{min}": "5", "{max}": "10", "{min} to {max}": "5 to 10", "{other}": "{other}", "{": "{"} {
		if got := (Skeleton{Task: task}).TaskFor(5, 10); got != want {
			t.Fatalf("%q => %q want%q", task, got, want)
		}
	}
}

func TestAReaderLimitCannotBeNegative(t *testing.T) {
	for i := range 3 {
		s := Article()
		*[]*int{&s.MaxTitleChars, &s.MaxParagraphSentences, &s.MaxWordsPerHeading}[i] = -1
		if s.validate() == nil {
			t.Errorf("limit %d accepted a negative value", i)
		}
	}
	if err := Article().validate(); err != nil {
		t.Errorf("the article skeleton's limits are refused: %v", err)
	}
}
