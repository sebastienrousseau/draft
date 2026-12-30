// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package check verifies a manuscript draft did not write: that its
// references name real works, its citations point at entries, and the works
// it cites say what it cites them for.
//
// Every finding comes from a fixed rule over the manuscript's own text and
// what the lookups return; a model is asked only to propose a quote for the
// support check, and the quote is then held to the verbatim gate
// (refs/support). A reference no lookup could ask about is never reported as
// clean: Report.Unavailable says the check is incomplete.
package check

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/sebastienrousseau/draft/internal/pdf"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
)

// Schema names the report format, a stable contract (docs/check-report.md).
const Schema = "draft.check-report/v1"

// The severities a finding can have.
const (
	Error = "error"
	Warn  = "warn"
)

// The finding codes. Each is documented with its rule in docs/check-report.md.
const (
	RefFabricated   = "REF-FABRICATED"
	RefMismatch     = "REF-MISMATCH"
	RefDetails      = "REF-DETAILS"
	RefNotInJournal = "REF-NOT-IN-JOURNAL"
	RefAmbiguous    = "REF-AMBIGUOUS"
	RefRetracted    = "REF-RETRACTED"
	RefUnverifiable = "REF-UNVERIFIABLE"
	RefUncited      = "REF-UNCITED"
	CiteDangling    = "CITE-DANGLING"
	CiteUnsupported = "CITE-UNSUPPORTED"
	CiteWeak        = "CITE-WEAK"
	NumUnsourced    = "NUM-UNSOURCED"
	HedgeUpgrade    = "HEDGE-UPGRADE"
	QuoteUnsourced  = "QUOTE-UNSOURCED"
	Injection       = "INJECTION"
)

// Finding is one thing wrong with the manuscript.
type Finding struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
	// Line is the line of the extracted text the finding is on, from 1; 0
	// when it concerns the reference list as a whole.
	Line int `json:"line,omitempty"`
	// Page is the page that line is on, from 1, for a manuscript whose text
	// marks its pages (pdftotext's form feeds); 0 when it does not.
	Page     int    `json:"page,omitempty"`
	Sentence string `json:"sentence,omitempty"`
	// Reference is the entry concerned, as the list gives it.
	Reference string `json:"reference,omitempty"`
	Reason    string `json:"reason"`
	// Evidence is what the finding rests on: a record's address, a quote.
	Evidence string `json:"evidence,omitempty"`
}

// Summary counts what was checked.
type Summary struct {
	References  int `json:"references"`
	Cited       int `json:"cited"`
	Resolved    int `json:"resolved"`
	Unavailable int `json:"unavailable"`
	Unchecked   int `json:"unchecked"`
	Supported   int `json:"supported"`
	Errors      int `json:"errors"`
	Warnings    int `json:"warnings"`
}

// Report is the outcome of checking one manuscript.
type Report struct {
	Schema    string    `json:"schema"`
	Source    string    `json:"source"`
	Generator string    `json:"generator"`
	Summary   Summary   `json:"summary"`
	Findings  []Finding `json:"findings"`
	// Unavailable is set when a lookup could not be asked about some
	// reference and the check was not run offline: the report is then
	// incomplete, and is never clean.
	Unavailable bool `json:"unavailable"`
	// Notes say what was not checked and why.
	Notes []string `json:"notes,omitempty"`
}

// Supporter proposes a quote from a cited work's passages for a claim, as
// the support check asks (prompt.Support); refs/support decides the answer.
type Supporter interface {
	Support(ctx context.Context, claim string, passages []string) (string, error)
}

// Texts gives what can be read of a cited work, and how much of it: its
// full text, its abstract, or nothing (refs/support tiers).
type Texts interface {
	Text(ctx context.Context, ref refs.Reference, work *resolve.Work) (text, tier string)
}

// Options are what the check may use.
type Options struct {
	// Lookups resolve the references. None means every reference is
	// unchecked.
	Lookups []resolve.Lookup
	// Offline says the lookups are local only, so a reference they do not
	// know is unchecked, not unavailable.
	Offline bool
	// Bib is a bibliography the author vouches for; its entries join the
	// manuscript's own list for citation markers.
	Bib []refs.Reference
	// Supporter and Texts run the support check; without both it is not run.
	Supporter Supporter
	Texts     Texts
	// DOIExists asks the DOI system about a DOI no lookup knows, so a
	// DataCite DOI is not reported as made up. Without it such a DOI is
	// unverifiable.
	DOIExists DOIChecker
	// MissingFrom asks whether the journal an entry names lacks it, for an
	// entry without an identifier that no lookup knows. Without it such an
	// entry is unverifiable.
	MissingFrom JournalChecker
	// Contents asks the same of the venue's own list of its papers, for an
	// entry without an identifier (resolve.Contents.MissingFrom). known is
	// false when the venue has none.
	Contents func(ctx context.Context, ref refs.Reference) (missing *resolve.Holding, known bool, err error)
	// LinkGone asks whether the page an entry links is missing, for an entry
	// no lookup knows (resolve.Page.Gone). Without it links are not followed.
	LinkGone func(ctx context.Context, ref refs.Reference) bool
	// Data is the text of a data file every stated number must appear in.
	Data string
	// Hidden finds what the manuscript's pages hold and do not show. Nil for a
	// format that has no pages to draw.
	Hidden func(ctx context.Context) ([]pdf.Hidden, error)
	// DrawnList reads the manuscript's reference list in the order its pages
	// were drawn; see pdf.DrawnList. Nil for a format that has no pages.
	DrawnList func(ctx context.Context) string
	// Generator names the program, for the report.
	Generator string
}

