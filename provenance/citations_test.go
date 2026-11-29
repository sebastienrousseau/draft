// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

var citedRecords = []claims.Record{{Claim: "Routing helps small models.", SourceQuote: "Routing helps small models (Lu et al., 2024)", Type: "result", Strength: "demonstrated"}}

const citedBody = "# Routing\n\nRouting helps small models [1].\n\n## References\n\n1. Lu (2024). The AI Scientist. <https://arxiv.org/abs/2408.06292>\n"

func TestAttributeCitedLeavesTheListAndMarkersOut(t *testing.T) {
	plain := Attribute(citedBody, citedRecords)
	cited := AttributeCited(citedBody, citedRecords)
	if len(plain.Sentences) <= len(cited.Sentences) {
		t.Fatalf("the list was attributed: %d sentences against %d", len(cited.Sentences), len(plain.Sentences))
	}
	if len(cited.Sentences) != 1 || cited.SentencesWithUngroundedNumbers != 0 {
		t.Errorf("cited attribution = %+v", cited)
	}
	s := cited.Sentences[0]
	if citedBody[s.Start:s.End] != s.Text {
		t.Errorf("offsets %d:%d do not index the body", s.Start, s.End)
	}
	if plain.SentencesWithUngroundedNumbers == 0 {
		t.Error("the plain attribution should count the marker as a number; the test proves nothing")
	}
}

func TestAttributeCitedWithoutAListIsAttribute(t *testing.T) {
	body := "# Routing\n\nRouting helps small models."
	if a, b := Attribute(body, citedRecords), AttributeCited(body, citedRecords); a.Attributed != b.Attributed || len(a.Sentences) != len(b.Sentences) {
		t.Errorf("%+v against %+v", a, b)
	}
}

func TestManifestRecordsCitedReferences(t *testing.T) {
	refs := []CitedReference{
		{ID: "raaaaaaaaaa", Title: "The AI Scientist", ArXiv: "2408.06292", Status: "resolved", Resolver: "arxiv", Digest: "d1"},
		{ID: "rbbbbbbbbbb", Title: "Axioms", DOI: "10.1145/363235.363259", Status: "resolved", Resolver: "crossref"},
		{ID: "rcccccccccc", Status: "offline_unchecked"},
	}
	m := NewManifest(ManifestInput{Body: citedBody, Sources: []Source{{Path: "paper.pdf", SHA256: "s"}}, References: refs})
	var ids []string
	for _, in := range m.Ingredients {
		ids = append(ids, in.DocumentID)
	}
	if got := strings.Join(ids, ","); got != ",https://arxiv.org/abs/2408.06292,https://doi.org/10.1145/363235.363259" {
		t.Errorf("ingredient ids = %q", got)
	}
	b, _ := json.Marshal(m)
	if !strings.Contains(string(b), `"references":[{"id":"raaaaaaaaaa"`) || !strings.Contains(string(b), `"status":"offline_unchecked"`) {
		t.Errorf("grounding lacks the references:\n%s", b)
	}
	bare, _ := json.Marshal(NewManifest(ManifestInput{Body: citedBody}))
	if strings.Contains(string(bare), "references") || strings.Contains(string(bare), "document_id") {
		t.Errorf("a manifest that cites nothing changed shape:\n%s", bare)
	}
}

func TestReferenceIngredientFallsBackToTheURL(t *testing.T) {
	got := referenceIngredients([]CitedReference{{Title: "Site", URL: "https://example.org"}})
	if len(got) != 1 || got[0].DocumentID != "https://example.org" {
		t.Errorf("ingredients = %+v", got)
	}
}

func TestAuthorYearMarkersMatchOnlyRenderedCitations(t *testing.T) {
	m := AuthorYearMarkers([]string{"Lu et al., 2024a", "Smith, 2023"})
	for _, s := range []string{"(Lu et al., 2024a)", "(Smith, 2023; Lu et al., 2024a)"} {
		if m.FindString("x "+s+" y") != s {
			t.Errorf("%q not matched", s)
		}
	}
	for _, s := range []string{"(Lu et al., 2024)", "(in 2023)", "Smith, 2023"} {
		if m.MatchString(s) {
			t.Errorf("%q matched", s)
		}
	}
	if AuthorYearMarkers(nil).MatchString("") || AuthorYearMarkers(nil).MatchString("(Lu, 2024)") {
		t.Error("an empty label set matched")
	}
	att := AttributeCitedAs("Growth reached 12% in the trial (Smith, 2023).\n\n## References\n\n- Smith (2023). T.\n", nil, []string{"Smith, 2023"})
	if len(att.Sentences) != 1 || strings.Join(att.Sentences[0].UngroundedNumbers, ",") != "12" {
		t.Errorf("sentences %+v", att.Sentences)
	}
}
