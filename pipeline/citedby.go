// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
)

// "Cited by" looks the other way along the seed's citations, at later work
// that cites it. It needs the seed's own record, so only a seed that prints
// its arXiv ID or DOI on its first page is asked about: that work is
// public, and its identifier is all that is sent. A title never is, since
// it may be a document nobody else has seen.

var (
	arxivOwnID = regexp.MustCompile(`arXiv:(\d{4}\.\d{4,5})(?:v\d+)?\s+\[`)
	pageDOI    = regexp.MustCompile(`\b10\.\d{4,9}/[^\s"<>]+`)
)

// ownDOI is the DOI a first page gives, arXiv's for a stamped preprint, or
// "". One that is not arXiv's may be a cited work's: see isSeed.
func ownDOI(head string) string {
	if m := arxivOwnID.FindStringSubmatch(head); m != nil {
		return arxivDOI + m[1]
	}
	return strings.TrimRight(pageDOI.FindString(head), ".,;)")
}

const arxivDOI = "10.48550/arXiv."

// citer is a lookup that knows which works cite another.
type citer interface {
	resolve.Lookup
	CitedBy(ctx context.Context, workURL string) ([]resolve.Work, error)
}

// citedBy is the works citing the seeds that can be read, closest to the
// claims first, without those the seeds cite themselves.
func (r *Runner) citedBy(ctx context.Context, records []claims.Record) []candidate {
	terms := claimTerms(records)
	seen := map[string]bool{}
	for _, cr := range r.citations.cited {
		if cr.res.Work != nil {
			seen[strings.ToLower(cr.res.Work.DOI)] = true
		}
	}
	var out []candidate
	for _, w := range r.citingSeeds(ctx) {
		key := strings.ToLower(w.DOI)
		if w.FullText == "" || w.Retracted || (key != "" && seen[key]) {
			continue
		}
		seen[key] = true
		cr := &citedRef{ref: refs.Reference{ID: refs.EntryID(w.URL + " " + w.Title)},
			res: resolve.Resolution{Status: resolve.Resolved, Resolver: "openalex", Work: &w}}
		out = append(out, candidate{cr: cr, score: overlap(terms, w.Title+" "+w.Abstract)})
	}
	slices.SortStableFunc(out, byScore)
	return out
}

func byScore(a, b candidate) int {
	switch {
	case a.score > b.score:
		return -1
	case a.score < b.score:
		return 1
	}
	return 0
}

// citingSeeds asks the first lookup that can say which works cite each
// source of this run.
func (r *Runner) citingSeeds(ctx context.Context) []resolve.Work {
	lookups := r.activeLookups(ctx)
	i := slices.IndexFunc(lookups, func(l resolve.Lookup) bool { _, ok := l.(citer); return ok })
	if i < 0 {
		return nil
	}
	index := lookups[i].(citer)
	var out []resolve.Work
	for _, name := range slices.Sorted(maps.Keys(r.sources)) {
		seed := r.sources[name]
		if seed.DOI == "" {
			continue
		}
		works, err := citingSeed(ctx, index, seed)
		if err != nil {
			r.warn(fmt.Sprintf("discovery: could not ask what cites %s: %v", name, err))
			continue
		}
		out = append(out, works...)
	}
	return out
}

func citingSeed(ctx context.Context, index citer, seed sourceInfo) ([]resolve.Work, error) {
	found, _, err := index.Find(ctx, refs.Reference{DOI: seed.DOI})
	if err != nil || len(found) == 0 || !isSeed(found[0], seed) {
		return nil, err
	}
	return index.CitedBy(ctx, found[0].URL)
}

// isSeed says whether w is the source seed: arXiv's stamp names the paper it
// is printed on, while any other DOI must bring back the title on the page.
func isSeed(w resolve.Work, seed sourceInfo) bool {
	if strings.HasPrefix(seed.DOI, arxivDOI) {
		return true
	}
	have := claimTerms([]claims.Record{{Claim: seed.Title}})
	want := claimTerms([]claims.Record{{Claim: plainTitle(w.Title)}})
	for t := range want {
		if !have[t] {
			return false
		}
	}
	return len(want) > 0
}
