// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package claims

import "testing"

func TestDataValuesRetainsOnlyUsableVerifiedCells(t *testing.T) {
	cell := Record{Kind: KindData, Claim: "baseline count is -8."}
	records := []Record{cell, {Claim: "a prose claim"}, {Kind: KindData, Claim: "ambiguous value is 2 and 3."}}
	got := DataValues(records)
	if len(got) != 1 || got[ValueID(cell)] != "-8" {
		t.Fatalf("wrong data index: %v", got)
	}
	if len(DataValues(nil)) != 0 {
		t.Fatal("empty input invented a value")
	}
}
