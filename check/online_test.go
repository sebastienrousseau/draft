// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"context"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
)

// answers gives one answer to every request, and keeps the hosts asked.
type answers struct {
	body  string
	hosts *[]string
}

func (a answers) RoundTrip(r *http.Request) (*http.Response, error) {
	*a.hosts = append(*a.hosts, r.URL.Host)
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(a.body)), Request: r}, nil
}

func TestOnlineAsksTheRegistriesInOrder(t *testing.T) {
	var hosts []string
	var gaps []time.Duration
	fetcher := func(gap time.Duration, _ map[string]string) *resolve.Fetcher {
		gaps = append(gaps, gap)
		return &resolve.Fetcher{Client: &http.Client{Transport: answers{`{"responseCode":1}`, &hosts}}, Attempts: 1}
	}
	names := func(o Options) string {
		var out []string
		for _, l := range o.Lookups {
			out = append(out, l.Name())
		}
		return strings.Join(out, " ")
	}
	var plain, all Options
	Online{Fetcher: fetcher}.Ask(&plain)
	Online{Fetcher: fetcher, Pages: fetcher(0, nil), SemanticScholarKey: "k"}.Ask(&all)
	// Each registry says how often it may be asked: arXiv, Crossref, OpenAlex,
	// PubMed, Semantic Scholar, doi.org and the venues' own pages.
	want := []time.Duration{3 * time.Second, time.Second, 200 * time.Millisecond, 400 * time.Millisecond, 1100 * time.Millisecond, time.Second, time.Second}
	if got := gaps[len(gaps)-len(want):]; !slices.Equal(got, want) {
		t.Errorf("gaps %v, want %v", got, want)
	}
	if got := names(plain); got != "arxiv pubmed crossref openalex arxiv openalex" || plain.LinkGone != nil || plain.MissingFrom == nil || plain.Contents == nil {
		t.Errorf("without pages: %q", got)
	}
	if got := names(all); got != "arxiv pubmed crossref openalex semanticscholar arxiv openalex page" || all.LinkGone == nil {
		t.Errorf("with everything: %q", got)
	}
	if ok, err := all.DOIExists(context.Background(), "10.1/x"); !ok || err != nil || strings.Join(hosts, " ") != "doi.org" {
		t.Errorf("%v %v asked %q", ok, err, hosts)
	}
}

// named is a lookup of a given name.
type named struct {
	name  string
	works []resolve.Work
	err   error
}

func (n named) Name() string { return n.name }
func (n named) Find(context.Context, refs.Reference) ([]resolve.Work, []byte, error) {
	return n.works, nil, n.err
}

func one(t *testing.T, entry string, o Options) (Report, Finding) {
	t.Helper()
	o.Bib = refs.Parse("[1] "+entry, "x")
	rep := Check(context.Background(), "p", "It holds [1].", o)
	if len(rep.Findings) > 1 {
		t.Fatalf("%s: %+v", entry, rep.Findings)
	}
	if len(rep.Findings) == 0 {
		return rep, Finding{}
	}
	return rep, rep.Findings[0]
}

const tides = "Measuring Coastal Tides with Cheap Pressure Sensors"

func TestWhatAnEntrysOwnLinkSays(t *testing.T) {
	gone := func(context.Context, refs.Reference) bool { return true }
	nothing := []resolve.Lookup{named{name: "pubmed"}}
	for _, c := range []struct {
		entry, code, reason string
		o                   Options
	}{
		{"[" + tides + "](https://letters.example/7)", RefDetails, "the page the entry links does not exist, and no lookup has a record of the entry", Options{Lookups: nothing, LinkGone: gone}},
		{"[" + tides + "](https://letters.example/7)", "", "", Options{Lookups: nothing}},
		{"[" + tides + "](https://pubmed.ncbi.nlm.nih.gov/49865231/)", RefFabricated, "PubMed has no record with the entry's number", Options{Lookups: nothing}},
		{"[" + tides + "](https://pubmed.ncbi.nlm.nih.gov/49865231/)", RefUnverifiable, "no lookup has a record of the entry; it may be a book, report or work they do not index", Options{Lookups: []resolve.Lookup{named{name: "other"}}}},
		{"[" + tides + "](https://science.example/articles/srep35590)", RefDetails, "the entry's link has a publisher's address for the paper at another site", Options{Lookups: nothing}},
	} {
		if _, f := one(t, c.entry, c.o); f.Code != c.code || f.Reason != c.reason {
			t.Errorf("%s: %+v", c.entry, f)
		}
	}
	misplacedPaper := "L. Zheng and W. Chiang. Judging LLM-as-a-judge with MT-Bench. In NeurIPS, 2023. https://mirror.example/pdf/2306.05685.pdf"
	if _, f := one(t, misplacedPaper, Options{Lookups: lookups}); f.Code != RefDetails || f.Evidence != "https://mirror.example/pdf/2306.05685.pdf" {
		t.Errorf("%+v", f)
	}
}

