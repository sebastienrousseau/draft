// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0
package check

import (
	"strings"
	"testing"
)

func TestSourceAdaptersPreserveMeaningAndNeverPassGoldToChecker(t *testing.T) {
	source := Source{Name: "citeme", Revision: strings.Repeat("a", 40), Format: "citeme", Data: Resource{URL: "https://example.org/data", SHA256: strings.Repeat("b", 64)}}
	cases, err := Adapt(source, `{"refs":[{"ref_id":"real","text":"Real reference.","class":"EXISTS_CORRUPTED"},{"ref_id":"fake","text":"Fake reference.","class":"FABRICATED"}]}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 4 {
		t.Fatal(len(cases))
	}
	if cases[0].Fabricated || !strings.Contains(cases[0].Reference, "#jsonl=/0/refs/0/text") {
		t.Fatalf("%+v", cases[0])
	}
	if cases[1].Expected == nil || !*cases[1].Expected || !cases[2].Fabricated {
		t.Fatalf("%+v", cases)
	}
	if strings.Contains(cases[0].Reference, "seed_doi") {
		t.Fatal("gold leak")
	}
}
func TestStratifiedSelectionIsStableAndRetainsEveryCategory(t *testing.T) {
	var cases []Case
	for _, id := range []string{"b", "a", "d", "c"} {
		cases = append(cases, Case{ID: id, Task: ReferenceError, Stratum: string(id[0]%2 + '0'), Source: "set@1"})
	}
	got, err := Select(cases, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "a" || got[1].ID != "b" {
		t.Fatalf("%+v", got)
	}
}
