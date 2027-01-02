// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/refs"
)

// Only a journal has a volume to be wrong about: a conference's list has
// none, and an entry's volume is then nothing against it.
func TestAVolumeIsOnlyHeldAgainstAJournal(t *testing.T) {
	const title = "Tracking Lake Levels with Sparse Sensors"
	ref := refs.Reference{Title: title, Year: 2021, Raw: "Ida Kane. " + title + ". Journal of Machine Learning Research, 21(5):1-9, 2021."}
	for volume, want := range map[int]bool{0: false, 21: false, 22: true} {
		l := &listing{pages: []string{"p"}, volume: volume}
		if got := l.lacks(ref, "V", []string{title}); (got != nil) != want {
			t.Errorf("volume %d: %+v, want a finding: %v", volume, got, want)
		}
	}
}

func TestTheVolumeOfAJMLRYear(t *testing.T) {
	c, _ := contentsOf(nil)
	l, err := c.listing(t.Context(), jmlr, 2021)
	if err != nil || l.volume != 22 || !strings.Contains(l.pages[0], "22") {
		t.Errorf("%+v, %v; 2021 is volume 22", l, err)
	}
}

func TestFourWordsOfATitleAreEnoughToKnowIt(t *testing.T) {
	ref := refs.Reference{Title: "x", Raw: "Shore levels tracked near lakes, one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen, 2021"}
	for title, want := range map[string]bool{
		"Lakes near shore":        false,
		"Lakes near shore levels": true,
		// 17 and 16 of 20 words are the entry's: 85% is enough, 80% is not.
		"seventeen sixteen fifteen fourteen thirteen twelve eleven ten nine eight seven six five four three two one q1 q2 q3": true,
		"sixteen fifteen fourteen thirteen twelve eleven ten nine eight seven six five four three two one q1 q2 q3 q4":        false,
	} {
		if got := listedAs(ref, title); got != want {
			t.Errorf("%q is on the list: %v, want %v", title, got, want)
		}
	}
}
