// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

// The 2026-11-30 article put 60% of banks and 32% of corporates in one
// sentence as if one survey had measured both. They came from two.
var surveyClaims = []claims.Record{
	{Claim: "60% of banks plan to adopt instant payments.", SourceQuote: "60% of banks surveyed plan to adopt instant payments", Type: "metric", Strength: "demonstrated", Section: "report section 2"},
	{Claim: "32% of corporates plan to adopt instant payments.", SourceQuote: "32% of corporates responding plan to adopt instant payments", Type: "metric", Strength: "demonstrated", Section: "report section 5"},
}

func TestNumbersFromSeparatePopulationsInOneSentenceWarn(t *testing.T) {
	article := "Adoption is uneven: 60% of banks plan to adopt instant payments, against 32% of corporates."
	got := SeparatePopulations(article, surveyClaims)
	if len(got) != 1 || !strings.Contains(got[0], "numbers from different populations in one sentence") {
		t.Fatalf("warnings = %q", got)
	}
	if !strings.Contains(got[0], "banks") || !strings.Contains(got[0], "corporates") {
		t.Errorf("the warning does not name the two groups: %q", got[0])
	}
}

func TestSeparatePopulationsAreFineInSeparateSentences(t *testing.T) {
	article := "60% of banks plan to adopt instant payments. In a separate survey, 32% of corporates said the same."
	if got := SeparatePopulations(article, surveyClaims); len(got) != 0 {
		t.Errorf("warned about separate sentences: %q", got)
	}
}

func TestOneSectionIsTreatedAsOneStudy(t *testing.T) {
	recs := append([]claims.Record(nil), surveyClaims...)
	recs[1].Section = recs[0].Section
	article := "Adoption is uneven: 60% of banks plan to adopt instant payments, against 32% of corporates."
	if got := SeparatePopulations(article, recs); len(got) != 0 {
		t.Errorf("warned about two groups one section reports together: %q", got)
	}
}

func TestSharedPopulationIsNotAJuxtaposition(t *testing.T) {
	recs := []claims.Record{
		surveyClaims[0],
		{Claim: "45% of banks have a live service.", SourceQuote: "45% of banks have a live service", Type: "metric", Strength: "demonstrated", Section: "report section 5"},
	}
	article := "60% of banks plan to adopt instant payments and 45% of banks have a live service."
	if got := SeparatePopulations(article, recs); len(got) != 0 {
		t.Errorf("warned about two numbers on one population: %q", got)
	}
}

func TestClaimsWithoutSectionsOrPopulationsAreSkipped(t *testing.T) {
	article := "Adoption is uneven: 60% of banks plan to adopt instant payments, against 32% of corporates."
	noSections := append([]claims.Record(nil), surveyClaims...)
	noSections[0].Section, noSections[1].Section = "", ""
	if got := SeparatePopulations(article, noSections); len(got) != 0 {
		t.Errorf("warned with no sections known: %q", got)
	}
	noGroups := []claims.Record{
		{Claim: "Latency fell 40% on the benchmark.", SourceQuote: "latency fell 40% on the benchmark", Type: "result", Strength: "demonstrated", Section: "paper section 1"},
		{Claim: "Throughput rose 12% on the benchmark.", SourceQuote: "throughput rose 12% on the benchmark", Type: "result", Strength: "demonstrated", Section: "paper section 4"},
	}
	if got := SeparatePopulations("Latency fell 40% and throughput rose 12% on the benchmark.", noGroups); len(got) != 0 {
		t.Errorf("warned with no population named: %q", got)
	}
}

func TestPopulationsAreReadInSingularAndPlural(t *testing.T) {
	got := populations("A firm, two companies and every business respondent")
	for _, want := range []string{"firm", "company", "business", "respondent"} {
		if !got[want] {
			t.Errorf("missing %s in %v", want, got)
		}
	}
	if len(populations("the cache reduced latency")) != 0 {
		t.Error("found a population in text with none")
	}
}

func TestFaithfulnessReportsSeparatePopulations(t *testing.T) {
	article := "Adoption is uneven: 60% of banks plan to adopt instant payments, against 32% of corporates."
	_, warnings := Faithfulness(article, surveyClaims)
	if !containsSubstring(warnings, "numbers from different populations") {
		t.Errorf("Faithfulness did not report it: %q", warnings)
	}
}

func containsSubstring(list []string, sub string) bool {
	for _, s := range list {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
