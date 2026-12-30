// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"cmp"
	"context"
	"encoding/xml"
	"net/url"
	"regexp"
	"strings"

	"github.com/sebastienrousseau/draft/refs"
)

// ArXiv looks references up by arXiv id in arXiv's public API. An entry
// without an id is left to the other lookups, and to ArXivSearch after them.
type ArXiv struct {
	Fetcher *Fetcher
	// BaseURL is the API's root; "" means the public one.
	BaseURL string
}

// ArXivAPI is arXiv's public query API.
const ArXivAPI = "https://export.arxiv.org/api/query"

// ArXivPDF is where arXiv serves a paper's full text, by id.
const ArXivPDF = "https://arxiv.org/pdf/"

// Name is "arxiv".
func (a *ArXiv) Name() string { return "arxiv" }

// Find returns the record for the entry's arXiv id, or nothing when it has none.
func (a *ArXiv) Find(ctx context.Context, ref refs.Reference) ([]Work, []byte, error) {
	if ref.ArXiv == "" || !possible(ref.ArXiv) {
		return nil, nil, nil
	}
	return a.ask(ctx, url.Values{"id_list": {ref.ArXiv}})
}

// archives are those arXiv numbered papers in until 2007. arXiv refuses to look
// up an id in any other, which is an answer: it has no such paper.
var archives = regexp.MustCompile(`^(?i:acc-phys|adap-org|alg-geom|ao-sci|astro-ph|atom-ph|bayes-an|chao-dyn|chem-ph|cmp-lg|comp-gas|cond-mat|cs|dg-ga|funct-an|gr-qc|hep-ex|hep-lat|hep-ph|hep-th|math|math-ph|mtrl-th|nlin|nucl-ex|nucl-th|patt-sol|physics|plasm-ph|q-alg|q-bio|quant-ph|solv-int|supr-con)(?:\.[A-Za-z]{2})?/`)

// possible reports an id arXiv can have given: a new one, or one in an archive.
func possible(id string) bool { return !strings.Contains(id, "/") || archives.MatchString(id) }

func (a *ArXiv) ask(ctx context.Context, q url.Values) ([]Work, []byte, error) {
	body, err := a.Fetcher.Get(ctx, cmp.Or(a.BaseURL, ArXivAPI)+"?"+q.Encode())
	if err != nil {
		return nil, nil, err
	}
	works, err := arxivWorks(body)
	return works, body, err
}

// arxivFeed is the part of arXiv's Atom feed Match needs.
type arxivFeed struct {
	Entries []struct {
		ID        string `xml:"id"`
		Title     string `xml:"title"`
		Published string `xml:"published"`
		Updated   string `xml:"updated"`
		Summary   string `xml:"summary"`
		DOI       string `xml:"http://arxiv.org/schemas/atom doi"`
		Authors   []struct {
			Name string `xml:"name"`
		} `xml:"author"`
	} `xml:"entry"`
}

func arxivWorks(body []byte) ([]Work, error) {
	var feed arxivFeed
	if err := xml.Unmarshal(body, &feed); err != nil {
		return nil, err
	}
	var works []Work
	for _, e := range feed.Entries {
		_, id, found := strings.Cut(e.ID, "/abs/")
		if !found {
			continue // arXiv answers an unknown id with an error entry
		}
		w := Work{Title: strings.Join(strings.Fields(e.Title), " "), ArXiv: id, DOI: e.DOI, URL: e.ID, Venue: "arXiv",
			Abstract: strings.Join(strings.Fields(e.Summary), " "), FullText: ArXivPDF + id}
		w.Year = yearOf(e.Published)
		w.Years = []int{w.Year, max(w.Year, yearOf(e.Updated))}
		for _, au := range e.Authors {
			if f := strings.Fields(au.Name); len(f) != 0 {
				w.Authors = append(w.Authors, f[len(f)-1])
				w.Names = append(w.Names, au.Name)
			}
		}
		works = append(works, w)
	}
	return works, nil
}

// yearOf is the year a date such as "2023-02-16T23:29:01Z" starts with, or 0.
func yearOf(date string) int {
	return atoiPrefix(date[:min(4, len(date))])
}

func atoiPrefix(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
	}
	return n
}
