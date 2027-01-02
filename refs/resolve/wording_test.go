// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"slices"
	"testing"
)

// Two letters of a surname the wrong way round, or one added, lost or changed.
// Any other difference can be another way to write the name.
func TestAMisspeltAuthor(t *testing.T) {
	w := Work{Title: "Tides and marshes of two coasts", Authors: []string{"Fougeron", "Santos Mendoza"}, Year: 2020}
	for entry, want := range map[string]string{
		"Fogueron, M., & Mendoza, S. (2020). Tides and marshes of two coasts. Ocean Letters, 24(2), 294-296.":  `the entry writes "fogueron", the record "Fougeron"`,
		"Fougeron, M., & Mednoza, S. (2020). Tides and marshes of two coasts. Ocean Letters, 24(2), 294-296.":  `the entry writes "mednoza", the record "Santos Mendoza"`,
		"Fogueron, M., et al. (2020). Tides and marshes of two coasts. Ocean Letters, 24(2), 294-296.":         `the entry writes "fogueron", the record "Fougeron"`,
		"Fougeron, M., & Mendoza, S. (2020). Tides and marshes of two coasts. Ocean Letters, 24(2), 294-296.":  "",
		"Fougeron, M., et al. (2020). Tides and marshes of two coasts. Mednoza Press, 24(2), 294-296.":         "",
		"Fuogeorn, M., & Mendoza, S. (2020). Tides and marshes of two coasts. Ocean Letters, 24(2), 294-296.":  "",
		"Fougerom, M., & Mendoza, S. (2020). Tides and marshes of two coasts. Ocean Letters, 24(2), 294-296.":  `the entry writes "fougerom", the record "Fougeron"`,
		"Fougeronn, M., & Mendoza, S. (2020). Tides and marshes of two coasts. Ocean Letters, 24(2), 294-296.": `the entry writes "fougeronn", the record "Fougeron"`,
	} {
		got := Differences(ref(entry), w)
		if want == "" && len(got) > 0 || want != "" && !slices.Equal(got, []string{want}) {
			t.Errorf("%s: %q, want %q", entry, got, want)
		}
	}
	// One author's name can be another's with two letters swapped.
	two := Work{Title: w.Title, Authors: []string{"Brain", "Brian", "Voss"}, Year: 2020}
	if got := Differences(ref("Brian, M., & Voss, E. (2020). Tides and marshes of two coasts. Ocean Letters, 24(2), 294-296."), two); !slices.Equal(got, []string{"the entry leaves out Brain"}) {
		t.Errorf("%q", got)
	}
}

func TestTwoSwappedLettersAreRecognised(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"fudn", "fund", true}, {"ufnd", "fund", true}, {"fund", "fund", false}, {"nuf", "nfu", false},
		{"fdun", "fund", false}, {"funds", "fund", false}, {"fadn", "fund", false}, {"funb", "fund", false},
	} {
		if got := swapped(c.a, c.b); got != c.want {
			t.Errorf("%s, %s: %v", c.a, c.b, got)
		}
	}
}

// The work is still found when the misspelt author is its first.
func TestAMisspeltFirstAuthorStillMatches(t *testing.T) {
	w := Work{Title: "Tides and marshes of two coasts", Authors: []string{"Estany"}, Year: 2013}
	if !Match(ref("Esatny A. Tides and marshes of two coasts. Ocean Letters. 2013;35(1):9-9."), w) {
		t.Error("no match")
	}
}

// Another word where the rest of the title is the record's.
func TestAnotherWordInsideATitle(t *testing.T) {
	const record = "Tides and marshes of the two coasts"
	for title, want := range map[string]bool{
		"Tides systematic marshes of the two coasts":                  true,
		"Tides and marshes novel two coasts":                          true,
		"Tides and empirical marshes of the two coasts":               true,
		"Tides and really empirical marshes of the two coasts":        true,
		"Tides and three quite empirical marshes of two coasts":       false,
		"Tides and one more long empirical marshes of the two coasts": false,
		"Tides novel two coasts":                                      false,
		"Tides or marshes of the two coasts":                          false,
		"Tides via marshes of the two coasts":                         false,
		"Tides plus marshes of the two coasts":                        true,
		"Tides and marshes of the two coasts revisited":               false,
		"Novel tides and marshes of the two coasts":                   false,
		"Tides and marsh of the two coasts":                           false,
		"Tides and marshes of the two coasts":                         false,
	} {
		if got := slipped(title, record); got != want {
			t.Errorf("%s: %v", title, got)
		}
	}
	if got := Differences(ref("Kane, B. (2020). Tides systematic marshes of the two coasts. Ocean Letters, 24(2), 294-296."), Work{Title: record, Authors: []string{"Kane"}, Year: 2020}); !slices.Equal(got, []string{`the record's title is "` + record + `"`}) {
		t.Errorf("%q", got)
	}
}

// arXiv's record carries the year of the preprint, whatever was published
// since. The entry can give the later year, not an earlier one.
func TestTheYearOfAPublishedPreprint(t *testing.T) {
	const title = "Tides and marshes of two coasts"
	record := Work{Title: title, Authors: []string{"Kane"}, Year: 2018, ArXiv: "1808.10402", DOI: "10.1000/tides", Venue: "arXiv"}
	other := record
	other.Venue = "Ocean Letters"
	for _, c := range []struct {
		name, entry string
		w           Work
		want        []string
	}{
		{"published later", "Kane, B. (2021). " + title + ". https://arxiv.org/abs/1808.10402", record, nil},
		{"before the preprint", "Kane, B. (2015). " + title + ". https://arxiv.org/abs/1808.10402", record, []string{"the entry gives the year 2015, the record 2018"}},
		{"the published record", "Kane, B. (2021). " + title + ". https://arxiv.org/abs/1808.10402", other, []string{"the entry gives the year 2021, the record 2018"}},
	} {
		if got := Differences(ref(c.entry), c.w); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q", c.name, got)
		}
	}
}
