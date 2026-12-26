// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/sebastienrousseau/draft/refs"
)

// Holding is what Crossref holds of the journal an entry names, for a journal
// that has no work with the entry's title.
type Holding struct {
	Journal string
	Year    int
	// Works is how many of the journal's works Crossref dates to Year.
	Works int
}

const (
	// minHeld is how many works Crossref must hold of the journal in the
	// entry's year for a missing one to say anything.
	minHeld = 20
	// journalRows is how many journals or works are read from each answer.
	journalRows = 5
)

// journalName is the journal an entry gives after its title, up to its volume
// or year: "Sustainability, 24(1)", "Chemical Geology. 2009;13(1)" and
// "Discourse, vol. 44".
var journalName = regexp.MustCompile(`^[\s.,;'"’”]*(\p{Lu}[^.,;:()\d]{3,120}?)[.,]?\s+(?:(?i:vol(?:ume|\.)?)\s*)?\d`)

func journalOf(ref refs.Reference) string {
	text := afterTitle(ref)
	m := journalName.FindStringSubmatch(text)
	if ref.Title == "" || m == nil || len(volumesIn(text)) == 0 {
		return ""
	}
	return strings.TrimSpace(m[1])
}

// MissingFrom asks whether the journal an entry names lacks it. It answers
// only when that is evidence: Crossref lists one journal of exactly that name,
// holds its works for the entry's year and for the years on both sides, and
// finds no title near the entry's among them. Otherwise it is nil.
func (c *Crossref) MissingFrom(ctx context.Context, ref refs.Reference) (*Holding, error) {
	name := journalOf(ref)
	if name == "" || ref.Year == 0 {
		return nil, nil
	}
	// Crossref's search finds no journal for a name with "&" in it.
	body, err := c.Fetcher.Get(ctx, c.address("/journals", url.Values{"query": {strings.Join(strings.Fields(strings.ReplaceAll(name, "&", " ")), " ")}, "rows": {strconv.Itoa(journalRows)}}))
	if err != nil {
		return nil, err
	}
	issn, held, err := journalHeld(body, name, ref.Year)
	if held == nil || err != nil {
		return nil, err
	}
	if lacks, err := c.lacks(ctx, issn, ref); !lacks || err != nil {
		return nil, err
	}
	return held, nil
}

// lacks reports a journal with works around the entry's year, none of them
// with a title near the entry's.
func (c *Crossref) lacks(ctx context.Context, issn string, ref refs.Reference) (bool, error) {
	works, err := c.worksIn(ctx, issn, ref.Title, ref.Year)
	if err == nil && len(works) == 0 {
		// No work shares a word with the title, or the journal cannot be
		// searched by this ISSN. Only the first says anything of the entry.
		works, err = c.worksIn(ctx, issn, "", ref.Year)
	}
	near := func(w Work) bool { return titleShare(w.Title, ref.Raw) >= minCloseShare }
	return len(works) > 0 && !slices.ContainsFunc(works, near), err
}

// worksIn is the journal's works from year and the years beside it that best
// match title, or any of them when title is "".
func (c *Crossref) worksIn(ctx context.Context, issn, title string, year int) ([]Work, error) {
	q := url.Values{"rows": {strconv.Itoa(journalRows)}, "filter": {fmt.Sprintf("from-pub-date:%d,until-pub-date:%d", year-1, year+1)}}
	if title != "" {
		q.Set("query.bibliographic", clip(title, maxQuery))
	}
	body, err := c.Fetcher.Get(ctx, c.address("/journals/"+url.PathEscape(issn)+"/works", q))
	if err != nil {
		return nil, err
	}
	return crossrefList(body)
}

type crossrefJournal struct {
	Title      string   `json:"title"`
	ISSN       []string `json:"ISSN"`
	Breakdowns struct {
		// ByYear is pairs of a year and its number of works.
		ByYear [][2]int `json:"dois-by-issued-year"`
	} `json:"breakdowns"`
}

// journalHeld is the one journal called name in Crossref's answer and what it
// holds of year, or nil when there is no such journal, more than one, or too
// little of it.
func journalHeld(body []byte, name string, year int) (string, *Holding, error) {
	var r struct {
		Message struct {
			Items []crossrefJournal `json:"items"`
		} `json:"message"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return "", nil, err
	}
	j, ok := oneJournal(r.Message.Items, name)
	if !ok {
		return "", nil, nil
	}
	held := map[int]int{}
	for _, y := range j.Breakdowns.ByYear {
		held[y[0]] = y[1]
	}
	if held[year] < minHeld || held[year-1] == 0 || held[year+1] == 0 {
		return "", nil, nil
	}
	return j.ISSN[0], &Holding{Journal: j.Title, Year: year, Works: held[year]}, nil
}

// oneJournal is the journal called name, when just one is. Crossref lists some
// journals twice; two that only share a name share no ISSN.
func oneJournal(items []crossrefJournal, name string) (crossrefJournal, bool) {
	same := slices.DeleteFunc(items, func(j crossrefJournal) bool { return plainName(j.Title) != plainName(name) || len(j.ISSN) == 0 })
	if len(same) == 0 || slices.ContainsFunc(same, func(j crossrefJournal) bool { return !share(j.ISSN, same[0].ISSN) }) {
		return crossrefJournal{}, false
	}
	return same[0], true
}

// plainName is a journal's name without what entries and records differ in:
// case, punctuation, "The" and "and" for "&".
func plainName(s string) string {
	return strings.Join(slices.DeleteFunc(words(s), func(w string) bool { return w == "the" || w == "and" }), " ")
}
