// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"regexp"
	"slices"

	"github.com/sebastienrousseau/draft/claims"
)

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
