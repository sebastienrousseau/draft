// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/internal/picks"
	"github.com/sebastienrousseau/draft/validate"
)

// A digest without a model (engine.Rules): what stands in for its choice of
// findings and for its headings.

// inSummary is what it weighs that the abstract or the conclusion says it: more
// than its wording or a word of the title does.
const inSummary = 4

// saidOften is how many claims have to name a phrase before it heads one.
const saidOften = 3

// aTitleWord is a word of a title long enough to be about something.
var aTitleWord = regexp.MustCompile(`\p{L}{5,}`)

// byTitle is order with the claims nearest to their source's title first, as
// far as their weight allows: two of its words count as one more reason. What
// a model finds by reading, a title says in a dozen words.
func (r *Runner) byTitle(order []claims.Record) []claims.Record {
	near := map[claims.Record]int{}
	for _, rec := range order {
		quote := strings.ToLower(rec.SourceQuote)
		words := aTitleWord.FindAllString(strings.ToLower(r.sourceTitle(rec)), -1)
		slices.Sort(words)
		for _, w := range slices.Compact(words) {
			if strings.Contains(quote, w) {
				near[rec]++
			}
		}
		near[rec] = weightOf(rec, false) + near[rec]/2
		if strings.Contains(r.summary, quoteOf(rec)) {
			near[rec] += inSummary
		}
	}
	out := slices.Clone(order)
	slices.SortStableFunc(out, func(a, b claims.Record) int { return cmp.Compare(near[b], near[a]) })
	var found, rest []claims.Record
	for _, rec := range out {
		if picks.Finds(rec.SourceQuote) {
			found = append(found, rec)
		} else {
			rest = append(rest, rec)
		}
	}
	return append(found, rest...)
}

// phraseOf is the phrase of quote that the most of records name, the longest
// of those, or "": a source says again what it is about.
func phraseOf(quote string, records []claims.Record, fits func(string) bool) string {
	best, most := "", 0
	for _, phrase := range validate.Phrases(quote) {
		said := 0
		for _, rec := range records {
			if strings.Contains(strings.ToLower(rec.SourceQuote), strings.ToLower(phrase)) {
				said++
			}
		}
		if worth := said * len(strings.Fields(phrase)); said >= saidOften && worth > most && fits(capitalised(phrase)) {
			best, most = phrase, worth
		}
	}
	if best == "" {
		return ""
	}
	return capitalised(best)
}
