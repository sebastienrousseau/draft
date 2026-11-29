// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/internal/pdf"
	"github.com/sebastienrousseau/draft/provenance"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/bibtex"
	"github.com/sebastienrousseau/draft/refs/resolve"
	"github.com/sebastienrousseau/draft/refs/support"
)

// The writer may credit a claim only to a reference the claim's own quote
// cites, and only once that reference is known to name a real work. So a
// citation in the article traces to a verified quote that makes it and to
// the record that resolved it: the writer is given the marker, never the
// choice.

// citeState is a job's reference lists and the references its verified
// claims cite.
type citeState struct {
	lists []sourceList
	// cited are the references the verified claims cite, in the order first
	// cited, and byID the same by ID.
	cited []*citedRef
	byID  map[string]*citedRef
	// given are the citable references the writer was shown, and citing
	// the claims shown with each, which the support check reads.
	given  map[string]bool
	citing map[string][]string
	// lookups are the sources references are resolved against, built
	// once a run, and fetchers their HTTP clients by source, shared so a
	// full-text request keeps to the same source's rate.
	lookups  []resolve.Lookup
	built    bool
	fetchers map[string]*resolve.Fetcher
}

// sourceList is the reference list of one source, as read.
type sourceList struct {
	name, dir, text string
	bibFiles        []string
}

// citedRef is a reference a verified claim cites and what resolving it found.
type citedRef struct {
	ref     refs.Reference
	res     resolve.Resolution
	citable bool
	// support is what the support check found, when it ran.
	support support.Result
	// label is the citation's text in author-year style ("Lu et al.,
	// 2024a"), set when the article is rendered in it.
	label string
}

// keepList keeps a source's reference list for linking once claims verify.
func (c *citeState) keepList(src string, doc pdf.Document) {
	if doc.References == "" && len(doc.BibFiles) == 0 {
		return
	}
	c.lists = append(c.lists, sourceList{name: filepath.Base(src), dir: filepath.Dir(src), text: doc.References, bibFiles: doc.BibFiles})
}

// resolveBudget bounds the time a run spends resolving references, so a
// slow or unreachable source delays a draft by minutes, not hours. A
// reference not reached in time is unavailable, never assumed valid.
const resolveBudget = 5 * time.Minute

// maxBibBytes bounds a .bib file read beside a LaTeX source.
const maxBibBytes = 8 << 20

// linkCitations sets each record's Cites to the references its quote cites
// that the writer may cite, resolving them first. Records are changed in
// place.
func (r *Runner) linkCitations(ctx context.Context, records []claims.Record) {
	lists := r.parseLists()
	if len(lists) == 0 {
		return
	}
	c := &r.citations
	c.byID = map[string]*citedRef{}
	cites := make([][]string, len(records))
	for i, rec := range records {
		list := lists[sourceOf(rec.Section)]
		cites[i] = refs.Cited(rec.SourceQuote, list)
		for _, id := range cites[i] {
			c.note(id, list)
		}
	}
	r.resolveCited(ctx)
	for i := range records {
		records[i].Cites = c.citable(cites[i])
	}
	r.reportReferences(lists)
}

// sourceOf is the source file a section label names: "paper.pdf section 3"
// is "paper.pdf".
func sourceOf(label string) string { return claims.SourceOf(label) }

func (c *citeState) note(id string, list []refs.Reference) {
	if c.byID[id] != nil {
		return
	}
	for _, ref := range list {
		if ref.ID == id {
			cr := &citedRef{ref: ref}
			c.cited = append(c.cited, cr)
			c.byID[id] = cr
			return
		}
	}
}

// citable is ids without those the writer may not cite, space-separated.
func (c *citeState) citable(ids []string) string {
	var keep []string
	for _, id := range ids {
		if cr := c.byID[id]; cr != nil && cr.citable {
			keep = append(keep, id)
		}
	}
	return strings.Join(keep, " ")
}

// parseLists reads each source's list, and the .bib files a LaTeX source
// names beside it, keyed by source name.
func (r *Runner) parseLists() map[string][]refs.Reference {
	out := map[string][]refs.Reference{}
	for _, l := range r.citations.lists {
		list := refs.Parse(l.text, l.name)
		for _, b := range l.bibFiles {
			list = append(list, r.readBib(filepath.Join(l.dir, b+".bib"), l.name)...)
		}
		if len(list) > 0 {
			out[l.name] = append(out[l.name], list...)
		}
	}
	return out
}

func (r *Runner) readBib(path, source string) []refs.Reference {
	entries, _, err := loadBib(path)
	if err != nil {
		r.warn(fmt.Sprintf("could not read %s: %v", filepath.Base(path), err))
	}
	return refs.FromBibTeX(entries, source)
}

// loadBib reads and parses a BibTeX file, keeping the entries before any
// error, and returns its bytes for the digest a match carries.
func loadBib(path string) ([]bibtex.Entry, []byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, maxBibBytes))
	if err != nil {
		return nil, nil, err
	}
	entries, err := bibtex.Parse(string(data))
	return entries, data, err
}

