// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

func recs() []claims.Record {
	return []claims.Record{
		{Claim: "The model reached 0.82 on the test set", SourceQuote: "reached 0.82 on the test set", Type: "metric", Strength: "demonstrated"},
		{Claim: "Results may not generalise to larger models", SourceQuote: "may not generalise to larger models", Type: "limitation", Strength: "hedged"},
	}
}

func TestAFaithfulArticleHasNoErrors(t *testing.T) {
	article := "The model reached 0.82 on the test set. It may not generalise to larger models."
	errs, _ := Faithfulness(article, recs())
	// No metric-term violation, ends on punctuation, no duplicates.
	for _, e := range errs {
		if strings.Contains(e, "metric term") || strings.Contains(e, "truncated") {
			t.Errorf("unexpected error: %s", e)
		}
	}
}

func TestFaithfulnessMetricConversion(t *testing.T) {
	// "perplexity" appears in no claim -> flagged as a possible conversion.
	article := "The model achieved a perplexity of 12. It reached 0.82 on the test set."
	errs, _ := Faithfulness(article, recs())
	if !hasSubstr(errs, "perplexity") {
		t.Errorf("expected metric-conversion error, got %v", errs)
	}
}

func TestFaithfulnessMetricExpansionIsGrounded(t *testing.T) {
	// A claim cites the source's "val_bpb"; expanding it to "bits per byte" is the
	// same metric, so it must NOT be flagged as a conversion.
	grounded := []claims.Record{
		{Claim: "Group C reached a lower val_bpb than the baseline", SourceQuote: "best val_bpb of 1.20", Type: "metric", Strength: "demonstrated"},
	}
	article := "Group C reached a bits per byte of 1.20, beating the baseline."
	errs, _ := Faithfulness(article, grounded)
	if hasSubstr(errs, "bits per byte") {
		t.Errorf("a grounded bpb -> bits per byte expansion must not be flagged, got %v", errs)
	}

	// But a switch to a different metric with no equivalent form in the claims is
	// still a conversion.
	article2 := "The model achieved a perplexity of 12."
	errs2, _ := Faithfulness(article2, grounded)
	if !hasSubstr(errs2, "perplexity") {
		t.Errorf("a genuine metric switch should still be flagged, got %v", errs2)
	}
}

func TestACutArticleIsRefused(t *testing.T) {
	errs, _ := Faithfulness("A sentence that just stops and", recs())
	if !hasSubstr(errs, "truncated") {
		t.Errorf("expected truncation error, got %v", errs)
	}
}

func TestFaithfulnessDuplicateParagraphs(t *testing.T) {
	para := strings.Repeat("the routing gate keeps twelve of sixty four heads per token in this model design ", 3)
	article := para + "\n\n" + para + "\n\n" + para
	errs, _ := Faithfulness(article+".", recs())
	if !hasSubstr(errs, "duplicate") {
		t.Errorf("expected duplicate-paragraph error, got %v", errs)
	}
}

func TestFaithfulnessHedgeUpgradeWarning(t *testing.T) {
	// An assertive verb over a hedged claim's tokens -> warning.
	article := "The work demonstrates that it generalise to larger models beyond doubt."
	_, warnings := Faithfulness(article, recs())
	if !hasSubstr(warnings, "hedge upgrade") {
		t.Errorf("expected hedge-upgrade warning, got %v", warnings)
	}
}

func TestFaithfulnessUngroundedNumbers(t *testing.T) {
	article := "The model reached 0.82 on the test set, up from 999 last year."
	_, warnings := Faithfulness(article, recs())
	if !hasSubstr(warnings, "999") {
		t.Errorf("expected ungrounded-number warning, got %v", warnings)
	}
}

