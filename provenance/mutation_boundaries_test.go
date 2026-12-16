// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func contentWords(n int) map[string]bool {
	out := map[string]bool{}
	for i := 0; i < n; i++ {
		out[fmt.Sprintf("word%d", i)] = true
	}
	return out
}

func TestAttributionLexicalThresholdsAreInclusiveAndRejectWeakOverlap(t *testing.T) {
	for _, tc := range []struct {
		shared, total int
		want          bool
	}{{2, 3, false}, {3, 3, true}, {3, 20, false}, {6, 20, false}, {7, 20, true}, {8, 20, true}} {
		index := []indexed{{id: "claim", tokens: contentWords(tc.shared)}}
		hits := rankHits(index, contentWords(tc.total), nil)
		if (len(hits) == 1) != tc.want {
			t.Errorf("%d/%d lexical attribution: %+v", tc.shared, tc.total, hits)
		}
	}
}

func TestAttributionRequiresWordsAlongsideSharedNumbersAndRanksEvidence(t *testing.T) {
	index := []indexed{
		{id: "no number", tokens: contentWords(1)},
		{id: "no words", tokens: map[string]bool{"other": true}, numbers: map[string]bool{"42": true}},
		{id: "one number", tokens: contentWords(2), numbers: map[string]bool{"42": true}},
		{id: "two numbers", tokens: contentWords(1), numbers: map[string]bool{"42": true, "7": true}},
	}
	hits := rankHits(index, contentWords(20), map[string]bool{"42": true, "7": true})
	if len(hits) != 2 || hits[0].id != "two numbers" || hits[0].score != 201 || hits[1].id != "one number" || hits[1].score != 102 {
		t.Fatalf("unsupported or incorrectly ranked attribution: %+v", hits)
	}
	if hits := rankHits([]indexed{{id: "none", tokens: contentWords(1)}}, contentWords(1), nil); len(hits) != 0 {
		t.Fatal("a shared word without a number bypassed lexical minimum")
	}
}

func TestAttributionPreservesTieOrderAndCapsMatches(t *testing.T) {
	var index []indexed
	for _, id := range []string{"first", "second", "third", "fourth"} {
		index = append(index, indexed{id: id, tokens: contentWords(3)})
	}
	hits := rankHits(index, contentWords(3), nil)
	if len(hits) != 3 || hits[0].id != "first" || hits[1].id != "second" || hits[2].id != "third" {
		t.Fatalf("unstable or uncapped matches: %+v", hits)
	}
}

func TestSentenceSpansSelectExactOriginalBytesAfterMarkersAndUnicode(t *testing.T) {
	body := "# Résumé\n\n> - First statement. Second fragment\n  Third statement?\n"
	got := sentences(body)
	if len(got) != 3 {
		t.Fatalf("sentences: %+v", got)
	}
	for _, s := range got {
		if s.start != strings.Index(body, s.text) || s.end != s.start+len(s.text) || body[s.start:s.end] != s.text {
			t.Fatalf("wrong original byte span: %+v", s)
		}
	}
	if got[0].text != "First statement." || got[1].text != "Second fragment" || got[2].text != "Third statement?" {
		t.Fatalf("sentence content was truncated: %+v", got)
	}
}

func TestNoClaimsOrNumbersHaveExactZeroAttributionTotals(t *testing.T) {
	att := Attribute("# Heading\n\nA plain statement.\n", nil)
	if len(att.Sentences) != 1 || att.Attributed != 0 || att.Unattributed != 1 || att.SentencesWithUngroundedNumbers != 0 {
		t.Fatalf("invented attribution counts: %+v", att)
	}
	words := tokens("oak 'ab' agents")
	if !words["oak"] || words["ab"] || !words["agent"] {
		t.Fatalf("three-letter content words or plural normalisation lost: %+v", words)
	}
}

func TestIngredientsAndReferenceProseHandleFirstByteBoundaries(t *testing.T) {
	for name, want := range map[string]string{"/paper.pdf": "paper.pdf", `\paper.pdf`: "paper.pdf", "paper.pdf": "paper.pdf", "/": ""} {
		if got := baseName(name); got != want {
			t.Errorf("%q: %q, want %q", name, got, want)
		}
	}
	for _, prefix := range []string{"", "A sentence.\n"} {
		body := prefix + "\n" + ReferencesHeading + "\nReference 2026.\n"
		if got := proseOf(body, true); got != prefix+"\n" {
			t.Fatalf("prose boundary changed: %q", got)
		}
	}
}

func TestFirstGroundingAndDisclosureAssertionsAreNotDuplicatedOrLost(t *testing.T) {
	body := "# Title\n\nA sentence.\n"
	manifest := NewManifest(ManifestInput{Body: body})
	manifest.Assertions[0], manifest.Assertions[2] = manifest.Assertions[2], manifest.Assertions[0]
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	marked, err := MarkSigned(raw)
	if err != nil {
		t.Fatal(err)
	}
	g, _, err := ParseManifest(marked)
	if err != nil || !g.Signed {
		t.Fatalf("first grounding was not marked: %v", err)
	}
	manifest.Assertions[0], manifest.Assertions[1] = manifest.Assertions[1], manifest.Assertions[0]
	raw, err = json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	updated, _, err := Attest(raw, body, "reviewer", reviewTime)
	if err != nil {
		t.Fatal(err)
	}
	var out Manifest
	if err := json.Unmarshal(updated, &out); err != nil {
		t.Fatal(err)
	}
	labels := []string{}
	for _, a := range out.Assertions {
		labels = append(labels, a.Label)
	}
	if slices.Index(labels, AIDisclosureLabel) != 0 || strings.Count(strings.Join(labels, "|"), AIDisclosureLabel) != 1 {
		t.Fatalf("first disclosure duplicated or reordered: %v", labels)
	}
}

func TestNoDerivationsDoNotClaimValueVerification(t *testing.T) {
	manifest, ledger := deriving(t, nil)
	r := CheckArticle("b", manifest, ledger, nil)
	if !r.OK() || !r.LedgerMatches || r.Derivations != 0 || r.DerivationValuesChecked {
		t.Fatalf("empty computation acquired a value verification claim: %+v", r)
	}
}

func TestDecisionNotesAcceptTheInclusiveLimit(t *testing.T) {
	d := Decision{Index: 0, Text: "The first sentence.", Verdict: "flag", Note: strings.Repeat("x", maxNote)}
	_, flagged, err := ReadDecisions(decisionsFor(t, decidedText, d), decidedText)
	if err != nil || len(flagged) != 1 || len(flagged[0].Note) != maxNote {
		t.Fatalf("maximum note rejected: %v", err)
	}
}