func TestATitleNearlyARecords(t *testing.T) {
	record := []resolve.Lookup{named{name: "a", works: []resolve.Work{{Title: tides, Authors: []string{"Kane"}, Year: 2019, DOI: "10.1/tides"}}}}
	for entry, want := range map[string]string{
		"[Measuring River Tides with Cheap Pressure Sensors](https://letters.example/7)":  `the record's title is "` + tides + `"`,
		"[Measuring Coastal Tides with Cheap Pressure Gauges](https://letters.example/7)": `the record's title is "` + tides + `"`,
		"Nobody, Q. (2019). " + tides + ". Ocean Letters.":                                "the entry names Nobody, the record Kane",
	} {
		if _, f := one(t, entry, Options{Lookups: record}); f.Code != RefDetails || f.Reason != want {
			t.Errorf("%s: %+v", entry, f)
		}
	}
}

func TestSeveralRecordsNoneOfThemRight(t *testing.T) {
	entry := "B. Kane. " + tides + ". Ocean Letters, 2019."
	at := func(year int, doi string) resolve.Work {
		return resolve.Work{Title: tides, Authors: []string{"Kane", "Voss"}, Year: year, DOI: doi, Venue: "Ocean Letters"}
	}
	both := []resolve.Work{at(2020, "10.1/a"), at(2019, "10.1/b"), {Title: "Salt", Authors: []string{"Hale"}, Year: 2019}}
	if _, f := one(t, entry, Options{Lookups: []resolve.Lookup{named{name: "a", works: both}}}); f.Code != RefDetails || f.Reason != "the entry leaves out Voss" {
		t.Errorf("both leave one out: %+v", f)
	}
	// The least that is wrong is said, whichever record comes first, and the
	// first of two that say as much.
	shorter := at(2019, "10.1/c")
	shorter.Authors = []string{"Kane", "Yu"}
	longer := at(2019, "10.1/d")
	longer.Authors = []string{"Kane", "Hal"}
	for _, c := range []struct {
		works []resolve.Work
		want  string
	}{
		{[]resolve.Work{both[1], shorter}, "the entry leaves out Yu"},
		{[]resolve.Work{shorter, both[1]}, "the entry leaves out Yu"},
		{[]resolve.Work{longer, {Title: tides, Authors: []string{"Kane", "Moe"}, Year: 2019, DOI: "10.1/e", Venue: "Ocean Letters"}}, "the entry leaves out Hal"},
	} {
		if _, f := one(t, entry, Options{Lookups: []resolve.Lookup{named{name: "a", works: c.works}}}); f.Reason != c.want {
			t.Errorf("%q, want %q", f.Reason, c.want)
		}
	}
	both[1].Authors = []string{"Kane"}
	if _, f := one(t, entry, Options{Lookups: []resolve.Lookup{named{name: "a", works: both}}}); f.Code != RefAmbiguous {
		t.Errorf("one agrees: %+v", f)
	}
}

