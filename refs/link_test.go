// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package refs

import "testing"

// A list of links gives a title and little else, often behind a short
// "Kane et al., 2021, ".
func TestTitleOfALinkedEntry(t *testing.T) {
	for entry, want := range map[string]string{
		"[Kane et al., 2021, Noise reduction in tidal data using deep learning](https://arxiv.org/pdf/2005.06535.pdf)": "Noise reduction in tidal data using deep learning",
		"[Voss, E. 2008, A test of the tide model for rapid transitions](https://example.org/a.pdf)":                   "A test of the tide model for rapid transitions",
		"[Comparing the tidal landscapes of two coasts - PMC - NIH](https://example.org/PMC4981194/)":                  "Comparing the tidal landscapes of two coasts",
		"Kane & Voss, 2016, The growth rate of coastal marshes since 1950":                                             "The growth rate of coastal marshes since 1950",
		// No title: a journal, volume and page, as astronomy cites.
		"Kane et al., 2016, A&A, 594, A13": "",
		// Too short to be told from the name of a site.
		"[Harbour Press](https://example.org)":                          "",
		"[Into the marsh - PMC - NIH](https://example.org/PMC1456894/)": "Into the marsh",
	} {
		if got := fields(entry).Title; got != want {
			t.Errorf("%s:\n got %q\nwant %q", entry, got, want)
		}
	}
	// A whole reference inside a link is read as any other.
	full := "[Kane, B. (2019). Salt marsh recovery after storms. Ocean Letters, 4(2), 1-10.](https://example.org/a)"
	if got := fields(full).Title; got != "Salt marsh recovery after storms" {
		t.Errorf("title %q", got)
	}
}

func TestArXivIDInAnotherSitesLink(t *testing.T) {
	for link, want := range map[string]string{
		"https://researchgate.example/pdf/1812.04051.pdf": "1812.04051",
		"https://mirror.example/abs/2310.11336v2":         "2310.11336v2",
		"https://mirror.example/papers/2310.11336":        "2310.11336",
		"https://shop.example/pdf/1899.04051":             "", // no month 99
		"https://shop.example/pdf/1800.04051":             "", // nor 00
		"https://shop.example/item/1812.04051":            "",
		"https://shop.example/pdf/1812.040512":            "",
	} {
		if got := fields("[Tides and marshes of two coasts](" + link + ")").ArXiv; got != want {
			t.Errorf("%s: %q, want %q", link, got, want)
		}
	}
}

func TestYearFollowedByTwoFullStops(t *testing.T) {
	r := fields("Kane, B., & Voss, E. 2017..  Adaptive governance and coastal marshes: a decade of data.  Ocean Letters, 16(3), 210-499.  doi: ")
	if r.Title != "Adaptive governance and coastal marshes: a decade of data" || r.Year != 2017 {
		t.Errorf("title %q, year %d", r.Title, r.Year)
	}
}

// A publisher's page is at the DOI with a word after it.
func TestDOIInAPublishersLink(t *testing.T) {
	for link, want := range map[string]string{
		"https://www.frontiers.example/articles/10.3389/fphy.2019.00245/full": "10.3389/fphy.2019.00245",
		"https://journal.example/doi/10.1000/tides.12/abstract":               "10.1000/tides.12",
		"https://journal.example/10.1000/tides.12/pdf":                        "10.1000/tides.12",
		"https://doi.org/10.1000/tides/fuller":                                "10.1000/tides/fuller",
		"https://doi.org/10.1000/full":                                        "10.1000/full",
	} {
		if got := fields("[Tides and marshes of two coasts](" + link + ")").DOI; got != want {
			t.Errorf("%s: %q, want %q", link, got, want)
		}
	}
}

func TestAnEntryThatIsATitleAlone(t *testing.T) {
	for text, want := range map[string]string{
		"Coastal tides measured with cheap pressure sensors - arXiv":               "Coastal tides measured with cheap pressure sensors",
		"[2507.10676] Coastal Tides: A Scalable Sensor Framework for Pressure":     "Coastal Tides: A Scalable Sensor Framework for Pressure",
		"[2507.10676v2] Coastal Tides Measured With Cheap Pressure Sensors":        "Coastal Tides Measured With Cheap Pressure Sensors",
		"Coastal tides measured with sensors":                                      "",
		"Coastal tides measured with cheap sensors":                                "Coastal tides measured with cheap sensors",
		"Coastal tides measured with cheap sensors in 2019":                        "",
		"Coastal tides measured with cheap pressure sensors. Ocean Letters":        "",
		"Coastal tides measured with cheap pressure sensors, 12, from one harbour": "",
	} {
		if got := bareTitle(text); got != want {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
	got := Parse("[1] [2507.10676] Coastal Tides Measured With Cheap Pressure Sensors", "x")[0]
	if got.ArXiv != "2507.10676" || got.Title != "Coastal Tides Measured With Cheap Pressure Sensors" {
		t.Errorf("%+v", got)
	}
}

func TestAPublishersPathAtAnotherSite(t *testing.T) {
	for text, want := range map[string]string{
		"See https://researchgate.net/pdf/2306.05685.pdf now":   "https://researchgate.net/pdf/2306.05685.pdf",
		"[x](https://made-up.example/pdf/cond-mat/0309094.pdf)": "https://made-up.example/pdf/cond-mat/0309094.pdf",
		"https://arxiv.org/abs/2306.05685":                      "",
		"https://export.arxiv.org/pdf/cond-mat/0309094v2":       "",
		"https://www.alphaxiv.org/abs/2306.05685":               "",
		"[x](https://www.science.com/articles/srep35590)":       "https://www.science.com/articles/srep35590",
		"https://www.science.com/articles/s41534-025-01118-5.":  "https://www.science.com/articles/s41534-025-01118-5",
		"https://www.nature.com/articles/srep35590":             "",
		"https://link.springer.com/articles/s41534-025-01118-5": "",
		"https://made-up.example/articles/12":                   "",
		"":                                                      "",
	} {
		if got := Misplaced(text); got != want {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}
