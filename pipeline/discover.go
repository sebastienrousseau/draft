// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/pdf"
	"github.com/sebastienrousseau/draft/refs/resolve"
)

// Discovery reads, beside the seed, the works the seed's verified claims
// cite most, as sources of their own. A work joins the article only
// through claims verified against its own text, as any source does: it is
// never cited, nor are its findings stated, on the seed's word or its
// abstract. Nothing is searched for by topic: the candidates are the seed's
// own resolved references and, when those are too few, works that cite it
// (see citedby.go).

// maxDiscover bounds --discover.
const maxDiscover = 10

// candidate is a cited work that could be read.
type candidate struct {
	cr     *citedRef
	citing int
	score  float64
}

// discover adds the claims of up to cfg.References.Discover works the seed
// cites, best first, then works that cite it, and returns the records with
// theirs added. A work whose text yields no verified claim is left out and
// named in the log.
func (r *Runner) discover(ctx context.Context, records []claims.Record) []claims.Record {
	n := min(r.cfg.References.Discover, maxDiscover)
	if n <= 0 {
		return records
	}
	cands := r.candidates(ctx, records)
	r.log(fmt.Sprintf("discovery: %d cited work(s) can be read; reading up to %d", len(cands), n))
	found := r.readCandidates(ctx, cands, n)
	out := slices.Concat(records, found.records)
	if left := n - found.works; left > 0 {
		if citing := r.citedBy(ctx, records); len(citing) > 0 {
			r.log(fmt.Sprintf("discovery: %d work(s) citing the source can be read; reading up to %d", len(citing), left))
			out = append(out, r.readCandidates(ctx, citing, left).records...)
		}
	}
	return out
}

// discovered is what reading candidates gave.
type discovered struct {
	records []claims.Record
	works   int
}

// readCandidates reads candidates in order until n have given verified
// claims.
func (r *Runner) readCandidates(ctx context.Context, cands []candidate, n int) discovered {
	var out discovered
	for _, c := range cands {
		if out.works == n {
			break
		}
		found := r.readDiscovered(ctx, c.cr)
		if len(found) == 0 {
			r.log(fmt.Sprintf("discovery: %q gave no verified claim; it is not used", clipText(c.cr.describe(), 100)))
			continue
		}
		r.log(fmt.Sprintf("discovery: %q gave %d verified claim(s)", clipText(c.cr.describe(), 100), len(found)))
		out.records = append(out.records, found...)
		out.works++
	}
	return out
}

// candidates is the resolved works the claims cite that have a full text
// to read, most cited first, then the closest to the claims.
func (r *Runner) candidates(ctx context.Context, records []claims.Record) []candidate {
	terms := claimTerms(records)
	var out []candidate
	for _, cr := range r.citations.cited {
		w := cr.res.Work
		if cr.res.Status != resolve.Resolved || w == nil {
			continue
		}
		if w.FullText == "" {
			r.complete(ctx, w)
		}
		if w.FullText == "" {
			continue
		}
		out = append(out, candidate{cr: cr, citing: citing(records, cr.ref.ID), score: overlap(terms, w.Title+" "+w.Abstract)})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].citing != out[j].citing {
			return out[i].citing > out[j].citing
		}
		return out[i].score > out[j].score
	})
	return out
}

// citing is how many records cite id.
func citing(records []claims.Record, id string) int {
	n := 0
	for _, rec := range records {
		for _, c := range strings.Fields(rec.Cites) {
			if c == id {
				n++
			}
		}
	}
	return n
}

// claimTerms are the words of the claims, for ranking.
func claimTerms(records []claims.Record) map[string]bool {
	out := map[string]bool{}
	for _, rec := range records {
		for _, w := range strings.Fields(strings.ToLower(rec.Claim)) {
			if w = strings.Trim(w, ".,;:()[]\"'"); len(w) > 3 {
				out[w] = true
			}
		}
	}
	return out
}

// overlap is the share of text's words that are claim terms.
func overlap(terms map[string]bool, text string) float64 {
	words := strings.Fields(strings.ToLower(text))
	if len(words) == 0 {
		return 0
	}
	hit := 0
	for _, w := range words {
		if terms[strings.Trim(w, ".,;:()[]\"'")] {
			hit++
		}
	}
	return float64(hit) / float64(len(words))
}

// readDiscovered reads a cited work's full text and extracts and verifies
// its claims against it, as a source named after its reference.
func (r *Runner) readDiscovered(ctx context.Context, cr *citedRef) []claims.Record {
	w := cr.res.Work
	text, err := r.fullText(ctx, w.FullText, cr.res.Resolver)
	if err != nil || len(text) < minFullTextChars {
		return nil
	}
	name := "discovered " + cr.ref.ID
	doc := pdf.SplitDocument(name, text)
	if len(doc.Sections) == 0 {
		return nil
	}
	found, _, err := r.extractRecords(ctx, doc.Sections, r.chainFor(engine.KindExtract))
	if err != nil || len(found) == 0 {
		return nil
	}
	sum := sha256.Sum256([]byte(text))
	r.sourceDigests = append(r.sourceDigests, SourceDigest{Path: w.FullText, SHA256: hex.EncodeToString(sum[:]), Year: w.Year})
	if r.sources == nil {
		r.sources = map[string]sourceInfo{}
	}
	r.sources[name] = sourceInfo{Title: plainTitle(w.Title), Author: firstOrEmpty(w.Authors), Year: yearOf(w.Year)}
	return found
}

func firstOrEmpty(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}

func yearOf(y int) string {
	if y <= 0 {
		return ""
	}
	return fmt.Sprint(y)
}
