// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"context"
	"time"

	"github.com/sebastienrousseau/draft/refs/resolve"
)

// Online is what asking the public registries takes.
type Online struct {
	// Fetcher makes the client for one source, which waits interval between
	// requests and sends header with each.
	Fetcher func(interval time.Duration, header map[string]string) *resolve.Fetcher
	// Pages fetches the pages entries link. It must refuse private addresses
	// (fetch.Guarded): the manuscript chooses them. Nil follows no link.
	Pages *resolve.Fetcher
	// CrossrefMailto, OpenAlexKey and SemanticScholarKey are optional.
	CrossrefMailto, OpenAlexKey, SemanticScholarKey string
}

// Ask adds the public registries to o, in the order they are asked: those that
// know a work by its identifier or its title, then the searches for a work an
// entry gets wrong, then the page the entry links.
func (n Online) Ask(o *Options) {
	arxiv := resolve.ArXiv{Fetcher: n.Fetcher(3*time.Second, nil)}
	crossref := &resolve.Crossref{Fetcher: n.Fetcher(time.Second, nil), Mailto: n.CrossrefMailto}
	openalex := resolve.OpenAlex{Fetcher: n.Fetcher(200*time.Millisecond, resolve.OpenAlexHeader(n.OpenAlexKey))}
	o.Lookups = append(o.Lookups, &arxiv, &resolve.PubMed{Fetcher: n.Fetcher(400*time.Millisecond, nil)}, crossref, &openalex)
	if n.SemanticScholarKey != "" {
		o.Lookups = append(o.Lookups, &resolve.SemanticScholar{Fetcher: n.Fetcher(1100*time.Millisecond, map[string]string{"x-api-key": n.SemanticScholarKey})})
	}
	o.Lookups = append(o.Lookups, &resolve.Extra{Lookup: &resolve.ArXivSearch{ArXiv: arxiv}}, &resolve.Extra{Lookup: &resolve.OpenAlexAuthors{OpenAlex: openalex}})
	if n.Pages != nil {
		page := &resolve.Page{Fetcher: n.Pages}
		o.Lookups = append(o.Lookups, page)
		o.LinkGone = page.Gone
	}
	doi := n.Fetcher(time.Second, nil)
	o.DOIExists = func(ctx context.Context, d string) (bool, error) { return doi.DOIExists(ctx, "", d) }
	o.MissingFrom = crossref.MissingFrom
	contents := &resolve.Contents{Fetcher: n.Fetcher(time.Second, nil), Year: time.Now().Year()}
	o.Contents = contents.MissingFrom
}
