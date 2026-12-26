// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"fmt"
	"github.com/sebastienrousseau/draft/claims"
	"strings"
	"testing"
)

// BenchmarkErrors measures an article that passes, as v0.0.60's did: its
// 800 words are under "### " subheadings, within the article skeleton's 300
// words a heading. A draft that fails costs its messages too.
func BenchmarkErrors(b *testing.B) {
	md := "# Title\n\n<aside class=\"post-lead\"></aside>\n\nExecutive Summary\n\n## S\n\n" + strings.Repeat("word ", 290) + "\n\n### T\n\n" + strings.Repeat("word ", 290) + "\n\n### U\n\n" + strings.Repeat("word ", 220) + "."
	if errs := Errors(md); len(errs) != 0 {
		b.Fatalf("the benchmark article fails validation: %v", errs)
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = Errors(md)
	}
}

func BenchmarkFaithfulness(b *testing.B) {
	md := strings.Repeat("The result stands plainly. ", 200) + "."
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = Faithfulness(md, nil)
	}
}

// BenchmarkFaithfulnessWithClaims runs the checks that read sentence
// attribution (baselines, separate populations) on claims that give them
// work, so a change that attributes the article once per check again, as
// v0.0.53 did, shows up as a slowdown.
func BenchmarkFaithfulnessWithClaims(b *testing.B) {
	records := []claims.Record{
		{Claim: "Router-S uses 5x fewer FLOPs than the dense baseline.", SourceQuote: "Router-S uses 5x fewer FLOPs than the dense baseline", Type: "result", Strength: "demonstrated", Section: "paper section 2"},
		{Claim: "60% of banks use the platform.", SourceQuote: "60% of banks use the platform", Type: "metric", Strength: "demonstrated", Section: "paper section 3"},
		{Claim: "32% of corporates use it.", SourceQuote: "32% of corporates use it", Type: "metric", Strength: "demonstrated", Section: "paper section 4"},
	}
	md := strings.Repeat("Router-S uses 5x fewer FLOPs. 60% of banks and 32% of corporates use it. ", 60) + "."
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = Faithfulness(md, records)
	}
}

// BenchmarkDuplicateParagraphs guards the near-duplicate detector at a
// realistic article shape (many distinct paragraphs). The regression job
// compares it against the base revision, so a future change that reintroduces
// an O(n^2) blow-up in shingling or the pairwise scan shows up as a slowdown
// rather than sneaking in.
func BenchmarkDuplicateParagraphs(b *testing.B) {
	var sb strings.Builder
	for i := 0; i < 40; i++ {
		fmt.Fprintf(&sb, "## Section %d\n\n", i)
		for w := 0; w < 60; w++ {
			fmt.Fprintf(&sb, "topic%d-word%d ", i, w)
		}
		sb.WriteString("\n\n")
	}
	article := sb.String()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = DuplicateParagraphIndexes(article)
	}
}