// resolveCited resolves every cited reference and decides which may be cited:
// a resolved one always; one nobody could check only when the user allows.
// A reference looked up and not found, or matching two works, never is.
func (r *Runner) resolveCited(ctx context.Context) {
	res := r.resolver(ctx)
	if res != nil && len(r.citations.cited) > 0 {
		r.log(fmt.Sprintf("checking %d cited reference(s)", len(r.citations.cited)))
	}
	ctx, cancel := context.WithTimeout(ctx, resolveBudget)
	defer cancel()
	if res != nil {
		r.completeCited(ctx)
	}
	for _, cr := range r.citations.cited {
		cr.res = res.Resolve(ctx, cr.ref)
		unknown := cr.res.Status == resolve.Unchecked || cr.res.Status == resolve.Unavailable
		cr.citable = cr.res.Status == resolve.Resolved || (r.cfg.References.AllowUnchecked && unknown)
	}
}

// resolver is the lookups the configuration asks for, or nil for none.
func (r *Runner) resolver(ctx context.Context) *resolve.Resolver {
	lookups := r.activeLookups(ctx)
	if len(lookups) == 0 {
		return nil
	}
	return &resolve.Resolver{Lookups: lookups}
}

// activeLookups are the lookups a run resolves against, built on first
// use: the user's .bib and Zotero library first, which send nothing, then,
// with --resolve-refs, arXiv by id, Crossref, OpenAlex and, given a key,
// Semantic Scholar, each at its published rate.
func (r *Runner) activeLookups(ctx context.Context) []resolve.Lookup {
	if r.refLookups != nil {
		return r.refLookups
	}
	c := &r.citations
	if !c.built {
		c.built = true
		c.lookups = append(r.localLookups(ctx), r.onlineLookups()...)
	}
	return c.lookups
}

func (r *Runner) localLookups(ctx context.Context) []resolve.Lookup {
	var lookups []resolve.Lookup
	if p := r.cfg.References.BibPath; p != "" {
		entries, data, err := loadBib(p)
		if err != nil {
			r.warn(fmt.Sprintf("--bib: %v", err))
		}
		lookups = append(lookups, &resolve.BibFile{Records: refs.FromBibTeX(entries, filepath.Base(p)), Body: data})
	}
	if d := r.cfg.References.ZoteroDir; d != "" {
		lib, err := resolve.Zotero(ctx, d)
		if err != nil {
			r.warn(fmt.Sprintf("--zotero: %v", err))
		} else {
			lookups = append(lookups, lib)
		}
	}
	return lookups
}

func (r *Runner) onlineLookups() []resolve.Lookup {
	rc := r.cfg.References
	if !rc.Resolve {
		return nil
	}
	lookups := []resolve.Lookup{
		&resolve.ArXiv{Fetcher: r.fetcher("arxiv", 3*time.Second, nil)},
		&resolve.Crossref{Fetcher: r.fetcher("crossref", time.Second, nil), Mailto: rc.CrossrefMailto},
		&resolve.OpenAlex{Fetcher: r.fetcher("openalex", 200*time.Millisecond, nil)},
	}
	if rc.SemanticScholarKey != "" {
		lookups = append(lookups, &resolve.SemanticScholar{
			Fetcher: r.fetcher("semanticscholar", 1100*time.Millisecond, map[string]string{"x-api-key": rc.SemanticScholarKey})})
	}
	return lookups
}

// fetcher is the run's HTTP client for one source, made on first use.
func (r *Runner) fetcher(name string, interval time.Duration, header map[string]string) *resolve.Fetcher {
	c := &r.citations
	if f := c.fetchers[name]; f != nil {
		return f
	}
	if c.fetchers == nil {
		c.fetchers = map[string]*resolve.Fetcher{}
	}
	f := &resolve.Fetcher{Client: r.refClient, UserAgent: "draft/" + r.cfg.Version, Interval: interval, Cache: r.cache, Header: header}
	c.fetchers[name] = f
	return f
}

// reportReferences says what the run found, and names every cited
// reference the article may not cite, so a reader of the log knows why a
// claim went uncredited.
func (r *Runner) reportReferences(lists map[string][]refs.Reference) {
	total := 0
	for _, l := range lists {
		total += len(l)
	}
	counts := map[string]int{}
	for _, cr := range r.citations.cited {
		counts[cr.res.Status]++
	}
	r.log(fmt.Sprintf("references: %d listed, %d cited by verified claims", total, len(r.citations.cited)))
	if counts[resolve.Unchecked] == len(r.citations.cited) {
		if len(r.citations.cited) > 0 {
			r.log("cited references are unchecked; --resolve-refs or --bib lets the article cite them")
		}
		return
	}
	r.log(fmt.Sprintf("references: %d resolved, %d not found, %d ambiguous, %d unavailable",
		counts[resolve.Resolved], counts[resolve.NotFound], counts[resolve.Ambiguous], counts[resolve.Unavailable]))
	for _, cr := range r.citations.cited {
		if cr.res.Status != resolve.Resolved {
			r.warn(fmt.Sprintf("reference %s: %s", strings.ReplaceAll(cr.res.Status, "_", " "), clipText(cr.ref.Raw, 120)))
		}
	}
}

