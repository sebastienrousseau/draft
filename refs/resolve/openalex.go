// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/sebastienrousseau/draft/refs"
)

// OpenAlex looks references up in OpenAlex's public API, which needs no
// key: by DOI or PubMed number when the entry has one, else by a search for
// its title. Its
// records carry abstracts and open-access links, which the support check
// reads.
type OpenAlex struct {
	Fetcher *Fetcher
	// BaseURL is the API's root; "" means the public one.
	BaseURL string
}

// OpenAlexHeader is what sends an API key to OpenAlex, or nil without one. Go
// drops this header when a request is redirected to another site.
func OpenAlexHeader(key string) map[string]string {
	if key == "" {
		return nil
	}
	return map[string]string{"Authorization": "Bearer " + key}
}

// OpenAlexAPI is OpenAlex's public API.
const OpenAlexAPI = "https://api.openalex.org"

// Name is "openalex".
func (o *OpenAlex) Name() string { return "openalex" }

// Find returns the record for the entry's DOI or PubMed number, or the works a
// search for its title, else its text, ranks first. A PubMed number OpenAlex
// does not have is searched for by title: OpenAlex does not hold all of PubMed.
func (o *OpenAlex) Find(ctx context.Context, ref refs.Reference) ([]Work, []byte, error) {
	if ref.DOI != "" {
		return o.at(ctx, "doi:"+url.PathEscape(ref.DOI))
	}
	if id := PubMedID(ref); id != "" {
		works, body, err := o.at(ctx, id)
		for i := range works {
			works[i].PubMed = id
		}
		if len(works) > 0 || err != nil {
			return works, body, err
		}
	}
	return o.list(ctx, url.Values{"search": {clip(firstNonBlank(ref.Title, ref.Raw), maxQuery)}, "per-page": {strconv.Itoa(queryRows)}})
}

// at is the one work at an identifier, or none.
func (o *OpenAlex) at(ctx context.Context, id string) ([]Work, []byte, error) {
	body, err := o.Fetcher.Get(ctx, o.base()+"/works/"+id)
	if errors.Is(err, ErrNotFound) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	var it openAlexWork
	if err := json.Unmarshal(body, &it); err != nil {
		return nil, nil, err
	}
	return []Work{it.work()}, body, nil
}

// citingRows is how many citing works one request asks for: discovery reads
// ten sources at most, and not every one can be read.
const citingRows = 25

// CitedBy returns the open-access works that cite the one Find returned
// with this URL, most cited first.
func (o *OpenAlex) CitedBy(ctx context.Context, workURL string) ([]Work, error) {
	id := workURL[strings.LastIndexByte(workURL, '/')+1:]
	works, _, err := o.list(ctx, url.Values{"filter": {"cites:" + id + ",open_access.is_oa:true"},
		"sort": {"cited_by_count:desc"}, "per-page": {strconv.Itoa(citingRows)}})
	return works, err
}

func (o *OpenAlex) base() string {
	if o.BaseURL != "" {
		return o.BaseURL
	}
	return OpenAlexAPI
}

// list asks for the works a query matches.
func (o *OpenAlex) list(ctx context.Context, q url.Values) ([]Work, []byte, error) {
	body, err := o.Fetcher.Get(ctx, o.base()+"/works?"+q.Encode())
	if err != nil {
		return nil, nil, err
	}
	var list struct {
		Results []openAlexWork `json:"results"`
	}
	if err := json.Unmarshal(body, &list); err != nil {
		return nil, nil, err
	}
	works := make([]Work, 0, len(list.Results))
	for _, it := range list.Results {
		works = append(works, it.work())
	}
	return works, body, nil
}

// openAlexWork is the part of an OpenAlex work record Match and the
// support check need.
type openAlexWork struct {
	Title   string `json:"display_name"`
	DOI     string `json:"doi"`
	Year    int    `json:"publication_year"`
	ID      string `json:"id"`
	Authors []struct {
		Author struct {
			Name string `json:"display_name"`
		} `json:"author"`
	} `json:"authorships"`
	Location struct {
		Source *struct {
			Name  string `json:"display_name"`
			House string `json:"host_organization_name"`
		} `json:"source"`
	} `json:"primary_location"`
	Biblio struct {
		Volume string `json:"volume"`
		Page   string `json:"first_page"`
	} `json:"biblio"`
	IDs struct {
		ArXiv string `json:"arxiv"`
	} `json:"ids"`
	Abstract  map[string][]int `json:"abstract_inverted_index"`
	Retracted bool             `json:"is_retracted"`
	OA        *struct {
		PDF string `json:"pdf_url"`
	} `json:"best_oa_location"`
}

func (it openAlexWork) work() Work {
	w := Work{Title: strings.Join(strings.Fields(it.Title), " "), Year: it.Year, URL: it.ID,
		DOI: doiOf(it.DOI), Volume: it.Biblio.Volume, Page: it.Biblio.Page, Abstract: invertedText(it.Abstract), Retracted: it.Retracted}
	if it.Location.Source != nil {
		w.Venue, w.Publisher = it.Location.Source.Name, it.Location.Source.House
	}
	if it.OA != nil {
		w.FullText = it.OA.PDF
	}
	for _, a := range it.Authors {
		if f := strings.Fields(a.Author.Name); len(f) > 0 {
			// Some names end in an initial, their surname lost or before it.
			last := len(f) - 1
			if last > 0 && lettersOnly.MatchString(f[last]) && !lettersOnly.MatchString(f[last-1]) {
				last--
			}
			w.Authors = append(w.Authors, f[last])
			w.Names = append(w.Names, a.Author.Name)
		}
	}
	return w
}

// doiOf is a DOI without the resolver prefix OpenAlex writes it with.
func doiOf(s string) string {
	return strings.TrimPrefix(strings.TrimPrefix(s, "https://doi.org/"), "http://doi.org/")
}

// invertedText rebuilds an abstract OpenAlex stores as each word's
// positions.
func invertedText(index map[string][]int) string {
	type at struct {
		pos  int
		word string
	}
	var words []at
	for w, ps := range index {
		for _, p := range ps {
			words = append(words, at{p, w})
		}
	}
	slices.SortFunc(words, func(a, b at) int {
		if order := cmp.Compare(a.pos, b.pos); order != 0 {
			return order
		}
		return strings.Compare(a.word, b.word)
	})
	out := make([]string, len(words))
	for i, w := range words {
		out[i] = w.word
	}
	return strings.Join(out, " ")
}
