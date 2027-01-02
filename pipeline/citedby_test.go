// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/refs/resolve"
)

const citingWorks = `{"results":[
{"display_name":"Far","id":"https://openalex.org/W2","doi":"https://doi.org/10.1/far","best_oa_location":{"pdf_url":"far.pdf"}},
{"display_name":"Score on the test set","id":"https://openalex.org/W3","doi":"https://doi.org/10.1/near","authorships":[{"author":{"display_name":"Ada Near"}}],"publication_year":2025,"best_oa_location":{"pdf_url":"near.pdf"}},
{"display_name":"Score again","id":"https://openalex.org/W3b","doi":"https://doi.org/10.1/NEAR","best_oa_location":{"pdf_url":"twice.pdf"}},
{"display_name":"Score withdrawn","id":"https://openalex.org/W4","is_retracted":true,"best_oa_location":{"pdf_url":"retracted.pdf"}},
{"display_name":"Score cited already","id":"https://openalex.org/W5","doi":"https://doi.org/10.1/cited","best_oa_location":{"pdf_url":"cited.pdf"}},
{"display_name":"Score without a text","id":"https://openalex.org/W6"}]}`

// citedByRun is a runner whose seeds are sources, over a fake OpenAlex that
// answers the seed's DOI with seedTitle, and the requests it was sent.
func citedByRun(t *testing.T, discover int, seedTitle string, sources map[string]sourceInfo) (*Runner, chan Event, *[]string) {
	t.Helper()
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		asked = append(asked, req.URL.Path+"?"+req.URL.Query().Get("filter"))
		switch {
		case strings.HasSuffix(req.URL.Path, "/down"):
			w.WriteHeader(http.StatusBadRequest)
		case strings.HasPrefix(req.URL.Path, "/works/doi:"):
			_, _ = w.Write([]byte(`{"display_name":"` + seedTitle + `","id":"https://openalex.org/W1"}`))
		default:
			_, _ = w.Write([]byte(citingWorks))
		}
	}))
	t.Cleanup(srv.Close)
	cfg := testConfig(t)
	cfg.References.Discover = discover
	events := make(chan Event, 64)
	r := NewRunner(cfg, []engine.Engine{&fakeEngine{name: "fake"}}, events)
	r.refLookups = []resolve.Lookup{stubLookup{}, &resolve.OpenAlex{Fetcher: &resolve.Fetcher{Client: srv.Client()}, BaseURL: srv.URL}}
	r.sources = sources
	return r, events, &asked
}

func scoreSeed() []claims.Record {
	return []claims.Record{{Claim: "The system reached a score on the test set"}}
}

func stamped() map[string]sourceInfo {
	return map[string]sourceInfo{"seed.pdf": {DOI: "10.48550/arXiv.2604.05018"}}
}

func TestDiscoverFollowsCitedBy(t *testing.T) {
	read := stubFullText(t, discoverableText)
	r, _, asked := citedByRun(t, 2, "Whatever the index calls it", stamped())
	cited := resolvedWith("r00000000aa", "Caching", "")
	cited.res.Work.DOI = "10.1/cited"
	r.citations.cited = []*citedRef{cited}
	got := r.discover(context.Background(), scoreSeed())
	if strings.Join(*read, " ") != "near.pdf far.pdf" {
		t.Errorf("read %q; want the closest first, and neither the retracted work, the one cited already, nor one twice", *read)
	}
	if len(got) != 3 || got[0].Claim != scoreSeed()[0].Claim {
		t.Errorf("records %+v", got)
	}
	want := "/works/doi:10.48550/arXiv.2604.05018? /works?cites:W1,open_access.is_oa:true"
	if a := strings.Join(*asked, " "); !strings.HasSuffix(a, want) {
		t.Errorf("asked %q", a)
	}
	named := false
	for name, info := range r.sources {
		named = named || strings.HasPrefix(name, "discovered r") && info.Author == "Near" && info.Year == "2025"
	}
	if !named {
		t.Errorf("sources %+v", r.sources)
	}
}

