// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package support

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
)

const abstract = "We present a judge model. On MT-Bench, GPT-4 agrees with human experts 85% of the time, more than humans agree with each other."

func TestDecideSupportsOnlyAQuoteThatVerifies(t *testing.T) {
	claim := "GPT-4 agrees with human experts 85% of the time on MT-Bench"
	cases := []struct {
		name, tier, answer, verdict, quote string
	}{
		{"verified", FullText, "VERDICT: SUPPORTED\nQUOTE: GPT-4 agrees with human experts 85% of the time", Supported, "GPT-4 agrees with human experts 85% of the time"},
		{"markdown and quotes", Abstract, "**VERDICT:** Supported.\n**QUOTE:** \"GPT-4 agrees with human experts 85% of the time\"", Supported, "GPT-4 agrees with human experts 85% of the time"},
		{"first quote kept", Abstract, "VERDICT: SUPPORTED\nQUOTE: GPT-4 agrees with human experts 85% of the time\nQUOTE: something else entirely", Supported, "GPT-4 agrees with human experts 85% of the time"},
		{"invented quote", FullText, "VERDICT: SUPPORTED\nQUOTE: GPT-4 agrees with experts 95% of the time", Unsupported, ""},
		{"number missing from quote", FullText, "VERDICT: SUPPORTED\nQUOTE: GPT-4 agrees with human experts", Unsupported, ""},
		{"said unsupported", Abstract, "VERDICT: UNSUPPORTED\nQUOTE: GPT-4 agrees with human experts 85% of the time", Unconfirmed, ""},
		{"said not supported", FullText, "VERDICT: NOT SUPPORTED\nQUOTE: GPT-4 agrees with human experts 85% of the time", Unsupported, ""},
		{"no verdict", FullText, "QUOTE: GPT-4 agrees with human experts 85% of the time", Unsupported, ""},
		{"verdict without quote", Abstract, "VERDICT: SUPPORTED", Unconfirmed, ""},
		{"unreadable", Metadata, "yes", Unchecked, ""},
	}
	for _, c := range cases {
		got := Decide(c.tier, c.answer, claim, []string{"Unrelated passage about routing.", abstract})
		if got.Verdict != c.verdict || got.Quote != c.quote || got.Tier != c.tier || got.Claim != claim {
			t.Errorf("%s: %+v", c.name, got)
		}
	}
}

func TestDecideNeverJoinsTwoPassages(t *testing.T) {
	ps := []string{"The model agrees with human", "experts 85% of the time."}
	got := Decide(FullText, "VERDICT: SUPPORTED\nQUOTE: agrees with human experts 85% of the time", "agrees with human experts 85% of the time", ps)
	if got.Verdict != Unsupported {
		t.Errorf("a quote across two passages verified: %+v", got)
	}
}

func TestJoinSetsPassagesApart(t *testing.T) {
	if got := Join([]string{"a", "b"}); got != "a\n\n[…]\n\nb" {
		t.Errorf("Join = %q", got)
	}
}

func TestPassagesReturnsAShortTextWhole(t *testing.T) {
	if got := Passages("  "+abstract+"\n", "anything", len(abstract)); len(got) != 1 || got[0] != abstract {
		t.Errorf("Passages = %q", got)
	}
	if got := Passages(" \n ", "x", 10); got != nil {
		t.Errorf("empty text gave %q", got)
	}
}

// para is a paragraph long enough that two never share a window.
func para(s string) string { return s + strings.Repeat(" filler", 70) }

func TestPassagesKeepsTheBestInTextOrder(t *testing.T) {
	text := strings.Join([]string{
		para("Introduction. Judges are used widely in evaluation of chat assistants today."),
		para("Related work covers routing, caching and the history of benchmarks in detail."),
		para("Results. GPT-4 agreement with human experts reaches 85% on MT-Bench overall."),
		para("Limitations. Position bias affects the judge when answers are swapped around."),
		para("MT-Bench agreement with experts is also reported for Claude in the appendix."),
	}, "\n\n")
	got := Passages(text, "GPT-4 agreement with human experts on MT-Bench", 1200)
	if len(got) != 2 || !strings.HasPrefix(got[0], "Results.") || !strings.HasPrefix(got[1], "MT-Bench agreement") {
		t.Errorf("Passages = %q", got)
	}
}

func TestPassagesSkipsOneTooLongAndKeepsALaterFit(t *testing.T) {
	long := para("experts agreement experts experts experts")
	text := long + "\n\n" + para("experts agree here.") + "\n\n" + para("nothing relevant at all in this one.")
	got := Passages(text, "experts agree", len(long)-1)
	if len(got) != 1 || !strings.HasPrefix(got[0], "experts agree here.") {
		t.Errorf("Passages = %q", got)
	}
}

