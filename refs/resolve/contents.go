// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"cmp"
	"context"
	"fmt"
	"html"
	"regexp"
	"slices"
	"strconv"
	"sync"

	"github.com/sebastienrousseau/draft/refs"
)

// Contents reads what a venue itself says it published. NeurIPS, ICML, ICLR and
// the Journal of Machine Learning Research each list a year's papers on one
// page, and register few or none of them with Crossref, so a paper that is not
// on the page was not published there. It holds each page it has read, since a
// reference list names the same venue many times.
type Contents struct {
	Fetcher *Fetcher
	// Year is the current one, whose lists may still grow.
	Year int

	mu    sync.Mutex
	pages map[string][]byte
}

// listing is where a venue lists one year's papers, and how.
type listing struct {
	pages []string
	title *regexp.Regexp
	// volume is the year's, or 0 when the venue has none.
	volume int
	// least is how many papers the year has at the least. A page with fewer is
	// unfinished, or not the list.
	least int
}

const (
	neuripsPapers  = "https://proceedings.neurips.cc/paper_files/paper/"
	neuripsData    = "https://datasets-benchmarks-proceedings.neurips.cc/paper_files/paper/2021"
	pmlrVolumes    = "https://proceedings.mlr.press/"
	iclrPapers     = "https://iclr.cc/virtual/%d/papers.html"
	jmlrPapers     = "https://jmlr.org/papers/v%d/"
	firstNeurIPS   = 1987
	firstListed    = 2010 // the first year each list is long enough to tell
	firstICLR      = 2018
	beforeJMLR     = 1999 // volume 1 is of 2000
	leastPapers    = 250
	leastJMLR      = 80
	datasetsApart  = 2021 // the one year NeurIPS lists its datasets track elsewhere
	jmlr           = "JMLR"
	minListedWords = 4
)

var (
	jmlrNamed   = regexp.MustCompile(`\bJMLR\b|(?i:Journal of Machine Learning Research|J\. Mach\. Learn\. Res\b)`)
	jmlrBeside  = regexp.MustCompile(`(?i)workshop|proceedings|W&CP`)
	neuripsItem = regexp.MustCompile(`(?s)<a title="paper title"[^>]*>(.*?)</a>`)
	pmlrItem    = regexp.MustCompile(`(?s)<p class="title">(.*?)</p>`)
	iclrItem    = regexp.MustCompile(`(?s)<a href="/virtual/\d+/[a-z-]+/\d+">(.*?)</a>`)
	jmlrItem    = regexp.MustCompile(`(?s)<dt>(.*?)</dt>`)
	icmlVolume  = regexp.MustCompile(`"v(\d+)"><b>Volume \d+</b></a>\s*(?:Proceedings of ICML (\d{4})|ICML (\d{4}) Proceedings)\s*</li>`)
)

// MissingFrom reports an entry that its venue does not list for its year, or
// lists in another volume. known is false when the venue has no such list, and
// says nothing of the entry.
func (c *Contents) MissingFrom(ctx context.Context, ref refs.Reference) (h *Holding, known bool, err error) {
	venue := listedVenue(ref)
	if venue == "" || ref.Title == "" || ref.Year < firstListed || ref.Year >= c.Year {
		return nil, false, nil
	}
	l, err := c.listing(ctx, venue, ref.Year)
	if err != nil || l == nil {
		return nil, false, err
	}
	titles, err := c.titles(ctx, l)
	if err != nil || len(titles) < l.least {
		return nil, false, err
	}
	return l.lacks(ref, venue, titles), true, nil
}

// lacks is what a year's titles say against an entry, or nil.
func (l *listing) lacks(ref refs.Reference, venue string, titles []string) *Holding {
	h := &Holding{Journal: venue, Year: ref.Year, Works: len(titles), Conference: venue != jmlr, Page: l.pages[0]}
	if !slices.ContainsFunc(titles, func(t string) bool { return listedAs(ref, t) }) {
		return h
	}
	if l.volume > 0 && inOtherVolume(ref, l.volume) {
		h.Works, h.Volume, h.VolumeYear = 0, l.volume, ref.Year
		return h
	}
	return nil
}

// listedVenue is the venue an entry names of those that list their papers.
func listedVenue(ref refs.Reference) string {
	text := afterTitle(ref)
	if jmlrNamed.MatchString(text) {
		if jmlrBeside.MatchString(text) {
			return ""
		}
		return jmlr
	}
	return conferenceOf(ref)
}

// listing is a venue's for one year, or nil.
func (c *Contents) listing(ctx context.Context, venue string, year int) (*listing, error) {
	if venue == "NeurIPS" {
		l := &listing{pages: []string{neuripsPapers + strconv.Itoa(year)}, title: neuripsItem, volume: year - firstNeurIPS, least: leastPapers}
		if year == datasetsApart {
			l.pages = append(l.pages, neuripsData)
		}
		return l, nil
	}
	if venue == "ICML" {
		return c.icml(ctx, year)
	}
	if venue == "ICLR" && year >= firstICLR {
		return &listing{pages: []string{fmt.Sprintf(iclrPapers, year)}, title: iclrItem, least: leastPapers}, nil
	}
	if venue == jmlr {
		return &listing{pages: []string{fmt.Sprintf(jmlrPapers, year-beforeJMLR)}, title: jmlrItem, volume: year - beforeJMLR, least: leastJMLR}, nil
	}
	return nil, nil
}

// icml finds the volume of the Proceedings of Machine Learning Research that a
// year's ICML is.
func (c *Contents) icml(ctx context.Context, year int) (*listing, error) {
	body, err := c.page(ctx, pmlrVolumes)
	if err != nil {
		return nil, err
	}
	for _, m := range icmlVolume.FindAllSubmatch(body, -1) {
		if v := string(m[1]); cmp.Or(string(m[2]), string(m[3])) == strconv.Itoa(year) {
			return &listing{pages: []string{pmlrVolumes + "v" + v + "/"}, title: pmlrItem, volume: atoiPrefix(v), least: leastPapers}, nil
		}
	}
	return nil, nil
}

func (c *Contents) titles(ctx context.Context, l *listing) ([]string, error) {
	var out []string
	for _, p := range l.pages {
		body, err := c.page(ctx, p)
		if err != nil {
			return nil, err
		}
		for _, m := range l.title.FindAllSubmatch(body, -1) {
			out = append(out, html.UnescapeString(string(m[1])))
		}
	}
	return out, nil
}

// page is asked for once: another entry that needs it waits.
func (c *Contents) page(ctx context.Context, url string) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if body, ok := c.pages[url]; ok {
		return body, nil
	}
	body, err := c.Fetcher.Get(ctx, url)
	if err != nil {
		return nil, err
	}
	if c.pages == nil {
		c.pages = map[string][]byte{}
	}
	c.pages[url] = body
	return body, nil
}

// listedAs reports a listed title that is the entry's. The whole entry is
// compared, since its own title may be badly read. The list is complete, so a
// title merely near one on it is not there.
func listedAs(ref refs.Reference, title string) bool {
	return squash(title) == squash(ref.Title) || len(words(title)) >= minListedWords && titleShare(title, ref.Raw) >= MinTitleShare
}

// inOtherVolume reports an entry that gives a volume and not this one.
func inOtherVolume(ref refs.Reference, volume int) bool {
	text := afterTitle(ref)
	_, differs := otherNumber(text, volumesIn(text), strconv.Itoa(volume))
	return differs
}
