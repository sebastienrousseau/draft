// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/refs"
)

// aRecord is a conference paper as Crossref has it.
func aRecord() Work {
	return Work{Title: "Dense Retrieval for Long Legal Documents", Authors: []string{"Rivers", "Holt", "Marsh"},
		Names: []string{"Anna Rivers", "Ben Holt", "Cleo Marsh"}, Year: 2022, Page: "505-514",
		Venue:     "Proceedings of the 60th Annual Meeting of the Association for Computational Linguistics",
		Publisher: "Association for Computational Linguistics", Place: "Dublin, Ireland"}
}

// anEntry cites aRecord with rest after its venue and year.
func anEntry(authors, rest string) refs.Reference {
	title := aRecord().Title
	return refs.Reference{Title: title, FirstAuthor: "Rivers", Year: 2022,
		Raw: authors + ". " + title + ". Proceedings of the 60th Annual Meeting of the Association for Computational Linguistics. 2022. 505-514. " + rest}
}

const itsAuthors = "Anna Rivers, Ben Holt, Cleo Marsh"

func TestAWrongPublisherOrCityIsReported(t *testing.T) {
	for _, c := range []struct{ name, rest, want string }{
		{"as the record", "Dublin, Ireland. Association for Computational Linguistics", ""},
		{"short name", "ACL", ""},
		{"none given", "", ""},
		{"a publisher not known here", "Riverside Books", ""},
		{"another publisher", "Dublin, Ireland. Springer", "publisher is Springer"},
		{"another publisher, last", "Springer.", "publisher is Springer"},
		{"another city", "Berlin, Germany. Association for Computational Linguistics", "places it in Berlin, Germany"},
		{"the same city, state and all", "Dublin, Leinster, Ireland", ""},
		{"both", "Berlin, Germany. Elsevier", "publisher is Elsevier"},
	} {
		got := strings.Join(Differences(anEntry(itsAuthors, c.rest), aRecord()), "; ")
		if c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestAPublisherIsComparedOnlyWithinOneVersion(t *testing.T) {
	wrong := anEntry(itsAuthors, "Berlin, Germany. Springer")
	for name, change := range map[string]func(*Work){
		"no place given":        func(w *Work) { w.Place, w.Publisher = "", "" },
		"a preprint":            func(w *Work) { w.Venue, w.DOI = "arXiv", "10.48550/arXiv.2201.00001" },
		"an unlisted publisher": func(w *Work) { w.Place, w.Publisher = "", "Riverside Books" },
		"another venue":         func(w *Work) { w.Venue = "Journal of Legal Informatics" },
	} {
		w := aRecord()
		change(&w)
		if got := publicationDifferences(wrong, w); len(got) > 0 {
			t.Errorf("%s: %q", name, got)
		}
	}
}

func TestAPublisherIsNoVenue(t *testing.T) {
	ref := refs.Reference{Title: "Sparse Models for Tabular Forecasting", FirstAuthor: "Holt", Year: 2023,
		Raw: "Ben Holt, Anna Rivers. Sparse Models for Tabular Forecasting. KDD. 2023. 37. 9117-9125. Association for the Advancement of Artificial Intelligence (AAAI)"}
	w := Work{Title: ref.Title, Authors: []string{"Holt", "Rivers"}, Year: 2023, Volume: "37", Page: "9117-9125", Venue: "Proceedings of the AAAI Conference on Artificial Intelligence", Publisher: "Association for the Advancement of Artificial Intelligence (AAAI)"}
	if got := Differences(ref, w); len(got) != 1 || !strings.Contains(got[0], "the record's venue") {
		t.Errorf("KDD for AAAI: %q", got)
	}
	ref.Raw = strings.Replace(ref.Raw, "KDD", "AAAI", 1)
	if got := Differences(ref, w); len(got) != 0 {
		t.Errorf("AAAI: %q", got)
	}
	if !AtVenue(ref, w) || AtVenue(ref, aRecord()) {
		t.Error("AtVenue does not tell the entry's conference from another")
	}
}

func TestASeriesContradictsNoConference(t *testing.T) {
	w := aRecord()
	w.Venue, w.Publisher, w.Place = "Proceedings of Machine Learning Research", "", ""
	if got := Differences(anEntry(itsAuthors, ""), w); len(got) != 0 {
		t.Errorf("a paper printed in a series: %q", got)
	}
}

func TestAuthorsInAnotherOrderAreReported(t *testing.T) {
	for _, c := range []struct {
		authors string
		want    bool
	}{
		{itsAuthors, false},
		{"Anna Rivers, Cleo Marsh, Ben Holt", true},
		{"A. Rivers, C. Marsh, B. Holt", true},
		{"Ben Holt, Cleo Marsh, Anna Rivers", true},
		{"Anna Rivers, Cleo Marsh", false}, // left out, which another rule says
	} {
		got := strings.Join(Differences(anEntry(c.authors, ""), aRecord()), "; ")
		if strings.Contains(got, "in another order") != c.want {
			t.Errorf("%s: %q", c.authors, got)
		}
	}
	w := aRecord()
	w.Names = nil
	if got := reordered(anEntry("Anna Rivers, Cleo Marsh, Ben Holt", ""), w); got != nil {
		t.Errorf("a record without full names: %q", got)
	}
}

func TestAnAuthorAddedToAWorkByOneIsReported(t *testing.T) {
	w := aRecord()
	w.Authors, w.Names = w.Authors[:1], w.Names[:1]
	if got := strings.Join(Differences(anEntry("Anna Rivers, Elena Voss", ""), w), "; "); !strings.Contains(got, "Elena Voss") {
		t.Errorf("an invented second author: %q", got)
	}
}

func TestPlacedFindsAWorkUnderAnotherTitle(t *testing.T) {
	entry := func(authors, venue string) refs.Reference {
		title := "Finding Passages in Lengthy Court Records"
		return refs.Reference{Title: title, FirstAuthor: "Rivers", Year: 2022, Raw: authors + ". " + title + ". " + venue + ". 2022. 505-514"}
	}
	venue := aRecord().Venue
	one := aRecord()
	one.Authors, one.Names = one.Authors[:1], one.Names[:1]
	short := aRecord()
	short.Page = "7"
	later := aRecord()
	later.Year = 2023
	for _, c := range []struct {
		name string
		ref  refs.Reference
		w    Work
		want bool
	}{
		{"every author, year and page", entry(itsAuthors, "ACL"), aRecord(), true},
		{"another year", entry(itsAuthors, "ACL"), later, false},
		{"a page many works have", entry(itsAuthors, "ACL"), short, false},
		{"an author short", entry("Anna Rivers, Ben Holt", "ACL"), aRecord(), false},
		{"another author", entry("Anna Rivers, Ben Holt, Dan Frost", "ACL"), aRecord(), false},
		{"one author at the venue", entry("Anna Rivers", venue), one, true},
		{"one author elsewhere", entry("Anna Rivers", "Some Other Meeting"), one, false},
	} {
		if got := Placed(c.ref, []Work{c.w}) != nil; got != c.want {
			t.Errorf("%s: found %v, want %v", c.name, got, c.want)
		}
	}
}

func TestAnEntryOnArXivHasThePreprintsYear(t *testing.T) {
	w := Work{Title: "Dense Retrieval for Long Legal Documents", Authors: []string{"Rivers"}, Year: 2021, Venue: "arXiv", ArXiv: "2101.00001"}
	for raw, wrong := range map[string]bool{
		"arXiv. 2024":          true,
		"arXiv preprint, 2024": true,
		"arXiv. 2021":          false,
		"arXiv. 2022":          false,
		"Some Venue. 2024":     false,
	} {
		ref := refs.Reference{Title: w.Title, FirstAuthor: "Rivers", Year: atoiPrefix(raw[len(raw)-4:]), Raw: "Anna Rivers. " + w.Title + ". " + raw}
		if got := yearDifference(ref, w) != ""; got != wrong {
			t.Errorf("%s: reported %v, want %v", raw, got, wrong)
		}
	}
	// The preprint is the version such an entry names, whatever was printed later.
	book := Work{Title: w.Title, Authors: w.Authors, Year: 2021, Venue: "Adaptation and Learning"}
	ref := refs.Reference{Title: w.Title, FirstAuthor: "Rivers", Year: 2019, Raw: "Anna Rivers. " + w.Title + ". arXiv. 2019"}
	if got := Closest(ref, []Work{book, w}); got == nil || got.Venue != "arXiv" {
		t.Errorf("the closest record is %+v, want arXiv's", got)
	}
}

func TestTitlesReadGreekLettersAndAbbreviations(t *testing.T) {
	if titleShare("Low-Γ jets from compact mergers", "Low-{Gamma} jets from compact mergers") != 1 {
		t.Error("a Greek letter and its name are not one word")
	}
	ours, theirs := "Human-AI Collaboration in the Era of Large Language Models", "Human-AI Interaction in the Age of Large Language Models"
	if !replaced(words(ours), ours, theirs) {
		t.Error(`"AI interaction" was read as what "AI" stands for`)
	}
}

func TestRecordsKeepPublisherPlaceAndSurname(t *testing.T) {
	works, err := crossrefList([]byte(`{"message":{"items":[{"title":["A"],"publisher":"ACM","event":{"location":"Lyon, France"}}]}}`))
	if err != nil || len(works) != 1 || works[0].Publisher != "ACM" || works[0].Place != "Lyon, France" {
		t.Errorf("Crossref: %+v, %v", works, err)
	}
	o := &OpenAlex{Fetcher: &Fetcher{Attempts: 1, Client: &http.Client{Transport: always(`{"results":[{"display_name":"A","authorships":[{"author":{"display_name":"Jacob Austin D."}},{"author":{"display_name":"D."}}],"primary_location":{"source":{"display_name":"B","host_organization_name":"IEEE"}}}]}`)}}}
	works, _, err = o.Find(context.Background(), refs.Reference{Title: "A title long enough to search", Raw: "A title long enough to search"})
	if err != nil || len(works) != 1 || works[0].Publisher != "IEEE" || strings.Join(works[0].Authors, " ") != "Austin D." {
		t.Errorf("OpenAlex: %+v, %v", works, err)
	}
}

// always answers every request with the same body.
type always string

func (a always) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(string(a))), Request: r}, nil
}

// A conference's record under its preprint's DOI is still the conference's.
func TestAConferenceRecordWithAPreprintDOIHasAPublisher(t *testing.T) {
	w := aRecord()
	w.DOI = "10.48550/arXiv.2201.00001"
	if got := publicationDifferences(anEntry(itsAuthors, "Springer"), w); len(got) != 1 {
		t.Errorf("another publisher: %q", got)
	}
}

func TestTwoAuthorsAreEnough(t *testing.T) {
	w := aRecord()
	w.Authors, w.Names, w.Page = w.Authors[:2], w.Names[:2], "66-67"
	if got := reordered(anEntry("Ben Holt, Anna Rivers", ""), w); len(got) != 1 {
		t.Errorf("two authors the other way round: %q", got)
	}
	// Two authors, the year and a page of two figures, whatever the venue.
	title := "Finding Passages in Lengthy Court Records"
	ref := refs.Reference{Title: title, FirstAuthor: "Rivers", Year: 2022, Raw: "Anna Rivers, Ben Holt. " + title + ". Some Other Meeting. 2022. 66-67"}
	if Placed(ref, []Work{w}) == nil {
		t.Error("a work by two authors was not found under another title")
	}
}
