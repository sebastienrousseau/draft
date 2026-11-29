// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"regexp"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
)

// Citation links one sentence of the article to a reference it cites.
type Citation struct {
	// Sentence is the index of the citing sentence in Attribution.Sentences.
	Sentence int `json:"sentence"`
	// Marker is the citation as the article writes it: "[2]".
	Marker string `json:"marker"`
	// Ref is the cited reference's ID (refs.EntryID of its entry).
	Ref string `json:"ref"`
	// Support is what the support check found for the reference, when it
	// ran: the verdict, how much of the work was read, the verified quote,
	// and the digest of the text it was read from (see refs/support).
	Support *CitationSupport `json:"support,omitempty"`
}

// CitationSupport is the support check's finding for one citation.
type CitationSupport struct {
	Verdict string `json:"verdict"`
	Tier    string `json:"tier"`
	Claim   string `json:"claim,omitempty"`
	Quote   string `json:"quote,omitempty"`
	Digest  string `json:"digest,omitempty"`
}

// CitedReference is a work the article cites, as the manifest records it:
// which entry, which work it resolved to, by which source, and the digest
// of the record that source returned.
type CitedReference struct {
	ID       string `json:"id"`
	Title    string `json:"title,omitempty"`
	DOI      string `json:"doi,omitempty"`
	ArXiv    string `json:"arxiv,omitempty"`
	URL      string `json:"url,omitempty"`
	Status   string `json:"status"`
	Resolver string `json:"resolver,omitempty"`
	Digest   string `json:"digest,omitempty"`
}

// ReferencesHeading heads the reference list draft adds to an article
// whose citations it rendered.
const ReferencesHeading = "## References"

// renderedMarker is a citation as draft renders one: "[2]".
var renderedMarker = regexp.MustCompile(`\[\d{1,3}\]`)

// AttributeCited is Attribute for an article whose citations draft
// rendered. The reference list it added at the end is not the article's
// prose, and a citation's number is not a figure the article states, so
// neither is attributed or checked as one. Offsets still index body.
func AttributeCited(body string, records []claims.Record) Attribution {
	return attribute(body, records, renderedMarker)
}

// AttributeCitedAs is AttributeCited for citations draft rendered in
// author-year style. labels are the citations' texts as rendered inside
// the parentheses ("Lu et al., 2024a"), and a parenthesis of them, alone or
// separated by "; ", is a citation, so its year is not read as a figure
// the article states.
func AttributeCitedAs(body string, records []claims.Record, labels []string) Attribution {
	return attribute(body, records, AuthorYearMarkers(labels))
}

// AuthorYearMarkers matches a citation of labels as draft renders one:
// "(Lu et al., 2024)" or "(Lu et al., 2024; Smith, 2023)". With no labels
// it matches nothing.
func AuthorYearMarkers(labels []string) *regexp.Regexp {
	if len(labels) == 0 {
		return regexp.MustCompile(`[^\s\S]`)
	}
	quoted := make([]string, len(labels))
	for i, l := range labels {
		quoted[i] = regexp.QuoteMeta(l)
	}
	one := "(?:" + strings.Join(quoted, "|") + ")"
	return regexp.MustCompile(`\(` + one + `(?:; ` + one + `)*\)`)
}

// proseOf is the part of body that is prose to attribute: all of it, or,
// for a cited article, everything before the last reference list heading.
func proseOf(body string, cited bool) string {
	if !cited {
		return body
	}
	if i := strings.LastIndex(body, "\n"+ReferencesHeading+"\n"); i >= 0 {
		return body[:i+1]
	}
	return body
}

// statedText is a sentence with its citation markers blanked when draft
// rendered them, so "[2]" is not read as the number 2, nor "(Lu, 2024)" as
// the year.
func statedText(s string, markers *regexp.Regexp) string {
	if markers == nil {
		return s
	}
	return markers.ReplaceAllString(s, " ")
}

// referenceIngredients names each cited work that resolved as an input to
// the article, by its DOI or arXiv link.
func referenceIngredients(refs []CitedReference) []Ingredient {
	var out []Ingredient
	for _, r := range refs {
		id := workID(r)
		if id == "" {
			continue
		}
		out = append(out, Ingredient{Title: r.Title, Relationship: "inputTo", DocumentID: id})
	}
	return out
}

func workID(r CitedReference) string {
	switch {
	case r.DOI != "":
		return "https://doi.org/" + r.DOI
	case r.ArXiv != "":
		return "https://arxiv.org/abs/" + r.ArXiv
	}
	return r.URL
}
