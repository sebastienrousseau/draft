// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
)

// Small-machine article writing (plan item P2.25). Under --profile tight,
// rules pick the grounded claims and each model call receives at most
// maxTightClaimsPerCall claims to join, never the whole ledger at once.
const maxTightClaimsPerCall = 4

// tightArticles reports whether this run writes a full article under the
// small-machine tight profile.
func (r *Runner) tightArticles() bool {
	return r.cfg.Profile == config.ProfileTight && !r.digests()
}

// tightSectionGroups splits records into consecutive bounded slices of at
// most maxTightClaimsPerCall claims so a 2 GB model never receives more than
// its share of the source in a single call.
func tightSectionGroups(records []claims.Record) [][]claims.Record {
	if len(records) == 0 {
		return nil
	}
	var groups [][]claims.Record
	for start := 0; start < len(records); start += maxTightClaimsPerCall {
		end := min(start+maxTightClaimsPerCall, len(records))
		groups = append(groups, records[start:end])
	}
	return groups
}

// tightOpeningCap keeps the opening call inside the same per-call claim limit
// as the body sections when running under the tight profile.
func tightOpeningCap(records []claims.Record) []claims.Record {
	if len(records) <= maxTightClaimsPerCall {
		return records
	}
	return records[:maxTightClaimsPerCall]
}
