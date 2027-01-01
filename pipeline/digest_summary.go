// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"regexp"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/internal/pdf"
)

// summaryChars is how much text an abstract or a conclusion runs to at most,
// where no heading ends it.
const summaryChars = 4000

var (
	// summaryHead is a line that opens a source's own summary.
	summaryHead = regexp.MustCompile(`(?i)^[ivx\d.| ]*(?:abstract|summary|conclusions?|concluding remarks)\b.{0,30}$`)
	// summaryOver is a line that ends one.
	summaryOver = regexp.MustCompile(`(?i)^[ivx\d.| ]*(?:introduction\b.{0,10}$|(?:keywords?|index terms|references|acknowledge?ments?|funding|data availability|author contributions|appendix|supplementary)\b)`)
)

// summaryOf is what sources say of themselves in short, on one line: each
// one's text up to its introduction, where the abstract is, and its
// conclusion.
func summaryOf(sections []pdf.Section) string {
	var out strings.Builder
	source, room := "", 0
	for _, sec := range sections {
		if src := sourceOf(sec.Label); src != source {
			source, room = src, summaryChars
		}
		for _, line := range strings.Split(sec.Body, "\n") {
			line = strings.Join(strings.Fields(line), " ")
			if summaryHead.MatchString(line) {
				room = summaryChars
				continue
			}
			if summaryOver.MatchString(line) {
				room = 0
			}
			if room > 0 {
				room -= len(line)
				out.WriteString(line + " ")
			}
		}
	}
	return out.String()
}

var (
	// besideHead is a line over text on how the work was done, or behind it.
	besideHead = regexp.MustCompile(`(?i)^[ivx\d.| ]*(?:(?:materials? and )?methods?(?: and materials?)?|methodology|experimental (?:design|details|methods|section|settings?|setup)|implementation details|participants|data collection|statistical analys[ei]s|study design|supplementary (?:material|information)s?|glossary|nomenclature|abbreviations|appendix\b.{0,60})$`)
	// introHead is a line over what was known before.
	introHead = regexp.MustCompile(`(?i)^[ivx\d.| ]*(?:introduction|background|related works?|literature review|preliminaries)$`)
	// resultsHead is a line that ends both: one over results, or a section's
	// number and name. A number with a dot in it is a part of the same section,
	// and one before a small letter is a line of its text.
	resultsHead = regexp.MustCompile(`^(?i:[ivx\d.| ]*(?:abstract|summary|results?\b.{0,40}|findings|experiments?|evaluation|discussion\b.{0,40}|conclusions?\b.{0,40}))$|^\d{1,2}\.? \p{Lu}[^.,;]{2,60}$`)
)

// numberedHead opens on a section's number, and appendixHead needs none.
var (
	numberedHead = regexp.MustCompile(`^(?:\d|[IVX]+\.)`)
	appendixHead = regexp.MustCompile(`(?i)^(?:appendix|supplementary)\b`)
)

// place is where in a source a line stands.
type place struct {
	// numbered says that its headings have numbers, so that a line without one
	// is a column of a table: "Method" (PMC13909961, 2027-01-01).
	numbered, methods, intro bool
}

// at is the place from line on, and whether line is a heading.
func (p place) at(line string) (place, bool) {
	methods, intro := besideHead.MatchString(line), introHead.MatchString(line)
	if !methods && !intro && !resultsHead.MatchString(line) {
		return p, false
	}
	numbered := numberedHead.MatchString(line)
	if p.numbered && !numbered && !appendixHead.MatchString(line) {
		return p, true
	}
	return place{p.numbered || numbered, methods, intro}, true
}

// besideResults is the text of sections that holds no results, on one line:
// how the work was done, and what the introduction says that is not of the
// authors' own work. Where a source has no such headings, it is empty.
func besideResults(sections []pdf.Section) string {
	var out strings.Builder
	source, here := "", place{}
	for _, sec := range sections {
		if src := sourceOf(sec.Label); src != source {
			source, here = src, place{}
		}
		for _, line := range strings.Split(sec.Body, "\n") {
			line = strings.Join(strings.Fields(line), " ")
			next, heading := here.at(line)
			here = next
			if !heading && (here.methods || here.intro && !ownWork.MatchString(line)) {
				out.WriteString(line + " ")
			}
		}
	}
	return out.String()
}

// figures are the numbers of a sentence, whose other words say what they are of.
var figures = regexp.MustCompile(`\d[\d.,]*`)

// withoutTwins is records without those that differ from another in figures
// alone. What sets them apart is said elsewhere: "A total of 982 shared species"
// were of the faeces and 1,012 of the milk (PMC13918381, 2027-01-01).
func withoutTwins(records []claims.Record) []claims.Record {
	worded := func(rec claims.Record) string { return figures.ReplaceAllString(quoteOf(rec), "#") }
	said := map[string]int{}
	for _, rec := range records {
		said[worded(rec)]++
	}
	return slices.DeleteFunc(slices.Clone(records), func(rec claims.Record) bool { return said[worded(rec)] > 1 })
}

// ofNow is a sentence on how things are.
var ofNow = regexp.MustCompile(`\b(?:is|are|has|have|remains?)\b`)

// setsTheScene reports a quote that says how things are, with no figure, before
// the first word summary has of its authors' own work: an abstract opens on
// what is known.
func setsTheScene(quote, summary string) bool {
	if !ofNow.MatchString(quote) || figures.MatchString(quote) {
		return false
	}
	own := ownWork.FindStringIndex(summary)
	return own != nil && strings.Contains(summary[:own[0]], quote)
}
