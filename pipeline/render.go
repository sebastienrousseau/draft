// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"fmt"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/provenance"
	"github.com/sebastienrousseau/draft/refs/resolve"
	"github.com/sebastienrousseau/draft/rules"
)

// referencesTitle heads the list renderCitations adds.
const referencesTitle = provenance.ReferencesHeading

// renderCitations renders the article's markers in the house style and
// adds the list they point at, written from the resolved records, never by
// the model. It returns the references in list order.
func (r *Runner) renderCitations(md string) (string, []*citedRef) {
	if r.cfg.Style.CitationStyle == rules.CitationAuthorYear {
		return r.renderAuthorYear(md)
	}
	return r.renderNumbered(md)
}

// renderNumbered numbers the markers in the order they first appear.
func (r *Runner) renderNumbered(md string) (string, []*citedRef) {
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
	if cited[0].label != "" {
		return attributeAuthorYear(saved, records, cited)
	}
	att := provenance.AttributeCited(saved, records)
	for _, s := range att.Sentences {
		for _, m := range renderedMarker.FindAllStringSubmatch(s.Text, -1) {
			if n := atoiSmall(m[1]); n >= 1 && n <= len(cited) {
				att.Citations = append(att.Citations, provenance.Citation{Sentence: s.Index, Marker: m[0], Ref: cited[n-1].ref.ID, Support: cited[n-1].supportRecord()})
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
