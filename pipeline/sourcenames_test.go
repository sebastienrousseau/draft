// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"strings"
	"testing"
)

func TestReadSourceInfoFromAFirstPage(t *testing.T) {
	cases := []struct {
		page                string
		title, author, year string
		names               string
	}{
		{"PaperOrchestra: A Multi-Agent Framework\nfor Automated AI Research Paper Writing\nYiwen Song1 , Yale Song1 , Tomas Pfister1 and Jinsung Yoon1\n\narXiv:2604.05018v1 [cs.AI] 6 Apr 2026\n\n1 Google\nAbstract text from 2019.",
			"PaperOrchestra: A Multi-Agent Framework for Automated AI Research Paper Writing", "Song", "2026", "Song PaperOrchestra"},
		{"AUTO S YNTHESIS: An agentic system for automated\nmeta-analysis\nMoein Taherinezhad1 , Sebastian Maier2,3 , Gerardo Vitagliano4\n\narXiv:2607.15247v1 [cs.AI] 16 Jul 2026",
			"AUTO S YNTHESIS: An agentic system for automated meta-analysis", "Taherinezhad", "2026", "Taherinezhad"},
		{"Towards Efficient Routing\n\nA report, 2023.", "Towards Efficient Routing", "", "2023", ""},
		{"Scaling Laws\nJohn Smith and Ann Lee\nno year here", "Scaling Laws", "Smith", "", "Smith"},
		{"", "", "", "", ""},
	}
	for _, c := range cases {
		got := readSourceInfo(c.page)
		if got.Title != c.title || got.Author != c.author || got.Year != c.year || strings.Join(got.names(), " ") != c.names {
			t.Errorf("%.30q: %+v names %q", c.page, got, got.names())
		}
	}
	long := strings.Repeat("A title line\n", 2) + strings.Repeat("x", 4000) + " 1999"
	if got := readSourceInfo(long); got.Year != "" || got.Title != "A title line A title line "+strings.Repeat("x", 2974) {
		t.Errorf("only the first page is read: %+v", got.Year)
	}
	four := readSourceInfo("One\nTwo\nThree\nFour\n")
	if four.Title != "One Two Three" {
		t.Errorf("title %q", four.Title)
	}
}

func TestDescribeASource(t *testing.T) {
	if got := (sourceInfo{Title: "PaperOrchestra", Author: "Song", Year: "2026"}).describe(); got != "“PaperOrchestra”, Song et al., 2026" {
		t.Errorf("describe = %q", got)
	}
	if (sourceInfo{}).describe() != "" {
		t.Error("an empty source described")
	}
}

func TestTheComparisonRuleGetsNamesOnlyForSeveralSources(t *testing.T) {
	r := &Runner{sources: map[string]sourceInfo{"po.pdf": {Title: "PaperOrchestra: x", Author: "Song"}}}
	if r.validateOptions().SourceNames != nil {
		t.Error("a single source was given names to compare")
	}
	r.sources["cr.pdf"] = sourceInfo{Title: "CycleResearcher", Author: "Weng"}
	got := r.validateOptions().SourceNames
	if strings.Join(got["po.pdf"], " ") != "Song PaperOrchestra" || strings.Join(got["cr.pdf"], " ") != "Weng CycleResearcher" {
		t.Errorf("names %v", got)
	}
}
