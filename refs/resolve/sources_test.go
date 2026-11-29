// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/bibtex"
)

// The fixtures are trimmed copies of the shapes the public APIs answer
// with: Crossref's /works JSON and arXiv's Atom feed.

const crossrefWorkJSON = `{"status":"ok","message":{"DOI":"10.1145/363235.363259","URL":"https://doi.org/10.1145/363235.363259",
"title":["An axiomatic basis for computer programming"],"container-title":["Communications of the ACM"],
"author":[{"given":"C. A. R.","family":"Hoare"}],"issued":{"date-parts":[[1969,10]]},"volume":"12","page":"576-580"}}`

const crossrefListJSON = `{"status":"ok","message":{"items":[
{"DOI":"10.1000/other","title":["Axioms for programs"],"author":[{"family":"Floyd"}],"issued":{"date-parts":[[1967]]}},
{"DOI":"10.1145/363235.363259","title":["An axiomatic basis for computer programming"],"author":[{"family":"Hoare"}],"issued":{"date-parts":[[1969]]}},
{"DOI":"10.1000/org","title":["Standards"],"author":[{"name":"ACM Council"}],"issued":{"date-parts":[]},"volume":"3","article-number":"e12"}]}}`

const arxivFeedXML = `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom" xmlns:arxiv="http://arxiv.org/schemas/atom">
<entry><id>http://arxiv.org/abs/2306.05685v4</id><published>2023-06-09T17:59:48Z</published>
<title>Judging LLM-as-a-Judge with MT-Bench and
  Chatbot Arena</title><author><name>Lianmin Zheng</name></author><author><name>Wei-Lin Chiang</name></author>
<arxiv:doi>10.52202/075280-2020</arxiv:doi></entry></feed>`

const arxivErrorXML = `<?xml version="1.0"?><feed xmlns="http://www.w3.org/2005/Atom"><entry><id>http://arxiv.org/api/errors#incorrect_id_format_for_9999</id><title>Error</title></entry></feed>`

func server(t *testing.T, routes map[string]string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for prefix, body := range routes {
			if strings.HasPrefix(r.URL.String(), prefix) {
				_, _ = w.Write([]byte(body))
				return
			}
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestCrossrefResolvesByDOI(t *testing.T) {
	srv := server(t, map[string]string{"/works/10.1145%2F363235.363259": crossrefWorkJSON})
	c := &Crossref{Fetcher: fetcher(nil), BaseURL: srv.URL}
	entry := ref("C.A.R. Hoare. 1969. An axiomatic basis for computer programming. Commun. ACM 12, 10, 576–580. doi:10.1145/363235.363259")
	got := (&Resolver{Lookups: []Lookup{c}}).Resolve(context.Background(), entry)
	if got.Status != Resolved || got.Resolver != "crossref" || got.Work.Venue != "Communications of the ACM" || got.Work.Year != 1969 || got.Work.Volume != "12" || got.Work.Page != "576-580" {
		t.Errorf("resolution %+v %+v", got, got.Work)
	}
}

func TestCrossrefMissingDOIIsNotFound(t *testing.T) {
	srv := server(t, nil)
	c := &Crossref{Fetcher: fetcher(nil), BaseURL: srv.URL}
	entry := ref("A. Nobody. A paper that was never written. 2024. doi:10.9999/invented.1")
	if got := (&Resolver{Lookups: []Lookup{c}}).Resolve(context.Background(), entry); got.Status != NotFound {
		t.Errorf("status %q", got.Status)
	}
}

func TestCrossrefSearchesByTextAndMatchDecides(t *testing.T) {
	var asked string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.RawQuery
		_, _ = w.Write([]byte(crossrefListJSON))
	}))
	defer srv.Close()
	c := &Crossref{Fetcher: fetcher(nil), BaseURL: srv.URL}
	entry := ref("C.A.R. Hoare. 1969. An axiomatic basis for computer programming. Commun. ACM 12, 10, 576–580.")
	got := (&Resolver{Lookups: []Lookup{c}}).Resolve(context.Background(), entry)
	if got.Status != Resolved || got.Work.DOI != "10.1145/363235.363259" {
		t.Errorf("resolution %+v", got)
	}
	if !strings.Contains(asked, "query.bibliographic=") || strings.Contains(asked, "mailto") {
		t.Errorf("query %q", asked)
	}
}

func TestCrossrefSendsAContactOnlyWhenGiven(t *testing.T) {
	var asked string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.RawQuery
		_, _ = w.Write([]byte(crossrefWorkJSON))
	}))
	defer srv.Close()
	c := &Crossref{Fetcher: fetcher(nil), BaseURL: srv.URL, Mailto: "lab@example.org"}
	_, _, _ = c.Find(context.Background(), ref("C. Hoare. 1969. doi:10.1145/363235.363259"))
	if asked != "mailto=lab%40example.org" {
		t.Errorf("query %q", asked)
	}
}

