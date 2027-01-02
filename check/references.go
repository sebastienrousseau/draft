// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package check

import (
	"context"
	"fmt"
	"slices"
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
	// noPubMed is set when PubMed has no record with the entry's number.
	noPubMed bool
	// askedArXiv is set when arXiv was searched for the entry's title.
	askedArXiv bool
	// gone is set when the page the entry links is not there.
	gone bool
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
		c.askOfFound(ctx, opts)
	case resolve.NotFound, resolve.Unavailable:
		c.askOfUnknown(ctx, opts)
	}
}

// askOfFound asks about an entry whose work was found: whether its own DOI
// exists, when it was published, and whether the conference it names lacks it.
func (c *checkedRef) askOfFound(ctx context.Context, opts Options) {
	if !strings.EqualFold(c.res.Work.DOI, c.ref.DOI) {
		c.doiExists = askDOI(ctx, c.ref, nil, opts.DOIExists)
	}
	c.atID = othersAt(c.ref, c.seen)
	c.askPublished(ctx, opts.Lookups)
	if !c.askContents(ctx, opts) && resolve.Unplaced(c.ref, c.seen) {
		c.askWhereItSays(ctx, opts)
	}
}

func (c *checkedRef) askOfUnknown(ctx context.Context, opts Options) {
	c.gone = opts.LinkGone != nil && opts.LinkGone(ctx, c.ref)
	c.atID = atIdentifier(c.ref, c.seen)
	c.doiExists = askDOI(ctx, c.ref, c.atID, opts.DOIExists)
	c.noPubMed = len(c.atID) == 0 && resolve.PubMedID(c.ref) != "" && slices.ContainsFunc(opts.Lookups, isPubMed)
	c.askedArXiv = slices.ContainsFunc(opts.Lookups, func(l resolve.Lookup) bool { return l.Name() == "arxiv" })
	if !c.askContents(ctx, opts) {
		c.askWhereItSays(ctx, opts)
	}
}

// askContents asks the venue an entry names for its own list of papers, and
// says whether it has one. Nobody else need then be asked.
func (c *checkedRef) askContents(ctx context.Context, opts Options) bool {
	if opts.Contents == nil || c.ref.DOI != "" || c.ref.ArXiv != "" {
		return false
	}
	missing, known, _ := opts.Contents(ctx, c.ref)
	c.missing = missing
	return known
}

// askWhereItSays asks whether the journal or conference an entry without an
// identifier names lacks it. One that could not be asked about leaves the entry
// as it was.
func (c *checkedRef) askWhereItSays(ctx context.Context, opts Options) {
	if opts.MissingFrom != nil && c.ref.DOI == "" && c.ref.ArXiv == "" {
		c.missing, _ = opts.MissingFrom(ctx, c.ref)
	}
}

// isPubMed reports the lookup that has every PubMed number.
func isPubMed(l resolve.Lookup) bool { return l.Name() == "pubmed" }

// askPublished adds the years of the published version to a preprint's record
// that names one, when the entry's year is not the preprint's.
func (c *checkedRef) askPublished(ctx context.Context, lookups []resolve.Lookup) {
	doi := resolve.PublishedAt(c.ref, *c.res.Work)
	if doi == "" {
		return
	}
	for _, l := range lookups {
		works, _, err := l.Find(ctx, refs.Reference{DOI: doi})
		if err != nil || len(works) == 0 || works[0].Year == 0 {
			continue
		}
		w := *c.res.Work
		w.Years, w.Published = append(append(slices.Clone(w.Years), works[0].Year), works[0].Years...), true
		c.res.Work = &w
		return
	}
}

// othersAt is the works carrying the entry's identifier that are not the one it
// names: another title by other people.
func othersAt(ref refs.Reference, works []resolve.Work) []resolve.Work {
	return slices.DeleteFunc(atIdentifier(ref, works), func(w resolve.Work) bool { return resolve.Match(ref, w) })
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
	switch c.res.Status {
	case resolve.Ambiguous:
		if f, ok := noneAgrees(c); ok {
			return f, true
		}
		return Finding{Code: RefAmbiguous, Severity: Warn, Reason: "two records match the entry, so it cannot be told which work it names"}, true
	case resolve.Resolved:
		return firstOf(c, retracted, otherWork, noSuchDOI, resolvedDetails, atVenue, lackedByJournal, misplaced)
	case resolve.NotFound:
		f := notFound(c)
		return f, f.Code != RefUnverifiable || looksLikeEntry(c.ref)
	case resolve.Unavailable:
		// What one source says against an entry stands when another could not
		// be asked. That no lookup has it does not.
		return firstOf(c, against...)
	}
	return Finding{}, false
}

