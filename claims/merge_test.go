// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package claims

import (
	"fmt"
	"strings"
	"testing"
)

func sourceRecords(source string, n int, strength string) []Record {
	out := make([]Record, n)
	for i := range out {
		out[i] = Record{Claim: fmt.Sprintf("%s claim %d", source, i), SourceQuote: fmt.Sprintf("%s quote number %d here", source, i),
			Type: "result", Strength: strength, Section: fmt.Sprintf("%s section %d", source, i%5+1)}
	}
	return out
}

func countBySource(records []Record) map[string]int {
	out := map[string]int{}
	for _, r := range records {
		out[SourceOf(r.Section)]++
	}
	return out
}

func TestMergeBalancesSources(t *testing.T) {
	records := append(sourceRecords("long.pdf", 200, "demonstrated"), sourceRecords("short.pdf", 20, "demonstrated")...)
	got := countBySource(SelectMerged(records, MergePerSource, MergeTotal, 1<<20))
	if got["short.pdf"] != 20 || got["long.pdf"] != 30 {
		t.Errorf("selection %v, want all 20 of the short source and the 30-claim cap of the long", got)
	}
	five := records[:0:0]
	for _, s := range []string{"a", "b", "c", "d", "e"} {
		five = append(five, sourceRecords(s, 40, "suggested")...)
	}
	got = countBySource(SelectMerged(five, MergePerSource, MergeTotal, 1<<20))
	for _, s := range []string{"a", "b", "c", "d", "e"} {
		if got[s] != 18 {
			t.Errorf("five sources of 40 share 90: %v", got)
		}
	}
}

func TestQuotasShareWhatASmallSourceLeaves(t *testing.T) {
	cases := []struct {
		counts           []int
		perSource, total int
		want             string
	}{
		{[]int{200, 20}, 30, 90, "30 20"},
		{[]int{100, 100, 100, 100}, 30, 90, "23 23 22 22"},
		{[]int{5, 5}, 30, 90, "5 5"},
		{[]int{100, 2, 100}, 30, 50, "24 2 24"},
		{[]int{}, 30, 90, ""},
		{[]int{3}, 0, 90, "0"},
	}
	for _, c := range cases {
		got := strings.Trim(fmt.Sprint(quotas(c.counts, c.perSource, c.total)), "[]")
		if got != c.want {
			t.Errorf("quotas(%v, %d, %d) = %s, want %s", c.counts, c.perSource, c.total, got, c.want)
		}
	}
}

func TestPickQuotaPutsLimitationsAndDemonstratedFirst(t *testing.T) {
	var records []Record
	for i := 0; i < 10; i++ {
		strength := "suggested"
		if i%2 == 0 {
			strength = "demonstrated"
		}
		records = append(records, Record{Claim: fmt.Sprint(i), Strength: strength, Type: "result"})
	}
	records = append(records, Record{Claim: "lim1", Type: "limitation"}, Record{Claim: "lim2", Type: "limitation"})
	idx := make([]int, len(records))
	for i := range idx {
		idx[i] = i
	}
	lims, rest := pickQuota(records, idx, 6)
	if len(lims) != 1 || len(rest) != 5 {
		t.Fatalf("lims %v rest %v", lims, rest)
	}
	for _, i := range rest {
		if records[i].Strength != "demonstrated" {
			t.Errorf("a suggested claim %d came before a demonstrated one", i)
		}
	}
	lims, rest = pickQuota(records, idx, 12)
	if len(lims) != 2 || len(rest) != 10 {
		t.Errorf("all twelve: lims %v rest %v", lims, rest)
	}
	lims, rest = pickQuota(records, []int{10, 11}, 2)
	if len(lims) != 2 || len(rest) != 0 {
		t.Errorf("only limitations: lims %v rest %v", lims, rest)
	}
}

func TestRenderMergedPromptLedgerGroupsBySource(t *testing.T) {
	records := append(sourceRecords("a.pdf", 3, "demonstrated"), sourceRecords("b.pdf", 2, "demonstrated")...)
	got := RenderMergedPromptLedger(records, map[string]string{"a.pdf": "“Routing”, Lee et al., 2024"})
	ia, ib := strings.Index(got, "## SOURCE: a.pdf: “Routing”, Lee et al., 2024 (3 of its 3 verified claims)"), strings.Index(got, "## SOURCE: b.pdf (2 of its 2 verified claims)")
	if ia < 0 || ib < ia || !strings.Contains(got, "Included records: 5 of 5, from 2 sources") {
		t.Fatalf("ledger:\n%s", got)
	}
	if strings.Count(got[ia:ib], "CLAIM: a.pdf claim") != 3 || strings.Count(got[ib:], "CLAIM: b.pdf claim") != 2 {
		t.Errorf("claims are not under their source:\n%s", got)
	}
}

func TestSourceOfAndSources(t *testing.T) {
	if SourceOf("paper.pdf section 3") != "paper.pdf" || SourceOf("my section notes.md section 1") != "my section notes.md" || SourceOf("notes.md") != "notes.md" {
		t.Error("SourceOf")
	}
	got := Sources([]Record{{Section: "b section 1"}, {Section: "a section 2"}, {Section: "b section 3"}, {}})
	if strings.Join(got, ",") != "b,a," {
		t.Errorf("Sources = %q", got)
	}
}
