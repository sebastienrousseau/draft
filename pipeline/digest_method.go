// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"regexp"
	"slices"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/internal/picks"
)

// resultsThenMethods is order with the sentences that say what came out first
// and those on how the work was done behind the others, for a digest that has
// room for them.
func resultsThenMethods(order []claims.Record) []claims.Record {
	var found, other, methods []claims.Record
	for _, rec := range order {
		switch {
		case picks.TellsMethod(rec.SourceQuote):
			methods = append(methods, rec)
		case picks.Finds(rec.SourceQuote):
			found = append(found, rec)
		default:
			other = append(other, rec)
		}
	}
	return slices.Concat(found, other, methods)
}

// tellsLimit reports a limitation of the source's own work, and not a gap in
// its field: "There is a paucity of genomic data" was given as one of
// PMC13710198's, which names others (2027-01-01).
func tellsLimit(rec claims.Record) bool {
	return rec.Type == "limitation" && !picks.FieldGap(rec.SourceQuote)
}

var (
	// captionOpens begins the text under a figure or a table.
	captionOpens = regexp.MustCompile(`^(?:Figure|Fig\.?|Table) \d`)
	// studyTold is another's study as the subject of a sentence: "Jardan et
	// al. [53] investigated".
	studyTold = regexp.MustCompile(`\bet al\.?,? (?:\[\d+\]|\((?:19|20)\d\d\w?\)) \p{Ll}`)
	// paragraphGap is an empty line, or a new page.
	paragraphGap = regexp.MustCompile(`\n[ \t]*\n|\f`)
)

// notOwn reports a whole sentence that is not the source's own statement: it
// describes a figure, or goes on about a study of others that its paragraph
// tells, where the authors have not spoken of themselves since.
func notOwn(quote, before string) bool {
	paragraph := before
	if gaps := paragraphGap.FindAllStringIndex(before, -1); gaps != nil {
		paragraph = before[gaps[len(gaps)-1][1]:]
	}
	if captionOpens.MatchString(strings.TrimSpace(paragraph)) || saidOfOthers(quote, before) {
		return true
	}
	told := studyTold.FindAllStringIndex(paragraph, -1)
	return told != nil && !ownWork.MatchString(paragraph[told[len(told)-1][1]:]+" "+quote)
}
