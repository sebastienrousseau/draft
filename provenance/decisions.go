// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package provenance

import (
	"encoding/json"
	"fmt"
)

// Decisions is a reviewer's verdict on sentences of one text, as the page
// draft review --html writes it. It names the text by digest and each
// sentence by index and wording, so it can only be applied to the text it
// was made from.
type Decisions struct {
	Schema        int        `json:"schema"`
	ArticleSHA256 string     `json:"article_sha256"`
	Sentences     []Decision `json:"sentences"`
}

// Decision is the verdict on one sentence: accept, or flag with a note
// saying what is wrong.
type Decision struct {
	Index   int    `json:"index"`
	Text    string `json:"text"`
	Verdict string `json:"verdict"`
	Note    string `json:"note,omitempty"`
}

// maxNote bounds a note: it is printed back to the reviewer, and a note is a
// sentence or two, not a document.
const maxNote = 2000

// ReadDecisions checks a decisions file against body, the exact text being
// attested, and returns the indices of the sentences accepted and the
// decisions that flag one. A file for another text, or one whose sentences
// do not read as body's do, is refused.
func ReadDecisions(b []byte, body string) (accepted []int, flagged []Decision, err error) {
	var d Decisions
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, nil, fmt.Errorf("not a decisions file: %w", err)
	}
	if d.Schema != Schema {
		return nil, nil, fmt.Errorf("decisions file schema %d; this draft reads schema %d", d.Schema, Schema)
	}
	att := Attribute(body, nil)
	if d.ArticleSHA256 != att.ArticleSHA256 {
		return nil, nil, fmt.Errorf("the decisions are for another version of the text; review it again with draft review --html")
	}
	if len(d.Sentences) == 0 {
		return nil, nil, fmt.Errorf("the decisions file decides no sentence")
	}
	seen := map[int]bool{}
	for _, dec := range d.Sentences {
		if err := checkDecision(dec, att.Sentences, seen); err != nil {
			return nil, nil, err
		}
		if dec.Verdict == "flag" {
			flagged = append(flagged, dec)
		} else {
			accepted = append(accepted, dec.Index)
		}
	}
	return accepted, flagged, nil
}

// checkDecision checks one decision against the text's sentences, and marks
// its sentence seen.
func checkDecision(dec Decision, sentences []Sentence, seen map[int]bool) error {
	switch {
	case dec.Index < 0 || dec.Index >= len(sentences):
		return fmt.Errorf("the text has no sentence %d", dec.Index)
	case seen[dec.Index]:
		return fmt.Errorf("the decisions file decides sentence %d twice", dec.Index)
	case dec.Text != sentences[dec.Index].Text:
		return fmt.Errorf("sentence %d reads %q in the decisions file, not %q", dec.Index, dec.Text, sentences[dec.Index].Text)
	case dec.Verdict != "accept" && dec.Verdict != "flag":
		return fmt.Errorf("sentence %d has verdict %q; want accept or flag", dec.Index, dec.Verdict)
	case len(dec.Note) > maxNote:
		return fmt.Errorf("the note on sentence %d is over %d bytes", dec.Index, maxNote)
	}
	seen[dec.Index] = true
	return nil
}
