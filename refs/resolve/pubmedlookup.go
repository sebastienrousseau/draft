// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"cmp"
	"context"
	"encoding/json"
	"net/url"
	"strings"

	"github.com/sebastienrousseau/draft/refs"
)

// PubMed looks up the entries that link a paper in PubMed or PubMed Central, by
// its number, in NCBI's public API, which needs no key. It has the last word on
// them: a number it has no record of was never given out.
type PubMed struct {
	Fetcher *Fetcher
	// BaseURL is the API's root; "" means the public one.
	BaseURL string
}

// PubMedAPI is NCBI's public summary service.
const PubMedAPI = "https://eutils.ncbi.nlm.nih.gov/entrez/eutils/esummary.fcgi"

// Name is "pubmed".
func (p *PubMed) Name() string { return "pubmed" }

// Find returns the record at the number the entry links, or nothing for an
// entry without one.
func (p *PubMed) Find(ctx context.Context, ref refs.Reference) ([]Work, []byte, error) {
	kind, number, found := strings.Cut(PubMedID(ref), ":")
	if !found {
		return nil, nil, nil
	}
	db := "pubmed"
	if kind == "pmcid" {
		db, number = "pmc", strings.TrimPrefix(number, "PMC")
	}
	body, err := p.Fetcher.Get(ctx, cmp.Or(p.BaseURL, PubMedAPI)+"?"+url.Values{"db": {db}, "id": {number}, "retmode": {"json"}}.Encode())
	if err != nil {
		return nil, nil, err
	}
	w, err := pubMedWork(body, number)
	if w == nil || err != nil {
		return nil, body, err
	}
	w.PubMed = PubMedID(ref)
	w.URL = ref.URL
	return []Work{*w}, body, nil
}

// pubMedSummary is the part of a summary Match and Differences need. Result
// holds one under its number, beside a list of the numbers.
type pubMedSummary struct {
	Error   string `json:"error"`
	Title   string `json:"title"`
	Journal string `json:"fulljournalname"`
	Date    string `json:"pubdate"`
	Online  string `json:"epubdate"`
	Volume  string `json:"volume"`
	Pages   string `json:"pages"`
	Authors []struct {
		Name string `json:"name"`
	} `json:"authors"`
	IDs []struct {
		Type  string `json:"idtype"`
		Value string `json:"value"`
	} `json:"articleids"`
}

// pubMedWork is the record in a summary, or nil when it says there is none.
func pubMedWork(body []byte, number string) (*Work, error) {
	var r struct {
		Result map[string]json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, err
	}
	var s pubMedSummary
	if err := json.Unmarshal(r.Result[number], &s); err != nil {
		return nil, err
	}
	if s.Error != "" {
		return nil, nil
	}
	w := Work{Title: strings.TrimSuffix(plainText(s.Title), "."), Venue: plainText(s.Journal), Year: yearOf(s.Date), Volume: s.Volume, Page: s.Pages}
	for _, y := range []int{yearOf(s.Date), yearOf(s.Online)} {
		if y != 0 {
			w.Years = append(w.Years, y)
		}
	}
	for _, id := range s.IDs {
		if id.Type == "doi" {
			w.DOI = id.Value
		}
	}
	for _, a := range s.Authors {
		// "Del Gallo F": the initials come last.
		surname, initials := cutLast(a.Name)
		w.Authors = append(w.Authors, surname)
		w.Names = append(w.Names, strings.TrimSpace(initials+" "+surname))
	}
	return &w, nil
}

// cutLast is a name before its last word, and that word, or the name alone.
func cutLast(name string) (string, string) {
	i := strings.LastIndexByte(name, ' ')
	if i < 0 {
		return name, ""
	}
	return name[:i], name[i+1:]
}
