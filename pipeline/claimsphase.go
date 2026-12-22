// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"errors"
	"fmt"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/pdf"
)

// ErrNoVerifiedClaims is returned when no claim survives verification. The
// writer may state only verified claims, so with none there is nothing to
// write. The faithfulness checks see only numbers and metric terms, so an
// article written anyway would pass them on prose grounded in nothing.
var ErrNoVerifiedClaims = errors.New("no claim survived verification")

// groundClaims is phase 2: extract claims section by section, unless a ledger
// from an earlier attempt is on disk and still verifies, and render the
// compact ledger the writer is given. It fails rather than return an empty
// ledger.
func (r *Runner) groundClaims(ctx context.Context, job Job, sections []pdf.Section, outputDir string) ([]claims.Record, string, error) {
	r.phase(PhaseClaims, "running")
	records, dropped, err := r.resumeOrExtract(ctx, job, sections, outputDir, r.chainFor(engine.KindExtract))
	if err != nil {
		r.phase(PhaseClaims, "failed")
		return nil, "", err
	}
	r.log(fmt.Sprintf("verified %d claim(s), dropped %d", len(records), dropped))
	r.logExtractionCost()
	if len(records) == 0 {
		r.phase(PhaseClaims, "failed")
		return nil, "", fmt.Errorf("%w (%d dropped): nothing grounded to write from; "+
			"try --reader docling for tables or scanned pages, or another --extract-engine", ErrNoVerifiedClaims, dropped)
	}
	r.linkCitations(ctx, records)
	records = r.discover(ctx, records)
	if len(r.citations.cited) > 0 && r.ledgerPath != "" {
		// The ledger was saved as claims verified, before their citations
		// were linked and resolved; save it again so it binds them too.
		r.saveLedger(r.ledgerPath, records, dropped)
	}
	r.phase(PhaseClaims, "done")
	return records, r.writerText(records), nil
}

// promptLedger renders the compact ledger every writing prompt carries: the
// first draft, its continuations, a retry and a review all see the same claims.
//
// Claims from several sources (--merge) are grouped by source, each with a
// quota, so one long source cannot crowd out the rest.
func (r *Runner) promptLedger(records []claims.Record) string {
	if merged(records) {
		about := map[string]string{}
		for name, info := range r.sources {
			about[name] = info.describe()
		}
		return claims.RenderMergedPromptLedger(records, about)
	}
	return claims.RenderPromptLedger(records, maxPromptClaims, maxPromptClaimChars)
}

// writerLedger is the records promptLedger gives the writer, so a check on
// the draft holds it to what it was shown, not to the whole extraction.
func writerLedger(records []claims.Record) []claims.Record {
	if merged(records) {
		return claims.SelectMerged(records, claims.MergePerSource, claims.MergeTotal, claims.MergeChars)
	}
	return claims.SelectForPrompt(records, maxPromptClaims, maxPromptClaimChars)
}

// merged reports a ledger drawn from more than one source.
func merged(records []claims.Record) bool { return len(claims.Sources(records)) > 1 }
