// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"slices"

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
