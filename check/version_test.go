// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"context"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
)

func tidesEntry(after string) refs.Reference {
	title := "Forecasting Coastal Tides with Sparse Models"
	return refs.Reference{Title: title, FirstAuthor: "Kane", Year: 2022, ArXiv: "2201.00001", Raw: "Ida Kane, Leo Moss. " + title + ". " + after}
}

func tidesWork(venue, page string) resolve.Work {
	return resolve.Work{Title: tidesEntry("").Title, Authors: []string{"Kane", "Moss"}, Year: 2022, Venue: venue, Page: page}
}

// A title found under a DOI does not clear an arXiv id that is another paper's.
func TestAnIdentifierOfAnotherPaperIsReportedThoughTheTitleExists(t *testing.T) {
	other := resolve.Work{Title: "Segmenting Images of the Heart", Authors: []string{"Wang"}, Year: 2022, ArXiv: "2201.00001"}
	same := tidesWork("arXiv", "")
	same.ArXiv = "2201.00001"
	found := tidesWork("Journal of Tides", "")
	for name, c := range map[string]struct {
		works []resolve.Work
		want  int
	}{
		"another paper": {[]resolve.Work{other, found}, 1},
		"the same":      {[]resolve.Work{same, found}, 0},
	} {
		if got := othersAt(tidesEntry("2022"), c.works); len(got) != c.want {
			t.Errorf("%s: %d works, want %d", name, len(got), c.want)
		}
	}
	c := checkedRef{ref: tidesEntry("2022"), res: resolve.Resolution{Status: resolve.Resolved, Work: &found}, atID: []resolve.Work{other}}
	if f, ok := referenceFinding(c); !ok || f.Code != RefMismatch {
		t.Errorf("finding %+v, want a mismatch", f)
	}
}

// The preprint matches; the pages are the conference's, whose record has others.
func TestTheRecordOfTheEntrysOwnConferenceIsCompared(t *testing.T) {
	preprint := tidesWork("arXiv", "")
	entry := tidesEntry("ICML. 2022. 100-110")
	for page, wrong := range map[string]bool{"400-410": true, "100-110": false} {
		c := checkedRef{ref: entry, res: resolve.Resolution{Status: resolve.Resolved, Work: &preprint},
			seen: []resolve.Work{preprint, tidesWork("International Conference on Machine Learning", page)}}
		f, ok := referenceFinding(c)
		if ok != wrong || wrong && !strings.Contains(f.Reason, "starts at page 100") {
			t.Errorf("pages %s: %v %+v", page, ok, f)
		}
	}
}

// holds is a lookup that has these works whatever it is asked.
type holds []resolve.Work

func (h holds) Name() string { return "holds" }

func (h holds) Find(context.Context, refs.Reference) ([]resolve.Work, []byte, error) {
	return h, nil, nil
}

func TestTheChecksKeepThePaperAtTheEntrysIdentifier(t *testing.T) {
	other := resolve.Work{Title: "Segmenting Images of the Heart", Authors: []string{"Wang"}, Year: 2022, ArXiv: "2201.00001"}
	found := referenceFindings(resolveAll(context.Background(), []refs.Reference{tidesEntry("2022")}, Options{Lookups: []resolve.Lookup{holds{other}, holds{tidesWork("Journal of Tides", "")}}}))
	if len(found) != 1 || found[0].Code != RefMismatch {
		t.Errorf("findings %+v, want one mismatch", found)
	}
}

func TestAConferenceWithoutThePaperIsReported(t *testing.T) {
	title := "Forecasting Coastal Tides with Sparse Models"
	entry := refs.Reference{Title: title, FirstAuthor: "Kane", Year: 2022, Raw: "Ida Kane, Leo Moss. " + title + ". KDD. 2022"}
	lacks := func(context.Context, refs.Reference) (*resolve.Holding, error) {
		return &resolve.Holding{Journal: "KDD", Year: 2022, Works: 20, Conference: true}, nil
	}
	for venue, want := range map[string]int{"arXiv": 1, "Knowledge Discovery and Data Mining": 0} {
		found := referenceFindings(resolveAll(context.Background(), []refs.Reference{entry}, Options{Lookups: []resolve.Lookup{holds{tidesWork(venue, "")}}, MissingFrom: lacks}))
		if len(found) != want || want == 1 && (found[0].Code != RefNotInJournal || !strings.Contains(found[0].Reason, "conference")) {
			t.Errorf("a record at %s: %+v", venue, found)
		}
	}
}

func TestTheSameAuthorsPaperIsNamedOnlyWhenEveryLookupAnswered(t *testing.T) {
	entry := refs.Reference{Title: "Swift Adaptation of Tide Models", FirstAuthor: "Kane", Year: 2022, Raw: "Ida Kane, Leo Moss, Una Reid. Swift Adaptation of Tide Models. ICML. 2022"}
	paper := resolve.Work{Title: "Pruning by Example", Authors: []string{"Kane", "Moss", "Reid"}, Names: []string{"Ida Kane", "Leo Moss", "Una Reid"}, Year: 2022, Venue: "International Conference on Machine Learning"}
	for status, want := range map[string]bool{resolve.NotFound: true, resolve.Unavailable: false} {
		f, ok := samePeople(checkedRef{ref: entry, res: resolve.Resolution{Status: status}, seen: []resolve.Work{paper}})
		if ok != want || want && !strings.Contains(f.Evidence, "Pruning by Example") {
			t.Errorf("%s: %v %+v", status, ok, f)
		}
	}
	found := referenceFindings(resolveAll(context.Background(), []refs.Reference{entry}, Options{Lookups: []resolve.Lookup{holds{paper}}}))
	if len(found) != 1 || found[0].Code != RefDetails {
		t.Errorf("findings %+v, want the authors' own paper named", found)
	}
	if _, ok := samePeople(checkedRef{ref: entry, res: resolve.Resolution{Status: resolve.NotFound}}); ok {
		t.Error("a paper was named where none was seen")
	}
}
