// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/sebastienrousseau/draft/refs"
)

// Crossref looks references up in Crossref's public REST API, which needs
// no key: by DOI when the entry has one, else by its text.
type Crossref struct {
	Fetcher *Fetcher
	// BaseURL is the API's root; "" means the public one.
	BaseURL string
	// Mailto is the contact address Crossref asks polite clients to send.
	// It is sent only when set, and nothing sets it but the user.
	Mailto string
}

// CrossrefAPI is Crossref's public REST API.
const CrossrefAPI = "https://api.crossref.org"

// queryRows is how many candidates a text search returns. Match decides
// among them; the ranking is not trusted.
const queryRows = 3

// maxQuery bounds the entry text sent as a query.
const maxQuery = 400

// Name is "crossref".
func (c *Crossref) Name() string { return "crossref" }

// Find returns the record for the entry's DOI, or the works a search for
// its text ranks first.
func (c *Crossref) Find(ctx context.Context, ref refs.Reference) ([]Work, []byte, error) {
	if ref.DOI != "" {
		body, err := c.Fetcher.Get(ctx, c.address("/works/"+url.PathEscape(ref.DOI), url.Values{}))
		if errors.Is(err, ErrNotFound) {
			return nil, nil, nil
		}
		if err != nil {
			return nil, nil, err
		}
		works, err := crossrefWork(body)
		return works, body, err
	}
	body, err := c.Fetcher.Get(ctx, c.address("/works", url.Values{"query.bibliographic": {clip(ref.Raw, maxQuery)}, "rows": {strconv.Itoa(queryRows)}}))
	if err != nil {
		return nil, nil, err
	}
	works, err := crossrefList(body)
	return works, body, err
}

// address is a request to Crossref's API, with the user's contact address
// when they set one.
func (c *Crossref) address(path string, q url.Values) string {
	if c.Mailto != "" {
		q.Set("mailto", c.Mailto)
	}
	return cmp.Or(c.BaseURL, CrossrefAPI) + path + query(q)
}

func query(q url.Values) string {
	if len(q) == 0 {
		return ""
	}
	return "?" + q.Encode()
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return strings.ToValidUTF8(s[:n], "")
}

// crossrefItem is the part of a Crossref work record Match needs.
type crossrefItem struct {
	DOI    string   `json:"DOI"`
	Title  []string `json:"title"`
	URL    string   `json:"URL"`
	Author []struct {
		Given  string `json:"given"`
		Family string `json:"family"`
		Name   string `json:"name"`
	} `json:"author"`
	Container []string `json:"container-title"`
	Volume    string   `json:"volume"`
	Page      string   `json:"page"`
	Article   string   `json:"article-number"`
	Abstract  string   `json:"abstract"`
	UpdatedBy []struct {
		Type string `json:"type"`
	} `json:"updated-by"`
	Issued crossrefDate `json:"issued"`
	Print  crossrefDate `json:"published-print"`
	Online crossrefDate `json:"published-online"`
	// Created is when the DOI was registered: before the date of issue for an
	// article that was online first, long after it for an old one.
	Created   crossrefDate `json:"created"`
	Publisher string       `json:"publisher"`
	Event     struct {
		Location string `json:"location"`
	} `json:"event"`
	Issue struct {
		Print  crossrefDate `json:"published-print"`
		Online crossrefDate `json:"published-online"`
	} `json:"journal-issue"`
}

// crossrefDate is a date as Crossref writes one: [[2020, 8, 28]].
type crossrefDate struct {
	DateParts [][]int `json:"date-parts"`
}

// year is the date's year, or 0 without one.
func (d crossrefDate) year() int {
	if len(d.DateParts) == 0 || len(d.DateParts[0]) == 0 {
		return 0
	}
	return d.DateParts[0][0]
}

func crossrefWork(body []byte) ([]Work, error) {
	var r struct {
		Message crossrefItem `json:"message"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, err
	}
	return []Work{r.Message.work()}, nil
}

func crossrefList(body []byte) ([]Work, error) {
	var r struct {
		Message struct {
			Items []crossrefItem `json:"items"`
		} `json:"message"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, err
	}
	works := make([]Work, 0, len(r.Message.Items))
	for _, it := range r.Message.Items {
		works = append(works, it.work())
	}
	return works, nil
}

func (it crossrefItem) work() Work {
	w := Work{DOI: it.DOI, URL: it.URL, Title: first(it.Title), Venue: first(it.Container), Volume: it.Volume, Page: firstNonBlank(it.Page, it.Article),
		Abstract: StripMarkup(it.Abstract), Publisher: it.Publisher, Place: it.Event.Location}
	for _, u := range it.UpdatedBy {
		if strings.EqualFold(u.Type, "retraction") {
			w.Retracted = true
		}
	}
	for _, a := range it.Author {
		if name := firstNonBlank(a.Family, a.Name); name != "" {
			w.Authors = append(w.Authors, name)
			w.Names = append(w.Names, strings.TrimSpace(a.Given+" "+name))
		}
	}
	w.Year = it.Issued.year()
	for _, d := range []crossrefDate{it.Issued, it.Print, it.Online, it.Issue.Print, it.Issue.Online} {
		if y := d.year(); y != 0 {
			w.Years = append(w.Years, y)
		}
	}
	if y := it.Created.year(); y != 0 && y < w.Year {
		w.Years = append(w.Years, y)
	}
	return w
}

// markupTag is an XML or HTML tag, as Crossref abstracts carry JATS.
var markupTag = regexp.MustCompile(`<[^<>]{1,200}>`)

// StripMarkup is s without its tags, whitespace folded, and a leading
// "Abstract" heading dropped, as JATS abstracts open with one.
func StripMarkup(s string) string {
	s = strings.Join(strings.Fields(markupTag.ReplaceAllString(s, " ")), " ")
	return strings.TrimSpace(strings.TrimPrefix(s, "Abstract"))
}

func first(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return plainText(s[0])
}

// plainText is a title or name without the HTML Crossref writes some with
// ("Food &amp; Science"), whitespace folded.
func plainText(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(s)), " ")
}

func firstNonBlank(values ...string) string {
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}
