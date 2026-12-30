// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package claims

import (
	"fmt"
	"slices"
	"testing"
)

// paper is a ledger of n plain claims, ten to a section, with the claims in
// at put in place of the ones there.
func paper(n int, at map[int]string) []Record {
	out := make([]Record, n)
	for i := range out {
		out[i] = Record{Claim: fmt.Sprintf("Plain statement %s.", string(rune('a'+i%26))), Section: fmt.Sprintf("p.pdf section %d", i/10+1)}
		if c, ok := at[i]; ok {
			out[i].Claim = c
		}
	}
	return out
}

// The 2612.35541 article of 2026-12-27 never gave the paper's main result:
// its abstract, introduction and conclusion all state 1.58% against 0.31%,
// and the evenly spread 45 of 262 claims missed every one of them.
func TestSelectForPromptKeepsTheMainResult(t *testing.T) {
	const main = "The fence recorded 1.58% stale commits, against 0.31% for reads."
	records := paper(200, map[int]string{
		3:   main,
		14:  "Stale commits were 1.58% for the fence and 0.31% for reads.",
		195: "The fence had 1.58% stale commits and reads 0.31%.",
	})
	got := SelectForPrompt(records, 45, 1<<20)
	if len(got) != 45 {
		t.Fatalf("selected %d records, want 45", len(got))
	}
	if !slices.ContainsFunc(got, func(r Record) bool { return r.Claim == main }) {
		t.Error("the figure stated in three sections was not selected")
	}
	if tight := SelectForPrompt(records, 45, promptHeaderLen(200)+blockLen(records[3])); len(tight) != 1 || tight[0].Claim != main {
		t.Errorf("with room for one record the selection is %v, want the main result", tight)
	}
}

func TestSelectMergedKeepsEachSourcesMainResult(t *testing.T) {
	records := paper(200, map[int]string{3: "It is 1.58%.", 14: "It was 1.58%.", 195: "So 1.58%."})
	for i := range records {
		records[i].Strength = "demonstrated"
	}
	// Not demonstrated, so only the main results' own slots can take them.
	records[3].Strength, records[14].Strength, records[195].Strength = "suggested", "suggested", "suggested"
	other := slices.Clone(records)
	for i := range other {
		other[i].Section = "q.pdf" + other[i].Section[len("p.pdf"):]
	}
	got := SelectMerged(append(records, other...), 30, 90, 1<<20)
	n := 0
	for _, r := range got {
		if r.Claim == "It is 1.58%." {
			n++
		}
	}
	if n != 2 || len(got) != 60 {
		t.Errorf("%d of 2 main results among %d records, want both among 60", n, len(got))
	}
}

func TestAFigureThreeSectionsStateIsAHeadline(t *testing.T) {
	cases := []struct {
		name string
		at   map[int]string
		k    int
		want []int
	}{
		{"the figure most sections state comes first", map[int]string{
			1: "Of 325 flaws.", 11: "Some 325 flaws.", 21: "In all 325 flaws.",
			2: "Of 119 servers.", 12: "Some 119 servers.", 22: "The 119 servers.", 32: "All 119 servers.",
		}, 9, []int{2, 1}},
		{"one claim with both figures covers both", map[int]string{
			1: "Of 325 flaws.", 11: "In 119 servers, 325 flaws.", 21: "In 119 servers, 325 flaws.", 31: "All 119 servers.",
		}, 9, []int{11}},
		{"every figure of a claim is read", map[int]string{
			1: "Of 119, some 325.", 11: "Some 325.", 21: "All 325.",
		}, 9, []int{1}},
		{"two digits are enough", map[int]string{1: "Of 25.", 11: "Some 25.", 21: "All 25."}, 9, []int{1}},
		{"no more than asked for", map[int]string{
			1: "Of 325.", 11: "Some 325.", 21: "All 325.", 2: "Of 119.", 12: "Some 119.", 22: "All 119.",
		}, 1, []int{1}},
		{"two sections are not enough", map[int]string{1: "Of 325.", 11: "Some 325."}, 9, nil},
		{"of two claims with the figure the first is kept", map[int]string{9: "Of 325.", 10: "Some 325.", 21: "All 325."}, 9, []int{9}},
		{"the same section three times is one", map[int]string{1: "Of 325.", 2: "Some 325.", 3: "All 325."}, 9, nil},
		{"a grouped number is the same number", map[int]string{1: "Of 2,428.", 11: "Some 2428.", 21: "All 2,428."}, 9, []int{1}},
		{"a figure said twice in a claim counts once", map[int]string{
			1: "It is 325, yes 325.", 11: "Some 325.", 21: "All 325.", 2: "Of 119.", 12: "Some 119.", 22: "All 119.", 32: "The 119.",
		}, 9, []int{2, 1}},
		{"years, digits and names are not results", map[int]string{
			1: "In 2026, AES-128 took 5 steps of RFC9180.", 11: "In 2026, AES-128 took 5 steps of RFC9180.", 21: "In 2026, AES-128 took 5 steps of RFC9180.",
		}, 9, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			records := paper(40, c.at)
			all := make([]int, len(records))
			for i := range all {
				all[i] = i
			}
			if got := headlines(records, all, c.k); !slices.Equal(got, c.want) {
				t.Errorf("headlines = %v, want %v", got, c.want)
			}
		})
	}
}

// Main results take a fifth of the places and no more, so a paper that
// repeats many figures is still read to its end.
func TestMainResultsTakeAFifth(t *testing.T) {
	at := map[int]string{}
	for i := range 30 {
		at[i] = fmt.Sprintf("It is %d.", 300+i%10)
	}
	records := paper(100, at)
	want := []int{0, 1, 8, 20, 32, 44, 57, 69, 81, 93}
	all := make([]int, len(records))
	for i := range records {
		all[i], records[i].Page = i, i
	}
	var got []int
	for _, r := range SelectForPrompt(records, 10, 1<<20) {
		got = append(got, r.Page)
	}
	if !slices.Equal(got, want) {
		t.Errorf("one source gives %v, want %v", got, want)
	}
	if _, rest := pickQuota(records, all, 10); !slices.Equal(rest, want) {
		t.Errorf("a source of several gives %v, want %v", rest, want)
	}
}

// A table repeats its figures by its nature: they are not a paper's result.
func TestHeadlinesLeaveMinedCellsOut(t *testing.T) {
	records := paper(40, map[int]string{1: "Of 325.", 11: "Some 325.", 21: "All 325."})
	records[1].Kind = KindTable
	if got := headlines(records, []int{1, 11, 21}, 9); got != nil {
		t.Errorf("headlines = %v, want none: two sentences state the figure", got)
	}
}
