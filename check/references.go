// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"context"
	"fmt"
	"strings"

	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
)

// checkedRef is a reference and what resolving it found.
type checkedRef struct {
	ref refs.Reference
	res resolve.Resolution
	// atID are works a lookup returned for the entry's own identifier that
	// are not the entry: the identifier names another paper.
	atID []resolve.Work
	// doiExists is whether the DOI system knows the entry's DOI, when it
	// was asked.
	doiExists *bool
	// missing is the journal that lacks the entry, when that is known.
	missing *resolve.Holding
	// seen are the works the lookups returned, matched or not.
	seen []resolve.Work
}

// DOIChecker asks whether a DOI was ever registered (resolve.Fetcher.DOIExists).
type DOIChecker func(ctx context.Context, doi string) (bool, error)

// JournalChecker asks whether the journal an entry names lacks it
// (resolve.Crossref.MissingFrom). It is nil when that cannot be told.
type JournalChecker func(ctx context.Context, ref refs.Reference) (*resolve.Holding, error)

// seenLookup is a lookup that keeps every work it returned, so a work at the
// entry's identifier that Match refused can be reported as a mismatch.
type seenLookup struct {
	resolve.Lookup
	works *[]resolve.Work
}

// Find asks the lookup and keeps the works it returned.
func (s seenLookup) Find(ctx context.Context, ref refs.Reference) ([]resolve.Work, []byte, error) {
	works, body, err := s.Lookup.Find(ctx, ref)
	*s.works = append(*s.works, works...)
	return works, body, err
}

// resolveAll resolves every reference with the lookups given.
func resolveAll(ctx context.Context, list []refs.Reference, opts Options) []checkedRef {
	out := make([]checkedRef, 0, len(list))
	for _, ref := range list {
		var works []resolve.Work
		lookups := make([]resolve.Lookup, len(opts.Lookups))
		for i, l := range opts.Lookups {
			lookups[i] = seenLookup{l, &works}
		}
		c := checkedRef{ref: ref, res: (&resolve.Resolver{Lookups: lookups}).Resolve(ctx, ref), seen: works}
		c.askFurther(ctx, opts)
		if opts.Offline && c.res.Status == resolve.NotFound {
			// Local lookups only: not in the user's library is not proof.
			c.res.Status = resolve.Unchecked
		}
		out = append(out, c)
	}
	return out
}

// askFurther asks what the lookups could not tell: whether the entry's DOI was
// ever issued, and whether the journal it names lacks it.
func (c *checkedRef) askFurther(ctx context.Context, opts Options) {
	switch c.res.Status {
	case resolve.Resolved:
		if !strings.EqualFold(c.res.Work.DOI, c.ref.DOI) {
			c.doiExists = askDOI(ctx, c.ref, nil, opts.DOIExists)
		}
	case resolve.NotFound:
		c.atID = atIdentifier(c.ref, c.seen)
		c.doiExists = askDOI(ctx, c.ref, c.atID, opts.DOIExists)
		if opts.MissingFrom != nil && c.ref.DOI == "" && c.ref.ArXiv == "" {
			// A journal that could not be asked about leaves the entry
			// unverifiable, as it was.
			c.missing, _ = opts.MissingFrom(ctx, c.ref)
		}
	}
}

// atIdentifier is the works carrying the entry's DOI, arXiv id or PubMed
// number.
func atIdentifier(ref refs.Reference, works []resolve.Work) []resolve.Work {
	var out []resolve.Work
	for _, w := range works {
		if resolve.SameID(ref, w) {
			out = append(out, w)
		}
	}
	return out
}

func arxivBase(id string) string {
	if i := strings.LastIndex(id, "v"); i > 0 && strings.Trim(id[i+1:], "0123456789") == "" && i+1 < len(id) {
		return id[:i]
	}
	return id
}

// askDOI asks the DOI system about a DOI no lookup had a record for. It is
// not asked when a lookup returned a work at the DOI (the DOI exists, and
// names another paper) or when there is no DOI or no way to ask.
func askDOI(ctx context.Context, ref refs.Reference, atID []resolve.Work, exists DOIChecker) *bool {
	if ref.DOI == "" || len(atID) > 0 || exists == nil {
		return nil
	}
	ok, err := exists(ctx, ref.DOI)
	if err != nil {
		return nil
	}
	return &ok
}

// referenceFindings is what resolution found wrong with each reference.
func referenceFindings(checked []checkedRef) []Finding {
	var out []Finding
	for _, c := range checked {
		if f, ok := referenceFinding(c); ok {
			f.Reference = clip(c.ref.Raw, 300)
			out = append(out, f)
		}
	}
	return out
}

