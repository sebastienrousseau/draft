// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"strings"
	"testing"
)

func TestCitationsNameTheirResolversOnlyWhenSome(t *testing.T) {
	none := referenceParagraph(Grounding{References: []CitedReference{{}}})
	if !strings.Contains(none, "0 of 1 cited reference(s) resolved against authoritative records; 1 unchecked") {
		t.Error(none)
	}
	one := referenceParagraph(Grounding{References: []CitedReference{{Resolver: "crossref"}}})
	if !strings.Contains(one, "1 of 1 cited reference(s) resolved against authoritative records via crossref; 0 unchecked") {
		t.Error(one)
	}
}

func TestTheModelIsReadFromItsOwnAssertion(t *testing.T) {
	const other, own = `{"label":"other","data":{"modelName":"wrong"}}`, `{"label":"` + AIDisclosureLabel + `","data":{"modelName":"right"}}`
	for manifest, want := range map[string]string{
		`{"assertions":[` + other + `,` + own + `]}`:                                          "right",
		`{"assertions":[` + other + `]}`:                                                      "",
		`{"assertions":[{"label":"` + AIDisclosureLabel + `","data":"damaged"},` + own + `]}`: "right",
		`{not json`: "",
	} {
		if got := readDisclosureModel([]byte(manifest)); got != want {
			t.Errorf("%s = %q, want %q", manifest, got, want)
		}
	}
}

func TestRefinementIsNamedOnlyWhenItRan(t *testing.T) {
	if got := refineStage([]RefineRound{{}}); got != "gated critique-and-edit refinement (1 recorded round(s))" {
		t.Error(got)
	}
	if got := refineStage([]RefineRound{{Engine: "ollama", Model: "m"}, {Engine: "ollama", Model: "m"}}); got != "gated critique-and-edit refinement via ollama/m (2 recorded round(s))" {
		t.Error(got)
	}
	for rounds, want := range map[int]bool{0: false, 1: true} {
		text := stageParagraph(CheckReport{}, "", make([]RefineRound, rounds))
		if strings.Contains(text, "refinement") != want {
			t.Errorf("%d rounds: %s", rounds, text)
		}
	}
}