// WordCount measures the prose a reader sees. Splitting at every non-letter
// counted "3,000" and "FCA's" as two words each and the lead aside's tag
// attributes as words too, which put real drafts 68 to 171 words over their
// prose length and failed them against a limit they were inside.
func TestWordCountCountsProseNotMarkup(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want int
	}{
		{"one two three", 3},
		{"3,000 words and 0.82 on the test set", 8},
		{"the FCA's AI-driven, technology-agnostic approach", 5},
		{`<aside class="post-lead" aria-label="Article summary"><p>Two words</p></aside>`, 2},
		{"<!-- lead-start -->\nkept\n<!-- lead-end -->", 1},
		{"## Heading — here", 2},
		{"**TL;DR.** See [the report](https://example.org/a-b-c).", 4},
		{"café naïve", 2},
		// Unclosed markup is prose, as the regexp it replaced treated it.
		{"<a no close", 3},
		{"<!-- open", 1},
		{"[x](y no close", 3},
		{"<!-- a --> b <!-- c --", 2},
		{"x <b>y</b> <i z", 4},
		{"a ](b) c ](d", 3},
		{"< 3 and 4 > 2", 4},
		// A closer missing once is missing from every later opener too.
		{"<a one <b two", 4},
		{"<!-- a <!-- b", 2},
	} {
		if got := WordCount(tc.in); got != tc.want {
			t.Errorf("WordCount(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestWordCountAndArticleShape(t *testing.T) {
	if WordCount("one two three") != 3 {
		t.Error("word count wrong")
	}
	if !LooksLikeArticle("# Title\n\n## Section\n\ntext") {
		t.Error("should look like an article")
	}
	if LooksLikeArticle("no heading here") {
		t.Error("should not look like an article")
	}
}

func TestABannedPhraseIsRefused(t *testing.T) {
	errs := Errors("# T\n\n<aside class=\"post-lead\"></aside>\n\nExecutive Summary\n\n## S\n\n" +
		strings.Repeat("word ", 600) + "at its core this is fine.")
	if !hasSubstr(errs, "banned phrases") {
		t.Errorf("expected banned phrase detection, got %v", errs)
	}
}

func hasSubstr(ss []string, sub string) bool {
	for _, s := range ss {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

func TestShinglesAndJaccard(t *testing.T) {
	if len(shingles(nil, 4)) != 0 {
		t.Error("empty words -> no shingles")
	}
	if len(shingles([]string{"a", "b"}, 4)) != 1 {
		t.Error("fewer than k words -> single shingle")
	}
	if jaccard(map[uint64]struct{}{}, map[uint64]struct{}{}) != 0 {
		t.Error("two empty sets -> 0")
	}
	if jaccard(map[uint64]struct{}{1: {}}, map[uint64]struct{}{1: {}}) != 1 {
		t.Error("identical sets -> 1")
	}
	// Half-overlap: {1,2} vs {2,3} -> inter 1, union 3.
	if got := jaccard(map[uint64]struct{}{1: {}, 2: {}}, map[uint64]struct{}{2: {}, 3: {}}); got < 0.33 || got > 0.34 {
		t.Errorf("half-overlap jaccard = %v, want ~0.333", got)
	}
}

func TestWordBoundaryContains(t *testing.T) {
	// "ax" appears inside "taxi" (no boundary) then standalone (boundary).
	if !wordBoundaryContains("taxi and ax here", "ax") {
		t.Error("should find the word-boundary occurrence after skipping the embedded one")
	}
	if wordBoundaryContains("taxink", "ax") {
		t.Error("embedded-only occurrence should not match a word boundary")
	}
	if !wordBoundaryContains("f1 score", "f1") {
		t.Error("standalone term should match")
	}
	if wordBoundaryContains("short", "a much longer term") {
		t.Error("a term longer than the input cannot match")
	}
}

func TestDuplicateParagraphsMany(t *testing.T) {
	para := strings.Repeat("the routing gate keeps twelve of sixty four heads per token in this careful design ", 2)
	article := strings.Repeat(para+"\n\n", 5) // 5 near-identical paragraphs
	errs := duplicateParagraphs(article)
	if !hasSubstr(errs, "paragraphs nearly duplicate") {
		t.Errorf("expected the aggregate duplicate message, got %v", errs)
	}
}

func TestDerivedNumbersAreNotUngrounded(t *testing.T) {
	recs := []claims.Record{{Claim: "Ours scored 0.82.", SourceQuote: "Ours scored 0.82", Type: "metric", Strength: "demonstrated"}}
	article := "Ours scored 0.82, 0.08 above the base."
	if got := ungroundedNumbers(article, recs, true); len(got) != 1 || !strings.Contains(got[0], "0.08") {
		t.Fatalf("without the derivation: %q", got)
	}
	if got := ungroundedNumbers(article, recs, true, "0.08"); got != nil {
		t.Fatalf("with it: %q", got)
	}
	_, warnings := FaithfulnessWithOptions(article, recs, Options{Derived: []string{"0.08"}})
	for _, w := range warnings {
		if strings.Contains(w, "0.08") {
			t.Errorf("warning %q", w)
		}
	}
}
