// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"

	"github.com/sebastienrousseau/draft/refs"
)

// SemanticScholar looks references up in the Semantic Scholar Graph API:
// by DOI or arXiv id, else by a search for the title. Its API key goes in
// a request header, never in a URL, so it cannot reach the cache, an error
// or a log line.
type SemanticScholar struct {
	Fetcher *Fetcher
	// BaseURL is the API's root; "" means the public one.
	BaseURL string
}

// SemanticScholarAPI is the Semantic Scholar Graph API.
const SemanticScholarAPI = "https://api.semanticscholar.org/graph/v1"

// semanticScholarFields are the record fields asked for.
const semanticScholarFields = "title,year,authors,venue,externalIds,abstract,openAccessPdf,url"

// Name is "semanticscholar".
func (s *SemanticScholar) Name() string { return "semanticscholar" }

// Find returns the record for the entry's DOI or arXiv id, or the works a
// search for its title ranks first.
func (s *SemanticScholar) Find(ctx context.Context, ref refs.Reference) ([]Work, []byte, error) {
	base := s.BaseURL
	if base == "" {
		base = SemanticScholarAPI
	}
	fields := url.Values{"fields": {semanticScholarFields}}
	if id := paperID(ref); id != "" {
		body, err := s.Fetcher.Get(ctx, base+"/paper/"+url.PathEscape(id)+"?"+fields.Encode())
		if errors.Is(err, ErrNotFound) {
			return nil, nil, nil
		}
		if err != nil {
			return nil, nil, err
		}
		var p s2Paper
		if err := json.Unmarshal(body, &p); err != nil {
			return nil, nil, err
		}
		return []Work{p.work()}, body, nil
	}
	fields.Set("query", clip(firstNonBlank(ref.Title, ref.Raw), maxQuery))
	fields.Set("limit", strconv.Itoa(queryRows))
	body, err := s.Fetcher.Get(ctx, base+"/paper/search?"+fields.Encode())
	if err != nil {
		return nil, nil, err
	}
	var list struct {
		Data []s2Paper `json:"data"`
	}
	if err := json.Unmarshal(body, &list); err != nil {
		return nil, nil, err
	}
	works := make([]Work, 0, len(list.Data))
	for _, p := range list.Data {
		works = append(works, p.work())
	}
	return works, body, nil
}

// paperID is the entry's identifier as the API takes it.
func paperID(ref refs.Reference) string {
	if ref.DOI != "" {
		return "DOI:" + ref.DOI
	}
	if ref.ArXiv != "" {
		return "arXiv:" + ref.ArXiv
	}
	return ""
}

type s2Paper struct {
	Title   string `json:"title"`
	Year    int    `json:"year"`
	Venue   string `json:"venue"`
	URL     string `json:"url"`
	Authors []struct {
		Name string `json:"name"`
	} `json:"authors"`
	IDs struct {
		DOI   string `json:"DOI"`
		ArXiv string `json:"ArXiv"`
	} `json:"externalIds"`
	Abstract string `json:"abstract"`
	PDF      *struct {
		URL string `json:"url"`
	} `json:"openAccessPdf"`
}

func (p s2Paper) work() Work {
	w := Work{Title: strings.Join(strings.Fields(p.Title), " "), Year: p.Year, Venue: p.Venue, URL: p.URL,
		DOI: p.IDs.DOI, ArXiv: p.IDs.ArXiv, Abstract: strings.Join(strings.Fields(p.Abstract), " ")}
	if p.PDF != nil {
		w.FullText = p.PDF.URL
	}
	for _, a := range p.Authors {
		if f := strings.Fields(a.Name); len(f) > 0 {
			w.Authors = append(w.Authors, f[len(f)-1])
		}
	}
	return w
}
