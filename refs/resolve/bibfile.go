// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package resolve

import (
	"context"

	"github.com/sebastienrousseau/draft/refs"
)

// BibFile looks references up in BibTeX records the user supplied. It asks
// nothing of the network; its records are the user's own word for what a
// work is, held to the same Match rule as any other source.
type BibFile struct {
	Records []refs.Reference
	// Body is the file's bytes, whose digest names what was relied on.
	Body []byte
	// Label names the records' origin; "" means "bibfile".
	Label string
}

// Name is the records' origin: "bibfile", or "zotero" for a library.
func (b *BibFile) Name() string {
	if b.Label != "" {
		return b.Label
	}
	return "bibfile"
}

// Find offers every record as a candidate: Match picks the entry's, and a
// file with two records for one paper makes it ambiguous, as it is.
func (b *BibFile) Find(_ context.Context, _ refs.Reference) ([]Work, []byte, error) {
	works := make([]Work, 0, len(b.Records))
	for _, r := range b.Records {
		w := Work{Title: r.Title, Year: r.Year, DOI: r.DOI, ArXiv: r.ArXiv, URL: r.URL, Abstract: r.Abstract, FullText: r.File}
		if r.FirstAuthor != "" {
			w.Authors = []string{r.FirstAuthor}
		}
		works = append(works, w)
	}
	return works, b.Body, nil
}
