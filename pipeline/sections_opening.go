// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/provenance"
)

// What the opening is written from. It used to be shown every section whole
// and every claim again, so the last call of a run needed three times the
// memory of any before it, and on 2026-12-24 an 8 GB machine lost the model
// process on it. An opening needs each section's point, which the writing
// rules put in its first paragraph, and the claims that point rests on.
const (
	// openingClaimsPerSection is the most claims the opening is shown from
	// one section.
	openingClaimsPerSection = 3
	// maxLeadChars bounds one section's lead: a model may put a whole
	// section in one paragraph.
	maxLeadChars = 600
)

// openingLedger is the claims the opening may state. The sections may have
// cited any reference in shown, so all of them stay recorded as given:
// recording only the opening's would refuse the sections' own citations.
func (r *Runner) openingLedger(sections []string, groups [][]claims.Record, shown []claims.Record) string {
	chosen := openingClaims(sections, groups)
	if r.tightArticles() {
		chosen = tightOpeningCap(chosen)
	}
	ledger := r.promptLedger(chosen) + r.referencesBlock(chosen)
	r.referencesBlock(shown)
	return ledger
}

// sectionLead is a section's heading and first paragraph, its subheadings
// passed over.
func sectionLead(section string) string {
	heading, lead := "", ""
	for line := range strings.Lines(section) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") {
			if heading == "" {
				heading = line
			}
			continue
		}
		if line != "" {
			lead = clipLead(line)
			break
		}
	}
	return strings.TrimSpace(heading + "\n\n" + lead)
}

// sectionLeads is every section's lead, as the opening's prompt shows them.
func sectionLeads(sections []string) string {
	leads := make([]string, len(sections))
	for i, s := range sections {
		leads[i] = sectionLead(s)
	}
	return strings.Join(leads, "\n\n")
}

// clipLead cuts a lead over maxLeadChars at its last whole sentence.
func clipLead(lead string) string {
	clipped := clipText(lead, maxLeadChars)
	if clipped == lead {
		return lead
	}
	// The mark clipText adds would read as a sentence end.
	if whole := trimToLastSentence(strings.TrimSuffix(clipped, "…")); whole != "" {
		return whole
	}
	return clipped
}

// openingClaims picks up to openingClaimsPerSection of each group's claims:
// those its section's lead rests on, then the group's first others. They
// stay in ledger order.
func openingClaims(sections []string, groups [][]claims.Record) []claims.Record {
	var out []claims.Record
	for i, group := range groups {
		used := restsOn(sectionLead(sections[i]), group)
		others := openingClaimsPerSection - min(len(used), openingClaimsPerSection)
		kept := 0
		for _, rec := range group {
			if kept == openingClaimsPerSection {
				break
			}
			if !used[provenance.ClaimID(rec)] {
				if others == 0 {
					continue
				}
				others--
			}
			kept++
			out = append(out, rec)
		}
	}
	return out
}

// restsOn is the identifiers of the claims text's sentences draw on.
func restsOn(text string, group []claims.Record) map[string]bool {
	used := map[string]bool{}
	for _, s := range provenance.Attribute(stripDerivations(stripCitations(text)), group).Sentences {
		for _, id := range s.Claims {
			used[id] = true
		}
	}
	return used
}
