// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package required

import (
	"strings"
	"testing"
)

func TestARequiredWorkLeftOutIsReported(t *testing.T) {
	paper := Paper{
		ID:    "2604.05018",
		Title: "PaperOrchestra",
		Works: []Work{
			{Name: "STORM", Category: CategoryBaseline},
			{Name: "FActScore", Category: CategoryMetric, Aliases: []string{"FactScore"}},
			{Name: "arXiv-Bench", Category: CategoryDataset},
			{Name: "ReAct", Category: CategoryMethod, Aliases: []string{"Reason+Act"}},
			{Name: "", Category: CategoryMethod},
		},
	}
	article := "The authors compare against STORM and measure FactScore using Reason+Act."
	got := ScoreArticle(paper, article)
	if got.Present != 3 || got.Total != 5 {
		t.Fatalf("score = %d/%d, want 3/5", got.Present, got.Total)
	}
	if len(got.Missing) != 2 || got.Missing[0].Name != "arXiv-Bench" {
		t.Fatalf("missing = %+v, want arXiv-Bench first", got.Missing)
	}
	if got.ByCategory[CategoryBaseline] != (CategoryScore{Present: 1, Total: 1}) {
		t.Errorf("baseline = %+v", got.ByCategory[CategoryBaseline])
	}
	if got.ByCategory[CategoryDataset] != (CategoryScore{Present: 0, Total: 1}) {
		t.Errorf("dataset = %+v", got.ByCategory[CategoryDataset])
	}
}

func TestScoreSuiteAndMarkdownTableRequireEveryArticle(t *testing.T) {
	papers := []Paper{
		{ID: "p1", Works: []Work{{Name: "BM25", Category: CategoryBaseline}}},
		{ID: "p2", Works: []Work{{Name: "MMLU", Category: CategoryDataset}}},
	}
	if _, err := ScoreSuite("2027-01-01", "claude", papers, map[string]string{"p1": "Uses BM25."}); err == nil {
		t.Fatal("missing article did not return an error")
	}
	res, err := ScoreSuite("2027-01-01", "claude", papers, map[string]string{
		"p1": "Uses BM25.",
		"p2": "Evaluates a custom benchmark.",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Present != 1 || res.Total != 2 {
		t.Fatalf("suite = %d/%d, want 1/2", res.Present, res.Total)
	}
	table := FormatMarkdownTable(res)
	for _, want := range []string{"Measured 2027-01-01 with `claude`.", "| p1 | 1/1 | 1/1 | - | - | - | none |", "| p2 | 0/1 | - | 0/1 | - | - | MMLU |", "| **Total** | **1/2** |"} {
		if !strings.Contains(table, want) {
			t.Errorf("table missing %q:\n%s", want, table)
		}
	}
}