func referenceFinding(c checkedRef) (Finding, bool) {
	if c.res.Status == resolve.Ambiguous {
		return Finding{Code: RefAmbiguous, Severity: Warn, Reason: "two records match the entry, so it cannot be told which work it names"}, true
	}
	if c.res.Status == resolve.Resolved {
		if f, ok := retracted(c); ok {
			return f, true
		}
		if c.doiExists != nil && !*c.doiExists {
			return Finding{Code: RefDetails, Severity: Warn, Reason: "no registration agency issued the entry's DOI, though the work exists", Evidence: link(c.res.Work)}, true
		}
		return details(c.ref, c.res.Work)
	}
	if c.res.Status == resolve.NotFound && looksLikeEntry(c.ref) {
		return notFound(c), true
	}
	return Finding{}, false
}

// details is a finding when the entry gets the work's year, title or authors
// wrong. It is a warning: the record can be the one that is wrong.
func details(ref refs.Reference, w *resolve.Work) (Finding, bool) {
	if w == nil {
		return Finding{}, false
	}
	diff := resolve.Differences(ref, *w)
	if len(diff) == 0 {
		return Finding{}, false
	}
	return Finding{Code: RefDetails, Severity: Warn, Reason: strings.Join(diff, "; "), Evidence: fmt.Sprintf("%s: %q by %s", link(w), w.Title, strings.Join(w.Authors, ", "))}, true
}

func retracted(c checkedRef) (Finding, bool) {
	if c.res.Work == nil || !c.res.Work.Retracted {
		return Finding{}, false
	}
	return Finding{Code: RefRetracted, Severity: Error, Reason: "the cited work has been retracted", Evidence: c.res.Resolver + ": " + link(c.res.Work)}, true
}

// notFound classifies a reference every lookup answered and none matched.
// It is fabricated only when its own identifier is false: a DOI no
// registration agency issued, or an arXiv id with no paper. An entry
// without an identifier may be a book, a report or a work in another
// language no lookup indexes, so it is unverifiable, never fabricated.
func notFound(c checkedRef) Finding {
	if len(c.atID) > 0 {
		w := c.atID[0]
		return Finding{Code: RefMismatch, Severity: Error,
			Reason:   "the entry's identifier names a different work",
			Evidence: fmt.Sprintf("%s: %q by %s", link(&w), w.Title, strings.Join(w.Authors, ", "))}
	}
	if c.doiExists != nil && !*c.doiExists {
		return Finding{Code: RefFabricated, Severity: Error, Reason: "no registration agency issued the entry's DOI", Evidence: "https://doi.org/" + c.ref.DOI}
	}
	if c.ref.DOI == "" && c.ref.ArXiv != "" {
		return Finding{Code: RefFabricated, Severity: Error, Reason: "arXiv has no paper with the entry's id", Evidence: resolve.ArXivPDF + c.ref.ArXiv}
	}
	if f, ok := details(c.ref, resolve.Closest(c.ref, c.seen)); ok {
		return f
	}
	if c.missing != nil {
		return notInJournal(c.missing)
	}
	reason := "no lookup has a record of the entry; it may be a book, report or work they do not index"
	if c.doiExists != nil {
		reason = "the entry's DOI exists, but no lookup has its record"
	} else if c.ref.DOI != "" {
		reason = "no lookup has a record of the entry's DOI, and the DOI system could not be asked"
	}
	return Finding{Code: RefUnverifiable, Severity: Warn, Reason: reason}
}

func notInJournal(m *resolve.Holding) Finding {
	f := Finding{Code: RefNotInJournal, Severity: Warn, Reason: "the journal the entry names has no work with its title from that year or the years beside it",
		Evidence: fmt.Sprintf("crossref: %d works of %s from %d", m.Works, m.Journal, m.Year)}
	if m.Volume > 0 {
		f.Reason = "the journal the entry names was still in a lower volume years later"
		f.Evidence = fmt.Sprintf("crossref: volume %d of %s is from %d", m.Volume, m.Journal, m.VolumeYear)
	}
	return f
}

func link(w *resolve.Work) string {
	if w.DOI != "" {
		return "https://doi.org/" + w.DOI
	}
	if w.ArXiv != "" {
		return "https://arxiv.org/abs/" + w.ArXiv
	}
	return w.URL
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := n
	for cut > 0 && s[cut]&0xC0 == 0x80 {
		cut--
	}
	return s[:cut] + "…"
}
