// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

const decidedText = "# T\n\nThe first sentence. The second sentence.\n"

func decisionsFor(t *testing.T, body string, ds ...Decision) []byte {
	t.Helper()
	b, err := json.Marshal(Decisions{Schema: Schema, ArticleSHA256: Attribute(body, nil).ArticleSHA256, Sentences: ds})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestReadDecisionsSplitsAcceptsFromFlags(t *testing.T) {
	b := decisionsFor(t, decidedText,
		Decision{Index: 1, Text: "The second sentence.", Verdict: "accept"},
		Decision{Index: 0, Text: "The first sentence.", Verdict: "flag", Note: "says too much"},
	)
	accepted, flagged, err := ReadDecisions(b, decidedText)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(accepted, []int{1}) {
		t.Errorf("accepted = %v", accepted)
	}
	if len(flagged) != 1 || flagged[0].Index != 0 || flagged[0].Note != "says too much" {
		t.Errorf("flagged = %+v", flagged)
	}
}

// A decisions file answers for one text, sentence by sentence; anything that
// does not line up with the text being attested is refused, not guessed at.
func TestReadDecisionsRefusesWhatDoesNotMatch(t *testing.T) {
	first := Decision{Index: 0, Text: "The first sentence.", Verdict: "accept"}
	cases := map[string]struct {
		file []byte
		want string
	}{
		"malformed":      {[]byte("{"), "not a decisions file"},
		"schema":         {[]byte(`{"schema":9}`), "schema 9"},
		"other text":     {decisionsFor(t, "# T\n\nAnother text.\n", first), "another version of the text"},
		"out of range":   {decisionsFor(t, decidedText, Decision{Index: 2, Verdict: "accept"}), "no sentence 2"},
		"negative":       {decisionsFor(t, decidedText, Decision{Index: -1, Verdict: "accept"}), "no sentence -1"},
		"sentence text":  {decisionsFor(t, decidedText, Decision{Index: 0, Text: "Changed.", Verdict: "accept"}), "sentence 0 reads"},
		"twice":          {decisionsFor(t, decidedText, first, first), "sentence 0 twice"},
		"verdict":        {decisionsFor(t, decidedText, Decision{Index: 0, Text: first.Text, Verdict: "maybe"}), `verdict "maybe"`},
		"no sentences":   {decisionsFor(t, decidedText), "decides no sentence"},
		"note too large": {decisionsFor(t, decidedText, Decision{Index: 0, Text: first.Text, Verdict: "flag", Note: strings.Repeat("x", maxNote+1)}), "note on sentence 0"},
	}
	for name, c := range cases {
		_, _, err := ReadDecisions(c.file, decidedText)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", name, err, c.want)
		}
	}
}

// The sentences a reviewer accepted one by one are recorded with the review,
// and the review still stands beside other roles' reviews of the same text.
func TestAttestWithRecordsAcceptedSentences(t *testing.T) {
	m := testManifest(t, decidedText)
	out, rv, err := AttestWith(m, decidedText, Attestation{Reviewer: "Ada", Role: "editor", When: reviewTime, Accepted: []int{0, 1}})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(rv.Accepted, []int{0, 1}) {
		t.Errorf("review = %+v", rv)
	}
	out, rv, _ = AttestAs(out, decidedText, "Bo", "legal", reviewTime)
	if len(rv.Earlier) != 1 || !slices.Equal(rv.Earlier[0].Accepted, []int{0, 1}) {
		t.Errorf("earlier = %+v", rv.Earlier)
	}
	if r := CheckArticle(decidedText, out, nil, nil); !r.OK() {
		t.Errorf("check: %+v", r.Problems)
	}
}