// fullerList is the reference list of the reading that holds more of it.
func (o Options) fullerList(ctx context.Context, list string) string {
	if o.DrawnList == nil {
		return list
	}
	return refs.Fuller(list, o.DrawnList(ctx))
}

// Check checks a manuscript's extracted text.
func Check(ctx context.Context, name, text string, opts Options) Report {
	rep := Report{Schema: Schema, Source: name, Generator: opts.Generator, Findings: []Finding{}}
	rep.add(injections(text)...)
	rep.addHidden(ctx, opts.Hidden)
	doc := pdf.SplitDocument(name, text)
	entries := opts.fullerList(ctx, doc.References)
	list := append(refs.Parse(entries, name), opts.Bib...)
	rep.Summary.References = len(list)
	if len(list) == 0 {
		rep.Notes = append(rep.Notes, "no reference list was found")
	}
	body := bodyLines(text, doc, entries)
	read := withMarks(body)
	cites := citations(read, list)
	rep.add(danglingCitations(read, list)...)
	rep.addUncited(list, read, name)
	checked := resolveAll(ctx, list, opts)
	rep.add(referenceFindings(checked)...)
	rep.count(checked)
	if opts.Supporter != nil && opts.Texts != nil {
		fs, supported := supportFindings(ctx, cites, checked, opts)
		rep.add(fs...)
		rep.Summary.Supported = supported
	} else {
		rep.Notes = append(rep.Notes, "support not checked: no model or no source of cited texts")
	}
	rep.add(numberFindings(body, opts.Data)...)
	rep.Unavailable = rep.Summary.Unavailable > 0 && !opts.Offline
	rep.paginate(text)
	rep.finish()
	return rep
}

// addUncited counts the entries that are cited and reports the others. When no citation at all was
// read, that says more about the reading than about the paper; and a
// superscript is easily lost, so a paper that cites that way gets a count.
func (rep *Report) addUncited(list []refs.Reference, body []marked, name string) {
	raised := superscripts(body, list)
	seen := citedIn(body, list, raised)
	rep.Summary.Cited = len(seen)
	missing := uncited(list, seen, name)
	switch {
	case raised != nil:
		note := "the citations are superscript numbers: they show which entries are cited, not which sentence cites them"
		if len(missing) > 0 {
			note += fmt.Sprintf("; no number was found for %d of %d entries, which may be uncited or lost in the reading", len(missing), len(list))
		}
		rep.Notes = append(rep.Notes, note)
	case len(list) > 0 && len(seen) == 0:
		rep.Notes = append(rep.Notes, "no citation of a listed entry was recognised, so entries nobody cites are not reported")
	default:
		rep.add(missing...)
	}
}

// addHidden looks for hidden text, and says so when it could not.
func (rep *Report) addHidden(ctx context.Context, find func(context.Context) ([]pdf.Hidden, error)) {
	if find == nil {
		return
	}
	hidden, err := find(ctx)
	if err != nil {
		rep.Notes = append(rep.Notes, "hidden text not looked for: "+err.Error())
	}
	rep.add(hiddenFindings(hidden)...)
}

func (rep *Report) add(fs ...Finding) { rep.Findings = append(rep.Findings, fs...) }

// paginate gives each finding on a line the page that line is on.
func (rep *Report) paginate(text string) {
	pages := linePages(text)
	if pages == nil {
		return
	}
	for i, f := range rep.Findings {
		if f.Line > 0 && f.Line <= len(pages) {
			rep.Findings[i].Page = pages[f.Line-1]
		}
	}
}

// linePages is the page each line of text is on, or nil for a text with no
// form feeds. pdftotext puts the feed that ends a page at the start of the
// next page's first line, so a feed counts from the line it is on.
func linePages(text string) []int {
	if !strings.Contains(text, "\f") {
		return nil
	}
	lines := strings.Split(text, "\n")
	pages := make([]int, len(lines))
	page := 1
	for i, l := range lines {
		page += strings.Count(l, "\f")
		pages[i] = page
	}
	return pages
}

// finish orders the findings, errors first then by line, and counts them.
func (rep *Report) finish() {
	sort.SliceStable(rep.Findings, func(i, j int) bool {
		a, b := rep.Findings[i], rep.Findings[j]
		if a.Severity != b.Severity {
			return a.Severity == Error
		}
		return a.Line < b.Line
	})
	for _, f := range rep.Findings {
		if f.Severity == Error {
			rep.Summary.Errors++
		} else {
			rep.Summary.Warnings++
		}
	}
}

func (rep *Report) count(checked []checkedRef) {
	for _, c := range checked {
		switch c.res.Status {
		case resolve.Resolved:
			rep.Summary.Resolved++
		case resolve.Unavailable:
			rep.Summary.Unavailable++
			rep.Notes = append(rep.Notes, fmt.Sprintf("reference %q not checked: %s", clip(c.ref.Raw, 120), strings.Join(c.res.Failures, "; ")))
		case resolve.Unchecked:
			rep.Summary.Unchecked++
		}
	}
}
