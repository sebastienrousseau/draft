// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/bibtex"
)

const openAlexWorkJSON = `{"id":"https://openalex.org/W1","display_name":"Judging LLM-as-a-Judge with MT-Bench and  Chatbot Arena",
"doi":"https://doi.org/10.52202/075280-2020","publication_year":2023,
"authorships":[{"author":{"display_name":"Lianmin Zheng"}},{"author":{"display_name":" "}},{"author":{"display_name":"Wei-Lin Chiang"}}],
"primary_location":{"source":{"display_name":"NeurIPS"}},"biblio":{"volume":"36","first_page":"46595"},
"abstract_inverted_index":{"judge":[2],"We":[0],"a":[1,3],"model.":[4]},
"best_oa_location":{"pdf_url":"https://example.org/judging.pdf"}}`

const openAlexListJSON = `{"results":[` + openAlexWorkJSON + `,{"id":"W2","display_name":"Other","publication_year":2001,"primary_location":{"source":null},"best_oa_location":null}]}`

const s2PaperJSON = `{"title":"Judging LLM-as-a-Judge with MT-Bench and Chatbot Arena","year":2023,"venue":"NeurIPS","url":"https://www.semanticscholar.org/paper/x",
"authors":[{"name":"Lianmin Zheng"},{"name":""},{"name":"Wei-Lin Chiang"}],"externalIds":{"DOI":"10.52202/075280-2020","ArXiv":"2306.05685"},
"abstract":"We present  a judge.","openAccessPdf":{"url":"https://arxiv.org/pdf/2306.05685"}}`

const zhengEntry = "Lianmin Zheng, Wei-Lin Chiang. Judging LLM-as-a-judge with MT-Bench and Chatbot Arena. NeurIPS 2023."

func TestOpenAlexResolvesByDOIWithItsAbstractAndText(t *testing.T) {
	srv := server(t, map[string]string{"/works/doi:10.52202%2F075280-2020": openAlexWorkJSON})
	o := &OpenAlex{Fetcher: fetcher(nil), BaseURL: srv.URL}
	got := (&Resolver{Lookups: []Lookup{o}}).Resolve(context.Background(), ref(zhengEntry+" doi:10.52202/075280-2020"))
	w := got.Work
	if got.Status != Resolved || got.Resolver != "openalex" || w.DOI != "10.52202/075280-2020" || w.Title != "Judging LLM-as-a-Judge with MT-Bench and Chatbot Arena" ||
		w.Venue != "NeurIPS" || w.Volume != "36" || w.Page != "46595" || w.Year != 2023 || len(w.Authors) != 2 || w.Authors[1] != "Chiang" {
		t.Fatalf("resolution %+v %+v", got, w)
	}
	if w.Abstract != "We a judge a model." || w.FullText != "https://example.org/judging.pdf" || w.URL != "https://openalex.org/W1" {
		t.Errorf("abstract %q, text %q", w.Abstract, w.FullText)
	}
}

func TestOpenAlexSearchesByTitle(t *testing.T) {
	var asked string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.Query().Get("search") + "|" + r.URL.Query().Get("per-page")
		_, _ = w.Write([]byte(openAlexListJSON))
	}))
	defer srv.Close()
	o := &OpenAlex{Fetcher: fetcher(nil), BaseURL: srv.URL}
	entry := ref(zhengEntry)
	works, body, err := o.Find(context.Background(), entry)
	if err != nil || len(works) != 2 || len(body) == 0 || works[1].Venue != "" || works[1].FullText != "" {
		t.Fatalf("%+v %v", works, err)
	}
	if asked != entry.Title+"|3" {
		t.Errorf("asked %q", asked)
	}
	if _, _, err := o.Find(context.Background(), refs.Reference{Raw: "x"}); err != nil {
		t.Error(err)
	}
	if asked != "x|3" {
		t.Errorf("an entry without a title asked %q", asked)
	}
}

func TestOpenAlexAnswersAndFailures(t *testing.T) {
	srv := server(t, map[string]string{"/works/doi:10.1%2Fbad": "{", "/works?": "{"})
	o := &OpenAlex{Fetcher: fetcher(nil), BaseURL: srv.URL}
	if works, _, err := o.Find(context.Background(), refs.Reference{DOI: "10.1/none"}); works != nil || err != nil {
		t.Errorf("a missing DOI: %v %v", works, err)
	}
	for _, r := range []refs.Reference{{DOI: "10.1/bad"}, {Raw: "x"}} {
		if _, _, err := o.Find(context.Background(), r); err == nil {
			t.Errorf("%+v: an unreadable answer read", r)
		}
	}
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadRequest) }))
	defer down.Close()
	o.BaseURL = down.URL
	for _, r := range []refs.Reference{{DOI: "10.1/x"}, {Raw: "x"}} {
		if _, _, err := o.Find(context.Background(), r); err == nil {
			t.Errorf("%+v: no error", r)
		}
	}
	if (&OpenAlex{}).Name() != "openalex" || doiOf("http://doi.org/10.1/x") != "10.1/x" || invertedText(nil) != "" {
		t.Error("helpers")
	}
}

