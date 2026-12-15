// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"encoding/xml"
	"net/url"
	"strings"

	"github.com/sebastienrousseau/draft/refs"
)

// ArXiv looks references up by arXiv id in arXiv's public API. An entry
// without an id is left to the other lookups: arXiv's text search ranks
// too loosely to be worth a request.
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
	if ref.ArXiv == "" {
		return nil, nil, nil
	}
	base := a.BaseURL
	if base == "" {
		base = ArXivAPI
	}
	body, err := a.Fetcher.Get(ctx, base+"?"+url.Values{"id_list": {ref.ArXiv}}.Encode())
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
		id := e.ID[strings.LastIndex(e.ID, "/abs/")+len("/abs/"):]
		if !strings.Contains(e.ID, "/abs/") {
			continue // arXiv answers an unknown id with an error entry
		}
		w := Work{Title: strings.Join(strings.Fields(e.Title), " "), ArXiv: id, DOI: e.DOI, URL: e.ID, Venue: "arXiv",
			Abstract: strings.Join(strings.Fields(e.Summary), " "), FullText: ArXivPDF + id}
		if len(e.Published) >= 4 {
			w.Year = atoiPrefix(e.Published[:4])
		}
		for _, au := range e.Authors {
			if f := strings.Fields(au.Name); len(f) != 0 {
				w.Authors = append(w.Authors, f[len(f)-1])
			}
		}
		works = append(works, w)
	}
	return works, nil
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