func TestPassagesFitsExactlyAtTheLimitAndKeepsOnlyMatches(t *testing.T) {
	a, b := para("alpha beta gamma"), para("delta alpha epsilon")
	text := a + "\n\n" + b + "\n\n" + para("zeta eta theta iota")
	got := Passages(text, "alpha", len(a)+len(b))
	if len(got) != 2 {
		t.Errorf("two passages that fit exactly gave %q", got)
	}
	if got := Passages(text, "alpha", 10*len(text)/9); len(got) != 1 || got[0] != strings.TrimSpace(text) {
		t.Errorf("a text that fits is not one passage: %d", len(got))
	}
	if got := Passages(text, "omega", len(a)+len(b)); len(got) != 0 {
		t.Errorf("passages sharing no word were kept: %q", got)
	}
}

func TestSplitJoinsShortParagraphsIntoWindows(t *testing.T) {
	text := "1\n\nM\n\nThe method reads a bib file.\n\n" + para("A longer paragraph follows") + "\n\n" + para("and another one")
	ps := split(text)
	if len(ps) != 2 || ps[0] != "1\n\nM\n\nThe method reads a bib file.\n\n"+para("A longer paragraph follows") {
		t.Errorf("windows %q", ps)
	}
	if strings.Join(ps, "\n\n") != text {
		t.Error("windows are not stretches of the text")
	}
}

func TestSplitCutsLongParagraphsAtSentences(t *testing.T) {
	sentence := strings.Repeat("word ", 20) + "end. "
	para := strings.Repeat(sentence, 12)
	ps := split(para)
	if len(ps) < 2 {
		t.Fatalf("one window for %d characters", len(para))
	}
	for _, p := range ps {
		if len(p) > windowChars || !strings.HasSuffix(p, ".") {
			t.Errorf("window %d chars ends %q", len(p), p[max(0, len(p)-6):])
		}
	}
	if strings.Join(ps, " ") != strings.TrimSpace(para) {
		t.Error("windows lost text")
	}
}

func TestWindowCutFallsBackToSpacesAndRunes(t *testing.T) {
	spaced := strings.Repeat("abcdefghi ", 100)
	if c := windowCut(spaced); spaced[c] != ' ' || c > windowChars {
		t.Errorf("cut %d at %q", c, spaced[c])
	}
	early := "One. two " + strings.Repeat("x", windowChars)
	if c := windowCut(early); c != 8 {
		t.Errorf("cut %d, want the space at 8, not the sentence in the first half", c)
	}
	runes := "a" + strings.Repeat("é", windowChars)
	c := windowCut(runes)
	if c != windowChars-1 || runes[c]&0xC0 == 0x80 {
		t.Errorf("cut %d inside a character", c)
	}
	ascii := strings.Repeat("x", windowChars+5)
	if c := windowCut(ascii); c != windowChars {
		t.Errorf("cut %d, want %d", c, windowChars)
	}
}

func TestScoreWeighsRareTermsAndShortPassages(t *testing.T) {
	ps := []string{"judge judge model", "judge model model model model model model model", "model evaluation"}
	s := rank(ps, terms("judge"))
	if !(s[0] > s[1] && s[1] > 0 && s[2] == 0) {
		t.Errorf("scores %v", s)
	}
	rare := rank([]string{"alpha common", "beta common", "common common"}, terms("alpha common"))
	if !(rare[0] > rare[1]) {
		t.Errorf("a rare term did not weigh more: %v", rare)
	}
	long := rank([]string{"judge", "judge filler filler filler filler"}, terms("judge"))
	if !(long[0] > long[1]) {
		t.Errorf("a short passage did not score higher: %v", long)
	}
}

func TestScoreMatchesBM25(t *testing.T) {
	doc := map[string]int{"judge": 2, "model": 1}
	got := score(doc, map[string]bool{"judge": true}, map[string]int{"judge": 1}, 3, 2)
	// idf = ln(1 + (3-1+0.5)/(1+0.5)); tf part = 2*2.2/(2+1.2*(0.25+0.75*3/2))
	want := 0.9808292530117262 * 4.4 / (2 + 1.2*(0.25+0.75*1.5))
	if d := got - want; d > 1e-9 || d < -1e-9 {
		t.Errorf("score = %v, want %v", got, want)
	}
}

func TestCountsDropsShortAndCommonWords(t *testing.T) {
	got := counts("The judge, a model: judge-of 85% x")
	if got["judge"] != 2 || got["model"] != 1 || got["85"] != 1 || got["the"] != 0 || got["of"] != 0 || got["x"] != 0 || got["a"] != 0 {
		t.Errorf("counts = %v", got)
	}
	if lengthOf(got) != 4 {
		t.Errorf("length %d", lengthOf(got))
	}
}

func FuzzDecide(f *testing.F) {
	f.Add("VERDICT: SUPPORTED\nQUOTE: GPT-4 agrees with human experts 85% of the time", abstract)
	f.Fuzz(func(t *testing.T, answer, text string) {
		got := Decide(FullText, answer, "agrees with experts", Passages(text, "agrees with experts", 500))
		if got.Verdict == Supported && !strings.Contains(claims.Normalise(text), claims.Normalise(got.Quote)) {
			t.Errorf("supported quote %q not from text", got.Quote)
		}
	})
}
