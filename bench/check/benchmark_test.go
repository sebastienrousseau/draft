// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0
package check

import (
	"context"
	"testing"
)

func BenchmarkNativeCitation(b *testing.B) {
	options := SyntheticOptions()
	input := Input{ID: "bench", Task: Fabrication, Reference: "Smith. Authored benchmark result number 0. 2025. doi:10.1234/draftbench-real-0"}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := CheckInput(context.Background(), input, options); err != nil {
			b.Fatal(err)
		}
	}
}
func BenchmarkScoreSuite(b *testing.B) {
	cases := Synthetic()
	predictions := make([]Prediction, len(cases))
	for i, c := range cases {
		predictions[i] = Prediction{ID: c.ID}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := EvaluateSuite(cases, predictions); err != nil {
			b.Fatal(err)
		}
	}
}
