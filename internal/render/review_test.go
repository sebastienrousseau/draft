// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/provenance"
	"github.com/sebastienrousseau/draft/validate"
)

// hostile is text a source or an editor could put in a sentence or a quote:
// each piece would run script or break out of an attribute if it reached
// the page unescaped.
const hostile = `<script>alert(1)</script> <img src=x onerror=alert(1)> <a href="javascript:x">y</a> "' </textarea>`

func reviewInput() ReviewInput {
	return ReviewInput{
		Stem:          `stem"><script>`,
		ArticleSHA256: "ab12",
		Attribution: provenance.Attribution{
			Sentences: []provenance.Sentence{
				{Index: 0, Text: "Framing first."},
				{Index: 1, Text: "It reached 0.82. " + hostile, Claims: []string{"c1"}},
				{Index: 2, Text: "An unclaimed 99 percent.", UngroundedNumbers: []string{"99"}},
			},
			Claims: []provenance.Claim{{ID: "c1", Claim: "Score " + hostile, Quote: "we reach 0.82 " + hostile}},
		},
		Note: "Edited " + hostile,
	}
}

func cspHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}

// The review page shows text the source and the model chose, so none of it
// may become markup; and the page's own script and style are the only ones
// its Content-Security-Policy lets run, so even a slip in escaping could not
// run injected script.
func TestReviewPagePassesTheUnsafeMarkupChecks(t *testing.T) {
	page := string(ReviewPage(reviewInput()))
	head, body, ok := strings.Cut(page, "</head>")
	if !ok {
		t.Fatal("no head")
	}
	csp := "default-src 'none'; script-src " + cspHash(reviewScript) + "; style-src " + cspHash(reviewStyle) + "; base-uri 'none'; form-action 'none'"
	if !strings.Contains(head, `<meta http-equiv="Content-Security-Policy" content="`+csp+`">`) {
		t.Errorf("no policy pinning the page's own script and style:\n%s", head)
	}
	own := "<script>" + reviewScript + "</script>"
	if strings.Count(body, own) != 1 {
		t.Fatalf("the page's own script appears %d times", strings.Count(body, own))
	}
	if found := validate.UnsafeMarkup(strings.Replace(body, own, "", 1)); found != nil {
		t.Errorf("untrusted text became markup: %v", found)
	}
	if strings.Count(head, "<script") != 0 || strings.Count(head, "<title>") != 1 || strings.Contains(head, `"><script>`) {
		t.Errorf("head carries untrusted markup:\n%s", head)
	}
}

func TestReviewPageShowsEachSentenceWithItsEvidence(t *testing.T) {
	page := string(ReviewPage(reviewInput()))
	for _, want := range []string{
		`data-sha256="ab12"`,
		`<li class="framing" data-i="0">`,
		`<li class="grounded" data-i="1">`,
		`<li class="numbers" data-i="2">`,
		"we reach 0.82 &lt;script&gt;",
		"<summary>1 claim</summary>",
		"99: found in no verified claim",
		`name="v2" value="flag"`,
		"Edited &lt;script&gt;",
		"3 sentences: 1 rests on a claim, 1 carries a number found in no claim.",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
}

// A sentence may name a claim the attribution does not list, when the
// attribution file was edited by hand; it is shown by its ID.
func TestReviewPageNamesAnUnknownClaim(t *testing.T) {
	in := reviewInput()
	in.Attribution.Claims = nil
	in.Note = ""
	page := string(ReviewPage(in))
	if !strings.Contains(page, "c1: not in the attribution file") || strings.Contains(page, `class="note"`) {
		t.Errorf("page:\n%s", page)
	}
}