func TestCitedByFillsOnlyWhatTheReferencesLeave(t *testing.T) {
	read := stubFullText(t, discoverableText)
	r, _, asked := citedByRun(t, 1, "T", stamped())
	r.citations.cited = []*citedRef{resolvedWith("r00000000aa", "Caching", "own.pdf")}
	r.discover(context.Background(), scoreSeed())
	if strings.Join(*read, " ") != "own.pdf" || len(*asked) != 0 {
		t.Errorf("read %q after asking %q", *read, *asked)
	}
	r, _, _ = citedByRun(t, 2, "T", stamped())
	r.citations.cited = []*citedRef{resolvedWith("r00000000aa", "Caching", "own.pdf")}
	*read = nil
	if r.discover(context.Background(), scoreSeed()); strings.Join(*read, " ") != "own.pdf near.pdf" {
		t.Errorf("read %q", *read)
	}
}

// A document nobody else has seen must not be named to a service.
func TestCitedByAsksNothingAboutASeedWithoutAnIdentifier(t *testing.T) {
	r, _, asked := citedByRun(t, 2, "T", map[string]sourceInfo{"board-paper.docx": {Title: "Our secret merger"}})
	if got := r.discover(context.Background(), scoreSeed()); len(got) != 1 || len(*asked) != 0 {
		t.Errorf("asked %q", *asked)
	}
}

func TestAPageDOIMustBringBackTheTitle(t *testing.T) {
	seed := func(doi string) map[string]sourceInfo {
		return map[string]sourceInfo{"seed.pdf": {Title: "OPEN Offloading tasks to the edge", DOI: doi}}
	}
	for title, want := range map[string]int{"Offloading Tasks to the Edge": 2, "Offloading tasks to the cloud": 1, "": 1} {
		stubFullText(t, discoverableText)
		r, _, _ := citedByRun(t, 1, title, seed("10.1038/x1"))
		if got := r.discover(context.Background(), scoreSeed()); len(got) != want {
			t.Errorf("%q: %d records, want %d", title, len(got), want)
		}
	}
	r, events, _ := citedByRun(t, 1, "T", seed("10.1038/down"))
	r.discover(context.Background(), scoreSeed())
	close(events)
	warned := false
	for e := range events {
		w, ok := e.(WarnEvent)
		warned = warned || ok && strings.Contains(string(w), "could not ask what cites seed.pdf")
	}
	if !warned {
		t.Error("a failed lookup was not reported")
	}
	r, events, _ = citedByRun(t, 1, "T", map[string]sourceInfo{"board-paper.docx": {}})
	if r.discover(context.Background(), scoreSeed()); strings.Contains(drained(events), "citing the source") {
		t.Error("no citing work was logged as some")
	}
	r.refLookups = []resolve.Lookup{stubLookup{}}
	if got := r.citingSeeds(context.Background()); got != nil {
		t.Errorf("%+v from no index", got)
	}
}

func TestThePapersOwnDOIIsFoundInItsHead(t *testing.T) {
	for head, want := range map[string]string{
		"arXiv:2604.05018v2 [cs.CL] 6 Apr 2026 doi 10.1/a": "10.48550/arXiv.2604.05018",
		"as in arXiv:1706.03762, we":                       "",
		"https://doi.org/10.1038/s41598-026-81521-x.":      "10.1038/s41598-026-81521-x",
		"A title and no identifier":                        "",
	} {
		if got := readSourceInfo(head).DOI; got != want {
			t.Errorf("%q gave %q, want %q", head, got, want)
		}
	}
}

func TestCloserWorksComeFirst(t *testing.T) {
	a, b := candidate{score: 1}, candidate{score: 0.5}
	if byScore(a, b) >= 0 || byScore(b, a) <= 0 || byScore(a, a) != 0 {
		t.Error("order")
	}
}
