// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package claims

import (
	"fmt"
	"slices"
	"strings"
)

// The writer's budget when it is given claims from several sources: up to
// MergePerSource from each and MergeTotal in all, within MergeChars.
const (
	MergePerSource = 30
	MergeTotal     = 90
	MergeChars     = 28000
)

// SourceOf is the source a section label names: "paper.pdf section 3" is
// "paper.pdf". A label without a section is the source itself.
func SourceOf(label string) string {
	if i := strings.LastIndex(label, " section "); i != -1 {
		return label[:i]
	}
	return label
}

// Sources is the distinct sources records come from, in the order first
// seen. A record with no section counts as its own unnamed source.
func Sources(records []Record) []string {
	var out []string
	seen := map[string]bool{}
	for _, r := range records {
		s := SourceOf(r.Section)
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// SelectMerged chooses the records the writer is given from several
// sources, so a long source cannot crowd out a short one: each source gets
// a quota of at most perSource, shared out so the total is at most total
// (a source with fewer claims than its share gives the rest to the others),
// and within its quota a source keeps its limitations' fifth, then a fifth
// for its main results (see headlines), then its demonstrated claims, then
// the rest, each spread across the source. The
// character budget then drops records as SelectForPrompt does. The result
// is in ledger order and deterministic.
func SelectMerged(records []Record, perSource, total, maxChars int) []Record {
	bySource := map[string][]int{}
	sources := Sources(records)
	for i, r := range records {
		s := SourceOf(r.Section)
		bySource[s] = append(bySource[s], i)
	}
	counts := make([]int, len(sources))
	for i, s := range sources {
		counts[i] = len(bySource[s])
	}
	var lims, rest []int
	for i, q := range quotas(counts, perSource, total) {
		l, r := pickQuota(records, bySource[sources[i]], q)
		lims, rest = append(lims, l...), append(rest, r...)
	}
	return budgeted(records, lims, rest, maxChars)
}

// quotas shares slots round by round in source order, stopping at each
// source's count or perSource cap. It avoids first lowering a common cap
// and then compensating for that reduction in a second allocation pass.
func quotas(counts []int, perSource, total int) []int {
	out := make([]int, len(counts))
	left := max(0, total)
	for left > 0 {
		next := quotaRound(out, counts, perSource, left)
		if next == left {
			break
		}
		left = next
	}
	return out
}

func quotaRound(out, counts []int, perSource, left int) int {
	for i, count := range counts {
		if out[i] < count && out[i] < perSource {
			out[i]++
			left--
			if left == 0 {
				return 0
			}
		}
	}
	return left
}

// pickQuota chooses k of one source's records: a fifth (at least one) for
// limitations, a fifth for main results, then demonstrated claims, then the
// rest, each spread across the source, then more limitations for any slot
// left. It returns the limitations and the others apart, as budgeted wants
// them.
func pickQuota(records []Record, idx []int, k int) (lims, rest []int) {
	limIdx, demo, other := classify(records, idx)
	lims = spread(limIdx, min(len(limIdx), k, max(1, k/5)))
	rest = headlines(records, append(slices.Clone(demo), other...), k/5)
	demo, other = without(demo, rest), without(other, rest)
	rest = append(rest, spread(demo, k-len(lims)-len(rest))...)
	rest = append(rest, spread(other, k-len(lims)-len(rest))...)
	if spare := k - len(lims) - len(rest); spare != 0 {
		lims = append(lims, spread(without(limIdx, lims), spare)...)
	}
	return lims, rest
}

// classify splits a source's records into limitations, demonstrated
// claims and the rest.
func classify(records []Record, idx []int) (lims, demo, other []int) {
	for _, i := range idx {
		if isLimitation(records[i]) {
			lims = append(lims, i)
			continue
		}
		if strings.EqualFold(strings.TrimSpace(records[i].Strength), "demonstrated") {
			demo = append(demo, i)
			continue
		}
		other = append(other, i)
	}
	return lims, demo, other
}

// RenderMergedPromptLedger is the compact ledger for a writer given several
// sources: the records SelectMerged chooses, grouped under a line naming
// each source, what about says of it (its title, author and year), and how
// many of its claims are shown.
func RenderMergedPromptLedger(records []Record, about map[string]string) string {
	selected := SelectMerged(records, MergePerSource, MergeTotal, MergeChars)
	total := map[string]int{}
	for _, r := range records {
		total[SourceOf(r.Section)]++
	}
	shown := map[string][]Record{}
	for _, r := range selected {
		shown[SourceOf(r.Section)] = append(shown[SourceOf(r.Section)], r)
	}
	var b strings.Builder
	b.WriteString(promptLedgerHeader)
	fmt.Fprintf(&b, "Included records: %d of %d, from %d sources\n\n", len(selected), len(records), len(total))
	for _, s := range Sources(records) {
		desc := ""
		if a := about[s]; a != "" {
			desc = ": " + a
		}
		fmt.Fprintf(&b, "## SOURCE: %s%s (%d of its %d verified claims)\n\n", s, desc, len(shown[s]), total[s])
		for _, r := range shown[s] {
			writePromptRecord(&b, r)
		}
	}
	return b.String()
}
