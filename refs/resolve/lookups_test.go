// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/refs"
)

// serving answers every request with body, or 404 for "", and keeps what was asked.
func serving(t *testing.T, body string) (string, *[]string) {
	t.Helper()
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Path+"?"+r.URL.Query().Encode())
		if body == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL, &asked
}

const pubMedPrion = `{"result":{"uids":["4981194"],"4981194":{"pubdate":"2016 Mar 3","epubdate":"2015 Dec 1","authors":[{"name":"Chiesa R"},{"name":"Del Gallo F"},{"name":"Prion Group"},{"name":"Imeri"}],"title":"Mice &amp; prions.","volume":"10","pages":"93-102","articleids":[{"idtype":"pmid","value":"26864450"},{"idtype":"doi","value":"10.1080/x"}],"fulljournalname":"Prion"}}}`

func TestPubMedReadsARecordByItsNumber(t *testing.T) {
	url, asked := serving(t, pubMedPrion)
	p := &PubMed{Fetcher: fetcher(nil), BaseURL: url}
	if p.Name() != "pubmed" {
		t.Errorf("name %q", p.Name())
	}
	entry := refs.Reference{URL: "https://pmc.ncbi.nlm.nih.gov/articles/PMC4981194/"}
	works, body, err := p.Find(context.Background(), entry)
	if err != nil || len(works) != 1 || len(body) == 0 {
		t.Fatalf("%+v, %v", works, err)
	}
	w := works[0]
	if w.Title != "Mice & prions" || w.Year != 2016 || !slices.Equal(w.Years, []int{2016, 2015}) || w.Volume != "10" || w.Page != "93-102" || w.Venue != "Prion" || w.DOI != "10.1080/x" || w.PubMed != "pmcid:PMC4981194" || w.URL != entry.URL {
		t.Errorf("%+v", w)
	}
	if got := strings.Join(w.Authors, "|") + " " + strings.Join(w.Names, "|"); got != "Chiesa|Del Gallo|Prion|Imeri R Chiesa|F Del Gallo|Group Prion|Imeri" {
		t.Errorf("authors %q", got)
	}
	if (*asked)[0] != "/?db=pmc&id=4981194&retmode=json" {
		t.Errorf("asked %q", *asked)
	}
	if _, _, err := p.Find(context.Background(), refs.Reference{URL: "https://pubmed.ncbi.nlm.nih.gov/4981194/"}); err != nil || (*asked)[1] != "/?db=pubmed&id=4981194&retmode=json" {
		t.Errorf("asked %q, %v", *asked, err)
	}
	if works, _, err := p.Find(context.Background(), refs.Reference{URL: "https://example.org/"}); works != nil || err != nil || len(*asked) != 2 {
		t.Errorf("asked about no number: %v %v %q", works, err, *asked)
	}
}

func TestPubMedSaysWhenItHasNoRecord(t *testing.T) {
	entry := refs.Reference{URL: "https://pubmed.ncbi.nlm.nih.gov/49865231/"}
	for body, fails := range map[string]bool{
		`{"result":{"49865231":{"error":"cannot get document summary"}}}`: false,
		`{"result":{}}`:              true,
		`not json`:                   true,
		``:                           true,
		`{"result":{"49865231":[]}}`: true,
	} {
		url, _ := serving(t, body)
		if works, _, err := (&PubMed{Fetcher: fetcher(nil), BaseURL: url}).Find(context.Background(), entry); works != nil || (err != nil) != fails {
			t.Errorf("%q: %v, %v", body, works, err)
		}
	}
}

func TestAnExtraLookupThatFailsIsNotAskedAgain(t *testing.T) {
	good := &stub{name: "a", works: []Work{tides}}
	if works, _, err := (&Extra{Lookup: good}).Find(context.Background(), refs.Reference{}); len(works) != 1 || err != nil {
		t.Errorf("%v, %v", works, err)
	}
	down := &stub{name: "b", err: io.ErrUnexpectedEOF}
	x := &Extra{Lookup: down}
	for range 3 {
		if works, _, err := x.Find(context.Background(), refs.Reference{}); works != nil || err != nil {
			t.Errorf("%v, %v", works, err)
		}
	}
	if down.calls != 1 {
		t.Errorf("asked %d times", down.calls)
	}
}

