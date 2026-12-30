// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package validate

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

func TestASentenceContraryToItsClaimIsWarnedAbout(t *testing.T) {
	recs := []claims.Record{
		{Claim: "Task-boundary instability degrades in-stream performance.", SourceQuote: "instability at a task boundary degrades performance in the stream"},
		{Claim: "Margin erosion lowers accuracy on old tasks.", SourceQuote: "erosion of the margin lowers accuracy on old tasks"},
	}
	article := "Task-boundary instability improves in-stream performance. Margin erosion lowers accuracy on old tasks. Clover improves honey."
	if _, warnings := Faithfulness(article, recs); strings.Contains(strings.Join(warnings, ""), "opposite of its claim") {
		t.Errorf("warned without being asked: %q", warnings)
	}
	errs, warnings := FaithfulnessWithOptions(article, recs, Options{Contrary: true})
	all := strings.Join(warnings, "\n")
	if !strings.Contains(all, `may say the opposite of its claim: "Task-boundary instability improves`) || !strings.Contains(all, `the claim: "Task-boundary instability degrades`) {
		t.Errorf("warnings: %q", warnings)
	}
	if strings.Count(all, "may say the opposite") != 1 || strings.Contains(strings.Join(errs, "\n"), "opposite of its claim") {
		t.Errorf("errors %q, warnings %q", errs, warnings)
	}
}

// Under half of its words in the closest claim, a sentence is about something
// else.
func TestOnlyACloseClaimIsCompared(t *testing.T) {
	recs := []claims.Record{{Claim: "Pruning improves recall on noisy queries.", SourceQuote: "x"}}
	if got := contraryToClaims("Pruning worsens recall on noisy queries.", recs); len(got) != 1 {
		t.Errorf("a close sentence: %q", got)
	}
	if got := contraryToClaims("Pruning worsens recall on speech, music, birdsong, engine hum and street sound.", recs); len(got) != 0 {
		t.Errorf("a distant sentence: %q", got)
	}
	if got := contraryToClaims("Pruning worsens recall.", nil); got != nil {
		t.Errorf("without claims: %q", got)
	}
}

// The claim named is the closest one, the first of two as close, and half of the
// sentence's words are enough.
func TestTheClosestClaimIsTheOneNamed(t *testing.T) {
	const said = "Pruning worsens recall on noisy queries."
	far := claims.Record{Claim: "Caching improves speech.", SourceQuote: "x"}
	near := claims.Record{Claim: "Pruning improves recall on noisy queries.", SourceQuote: "x"}
	if got := contraryToClaims(said, []claims.Record{far, near}); len(got) != 1 || !strings.Contains(got[0], `the claim: "Pruning improves`) {
		t.Errorf("the second claim is the closest: %q", got)
	}
	agrees := claims.Record{Claim: said, SourceQuote: "x"}
	if got := contraryToClaims(said, []claims.Record{agrees, near}); len(got) != 0 {
		t.Errorf("a claim that agrees word for word is closer: %q", got)
	}
	// Both hold four of the five words, and only the first is contrary.
	asClose := claims.Record{Claim: "Pruning worsens recall on noisy data.", SourceQuote: "x"}
	if got := contraryToClaims(said, []claims.Record{near, asClose}); len(got) != 1 {
		t.Errorf("of two as close the first counts: %q", got)
	}
	if got := contraryToClaims("Pruning worsens recall on noisy speech and music.", []claims.Record{near}); len(got) != 1 {
		t.Errorf("half of the words: %q", got)
	}
}