// rule is one thing that can be wrong with a reference.
type rule func(checkedRef) (Finding, bool)

// firstOf is what the first rule that finds something finds.
func firstOf(c checkedRef, rules ...rule) (Finding, bool) {
	for _, r := range rules {
		if f, ok := r(c); ok {
			return f, true
		}
	}
	return Finding{}, false
}

// noSuchDOI is a finding when a work that exists is given a DOI that does not.
func noSuchDOI(c checkedRef) (Finding, bool) {
	if c.doiExists == nil || *c.doiExists {
		return Finding{}, false
	}
	return Finding{Code: RefDetails, Severity: Warn, Reason: "no registration agency issued the entry's DOI, though the work exists", Evidence: link(c.res.Work)}, true
}

func resolvedDetails(c checkedRef) (Finding, bool) { return details(c.ref, c.res.Work) }

// atVenue is a finding when the record matched is of another version than the
// entry names, and the record of that version differs from the entry.
func atVenue(c checkedRef) (Finding, bool) {
	return details(c.ref, resolve.Version(c.ref, c.seen))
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

// noneAgrees is a finding when several records match the entry and it differs
// from each, so that it is wrong whichever it names. It reports the nearest.
func noneAgrees(c checkedRef) (Finding, bool) {
	var best Finding
	found := false
	for i := range c.seen {
		if !resolve.Match(c.ref, c.seen[i]) {
			continue
		}
		f, wrong := details(c.ref, &c.seen[i])
		if !wrong {
			return Finding{}, false
		}
		if !found || len(f.Reason) < len(best.Reason) {
			best, found = f, true
		}
	}
	return best, found
}

// misplaced is a finding when the entry links a paper with arXiv's or
// Nature's address for it, at a site that is not theirs.
func misplaced(c checkedRef) (Finding, bool) {
	at := refs.Misplaced(c.ref.Raw)
	if at == "" {
		return Finding{}, false
	}
	return Finding{Code: RefDetails, Severity: Warn, Reason: "the entry's link has a publisher's address for the paper at another site", Evidence: at}, true
}

func retracted(c checkedRef) (Finding, bool) {
	if c.res.Work == nil || !c.res.Work.Retracted {
		return Finding{}, false
	}
	return Finding{Code: RefRetracted, Severity: Error, Reason: "the cited work has been retracted", Evidence: c.res.Resolver + ": " + link(c.res.Work)}, true
}

// against are the rules for a reference no lookup matched, each resting on
// what one source says, the surest first. It is fabricated only when its own
// identifier is false: a DOI no registration agency issued, or an arXiv id or
// PubMed number with no paper. An entry without an identifier may be a book, a
// report or a work in another language no lookup indexes, so it is
// unverifiable, never fabricated.
var against = []rule{otherWork, inventedDOI, inventedNumber, nearRecord, samePeople, lackedByJournal, lackedByArXiv, misplaced, deadLink}

// notFound classifies a reference every lookup answered and none matched.
func notFound(c checkedRef) Finding {
	if f, ok := firstOf(c, against...); ok {
		return f
	}
	reason := "no lookup has a record of the entry; it may be a book, report or work they do not index"
	if c.doiExists != nil {
		reason = "the entry's DOI exists, but no lookup has its record"
	} else if c.ref.DOI != "" {
		reason = "no lookup has a record of the entry's DOI, and the DOI system could not be asked"
	}
	return Finding{Code: RefUnverifiable, Severity: Warn, Reason: reason}
}

func otherWork(c checkedRef) (Finding, bool) {
	if len(c.atID) == 0 {
		return Finding{}, false
	}
	w := c.atID[0]
	return Finding{Code: RefMismatch, Severity: Error,
		Reason:   "the entry's identifier names a different work",
		Evidence: fmt.Sprintf("%s: %q by %s", link(&w), w.Title, strings.Join(w.Authors, ", "))}, true
}

func inventedDOI(c checkedRef) (Finding, bool) {
	if c.doiExists == nil || *c.doiExists {
		return Finding{}, false
	}
	return Finding{Code: RefFabricated, Severity: Error, Reason: "no registration agency issued the entry's DOI", Evidence: "https://doi.org/" + c.ref.DOI}, true
}

// inventedNumber is a finding when the registry that gives the entry's number
// out has no record of it, which is known only when every lookup answered.
func inventedNumber(c checkedRef) (Finding, bool) {
	if c.res.Status != resolve.NotFound || c.ref.DOI != "" {
		return Finding{}, false
	}
	if c.ref.ArXiv != "" {
		return Finding{Code: RefFabricated, Severity: Error, Reason: "arXiv has no paper with the entry's id", Evidence: resolve.ArXivPDF + c.ref.ArXiv}, true
	}
	if c.noPubMed {
		return Finding{Code: RefFabricated, Severity: Error, Reason: "PubMed has no record with the entry's number", Evidence: c.ref.URL}, true
	}
	return Finding{}, false
}

// nearRecord is a finding when a lookup returned the work the entry means, with
// a detail that differs.
func nearRecord(c checkedRef) (Finding, bool) {
	for _, find := range []func(refs.Reference, []resolve.Work) *resolve.Work{resolve.Closest, resolve.Placed, resolve.Titled, resolve.NearlyTitled} {
		if f, ok := details(c.ref, find(c.ref, c.seen)); ok {
			return f, true
		}
	}
	return Finding{}, false
}

// samePeople is a finding when no lookup has the entry's title and its authors
// have one paper at its conference that year, under another.
func samePeople(c checkedRef) (Finding, bool) {
	w := resolve.SamePeople(c.ref, c.seen)
	if w == nil || c.res.Status != resolve.NotFound {
		return Finding{}, false
	}
	return Finding{Code: RefDetails, Severity: Warn, Reason: "no lookup has the entry's title; the same authors have another paper at that conference that year", Evidence: fmt.Sprintf("%s: %q by %s", link(w), w.Title, strings.Join(w.Authors, ", "))}, true
}

func lackedByJournal(c checkedRef) (Finding, bool) {
	if c.missing == nil {
		return Finding{}, false
	}
	return notInJournal(c.missing), true
}

// lackedByArXiv is a finding when an entry says it is on arXiv and arXiv, which
// answered, has no such title.
func lackedByArXiv(c checkedRef) (Finding, bool) {
	if c.res.Status != resolve.NotFound || !c.askedArXiv || !resolve.NotOnArXiv(c.ref, c.seen) {
		return Finding{}, false
	}
	return Finding{Code: RefNotInJournal, Severity: Warn, Reason: "arXiv, where the entry says the work is, has none with its title", Evidence: "export.arxiv.org"}, true
}

func deadLink(c checkedRef) (Finding, bool) {
	if !c.gone {
		return Finding{}, false
	}
	return Finding{Code: RefDetails, Severity: Warn, Reason: "the page the entry links does not exist, and no lookup has a record of the entry", Evidence: c.ref.URL}, true
}

func notInJournal(m *resolve.Holding) Finding {
	f := Finding{Code: RefNotInJournal, Severity: Warn, Reason: "the journal the entry names has no work with its title from that year or the years beside it",
		Evidence: fmt.Sprintf("crossref: %d works of %s from %d", m.Works, m.Journal, m.Year)}
	if m.Conference {
		f.Reason, f.Evidence = "the conference the entry names has no paper with its title that year", fmt.Sprintf("crossref: papers of %s %d were found, and none has it", m.Journal, m.Year)
	}
	if m.Page != "" {
		return notListed(f, m)
	}
	if m.Volume > 0 {
		f.Reason = "the journal the entry names was at another volume that year"
		if m.VolumeYear > m.Year {
			f.Reason = "the journal the entry names was still in a lower volume years later"
		}
		if m.VolumeYear < m.Year {
			f.Reason = "the journal the entry names was already in a higher volume years before"
		}
		f.Evidence = fmt.Sprintf("crossref: volume %d of %s is from %d", m.Volume, m.Journal, m.VolumeYear)
	}
	return f
}

// notListed words what the venue's own list of its papers says against an entry.
func notListed(f Finding, m *resolve.Holding) Finding {
	f.Reason = fmt.Sprintf("%s does not list a paper with the entry's title for %d", m.Journal, m.Year)
	f.Evidence = fmt.Sprintf("%s: %d papers", m.Page, m.Works)
	if m.Volume > 0 {
		f.Reason = fmt.Sprintf("%s was at volume %d in %d, not at the entry's", m.Journal, m.Volume, m.Year)
		f.Evidence = m.Page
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
