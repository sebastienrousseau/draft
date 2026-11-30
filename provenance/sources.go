// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"sort"

	"github.com/sebastienrousseau/draft/claims"
)

// addSources lists, on each sentence, the sources of the claims it rests
// on, when the claims come from more than one source.
func addSources(sentences []Sentence, records []claims.Record) {
	if len(claims.Sources(records)) < 2 {
		return
	}
	sourceOf := map[string]string{}
	for _, r := range records {
		sourceOf[ClaimID(r)] = claims.SourceOf(r.Section)
	}
	for i := range sentences {
		seen := map[string]bool{}
		for _, id := range sentences[i].Claims {
			if src := sourceOf[id]; !seen[src] {
				seen[src] = true
				sentences[i].Sources = append(sentences[i].Sources, src)
			}
		}
		sort.Strings(sentences[i].Sources)
	}
}
