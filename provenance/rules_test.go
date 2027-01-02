// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"encoding/json"
	"strings"
	"testing"
)

// A digest no model touched says so, and a review of it adds no AI disclosure.
func TestADigestWithoutAModelIsNotMarkedAsAIs(t *testing.T) {
	made := func(noModel bool) ([]json.RawMessage, CheckReport) {
		b, err := json.Marshal(NewManifest(ManifestInput{Title: "x", Body: "b\n", Engine: "rules", Model: "none", NoModel: noModel}))
		if err != nil {
			t.Fatal(err)
		}
		var m manifestFile
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		var out []json.RawMessage
		var raw struct{ Assertions []json.RawMessage }
		if err := json.Unmarshal(b, &raw); err != nil {
			t.Fatal(err)
		}
		out = raw.Assertions
		return out, CheckArticle("b\n", b, nil, nil)
	}
	assertions, r := made(true)
	if got := stageParagraph(r, "", nil); !strings.Contains(got, "No trained model was used") {
		t.Errorf("disclosed: %s", got)
	}
	if !RuleMade(r.SourceType) || AIGenerated(r.SourceType) || r.Oversight != "" || !r.OK() {
		t.Errorf("made by rules: %+v", r)
	}
	row := BuildArt50Row("a.md", r, nil, VerificationRecord{Disclosure: DisclosureState{DigitalSourceType: r.SourceType}})
	if row.MarkingPresent || row.EvidenceNote != "no model used: sentences of the source chosen by rules" {
		t.Errorf("row %+v", row)
	}
	reviewed, err := withReview(assertions, Review{Reviewer: "A"}, "none")
	if err != nil || len(reviewed) != len(assertions)+1 || labelOf(reviewed[len(reviewed)-1]) != ReviewLabel {
		t.Errorf("reviewed: %v, %s", err, reviewed)
	}
	if _, r := made(false); RuleMade(r.SourceType) || !AIGenerated(r.SourceType) || r.Oversight == "" {
		t.Errorf("made with a model: %+v", r)
	}
}
