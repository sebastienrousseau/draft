// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

// localQuoter is quoter as a model on this machine.
type localQuoter struct{ quoter }

func (*localQuoter) Name() string { return "ollama" }

// Of 18 digests a small local model wrote, nearly every misleading line was
// one it had worded itself, whatever the rules (F150, 2026-12-30).
func TestALocalModelWordsNoLineOfADigest(t *testing.T) {
	eng := &localQuoter{quoter{pick: "3, 1, 7", drifts: "Cardiff"}}
	r := digestRunner(t, eng)
	records := siteRecords(18)
	md, prompt, style, err := r.compose(context.Background(), records, "")
	if err != nil {
		t.Fatal(err)
	}
	top, body, _ := strings.Cut(md, "\n## ")
	if !strings.Contains(top, "\n\n**\""+records[2].SourceQuote+"\"** — **trial.pdf** · p. 2\n\n") {
		t.Errorf("the standfirst is not the first sentence picked:\n%s", top)
	}
	_, table, _ := strings.Cut(body, "### Selected Quotations & Data Points")
	lines := append(regexp.MustCompile(`\n> \* \*\*\w+:\*\* (.*) — \*\*trial.pdf\*\* · p. \d+`).FindAllStringSubmatch(top, -1),
		regexp.MustCompile(`\n\| (.*?) \|.*Verified`).FindAllStringSubmatch(table, -1)...)
	if len(lines) != maxFindings-1+maxDataPoints {
		t.Errorf("%d lines above and in the table:\n%s", len(lines), md)
	}
	for _, l := range lines {
		quote := strings.Trim(l[1], `"`)
		if l[1] != `"`+quote+`"` || !slices.ContainsFunc(records, func(rec claims.Record) bool { return rec.SourceQuote == quote }) {
			t.Errorf("a line is no quotation: %s", l[1])
		}
	}
	for _, rec := range records {
		if n := strings.Count(md, rec.SourceQuote); n > 1 {
			t.Errorf("a sentence is printed %d times: %s", n, rec.SourceQuote)
		}
	}
	if n := strings.Count(md, "\n## "); n != maxFindings {
		t.Errorf("%d sections", n)
	}
	got, err := r.validateWithRetry(context.Background(), prompt, md, records, style)
	if err != nil || got != md {
		t.Errorf("the finished digest was refused or changed: %v", err)
	}
}

func TestAHeadingIsNotOnlyACitation(t *testing.T) {
	r := digestRunner(t, &quoter{head: []string{"Du et al"}, topic: "Du et al"})
	records := siteRecords(1)
	records[0].SourceQuote = "Support is the degree to which people feel respected (Du et al., 2026)."
	found, err := r.placeFindings(context.Background(), []restated{{rec: records[0], line: "x"}}, nil, records)
	if err != nil || found[0].heading != "Finding 1" {
		t.Errorf("headed %+v, %v", found, err)
	}
}

func TestALocalDigestNeedsSentencesForBothParts(t *testing.T) {
	for n, want := range map[int]string{7: "only 7 finding(s) can be quoted on their own; a digest needs 8", 10: ""} {
		_, _, _, err := digestRunner(t, &localQuoter{quoter{pick: "1"}}).compose(context.Background(), siteRecords(n), "")
		if (err == nil) != (want == "") || (err != nil && !strings.Contains(err.Error(), want)) {
			t.Errorf("with %d sentences: %v, want %q", n, err, want)
		}
	}
}