func TestCrossrefReportsAnUnreadableAnswer(t *testing.T) {
	srv := server(t, map[string]string{"/works": "not json"})
	c := &Crossref{Fetcher: fetcher(nil), BaseURL: srv.URL}
	for _, raw := range []string{"C. Hoare. Axioms. 1969. doi:10.1145/1", "C. Hoare. Axioms. 1969."} {
		if _, _, err := c.Find(context.Background(), ref(raw)); err == nil {
			t.Errorf("%q: no error", raw)
		}
	}
}

func TestArXivResolvesById(t *testing.T) {
	srv := server(t, map[string]string{"/?id_list=2306.05685": arxivFeedXML})
	a := &ArXiv{Fetcher: fetcher(nil), BaseURL: srv.URL + "/"}
	entry := ref("Lianmin Zheng et al. Judging LLM-as-a-judge with MT-Bench. arXiv:2306.05685, 2023.")
	got := (&Resolver{Lookups: []Lookup{a}}).Resolve(context.Background(), entry)
	if got.Status != Resolved || got.Work.ArXiv != "2306.05685v4" || got.Work.Year != 2023 || got.Work.Authors[0] != "Zheng" {
		t.Errorf("resolution %+v %+v", got, got.Work)
	}
}

func TestArXivSkipsAnEntryWithoutAnIdAndAnUnknownId(t *testing.T) {
	srv := server(t, map[string]string{"/?id_list=9999": arxivErrorXML, "/?id_list=bad": "<feed"})
	a := &ArXiv{Fetcher: fetcher(nil), BaseURL: srv.URL + "/"}
	if works, _, err := a.Find(context.Background(), ref("No id here. 2023.")); works != nil || err != nil {
		t.Errorf("no id: %v %v", works, err)
	}
	if works, _, err := a.Find(context.Background(), refs.Reference{ArXiv: "9999"}); len(works) != 0 || err != nil {
		t.Errorf("unknown id: %v %v", works, err)
	}
	if _, _, err := a.Find(context.Background(), refs.Reference{ArXiv: "bad"}); err == nil {
		t.Error("an unreadable feed gave no error")
	}
}

func TestBibFileResolvesFromTheUsersRecords(t *testing.T) {
	src := "@article{hoare69, author={Hoare, C. A. R.}, title={An axiomatic basis for computer programming}, year={1969}, journal={CACM}}"
	entries, err := bibtex.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	b := &BibFile{Records: refs.FromBibTeX(entries, "refs.bib"), Body: []byte(src)}
	entry := ref("C.A.R. Hoare. 1969. An axiomatic basis for computer programming. Commun. ACM 12.")
	got := (&Resolver{Lookups: []Lookup{b}}).Resolve(context.Background(), entry)
	if got.Status != Resolved || got.Resolver != "bibfile" || got.Digest == "" {
		t.Errorf("resolution %+v", got)
	}
}

func TestClipKeepsValidText(t *testing.T) {
	if got := clip("ééé", 3); got != "é" {
		t.Errorf("clip = %q", got)
	}
	if got := clip("short", 10); got != "short" {
		t.Errorf("clip = %q", got)
	}
}

func TestSourcesReportAFailedRequest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadRequest) }))
	defer srv.Close()
	a := &ArXiv{Fetcher: fetcher(nil), BaseURL: srv.URL}
	if _, _, err := a.Find(context.Background(), refs.Reference{ArXiv: "2306.05685"}); err == nil {
		t.Error("arXiv: no error")
	}
	c := &Crossref{Fetcher: fetcher(nil), BaseURL: srv.URL}
	for _, r := range []refs.Reference{{DOI: "10.1/x"}, {Raw: "A. Smith. Routing. 2021."}} {
		if _, _, err := c.Find(context.Background(), r); err == nil {
			t.Errorf("crossref %+v: no error", r)
		}
	}
	if atoiPrefix("20x6") != 0 || digest(nil) != "" {
		t.Error("helpers")
	}
	custom := &http.Client{}
	if (&Fetcher{Client: custom}).client() != custom {
		t.Error("a custom client was not used")
	}
}

func TestFetcherWaitStopsWithItsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := (&Fetcher{}).wait(ctx, time.Hour); err == nil {
		t.Error("wait outlived its context")
	}
	if err := (&Fetcher{}).wait(context.Background(), time.Millisecond); err != nil {
		t.Errorf("wait = %v", err)
	}
}
