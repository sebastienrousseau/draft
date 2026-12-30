// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"cmp"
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
	// Volume is one the journal was at in VolumeYear, when that rules out the
	// entry's: another in the same year, a lower one later, or a higher one
	// before. Works is then 0.
	Volume, VolumeYear int
	// Conference is set when Journal is a conference, whose Works are those of
	// its papers seen.
	Conference bool
	// Page is the venue's own list of its papers, when that is what lacks the
	// entry, and not Crossref.
	Page string
}

const (
	// minHeld is how many works Crossref must hold of the journal in the
	// entry's year for a missing one to say anything.
	minHeld = 20
	// journalRows is how many journals or works are read from each answer.
	journalRows = 5
	// maxNamesakes is how many journals of one name are asked about. The entry
	// is in none of them only when each says so.
	maxNamesakes = 3
)

// journalName is the journal an entry gives after its title, up to its volume
// or year: "Sustainability, 24(1)", "Chemical Geology. 2009;13(1)",
// "Discourse, vol. 44" and "Terra Livre, v. 15".
var journalName = regexp.MustCompile(`^[\s.,;'"’”]*(\p{L}[^.,;:()\d]{3,120}?)[.,]?\s+(?:(?i:vol(?:ume|\.)?|v\.)\s*)?\d`)

func journalOf(ref refs.Reference) string {
	text := afterTitle(ref)
	m := journalName.FindStringSubmatch(text)
	if ref.Title == "" || m == nil || len(volumesIn(text)) == 0 {
		return ""
	}
	return strings.TrimSpace(m[1])
}

// MissingFrom asks whether the journal an entry names lacks it. It answers
// only when that is evidence: Crossref holds the journal's works for the entry's
// year and for the years on both sides, and finds no title near the entry's
// among them; or the journal's volumes in that year, or before or after it, rule
// the entry's out. When journals share the name, each must say so. Otherwise it
// is nil.
func (c *Crossref) MissingFrom(ctx context.Context, ref refs.Reference) (*Holding, error) {
	name := journalOf(ref)
	if name == "" || ref.Year == 0 {
		return c.missingAt(ctx, ref)
	}
	// Crossref's search finds no journal for a name with "&" in it.
	body, err := c.Fetcher.Get(ctx, c.address("/journals", url.Values{"query": {strings.Join(strings.Fields(strings.ReplaceAll(name, "&", " ")), " ")}, "rows": {strconv.Itoa(journalRows)}}))
	if err != nil {
		return nil, err
	}
	named, err := journalsNamed(body, name)
	if err != nil || len(named) > maxNamesakes {
		return nil, err
	}
	var found *Holding
	for i := range named {
		h, err := c.missingFrom(ctx, &named[i], ref)
		if h == nil || err != nil {
			return nil, err
		}
		found = cmp.Or(found, h)
	}
	return found, nil
}

// missingFrom is what shows that one journal lacks the entry, or nil.
func (c *Crossref) missingFrom(ctx context.Context, j *crossrefJournal, ref refs.Reference) (*Holding, error) {
	if held := j.holding(ref.Year); held != nil {
		lacks, err := c.lacks(ctx, j.ISSN, ref)
		if err != nil {
			return nil, err
		}
		if lacks {
			return held, nil
		}
	}
	return c.otherVolume(ctx, j, ref)
}

// lacks reports a journal with works around the entry's year, none of them
// with a title near the entry's. Crossref can file them under any one of the
// journal's ISSNs.
func (c *Crossref) lacks(ctx context.Context, issns []string, ref refs.Reference) (bool, error) {
	for _, issn := range issns {
		if works, err := c.nearest(ctx, issn, ref); len(works) > 0 || err != nil {
			near := func(w Work) bool { return titleShare(w.Title, ref.Raw) >= minCloseShare }
			return !slices.ContainsFunc(works, near), err
		}
	}
	return false, nil
}

// nearest is the journal's works around the entry's year that best match its
// title.
func (c *Crossref) nearest(ctx context.Context, issn string, ref refs.Reference) ([]Work, error) {
	works, err := c.worksIn(ctx, issn, ref.Title, ref.Year)
	if err == nil && len(works) == 0 {
		// No work shares a word with the title, or the journal cannot be
		// searched by this ISSN. Only the first says anything of the entry.
		works, err = c.worksIn(ctx, issn, "", ref.Year)
	}
	return works, err
}

// worksIn is the journal's works from year and the years beside it that best
// match title, or any of them when title is "".
func (c *Crossref) worksIn(ctx context.Context, issn, title string, year int) ([]Work, error) {
	q := url.Values{"rows": {strconv.Itoa(journalRows)}, "filter": {fmt.Sprintf("from-pub-date:%d,until-pub-date:%d", year-1, year+1)}}
	if title != "" {
		q.Set("query.bibliographic", clip(title, maxQuery))
	}
	return c.journalWorks(ctx, issn, q)
}

func (c *Crossref) journalWorks(ctx context.Context, issn string, q url.Values) ([]Work, error) {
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

// journalsNamed are the journals called name in Crossref's answer. Crossref
// lists some twice: two that share an ISSN are one.
func journalsNamed(body []byte, name string) ([]crossrefJournal, error) {
	var r struct {
		Message struct {
			Items []crossrefJournal `json:"items"`
		} `json:"message"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, err
	}
	var out []crossrefJournal
	for _, j := range r.Message.Items {
		j.Title = plainText(j.Title)
		listed := slices.ContainsFunc(out, func(o crossrefJournal) bool { return share(o.ISSN, j.ISSN) })
		if plainName(j.Title) == plainName(name) && len(j.ISSN) > 0 && !listed {
			out = append(out, j)
		}
	}
	return out, nil
}

// holding is what Crossref holds of the journal's year, or nil when that is
// too little to tell anything by.
func (j *crossrefJournal) holding(year int) *Holding {
	held := map[int]int{}
	for _, y := range j.Breakdowns.ByYear {
		held[y[0]] = y[1]
	}
	if held[year] < minHeld || held[year-1] == 0 || held[year+1] == 0 {
		return nil
	}
	return &Holding{Journal: j.Title, Year: year, Works: held[year]}
}

// plainName is a journal's name without what entries and records differ in:
// case, punctuation, "The" and "and" for "&".
func plainName(s string) string {
	return strings.Join(slices.DeleteFunc(words(s), func(w string) bool { return w == "the" || w == "and" }), " ")
}