func TestArXivSearchQuery(t *testing.T) {
	const tail = " Measuring Coastal Tides with Cheap Sensors. ICLR, 2022."
	const title = `ti:"measuring coastal tides with cheap sensors"`
	for text, want := range map[string]string{
		"Ana Alvarez, Fangyu Li, Bo Kane, Else Voss." + tail: title + " OR (au:alvarez AND au:li AND au:kane)",
		"Ana Alvarez and Bo Kane." + tail:                    title + " OR (au:alvarez AND au:kane)",
		"Ana Alvarez." + tail:                                title + " OR (au:alvarez AND ti:measuring AND ti:coastal)",
		"Ana Alvarez, Bo Kane. Coastal tides now. 2022.":     "",
	} {
		if got := arxivQuery(ref(text)); got != want {
			t.Errorf("%s:\n got %q\nwant %q", text, got, want)
		}
	}
	for _, r := range []refs.Reference{{Title: "one two three four", DOI: "10.1/x"}, {Title: "one two three four", ArXiv: "2201.00001"}} {
		if got := arxivQuery(r); got != "" {
			t.Errorf("an entry with an identifier: %q", got)
		}
	}
	if got := arxivQuery(refs.Reference{Title: "one two three four"}); got != `ti:"one two three four"` {
		t.Errorf("no author: %q", got)
	}
}

