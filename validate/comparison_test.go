// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

var twoSources = []claims.Record{
	{Claim: "Routing cuts latency by 40 percent", SourceQuote: "routing cuts latency by 40 percent", Section: "lee.pdf section 2"},
	{Claim: "Caching raises throughput by 25 percent", SourceQuote: "caching raises throughput by 25 percent", Section: "smith.pdf section 1"},
}

var sourceNames = map[string][]string{"lee.pdf": {"Lee"}, "smith.pdf": {"Smith", "CacheNet"}}

func TestAComparisonMustRestOnEachSourceItNames(t *testing.T) {
	bad := "Unlike Smith (2024), Lee (2025) finds that routing cuts latency by 40 percent."
	errs, _ := FaithfulnessWithOptions(bad, twoSources, Options{SourceNames: sourceNames})
	if !hasError(errs, "comparison names smith.pdf but rests on no claim from it") || hasError(errs, "comparison names lee.pdf") {
		t.Errorf("errors %q", errs)
	}
	good := "Lee finds routing cuts latency by 40 percent, whereas Smith finds caching raises throughput by 25 percent."
	if errs, _ := FaithfulnessWithOptions(good, twoSources, Options{SourceNames: sourceNames}); hasError(errs, "comparison names") {
		t.Errorf("a comparison resting on both sources failed: %q", errs)
	}
}

func TestTheComparisonRuleNeedsTwoNamedSourcesAndAComparison(t *testing.T) {
	cases := map[string]Options{
		// One source named.
		"Unlike earlier work, Lee finds routing cuts latency by 40 percent.": {SourceNames: sourceNames},
		// Two named, no comparison.
		"Lee finds routing cuts latency by 40 percent. Smith wrote about it.": {SourceNames: sourceNames},
		// A comparison, but a single-source article.
		"Unlike Smith, Lee finds routing cuts latency by 40 percent.": {SourceNames: map[string][]string{"lee.pdf": {"Lee"}}},
		// A name inside another word is not a mention.
		"Unlike Smithson, Lee finds routing cuts latency by 40 percent.": {SourceNames: sourceNames},
	}
	for text, opts := range cases {
		if errs, _ := FaithfulnessWithOptions(text, twoSources, opts); hasError(errs, "comparison names") {
			t.Errorf("%q: %q", text, errs)
		}
	}
	if errs, _ := FaithfulnessWithOptions("Lee finds routing cuts latency by 40 percent, in contrast to CacheNet.", twoSources, Options{SourceNames: sourceNames}); !hasError(errs, "names smith.pdf") {
		t.Errorf("a title name was not read: %q", errs)
	}
	if pats := namePatterns(map[string][]string{"a": {" ", ""}}); len(pats) != 0 {
		t.Error("a blank name made a pattern")
	}
	if !hasSource([]string{"Lee.PDF"}, "lee.pdf") || hasSource(nil, "x") {
		t.Error("hasSource")
	}
}

func hasError(errs []string, sub string) bool {
	for _, e := range errs {
		if strings.Contains(e, sub) {
			return true
		}
	}
	return false
}

// Two sources may share a lead author or the first word of a title. One
// mention of it then read as naming both, so a sentence about either was a
// comparison resting on no claim from the other, and the article failed.
func TestANameTwoSourcesShareNamesNeither(t *testing.T) {
	pats := namePatterns(map[string][]string{
		"a.txt": {"Router-S", "Lee"},
		"b.txt": {"Router-S", "Kim"},
		"c.txt": {"Router-S"},
	})
	for text, want := range map[string]string{
		"Router-S used fewer FLOPs than the baseline.": "",
		"Lee reports fewer FLOPs than Kim.":            "a.txt b.txt",
		"Kim reports fewer FLOPs than the baseline.":   "b.txt",
	} {
		if got := strings.Join(namedSources(text, pats), " "); got != want {
			t.Errorf("%q names %q, want %q", text, got, want)
		}
	}
}
