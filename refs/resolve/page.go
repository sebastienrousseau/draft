// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"errors"
	"html"
	"net"
	"net/url"
	"regexp"
	"strings"

	"github.com/sebastienrousseau/draft/refs"
)

// Page reads the page an entry links, for an entry without an identifier a
// registry knows. Publishers and repositories put the work's details in a
// page's citation tags, for reference managers; they are read here as a record.
//
// The address comes from the manuscript, so Fetcher's client must be one that
// refuses private addresses (fetch.Guarded).
type Page struct{ Fetcher *Fetcher }

// Name is "page".
func (p *Page) Name() string { return "page" }

// Find returns the work the linked page describes, or nothing when there is no
// page to ask or it does not say. A page that cannot be read says nothing
// about the entry, so it is no error: many sites refuse programs.
func (p *Page) Find(ctx context.Context, ref refs.Reference) ([]Work, []byte, error) {
	at := pageOf(ref)
	if at == "" {
		return nil, nil, nil
	}
	body, err := p.Fetcher.Get(ctx, at)
	if err != nil {
		return nil, nil, nil
	}
	w := pageWork(string(body))
	if w == nil {
		return nil, nil, nil
	}
	w.URL = at
	return []Work{*w}, body, nil
}

// Gone reports that the entry links a page that is not there: its site says
// so, or there is no such site.
func (p *Page) Gone(ctx context.Context, ref refs.Reference) bool {
	at := pageOf(ref)
	if at == "" {
		return false
	}
	_, err := p.Fetcher.Get(ctx, at)
	var dns *net.DNSError
	return errors.Is(err, ErrNotFound) || errors.As(err, &dns) && dns.IsNotFound
}

// pageOf is the address an entry links, or "" when a registry can be asked
// about it instead.
func pageOf(ref refs.Reference) string {
	if ref.DOI != "" || ref.ArXiv != "" || PubMedID(ref) != "" {
		return ""
	}
	u, err := url.Parse(ref.URL)
	if err != nil || u.Scheme != "https" || u.User != nil {
		return ""
	}
	return ref.URL
}

var (
	// citationTag is one tag of a page that describes the work on it.
	citationTag = regexp.MustCompile(`(?is)<meta\s[^>]*\bname\s*=\s*["']?(?:bepress_)?citation_(title|author|date|publication_date|journal_title|volume|firstpage|doi)\b[^>]*>`)
	tagContent  = regexp.MustCompile(`(?is)\bcontent\s*=\s*(?:"([^"]*)"|'([^']*)')`)
)

// pageWork is the work a page's citation tags describe, or nil without a title.
func pageWork(page string) *Work {
	var w Work
	for _, m := range citationTag.FindAllStringSubmatch(page, -1) {
		c := tagContent.FindStringSubmatch(m[0])
		if c == nil {
			continue
		}
		w.describe(strings.ToLower(m[1]), plainText(html.UnescapeString(c[1]+c[2])))
	}
	if w.Title == "" {
		return nil
	}
	return &w
}

// describe sets what one citation tag says.
func (w *Work) describe(tag, value string) {
	switch tag {
	case "title":
		w.Title = strings.TrimPrefix(value, "RETRACTED ARTICLE: ")
	case "author":
		surname, given, comma := strings.Cut(value, ",")
		if !comma {
			given, surname = cutLast(value)
			if surname == "" {
				given, surname = "", value
			}
		}
		w.Authors = append(w.Authors, surname)
		w.Names = append(w.Names, strings.TrimSpace(given+" "+surname))
	case "journal_title":
		w.Venue = value
	case "volume":
		w.Volume = value
	case "firstpage":
		w.Page = value
	case "doi":
		w.DOI = value
	default:
		w.addYear(value)
	}
}

// addYear adds the year in a date to those the work is known by.
func (w *Work) addYear(date string) {
	y := yearOf(date)
	if y == 0 {
		return
	}
	if w.Year == 0 {
		w.Year = y
	}
	w.Years = append(w.Years, y)
}