func clipText(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := n
	for cut > 0 && !utf8Start(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}

func utf8Start(b byte) bool { return b&0xC0 != 0x80 }

// writerText is the ledger every writing prompt carries: the claims, then
// what each reference the shown claims may cite names.
func (r *Runner) writerText(records []claims.Record) string {
	return r.promptLedger(records) + r.referencesBlock(writerLedger(records))
}

// referencesBlock lists the references the shown claims may cite, and
// records them as given, so a marker for any other is refused.
func (r *Runner) referencesBlock(shown []claims.Record) string {
	var b strings.Builder
	given := map[string]bool{}
	citing := map[string][]string{}
	for _, rec := range shown {
		for _, id := range strings.Fields(rec.Cites) {
			cr := r.citations.byID[id]
			if cr == nil {
				continue
			}
			citing[id] = append(citing[id], rec.Claim)
			if given[id] {
				continue
			}
			given[id] = true
			fmt.Fprintf(&b, "[%s] %s\n", id, cr.describe())
		}
	}
	r.citations.given, r.citations.citing = given, citing
	if len(given) == 0 {
		return ""
	}
	return "\n\nREFERENCES (what each marker names; not a source of facts)\n" + b.String()
}

// describe names a reference for the writer: its record when resolved,
// else the entry as the source gives it.
func (cr *citedRef) describe() string {
	w := cr.res.Work
	if w == nil {
		return clipText(cr.ref.Raw, 300)
	}
	return strings.TrimSpace(fmt.Sprintf("%s (%d). %s.", authorList(w.Authors), w.Year, plainTitle(w.Title)))
}

var (
	// citeMarker is the marker the writer cites a reference with.
	citeMarker = regexp.MustCompile(`\[(r[0-9a-f]{10})\]`)
	// markerWithSpace is a marker and the space before it, as stripped for
	// the checks that read the article as prose.
	markerWithSpace = regexp.MustCompile(` ?\[r[0-9a-f]{10}\]`)
	// referencesHeading is a reference list the writer wrote itself.
	referencesHeading = regexp.MustCompile(`(?im)^#{1,6}\s*(?:references|bibliography|works cited|sources)\s*$`)
	// renderedMarker is a numbered citation as rendered.
	renderedMarker = regexp.MustCompile(`\[(\d{1,3})\]`)
	htmlTag        = regexp.MustCompile(`<[^>]{1,200}>`)
)

// stripCitations is the article without its markers, as the style and
// faithfulness checks read it: a marker's hex digits are not numbers.
func stripCitations(md string) string {
	return markerWithSpace.ReplaceAllString(md, "")
}

// checkCitations reports what is wrong with the article's citations: a
// marker for a reference the writer was not given, and, when it was given
// some, any citation or reference list it wrote itself.
func (r *Runner) checkCitations(md string) []string {
	var errs []string
	seen := map[string]bool{}
	add := func(e string) {
		if !seen[e] {
			seen[e] = true
			errs = append(errs, e)
		}
	}
	for _, m := range citeMarker.FindAllStringSubmatch(md, -1) {
		if !r.citations.given[m[1]] {
			add(fmt.Sprintf("the article cites [%s], which no CLAIM's CITES gives: use only the markers CITES lists", m[1]))
		}
	}
	if len(r.citations.given) == 0 {
		return errs
	}
	errs = append(errs, r.tooFewCitations(md)...)
	plain := stripCitations(md)
	for _, m := range refs.Markers(plain) {
		add(fmt.Sprintf("the article writes its own citation %q: cite only with the markers CITES gives", m.Text))
	}
	if referencesHeading.MatchString(plain) {
		add("the article carries its own reference list: leave it out; one is added from the verified references")
	}
	return errs
}

// manifestReferences are the cited references as the manifest records them.
func manifestReferences(cited []*citedRef) []provenance.CitedReference {
	var out []provenance.CitedReference
	for _, cr := range cited {
		mr := provenance.CitedReference{ID: cr.ref.ID, Status: cr.res.Status, Resolver: cr.res.Resolver, Digest: cr.res.Digest}
		if w := cr.res.Work; w != nil {
			mr.Title, mr.DOI, mr.ArXiv, mr.URL = plainTitle(w.Title), w.DOI, w.ArXiv, w.URL
		}
		out = append(out, mr)
	}
	return out
}

// tooFewCitations holds a skeleton that cites (related-work) to its
// minimum, or to every reference the writer was given when there are
// fewer.
func (r *Runner) tooFewCitations(md string) []string {
	want := min(r.cfg.Skeleton.MinCitations, len(r.citations.given))
	cited := map[string]bool{}
	for _, m := range citeMarker.FindAllStringSubmatch(md, -1) {
		if r.citations.given[m[1]] {
			cited[m[1]] = true
		}
	}
	if len(cited) >= want {
		return nil
	}
	return []string{fmt.Sprintf("the %s skeleton cites the works it describes: cite at least %d of the works CITES gives, not %d", r.cfg.Skeleton.Name, want, len(cited))}
}
