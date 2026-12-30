// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import (
	"regexp"
	"testing"
)

func TestANumberSeenAgainOpensNoEntry(t *testing.T) {
	pat := regexp.MustCompile(`^\[(\d+)\]`)
	for line, want := range map[string]bool{"[3] Kane, I.": false, "[4] Kane, I.": true, "[5] Kane, I.": true, "[2] Kane, I.": false} {
		if _, got := opens(pat, line, 3); got != want {
			t.Errorf("after entry 3, %q opens one: %v, want %v", line, got, want)
		}
	}
}

func TestAnEntryHiddenOnTheFirstLineIsFound(t *testing.T) {
	own, found := hiddenEntries([]string{"Lake Research (2026)17:118 5. Kane, I. Lakes. 2020"}, 5, 6)
	if len(found) != 1 || found[0].text != "Kane, I. Lakes. 2020" || len(own) != 0 {
		t.Errorf("own %q, found %+v", own, found)
	}
}

// A list gives the year after the authors when three entries do and they are
// at least four in five.
func TestHowManyEntriesMakeADatedList(t *testing.T) {
	dated := func(n int) []string {
		return []string{"Kane, I. (2017). Lakes.", "Moss, L. (2018). Rivers.", "Reed, A. (2019). Seas.", "Ford, B. (2020). Ponds."}[:n]
	}
	const undated = "Marsh, C. & Lane, D. Shores, 2021."
	for _, c := range []struct {
		lines []string
		want  bool
	}{
		{dated(2), false},
		{dated(3), true},
		{append(dated(4), undated), true},
		{append(dated(3), undated), false},
	} {
		if got, ok := splitDated(c.lines); ok != c.want || len(got) != len(c.lines) {
			t.Errorf("%q: dated %v in %d entries, want %v in %d", c.lines, ok, len(got), c.want, len(c.lines))
		}
	}
}