// Another spelling of a word is no other title.
func TestAnotherSpellingIsNotReported(t *testing.T) {
	record := []resolve.Lookup{named{name: "a", works: []resolve.Work{{Title: "MHD simulations of jet acceleration from Keplerian accretion disks", Authors: []string{"Kane"}, Year: 2007}}}}
	if _, f := one(t, "[MHD simulations of jet acceleration from Keplerian accretion discs](https://letters.example/7)", Options{Lookups: record}); f.Code != "" {
		t.Errorf("%+v", f)
	}
}

// A preprint's record can name the published version: its years count too.
func TestTheYearOfThePublishedVersion(t *testing.T) {
	preprint := resolve.Work{Title: tides, Authors: []string{"Kane"}, Year: 2019, Venue: "arXiv", ArXiv: "1901.00001", DOI: "10.1/tides"}
	entry := func(year string) string { return "B. Kane. " + tides + ". " + year + ". arXiv:1901.00001." }
	published := publishedIn(2021)
	for _, c := range []struct {
		name, year, code string
		lookups          []resolve.Lookup
	}{
		{"published that year", "2021", "", []resolve.Lookup{preprintAt{preprint}, published}},
		{"in neither year", "2024", RefDetails, []resolve.Lookup{preprintAt{preprint}, published}},
		{"no record of it", "2024", "", []resolve.Lookup{preprintAt{preprint}}},
		{"the preprint's own year", "2019", "", []resolve.Lookup{preprintAt{preprint}, published}},
	} {
		if _, f := one(t, entry(c.year), Options{Lookups: c.lookups}); f.Code != c.code {
			t.Errorf("%s: %+v", c.name, f)
		}
	}
}

type preprintAt struct{ w resolve.Work }

func (preprintAt) Name() string { return "arxiv" }
func (p preprintAt) Find(_ context.Context, r refs.Reference) ([]resolve.Work, []byte, error) {
	if r.ArXiv == "" {
		return nil, nil, nil
	}
	return []resolve.Work{p.w}, nil, nil
}

type publishedIn int

func (publishedIn) Name() string { return "crossref" }
func (p publishedIn) Find(_ context.Context, r refs.Reference) ([]resolve.Work, []byte, error) {
	if r.DOI == "" {
		return nil, nil, nil
	}
	return []resolve.Work{{DOI: r.DOI, Year: int(p)}}, nil, nil
}

// What one source says against an entry stands when another could not be asked,
// and the check still counts as incomplete. What rests on every source having
// answered is not said.
func TestFindingsWhenALookupIsDown(t *testing.T) {
	down := named{name: "b", err: errors.New("connection refused")}
	missing := func(context.Context, refs.Reference) (*resolve.Holding, error) {
		return &resolve.Holding{Journal: "Ocean Letters", Year: 2016, Volume: 3, VolumeYear: 2010}, nil
	}
	rep, f := one(t, "Kane, B. (2016). "+tides+". Ocean Letters, 1(1), 1-9.", Options{Lookups: []resolve.Lookup{down}, MissingFrom: missing})
	if f.Code != RefNotInJournal || f.Reason != "the journal the entry names was already in a higher volume years before" || !rep.Unavailable {
		t.Errorf("%+v, unavailable %v", f, rep.Unavailable)
	}
	for _, entry := range []string{"L. Zheng. Judging. NeurIPS, 2023. arXiv:2306.05685.", "[" + tides + "](https://pubmed.ncbi.nlm.nih.gov/49865231/)", "Kane, B. (2016). " + tides + ". Ocean Letters."} {
		if rep, f := one(t, entry, Options{Lookups: []resolve.Lookup{down, named{name: "pubmed"}}}); f.Code != "" || !rep.Unavailable {
			t.Errorf("%s: %+v", entry, f)
		}
	}
}

func TestWhatTheJournalsVolumesSay(t *testing.T) {
	for year, want := range map[int]string{
		2015: "the journal the entry names was already in a higher volume years before",
		2016: "the journal the entry names was at another volume that year",
		2017: "the journal the entry names was still in a lower volume years later",
	} {
		if got := notInJournal(&resolve.Holding{Journal: "Ocean Letters", Year: 2016, Volume: 3, VolumeYear: year}).Reason; got != want {
			t.Errorf("%d: %q", year, got)
		}
	}
}
