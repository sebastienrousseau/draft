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
	"github.com/sebastienrousseau/draft/internal/pdf"
)

// localQuoter is quoter as a model on this machine.
type localQuoter struct{ quoter }

func (*localQuoter) Name() string { return "ollama" }

// siteSections is a source with records in it, each opening a paragraph but
// every third, which stands after the sentence of the one before.
func siteSections(records []claims.Record) []pdf.Section {
	var b strings.Builder
	for i, rec := range records {
		if i%3 != 2 {
			b.WriteString("\n\n")
		}
		b.WriteString(rec.SourceQuote + ". ")
	}
	return []pdf.Section{{Label: records[0].Section, Body: b.String(), FirstPage: 1}}
}

// Of 18 digests a small local model wrote, nearly every misleading line was
// one it had worded itself, whatever the rules (F150, 2026-12-30).
func TestALocalModelWordsNoLineOfADigest(t *testing.T) {
	r := digestRunner(t, &localQuoter{quoter{pick: "3, 1, 7, 12", drifts: "Cardiff"}})
	records := siteRecords(18)
	records, err := r.digestible(records, siteSections(records))
	if err != nil {
		t.Fatal(err)
	}
	md, prompt, style, err := r.compose(context.Background(), records, "")
	if err != nil {
		t.Fatal(err)
	}
	top, body, _ := strings.Cut(md, "\n## ")
	if !strings.Contains(top, "\n\n**\""+records[0].SourceQuote+"\"** — **trial.pdf** · p. 1\n\n") {
		t.Errorf("the standfirst is not the first sentence picked that stands alone:\n%s", top)
	}
	_, table, _ := strings.Cut(body, "### Selected Quotations & Data Points")
	lines := append(regexp.MustCompile(`\n> \* \*\*\w+:\*\* (.*) — \*\*trial.pdf\*\* · p. \d+`).FindAllStringSubmatch(top, -1),
		regexp.MustCompile(`\n\| (.*?) \|.*Verified`).FindAllStringSubmatch(table, -1)...)
	if len(lines) < maxFindings-1 {
		t.Errorf("%d lines above and in the table:\n%s", len(lines), md)
	}
	for _, l := range lines {
		quote := strings.Trim(l[1], `"`)
		if l[1] != `"`+quote+`"` || !slices.ContainsFunc(records, func(rec claims.Record) bool { return rec.SourceQuote == quote }) {
			t.Errorf("a line is no quotation: %s", l[1])
		}
	}
	for i, rec := range records {
		if i%3 == 2 && strings.Contains(top+table, rec.SourceQuote) {
			t.Errorf("a sentence that needs the one before stands without it: %s", rec.SourceQuote)
		}
		if n := strings.Count(md, rec.SourceQuote); n > 1 {
			t.Errorf("a sentence is printed %d times: %s", n, rec.SourceQuote)
		}
	}
	if n := strings.Count(md, "\n## "); n != maxFindings {
		t.Errorf("%d sections", n)
	}
	if !strings.Contains(body, "**Context:** Just before this, the source says: \"The ") || len(r.settingsUsed) == 0 ||
		slices.ContainsFunc(r.settingsUsed, func(rec claims.Record) bool { return rec.SourceQuote == "" }) {
		t.Errorf("no sentence before a quotation:\n%s", body)
	}
	got, err := r.validateWithRetry(context.Background(), prompt, md, append(records, r.settingsUsed...), style)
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

// Three of ten papers had hardly a sentence that can be read alone.
func TestALocalSummaryIsAsShortAsItHasToBe(t *testing.T) {
	for alone, want := range map[int]string{0: noStandfirst, 1: "**\"The Aberdeen", 2: "> **Key Points**"} {
		records := siteRecords(8)
		r := digestRunner(t, &localQuoter{quoter{pick: "1"}})
		r.settings = map[claims.Record]setting{}
		for i, rec := range records {
			r.settings[rec] = setting{alone: i < alone}
		}
		md, err := r.writeDigest(context.Background(), records)
		if err != nil || !strings.Contains(md, want) || strings.Contains(md, "Key Points") != (alone > 1) || strings.Contains(md, noStandfirst) != (alone == 0) {
			t.Errorf("with %d that stand alone: %v\n%s", alone, err, md)
		}
	}
	r := digestRunner(t, &localQuoter{quoter{pick: "1"}})
	if _, err := r.writeDigest(context.Background(), siteRecords(3)); err == nil || !strings.Contains(err.Error(), "only 3 finding(s)") {
		t.Errorf("three sentences make a digest: %v", err)
	}
}

func TestAShortSummaryGainsItsLimitation(t *testing.T) {
	records := siteRecords(3)
	records[2].Type = "limitation"
	r := digestRunner(t, &localQuoter{})
	lead, rest, err := r.withLimitation(context.Background(), []restated{{rec: records[0]}}, records[1:])
	if err != nil || len(lead) != 2 || lead[1].rec != records[2] || !slices.Equal(rest, records[1:2]) {
		t.Errorf("%v and %v, %v", lead, rest, err)
	}
}

func TestAFullSummaryChangesItsLastLineForALimitation(t *testing.T) {
	records := siteRecords(maxFindings + 1)
	records[maxFindings].Type = "limitation"
	var full []restated
	for _, rec := range records[:maxFindings] {
		full = append(full, restated{rec: rec})
	}
	lead, rest, err := digestRunner(t, &localQuoter{}).withLimitation(context.Background(), full, records[maxFindings:])
	if err != nil || len(lead) != maxFindings || lead[maxFindings-1].rec != records[maxFindings] || !slices.Equal(rest, records[maxFindings-1:maxFindings]) {
		t.Errorf("%d lines and %v, %v", len(lead), rest, err)
	}
}

func TestTheFewestSentencesMakeADigest(t *testing.T) {
	r := digestRunner(t, &localQuoter{})
	if out, err := r.toQuote(nil, siteRecords(minFindings)); err != nil || len(out) != minFindings {
		t.Errorf("%d sentences, %v", len(out), err)
	}
}

func TestALocalTableQuotesWhatStandsAlone(t *testing.T) {
	records := siteRecords(18)
	r := digestRunner(t, &localQuoter{quoter{pick: "1"}})
	r.settings = map[claims.Record]setting{}
	for i, rec := range records {
		r.settings[rec] = setting{alone: i != 14}
	}
	md, err := r.writeDigest(context.Background(), records)
	_, table, _ := strings.Cut(md, "### Selected Quotations & Data Points")
	if err != nil || strings.Count(table, "\n| \"The ") != maxDataPoints || strings.Contains(table, records[14].SourceQuote) {
		t.Errorf("%v\n%s", err, table)
	}
}