func TestTheSurnameIsReadFromAName(t *testing.T) {
	for name, want := range map[string]string{"Fangyu Li": "li", "Lane PCR": "lane", "Kane, B. T.": "kane", "S.-C. Dai": "dai", "O'Neil": "neil", "B. T.": "", "": ""} {
		if got := surnameOf(name); got != want {
			t.Errorf("surnameOf(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestArXivSearchAsksForTwentyPapers(t *testing.T) {
	url, asked := serving(t, `<feed xmlns="http://www.w3.org/2005/Atom"><entry><id>http://arxiv.org/abs/2201.00001v1</id><title>Tides</title><published>2022-01-01T00:00:00Z</published><author><name>Ana Alvarez</name></author></entry></feed>`)
	a := &ArXivSearch{ArXiv{Fetcher: fetcher(nil), BaseURL: url}}
	works, _, err := a.Find(context.Background(), refs.Reference{Title: "one two three four"})
	if err != nil || len(works) != 1 || a.Name() != "arxiv" || !strings.Contains((*asked)[0], "max_results=20&search_query=ti%3A%22one+two+three+four%22") {
		t.Errorf("%v %v %q", works, err, *asked)
	}
	if works, _, err := a.Find(context.Background(), refs.Reference{Title: "too short"}); works != nil || err != nil || len(*asked) != 1 {
		t.Errorf("%v %v %q", works, err, *asked)
	}
}

func TestOpenAlexAuthorsAsksForWhatTheyWroteTogether(t *testing.T) {
	url, asked := serving(t, `{"results":[{"display_name":"Tides","publication_year":2021}]}`)
	o := &OpenAlexAuthors{OpenAlex{Fetcher: fetcher(nil), BaseURL: url}}
	entry := ref("Ana Alvarez, Fangyu Li, Bo Kane, Else Voss. Measuring Coastal Tides with Cheap Sensors. ICLR, 2022.")
	works, _, err := o.Find(context.Background(), entry)
	if err != nil || len(works) != 1 {
		t.Fatalf("%v, %v", works, err)
	}
	if want := "/works?filter=raw_author_name.search%3Aalvarez%2Craw_author_name.search%3Ali%2Craw_author_name.search%3Akane%2Cpublication_year%3A2021-2023&per-page=20"; (*asked)[0] != want {
		t.Errorf("asked %q", *asked)
	}
	undated, known, listed := entry, entry, entry
	undated.Year, known.DOI, listed.ArXiv = 0, "10.1/x", "2201.00001"
	alone := ref("Ana Alvarez. Measuring Coastal Tides with Cheap Sensors. ICLR, 2022.")
	nobody := entry
	nobody.FirstAuthor = ""
	for _, r := range []refs.Reference{undated, known, listed, alone, nobody} {
		if works, _, err := o.Find(context.Background(), r); works != nil || err != nil {
			t.Errorf("%+v: %v, %v", r, works, err)
		}
	}
	if len(*asked) != 1 {
		t.Errorf("asked %q", *asked)
	}
}

// pages answers each address with a page, 404 for "", or no such host.
type pages map[string]string

func (p pages) RoundTrip(r *http.Request) (*http.Response, error) {
	body, known := p[r.URL.String()]
	if !known {
		return nil, &net.DNSError{Err: "no such host", Name: r.URL.Host, IsNotFound: true}
	}
	if body == "busy" {
		return nil, &net.DNSError{Err: "server misbehaving", Name: r.URL.Host}
	}
	rec := httptest.NewRecorder()
	if body == "" {
		rec.WriteHeader(http.StatusNotFound)
	}
	_, _ = rec.WriteString(body)
	resp := rec.Result()
	resp.Request = r
	return resp, nil
}

const tidesPage = `<html><head><title>Tides | Letters</title>
<meta name="citation_title" content="RETRACTED ARTICLE: Coastal &amp; river tides">
<META content='Alvarez, Ana' name='citation_author'>
<meta name="citation_author" content="Bo Kane"><meta name="citation_author" content="Plato">
<meta name="citation_journal_title" content="Ocean Letters"><meta name="citation_volume" content="7">
<meta name="citation_firstpage" content="12"><meta name="citation_doi" content="10.1/tides">
<meta name="citation_publication_date" content="2019/03/01"><meta name="citation_date" content="2018">
<meta name="citation_date" content="March 2018"><meta name="citation_author">
<meta name="citation_pdf_url" content="x"></head></html>`

func TestAPageDescribesItsWork(t *testing.T) {
	const at = "https://letters.example/7/12"
	p := &Page{Fetcher: &Fetcher{Client: &http.Client{Transport: pages{at: tidesPage, "https://letters.example/plain": "<title>Tides</title>"}}, Attempts: 1}}
	works, body, err := p.Find(context.Background(), refs.Reference{URL: at})
	if err != nil || len(works) != 1 || len(body) == 0 || p.Name() != "page" {
		t.Fatalf("%v, %v", works, err)
	}
	w := works[0]
	if w.Title != "Coastal & river tides" || w.Venue != "Ocean Letters" || w.Volume != "7" || w.Page != "12" || w.DOI != "10.1/tides" || w.Year != 2019 || !slices.Equal(w.Years, []int{2019, 2018}) || w.URL != at {
		t.Errorf("%+v", w)
	}
	if got := strings.Join(w.Authors, "|") + " " + strings.Join(w.Names, "|"); got != "Alvarez|Kane|Plato Ana Alvarez|Bo Kane|Plato" {
		t.Errorf("authors %q", got)
	}
	if !SameID(refs.Reference{URL: at}, w) || SameID(refs.Reference{URL: at + "3"}, w) || SameID(refs.Reference{}, Work{}) {
		t.Error("a page's work is at its own address only")
	}
	for _, other := range []string{"https://letters.example/plain", "https://gone.example/", "http://letters.example/7/12", ""} {
		if works, _, err := p.Find(context.Background(), refs.Reference{URL: other}); works != nil || err != nil {
			t.Errorf("%q: %v, %v", other, works, err)
		}
	}
	bepress := pageWork(`<meta name="bepress_citation_title" content="Tides">`)
	if bepress == nil || bepress.Title != "Tides" {
		t.Errorf("%+v", bepress)
	}
}

func TestAPageThatIsGone(t *testing.T) {
	p := &Page{Fetcher: &Fetcher{Client: &http.Client{Transport: pages{"https://a.example/there": "x", "https://a.example/missing": "", "https://busy.example/": "busy"}}, Attempts: 1}}
	for at, want := range map[string]bool{
		"https://a.example/there": false, "https://a.example/missing": true, "https://made-up.example/": true,
		"https://busy.example/": false, "http://made-up.example/": false, "https://user@made-up.example/": false, "https://made up%zz/": false, "": false,
	} {
		if got := p.Gone(context.Background(), refs.Reference{URL: at}); got != want {
			t.Errorf("%q: %v", at, got)
		}
	}
	const made = "https://made-up.example/"
	for _, r := range []refs.Reference{{URL: made, DOI: "10.1/x"}, {URL: made, ArXiv: "2201.00001"}, {URL: "https://pubmed.ncbi.nlm.nih.gov/1/"}} {
		if p.Gone(context.Background(), r) {
			t.Errorf("%+v is a registry's to answer for", r)
		}
	}
}