func TestSemanticScholarResolvesByIdAndSendsItsKeyOnlyInAHeader(t *testing.T) {
	const key = "s2-secret-key-123"
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.String())
		if r.Header.Get("x-api-key") != key {
			t.Errorf("key header = %q", r.Header.Get("x-api-key"))
		}
		if strings.HasPrefix(r.URL.Path, "/paper/arXiv:") {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(s2PaperJSON))
	}))
	defer srv.Close()
	cache := memCache{}
	f := fetcher(cache)
	f.Header = map[string]string{"x-api-key": key}
	f.Attempts = 1
	s := &SemanticScholar{Fetcher: f, BaseURL: srv.URL}
	got := (&Resolver{Lookups: []Lookup{s}}).Resolve(context.Background(), ref(zhengEntry+" doi:10.52202/075280-2020"))
	w := got.Work
	if got.Status != Resolved || got.Resolver != "semanticscholar" || w.ArXiv != "2306.05685" || w.Abstract != "We present a judge." ||
		w.FullText != "https://arxiv.org/pdf/2306.05685" || len(w.Authors) != 2 || w.Venue != "NeurIPS" {
		t.Fatalf("resolution %+v %+v", got, w)
	}
	if !strings.Contains(paths[0], "/paper/DOI:10.52202") || !strings.Contains(paths[0], "fields=") {
		t.Errorf("asked %q", paths[0])
	}
	_, _, err := s.Find(context.Background(), refs.Reference{ArXiv: "2306.05685"})
	if err == nil || strings.Contains(err.Error(), key) {
		t.Errorf("a failed request said %v", err)
	}
	for k, v := range cache {
		if strings.Contains(k, key) || strings.Contains(v, key) {
			t.Error("the key reached the cache")
		}
	}
	for _, p := range paths {
		if strings.Contains(p, key) {
			t.Errorf("the key reached a URL: %s", p)
		}
	}
}

func TestSemanticScholarSearchesByTitle(t *testing.T) {
	var asked string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.Path + "?" + r.URL.Query().Get("query") + "|" + r.URL.Query().Get("limit")
		_, _ = w.Write([]byte(`{"data":[` + s2PaperJSON + `,{"title":"Other","openAccessPdf":null}]}`))
	}))
	defer srv.Close()
	s := &SemanticScholar{Fetcher: fetcher(nil), BaseURL: srv.URL}
	works, _, err := s.Find(context.Background(), ref(zhengEntry))
	if err != nil || len(works) != 2 || works[1].FullText != "" {
		t.Fatalf("%+v %v", works, err)
	}
	if asked != "/paper/search?"+ref(zhengEntry).Title+"|3" {
		t.Errorf("asked %q", asked)
	}
}

func TestSemanticScholarAnswersAndFailures(t *testing.T) {
	srv := server(t, map[string]string{"/paper/DOI:10.1%2Fbad": "{", "/paper/search": "{"})
	s := &SemanticScholar{Fetcher: fetcher(nil), BaseURL: srv.URL}
	if works, _, err := s.Find(context.Background(), refs.Reference{DOI: "10.1/none"}); works != nil || err != nil {
		t.Errorf("a missing DOI: %v %v", works, err)
	}
	for _, r := range []refs.Reference{{DOI: "10.1/bad"}, {Raw: "x"}} {
		if _, _, err := s.Find(context.Background(), r); err == nil {
			t.Errorf("%+v: an unreadable answer read", r)
		}
	}
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadRequest) }))
	defer down.Close()
	s.BaseURL = down.URL
	if _, _, err := s.Find(context.Background(), refs.Reference{Raw: "x"}); err == nil {
		t.Error("no error")
	}
	if (&SemanticScholar{}).Name() != "semanticscholar" || paperID(refs.Reference{}) != "" || paperID(refs.Reference{ArXiv: "1"}) != "arXiv:1" {
		t.Error("helpers")
	}
}

