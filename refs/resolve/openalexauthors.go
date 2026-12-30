// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/sebastienrousseau/draft/refs"
)

// OpenAlexAuthors looks for an entry among what its first authors wrote
// together around its year, in OpenAlex. A search for a title that was changed
// ranks other papers first; this finds the one it was changed from. It belongs
// after every other lookup: OpenAlex answers a limited number of searches a day.
type OpenAlexAuthors struct{ OpenAlex }

// Find returns what the entry's first authors wrote together within a year
// of it, or nothing for an entry that has an identifier or names one author.
func (o *OpenAlexAuthors) Find(ctx context.Context, ref refs.Reference) ([]Work, []byte, error) {
	first, others := words(ref.FirstAuthor), coauthors(ref)
	if ref.DOI != "" || ref.ArXiv != "" || ref.Year == 0 || len(first) == 0 || len(others) == 0 {
		return nil, nil, nil
	}
	by := "raw_author_name.search:" + strings.Join(append([]string{first[len(first)-1]}, others...), ",raw_author_name.search:")
	return o.list(ctx, url.Values{
		"filter":   {fmt.Sprintf("%s,publication_year:%d-%d", by, ref.Year-1, ref.Year+1)},
		"per-page": {strconv.Itoa(searchRows)},
	})
}
