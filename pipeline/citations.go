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
	// given are the citable references the writer was shown.
	given map[string]bool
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
func sourceOf(label string) string {
	if i := strings.LastIndex(label, " section "); i >= 0 {
		return label[:i]
	}
	return label
}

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
	res := r.resolver()
	if res != nil && len(r.citations.cited) > 0 {
		r.log(fmt.Sprintf("checking %d cited reference(s)", len(r.citations.cited)))
	}
	ctx, cancel := context.WithTimeout(ctx, resolveBudget)
	defer cancel()
	for _, cr := range r.citations.cited {
		cr.res = res.Resolve(ctx, cr.ref)
		unknown := cr.res.Status == resolve.Unchecked || cr.res.Status == resolve.Unavailable
		cr.citable = cr.res.Status == resolve.Resolved || (r.cfg.References.AllowUnchecked && unknown)
	}
}

// resolver is the lookups the configuration asks for, or nil for none: the
// user's .bib first, then arXiv by id and Crossref, at each one's published
// rate. Nothing is sent anywhere without --resolve-refs.
func (r *Runner) resolver() *resolve.Resolver {
	if r.refLookups != nil {
		return &resolve.Resolver{Lookups: r.refLookups}
	}
	var lookups []resolve.Lookup
	if p := r.cfg.References.BibPath; p != "" {
		entries, data, err := loadBib(p)
		if err != nil {
			r.warn(fmt.Sprintf("--bib: %v", err))
		}
		lookups = append(lookups, &resolve.BibFile{Records: refs.FromBibTeX(entries, filepath.Base(p)), Body: data})
	}
	if r.cfg.References.Resolve {
		agent := "draft/" + r.cfg.Version
		lookups = append(lookups,
			&resolve.ArXiv{Fetcher: &resolve.Fetcher{UserAgent: agent, Interval: 3 * time.Second, Cache: r.cache}},
			&resolve.Crossref{Fetcher: &resolve.Fetcher{UserAgent: agent, Interval: time.Second, Cache: r.cache}, Mailto: r.cfg.References.CrossrefMailto})
	}
	if len(lookups) == 0 {
		return nil
	}
	return &resolve.Resolver{Lookups: lookups}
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
	return promptLedger(records) + r.referencesBlock(writerLedger(records))
}

// referencesBlock lists the references the shown claims may cite, and
// records them as given, so a marker for any other is refused.
func (r *Runner) referencesBlock(shown []claims.Record) string {
	var b strings.Builder
	given := map[string]bool{}
	for _, rec := range shown {
		for _, id := range strings.Fields(rec.Cites) {
			cr := r.citations.byID[id]
			if given[id] || cr == nil {
				continue
			}
			given[id] = true
			fmt.Fprintf(&b, "[%s] %s\n", id, cr.describe())
		}
	}
	r.citations.given = given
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
	plain := stripCitations(md)
	for _, m := range refs.Markers(plain) {
		add(fmt.Sprintf("the article writes its own citation %q: cite only with the markers CITES gives", m.Text))
	}
	if referencesHeading.MatchString(plain) {
		add("the article carries its own reference list: leave it out; one is added from the verified references")
	}
	return errs
}

// referencesTitle heads the list renderCitations adds.
const referencesTitle = provenance.ReferencesHeading

// renderCitations numbers the article's markers in the order they first
// appear and adds the list they point at, written from the resolved
// records, never by the model. It returns the references in list order.
func (r *Runner) renderCitations(md string) (string, []*citedRef) {
	var used []*citedRef
	number := map[string]int{}
	body := citeMarker.ReplaceAllStringFunc(md, func(m string) string {
		id := m[1 : len(m)-1]
		cr := r.citations.byID[id]
		if cr == nil || !r.citations.given[id] {
			return m // refused by checkCitations before the article is saved
		}
		if number[id] == 0 {
			used = append(used, cr)
			number[id] = len(used)
		}
		return fmt.Sprintf("[%d]", number[id])
	})
	if len(used) == 0 {
		return md, nil
	}
	var b strings.Builder
	b.WriteString(strings.TrimRight(body, "\n") + "\n\n" + referencesTitle + "\n\n")
	for i, cr := range used {
		fmt.Fprintf(&b, "%d. %s\n", i+1, cr.entry())
	}
	return strings.TrimRight(b.String(), "\n"), used
}

// entry is a reference as the list renders it: authors, year, title and
// venue from the resolved record with a link to it, or the source's own
// entry, marked unchecked, when the user allowed citing one.
func (cr *citedRef) entry() string {
	w := cr.res.Work
	if w == nil {
		return clipText(cr.ref.Raw, 400) + " (not checked)"
	}
	parts := []string{fmt.Sprintf("%s (%d). %s.", authorList(w.Authors), w.Year, plainTitle(w.Title))}
	if v := plainTitle(w.Venue); v != "" {
		parts = append(parts, "*"+v+"*.")
	}
	if link := workLink(w); link != "" {
		parts = append(parts, "<"+link+">")
	}
	return strings.Join(parts, " ")
}

// authorList is up to three family names, then "et al.".
func authorList(authors []string) string {
	switch {
	case len(authors) == 0:
		return "Anonymous"
	case len(authors) > 3:
		return strings.Join(authors[:3], ", ") + " et al."
	}
	return strings.Join(authors, ", ")
}

// plainTitle drops the markup records carry in titles ("<i>", "<scp>") and
// folds whitespace, so a title cannot put HTML into the article.
func plainTitle(s string) string {
	return strings.Join(strings.Fields(htmlTag.ReplaceAllString(s, "")), " ")
}

func workLink(w *resolve.Work) string {
	switch {
	case w.DOI != "":
		return "https://doi.org/" + w.DOI
	case w.ArXiv != "":
		return "https://arxiv.org/abs/" + w.ArXiv
	}
	return w.URL
}

// attribute maps the saved article's sentences to claims and, when it
// cites references, its citations to the references they name.
func attribute(saved string, records []claims.Record, cited []*citedRef) provenance.Attribution {
	if len(cited) == 0 {
		return provenance.Attribute(saved, records)
	}
	att := provenance.AttributeCited(saved, records)
	for _, s := range att.Sentences {
		for _, m := range renderedMarker.FindAllStringSubmatch(s.Text, -1) {
			if n := atoiSmall(m[1]); n >= 1 && n <= len(cited) {
				att.Citations = append(att.Citations, provenance.Citation{Sentence: s.Index, Marker: m[0], Ref: cited[n-1].ref.ID})
			}
		}
	}
	return att
}

func atoiSmall(s string) int {
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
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
