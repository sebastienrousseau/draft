// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/sebastienrousseau/draft/refs"
)

// ArXivSearch looks for an entry without an identifier among arXiv's papers. It
// belongs after Crossref, which has most published work: many conferences
// register no DOIs, and their papers are found here. The search is by field, for
// the title as the entry has it or for papers its first authors wrote together,
// so that a paper whose title or author the entry gets wrong is found too.
type ArXivSearch struct{ ArXiv }

const (
	// searchRows is how many papers a search returns. Two authors can have
	// written many together.
	searchRows = 20
	// minSought is the least words a title must have to be searched for.
	minSought = 4
)

// Name is "arxiv".
func (a *ArXivSearch) Name() string { return "arxiv" }

// Find returns the papers that could be the entry, or nothing for one that has
// an identifier or no title to go by.
func (a *ArXivSearch) Find(ctx context.Context, ref refs.Reference) ([]Work, []byte, error) {
	q := arxivQuery(ref)
	if q == "" {
		return nil, nil, nil
	}
	// The title alone first: among what people of common names wrote, arXiv
	// ranks the paper that has it below papers with a thousand authors.
	works, body, err := a.search(ctx, titleQuery(ref))
	if len(works) > 0 || err != nil || q == titleQuery(ref) {
		return works, body, err
	}
	return a.search(ctx, q)
}

func (a *ArXivSearch) search(ctx context.Context, q string) ([]Work, []byte, error) {
	return a.ask(ctx, url.Values{"search_query": {q}, "max_results": {strconv.Itoa(searchRows)}})
}

// titleQuery is the title as a phrase. arXiv's index drops an apostrophe and
// joins what stands on either side of it.
func titleQuery(ref refs.Reference) string {
	return `ti:"` + strings.Join(words(apostrophes.Replace(ref.Title)), " ") + `"`
}

var apostrophes = strings.NewReplacer("'", "", "\u2019", "")

// arxivQuery is the search for an entry, or "" when there is nothing to search
// for: its title as a phrase, or its first author with the next two, or with the
// longest words of the title.
func arxivQuery(ref refs.Reference) string {
	title := words(ref.Title)
	if ref.ArXiv != "" || ref.DOI != "" || len(title) < minSought {
		return ""
	}
	q := titleQuery(ref)
	first := words(ref.FirstAuthor)
	if len(first) == 0 {
		return q
	}
	with := "ti:" + strings.Join(longest(title, 2), " AND ti:")
	if others := coauthors(ref); len(others) > 0 {
		with = "au:" + strings.Join(others, " AND au:")
	}
	return q + " OR (au:" + first[len(first)-1] + " AND " + with + ")"
}

// maxCoauthors is how many authors after the first are asked for: with two, few
// other papers by people of the same names are found.
const maxCoauthors = 2

// coauthors are the surnames of the authors an entry lists after its first, as
// many as are asked for.
func coauthors(ref refs.Reference) []string {
	var out []string
	for i, name := range listedNames(listOf(ref)) {
		if s := surnameOf(name); i > 0 && s != "" && len(out) < maxCoauthors {
			out = append(out, s)
		}
	}
	return out
}

// lettersOnly is what a name has beside its surname when it is not in full: "J.",
// "PCR" or "S.-C.".
var lettersOnly = regexp.MustCompile(`^(?:\p{Lu}{1,3}|(?:-?\p{Lu}\.)+)$`)

// surnameOf is the last word of a name that is not its initials, or "".
func surnameOf(name string) string {
	parts := strings.Fields(strings.ReplaceAll(name, ",", " "))
	for i := len(parts) - 1; i >= 0; i-- {
		if ws := words(parts[i]); len(ws) > 0 && !lettersOnly.MatchString(parts[i]) {
			return ws[len(ws)-1]
		}
	}
	return ""
}

// longest is the n longest of ws, which say the most of a title.
func longest(ws []string, n int) []string {
	out := slices.Clone(ws)
	slices.SortStableFunc(out, func(a, b string) int { return len(b) - len(a) })
	return out[:min(n, len(out))]
}
