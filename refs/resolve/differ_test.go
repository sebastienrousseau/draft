// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/refs"
)

// tides is a made-up record the entries below cite, rightly or wrongly.
var tides = Work{Title: "Measuring Coastal Tides with Cheap Pressure Sensors", Authors: []string{"Álvarez", "de Rijke", "Kane"}, Year: 2019, DOI: "10.1/tides"}

func entry(text string) refs.Reference { return refs.Parse("[1] "+text, "t")[0] }

func TestADifferenceNamesWhatDiffers(t *testing.T) {
	for _, c := range []struct{ name, entry, want string }{
		{"right", "A. Alvarez, M. de Rijke, and B. Kane. Measuring Coastal Tides with Cheap Pressure Sensors. Ocean Letters, 2019.", ""},
		{"online a year early", "A. Alvarez, M. de Rijke, and B. Kane. Measuring Coastal Tides with Cheap Pressure Sensors. Ocean Letters, 2018.", ""},
		{"no year", "A. Alvarez, M. de Rijke, and B. Kane. Measuring Coastal Tides with Cheap Pressure Sensors. Ocean Letters.", ""},
		{"wrong year", "A. Alvarez, M. de Rijke, and B. Kane. Measuring Coastal Tides with Cheap Pressure Sensors. Ocean Letters, 2017.", "the entry gives the year 2017, the record 2019"},
		{"later year", "A. Alvarez, M. de Rijke, and B. Kane. Measuring Coastal Tides with Cheap Pressure Sensors. Ocean Letters, 2021.", "the entry gives the year 2021, the record 2019"},
		{"title changed", "A. Alvarez, M. de Rijke, and B. Kane. Measuring River Tides with Cheap Pressure Sensors. Ocean Letters, 2019.", `the record's title is "Measuring Coastal`},
		{"title cut short", "A. Alvarez, M. de Rijke, and B. Kane. Measuring Coastal Tides. Ocean Letters, 2019.", ""},
		{"line break", "A. Alvarez, M. de Rijke, and B. Ka- ne. Measuring Coas- tal Tides with Cheap Pressure Sensors. Ocean Letters, 2019.", ""},
		{"author left out", "A. Alvarez and M. de Rijke. Measuring Coastal Tides with Cheap Pressure Sensors. Ocean Letters, 2019.", "the entry leaves out Kane"},
		{"name inside a word", "A. Alvarez and M. de Rijke. KaneTides: Measuring Coastal Tides with Cheap Pressure Sensors. Ocean Letters, 2019.", "the entry leaves out Kane"},
		{"only an initial of the name", "A. Alvarez, M. de Rijke and K. Smith. Measuring Coastal Tides with Cheap Pressure Sensors. Ocean Letters, 2019.", "the entry leaves out Kane"},
		{"et al.", "A. Alvarez et al. Measuring Coastal Tides with Cheap Pressure Sensors. Ocean Letters, 2019.", ""},
		{"no author matches", "Q. Nobody. Measuring Coastal Tides with Cheap Pressure Sensors. Ocean Letters, 2019.", "the entry names Nobody, the record Álvarez, de Rijke, Kane"},
		{"an institute for the author", "University, 2019, Measuring Coastal Tides with Cheap Pressure Sensors", ""},
		{"one of the authors alone", "Kane, 2019, Measuring Coastal Tides with Cheap Pressure Sensors", ""},
	} {
		got := strings.Join(Differences(entry(c.entry), tides), "; ")
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestDifferencesAllowForTheRecord(t *testing.T) {
	ref := entry("A. Alvarez, M. de Rijke, and B. Kane. Measuring Coastal Tides with Cheap Pressure Sensors. Ocean Letters, 2021.")
	preprint := tides
	preprint.DOI, preprint.ArXiv = "", "1901.00001"
	if got := Differences(ref, preprint); got != nil {
		t.Errorf("a preprint's earlier year was reported: %q", got)
	}
	preprint.Year = 2023
	if got := Differences(ref, preprint); len(got) != 1 {
		t.Errorf("a preprint later than the entry was not: %q", got)
	}
	undated := tides
	undated.Year = 0
	if got := Differences(ref, undated); got != nil {
		t.Errorf("a record without a year was held against the entry: %q", got)
	}
}

func TestARespeltWordIsRecognised(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"summarization", "summarisation", true}, {"tables", "cables", true}, {"summarization", "summarisatiom", false},
		{"smart", "smarm", false}, {"driven", "drivens", false},
	} {
		if got := respelt(c.a, c.b); got != c.want {
			t.Errorf("respelt(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func TestTheClosestRecordIsCompared(t *testing.T) {
	other := Work{Title: "Salt Marsh Recovery after Storm Damage", Authors: []string{"Alvarez"}, Year: 2019, DOI: "10.1/marsh"}
	short := Work{Title: "Coastal Tides", Authors: []string{"Alvarez"}, Year: 2019, DOI: "10.1/short"}
	reprint := tides
	reprint.Year, reprint.DOI = 2022, "10.1/reprint"
	const authors = "M. de Rijke, A. Alvarez, and B. Kane. "
	for _, c := range []struct {
		name, entry string
		works       []Work
		want        string
	}{
		{"wrong first author", authors + "Measuring Coastal Tides with Cheap Pressure Sensors. 2019.", []Work{other, tides}, tides.DOI},
		{"nearest year", authors + "Measuring Coastal Tides with Cheap Pressure Sensors. 2022.", []Work{tides, reprint}, reprint.DOI},
		{"first of equals", authors + "Measuring Coastal Tides with Cheap Pressure Sensors. 2020.", []Work{tides, {Title: tides.Title, Authors: tides.Authors, Year: 2021, DOI: "10.1/twin"}}, tides.DOI},
		{"fuller title", authors + "Measuring Coastal Tides with Cheap Pressure Sensors. 2022.", []Work{{Title: "Measuring Coastal Tides with Cheap Pressure Gauges", Authors: tides.Authors, Year: 2022, DOI: "10.1/gauges"}, tides}, tides.DOI},
		{"reworded, all authors", authors + "Gauging Coastal Tides with Cheap Pressure Probes. 2019.", []Work{tides}, tides.DOI},
		{"reworded, one author missing", "M. de Rijke, A. Alvarez. Gauging Coastal Tides with Cheap Pressure Probes. 2019.", []Work{tides}, ""},
		{"reworded, two years apart", authors + "Gauging Coastal Tides with Cheap Pressure Probes. 2021.", []Work{tides}, ""},
		{"too few words", authors + "Gauging River Tides by Cheap Pressure Probes. 2019.", []Work{tides}, ""},
		{"one author is not enough", "A. Alvarez. Gauging Coastal Tides with Cheap Pressure Probes. 2019.", []Work{{Title: tides.Title, Authors: []string{"Alvarez"}, Year: 2019, DOI: "10.1/one"}}, ""},
		{"nobody named", "Q. Nobody. Measuring Coastal Tides with Cheap Pressure Sensors. 2019.", []Work{tides}, ""},
		{"title too short to tell", "B. Kane, A. Alvarez. Coastal Tides. 2019.", []Work{short}, ""},
		{"nothing found", authors + "Anything. 2019.", nil, ""},
	} {
		got := ""
		if w := Closest(entry(c.entry), c.works); w != nil {
			got = w.DOI
		}
		if got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// One title shortens a name the other spells out: the same title.
func TestATitleMayShortenAName(t *testing.T) {
	const by = "A. Alvarez, M. de Rijke, and B. Kane. "
	for _, c := range []struct{ ours, record string }{
		{"Safety of Large Tide Models", "Safety of LTMs"},
		{"Safety of LTMs", "Safety of Large Tide Models"},
		{"Graph Nets for RL", "Graph Nets for Reinforcement Learning"},
		{"LTM and RL at Sea", "Large Tide Model and Reinforcement Learning at Sea"},
		{"LTMs with Reinforcement Learning", "Large Tide Models with RL"},
	} {
		w := tides
		w.Title = c.record
		if got := Differences(entry(by+c.ours+". Ocean Letters, 2019."), w); got != nil {
			t.Errorf("%q against %q: %q", c.ours, c.record, got)
		}
	}
	for _, c := range []struct{ ours, record string }{
		{"Safety of Large Tide Models", "Safety of GTMs"},
		{"Safety of Large Tide Gauges", "Safety of LTMs"},
		{"Security of Large Tide Models", "Safety of LTMs"},
		{"Safety of Large Models", "Safety of LTMs"},
		{"Safety of Large Tide Models", "Safety of ltms"},
		{"Safety of Models Large", "Safety of LTMs"},
		{"Safety of Large Tide Models Ashore", "Safety of LTMs Offshore"},
	} {
		w := tides
		w.Title = c.record
		if got := Differences(entry(by+c.ours+". Ocean Letters, 2019."), w); len(got) != 1 {
			t.Errorf("%q against %q: %q, want one difference", c.ours, c.record, got)
		}
	}
}
