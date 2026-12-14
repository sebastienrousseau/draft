// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"strings"
	"testing"
)

func TestCitationRetryNamesSentenceAndItsClaimMarkers(t *testing.T) {
	r := &Runner{}
	r.citations.given = map[string]bool{"r0123456789": true, "r9876543210": true}
	r.citations.citing = map[string][]string{
		"r0123456789": {"Routing helps small models and scales well."},
		"r9876543210": {"Surveys count banks separately from corporates."},
	}
	errs := r.checkCitations("# Routing\n\nRouting helps small models and scales well (Smith, 2023).")
	detail := strings.Join(errs, "\n")
	for _, want := range []string{"sentence 1", "(Smith, 2023)", "[r0123456789]"} {
		if !strings.Contains(detail, want) {
			t.Errorf("missing %q in %s", want, detail)
		}
	}
	if strings.Contains(detail, "[r9876543210]") {
		t.Errorf("suggested an unrelated claim's marker: %s", detail)
	}
}

func TestCitationRetryDoesNotInventAnAttribution(t *testing.T) {
	r := &Runner{}
	r.citations.given = map[string]bool{"r0123456789": true}
	r.citations.citing = map[string][]string{"r0123456789": {"Routing helps small models."}}
	detail := strings.Join(r.checkCitations("Unicorns dance around the moon (Smith, 2023)."), "\n")
	if !strings.Contains(detail, "no verified claim") || strings.Contains(detail, "[r0123456789]") {
		t.Fatal(detail)
	}
}

func TestCitationRetryKeepsCitationsOutsideProseBlocked(t *testing.T) {
	r := &Runner{}
	r.citations.given = map[string]bool{"r0123456789": true}
	detail := strings.Join(r.checkCitations("# References (Smith, 2023)\n"), "\n")
	if !strings.Contains(detail, "writes its own citation") {
		t.Fatal(detail)
	}
}

func TestCitationRetryCombinesOnlyGivenMarkersForTheSameClaim(t *testing.T) {
	r := &Runner{}
	text := "Routing helps small models and scales well."
	r.citations.given = map[string]bool{"r0123456789": true, "r9876543210": true}
	r.citations.citing = map[string][]string{"r0123456789": {text, text}, "r9876543210": {text}, "r1111111111": {text}}
	detail := strings.Join(r.checkCitations("Routing helps small models and scales well (Smith, 2023)."), "\n")
	if !strings.Contains(detail, "[r0123456789] [r9876543210]") || strings.Contains(detail, "r1111111111") {
		t.Fatal(detail)
	}
}