func TestRecordsCarryTheirAbstractAndText(t *testing.T) {
	cr, err := crossrefWork([]byte(`{"message":{"DOI":"10.1/x","title":["T"],"abstract":"<jats:title>Abstract</jats:title><jats:p>We  show <jats:italic>x</jats:italic>.</jats:p>"}}`))
	if err != nil || cr[0].Abstract != "We show x ." {
		t.Errorf("crossref abstract %q %v", cr[0].Abstract, err)
	}
	ax, err := arxivWorks([]byte(strings.Replace(arxivFeedXML, "<title>", "<summary>We present\n  a judge.</summary><title>", 1)))
	if err != nil || ax[0].Abstract != "We present a judge." || ax[0].FullText != ArXivPDF+"2306.05685v4" {
		t.Errorf("arxiv %+v %v", ax, err)
	}
	src := `@article{z, author={Zheng, L.}, title={Judging}, year={2023}, abstract={We {present} a judge.}, file={Full Text:files/12/z.pdf:application/pdf;Snapshot:s.html:text/html}}`
	entries, _ := bibtex.Parse(src)
	b := &BibFile{Records: refs.FromBibTeX(entries, "refs.bib")}
	works, _, _ := b.Find(context.Background(), refs.Reference{})
	if works[0].Abstract != "We present a judge." || works[0].FullText != "files/12/z.pdf" {
		t.Errorf("bib %+v", works[0])
	}
}

func TestFetcherBoundsTheBodyItReads(t *testing.T) {
	srv := server(t, map[string]string{"/": strings.Repeat("x", 100)})
	f := fetcher(nil)
	f.MaxBody = 10
	body, err := f.Get(context.Background(), srv.URL+"/")
	if err != nil || len(body) != 10 {
		t.Errorf("read %d bytes, %v", len(body), err)
	}
	if (&Fetcher{}).maxBody() != maxBody {
		t.Error("default body limit")
	}
}

func TestRecordsCarryARetraction(t *testing.T) {
	cr, err := crossrefWork([]byte(`{"message":{"DOI":"10.1/x","title":["T"],"updated-by":[{"type":"correction"},{"type":"Retraction"}]}}`))
	if err != nil || !cr[0].Retracted {
		t.Errorf("crossref %+v %v", cr, err)
	}
	if plain, _ := crossrefWork([]byte(`{"message":{"DOI":"10.1/x","updated-by":[{"type":"correction"}]}}`)); plain[0].Retracted {
		t.Error("a correction read as a retraction")
	}
	var it openAlexWork
	if err := json.Unmarshal([]byte(`{"display_name":"T","is_retracted":true}`), &it); err != nil || !it.work().Retracted {
		t.Errorf("openalex %+v %v", it, err)
	}
}

func TestDOIExistsAsksTheHandleSystem(t *testing.T) {
	srv := server(t, map[string]string{"/10.5281%2Fzenodo.1": `{"responseCode":1,"handle":"10.5281/zenodo.1"}`, "/10.1%2Fempty": `{"responseCode":200}`, "/10.1%2Fbad": "{"})
	f := fetcher(nil)
	for doi, want := range map[string]bool{"10.5281/zenodo.1": true, "10.1/empty": false, "10.1/none": false} {
		if got, err := f.DOIExists(context.Background(), srv.URL+"/", doi); err != nil || got != want {
			t.Errorf("%s: %v %v", doi, got, err)
		}
	}
	if _, err := f.DOIExists(context.Background(), srv.URL+"/", "10.1/bad"); err == nil {
		t.Error("an unreadable answer read")
	}
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadRequest) }))
	defer down.Close()
	if _, err := f.DOIExists(context.Background(), down.URL+"/", "10.1/x"); err == nil {
		t.Error("a failed request gave no error")
	}
	asked := &recording{}
	_, _ = (&Fetcher{Attempts: 1, Client: &http.Client{Transport: asked}}).DOIExists(context.Background(), "", "10.1/x")
	if asked.url != "https://doi.org/api/handles/10.1%2Fx" {
		t.Errorf("asked %q, not the public handle API", asked.url)
	}
}

// recording refuses every request and keeps the address of the last.
type recording struct{ url string }

func (r *recording) RoundTrip(req *http.Request) (*http.Response, error) {
	r.url = req.URL.String()
	return nil, errors.New("offline")
}

func TestOpenAlexCitedBy(t *testing.T) {
	var asked string
	answer := openAlexListJSON
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		asked = q.Get("filter") + "|" + q.Get("sort") + "|" + q.Get("per-page")
		_, _ = w.Write([]byte(answer))
	}))
	defer srv.Close()
	o := &OpenAlex{Fetcher: fetcher(nil), BaseURL: srv.URL}
	works, err := o.CitedBy(context.Background(), "https://openalex.org/W42")
	if err != nil || len(works) != 2 || asked != "cites:W42,open_access.is_oa:true|cited_by_count:desc|25" {
		t.Errorf("%d works, %v, asked %q", len(works), err, asked)
	}
	answer = "{"
	if _, err := o.CitedBy(context.Background(), "W43"); err == nil {
		t.Error("an unreadable answer read")
	}
}
