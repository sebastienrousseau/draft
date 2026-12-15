// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"fmt"
	"sort"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/provenance"
	"github.com/sebastienrousseau/draft/refs"
)

// citationRetryDetails names the sentence and only suggests markers carried
// by its attributed, verified claims. An unmatched sentence gets no guessed
// reference. This is revision guidance; the revision still passes every gate.
func (r *Runner) citationRetryDetails(plain string) []string {
	if len(refs.Markers(plain)) == 0 {
		return nil
	}
	records := r.citationRetryRecords()
	byClaim := map[string][]string{}
	for _, rec := range records {
		byClaim[provenance.ClaimID(rec)] = append(byClaim[provenance.ClaimID(rec)], rec.Cites)
	}
	var details []string
	seen := map[string]bool{}
	for _, sentence := range provenance.Attribute(plain, records).Sentences {
		markers := refs.Markers(sentence.Text)
		if len(markers) == 0 {
			continue
		}
		guidance := citationGuidance(sentence.Claims, byClaim)
		for _, marker := range markers {
			seen[marker.Text] = true
			details = append(details, fmt.Sprintf("sentence %d writes its own citation %q in %q: %s", sentence.Index+1, marker.Text, sentence.Text, guidance))
		}
	}
	for _, marker := range refs.Markers(plain) {
		if !seen[marker.Text] {
			details = append(details, fmt.Sprintf("the article writes its own citation %q outside an attributed sentence: no verified claim supplies its marker; remove the unsupported citation", marker.Text))
		}
	}
	return details
}

func citationGuidance(ids []string, byClaim map[string][]string) string {
	seen := map[string]bool{}
	var markers []string
	for _, id := range ids {
		for _, marker := range byClaim[id] {
			if !seen[marker] {
				markers = append(markers, "["+marker+"]")
				seen[marker] = true
			}
		}
	}
	if len(markers) == 0 {
		return "no verified claim supplies a citation here; remove the unsupported citation or revise to a verified claim"
	}
	sort.Strings(markers)
	return "use only the markers its attributed claims carry: " + strings.Join(markers, " ")
}

func (r *Runner) citationRetryRecords() []claims.Record {
	var records []claims.Record
	for id, texts := range r.citations.citing {
		if !r.citations.given[id] {
			continue
		}
		for _, text := range texts {
			records = append(records, claims.Record{Claim: text, SourceQuote: text, Cites: id})
		}
	}
	return records
}
