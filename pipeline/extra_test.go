// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/validate"
)

func TestContinuationBudgetExhaustedTrimsToSentence(t *testing.T) {
	cfg := testConfig(t)
	// The first write is a full but unterminated article; each continuation also
	// stops on a length limit without closing. Once the budget is spent, the tail
	// is trimmed to the last complete sentence, so the draft still saves cleanly
	// instead of failing as truncated (which would force an expensive rewrite).
	eng := &fakeEngine{name: "fake", writer: func(call int) (string, bool) {
		if call == 1 {
			return validArticle(" and the thought trails off with no close"), true
		}
		return " still more unfinished text", true
	}}
	done, errText, logs := drain(t, cfg, []engine.Engine{eng}, Job{Sources: []string{writeSource(t)}})
	if errText != "" {
		t.Fatalf("trim fallback should let the draft save, got error: %s", errText)
	}
	if done.OutputPath == "" {
		t.Fatal("expected a saved article after trimming")
	}
	if eng.writeCalls < cfg.MaxContinue {
		t.Errorf("expected the continuation loop to run, calls=%d", eng.writeCalls)
	}
	if eng.lastWritePred != continuePredictTokens {
		t.Errorf("continuations should use the small cap %d, got %d", continuePredictTokens, eng.lastWritePred)
	}
	if !hasLog(logs, "trimmed a ragged tail") {
		t.Errorf("expected a trim log, got %v", logs)
	}
	data, _ := os.ReadFile(done.OutputPath)
	if !validate.EndsSentence(strings.TrimRight(string(data), " \t\r\n")) {
		t.Error("saved article should end on a complete sentence after trimming")
	}
}

func TestEnforceStyleRemovesBannedTerms(t *testing.T) {
	in := "Furthermore, this robust and seamless approach is paramount. In the realm of scale it will revolutionize things."
	got := enforceStyle(in)
	// No banned word or phrase may survive, and sentence-initial case is kept.
	for _, w := range rules.BannedWords {
		if wordBoundaryHit(strings.ToLower(got), w) {
			t.Errorf("banned word %q survived: %q", w, got)
		}
	}
	for _, p := range rules.BannedPhrases {
		if strings.Contains(strings.ToLower(got), p) {
			t.Errorf("banned phrase %q survived: %q", p, got)
		}
	}
	if !strings.HasPrefix(got, "Also,") {
		t.Errorf("sentence-initial replacement should keep capitalisation: %q", got)
	}
}

func TestEnforceStyleRepairsInflectedBannedWords(t *testing.T) {
	// Inflected banned words must be replaced with the correspondingly-inflected
	// neutral term, not left in place (the base-form-only matcher missed these).
	in := "The system leverages the data, utilizing caching, and fostered growth while harnessing power."
	got := enforceStyle(in)
	for _, bad := range []string{"leverages", "utilizing", "fostered", "harnessing"} {
		if strings.Contains(strings.ToLower(got), bad) {
			t.Errorf("inflected banned word %q survived: %q", bad, got)
		}
	}
	// The replacement keeps the inflection: leverages -> uses, harnessing -> using.
	if !strings.Contains(got, "uses") || !strings.Contains(got, "using") {
		t.Errorf("replacement should keep the inflection: %q", got)
	}
}

func TestEnforceStyleRepairsAdverbBannedWords(t *testing.T) {
	// Adverbial -ly forms map to the replacement's adverb: seamlessly -> smoothly,
	// robustly -> strongly, profoundly -> deeply.
	in := "It scales seamlessly, performs robustly, and profoundly changes the field."
	got := enforceStyle(in)
	for _, bad := range []string{"seamlessly", "robustly", "profoundly"} {
		if strings.Contains(strings.ToLower(got), bad) {
			t.Errorf("adverb banned word %q survived: %q", bad, got)
		}
	}
	for _, want := range []string{"smoothly", "strongly", "deeply"} {
		if !strings.Contains(got, want) {
			t.Errorf("expected clean adverb %q in: %q", want, got)
		}
	}
}

func TestEnforceStyleEveryBannedTermHasAReplacement(t *testing.T) {
	// Guards the rules invariant: nothing the validator bans is left uncovered by
	// StyleReplacements, and no replacement is itself banned.
	banned := map[string]bool{}
	for _, w := range append(append([]string{}, rules.BannedWords...), rules.BannedPhrases...) {
		banned[w] = true
		repl, ok := rules.StyleReplacements[w]
		if !ok || strings.TrimSpace(repl) == "" {
			t.Errorf("banned term %q has no style replacement", w)
		}
	}
	for term, repl := range rules.StyleReplacements {
		if banned[strings.ToLower(repl)] {
			t.Errorf("replacement %q for %q is itself banned", repl, term)
		}
	}
}

// wordBoundaryHit reports a whole-word match, mirroring the validator.
func wordBoundaryHit(s, word string) bool {
	re := regexp.MustCompile(`\b` + regexp.QuoteMeta(word) + `\b`)
	return re.MatchString(s)
}

func TestNormalizeStripsLeakedThesisLabel(t *testing.T) {
	in := "# Title\n\n**Opening thesis paragraph.** The real thesis follows here.\n"
	got := normalizeDraft(in)
	if strings.Contains(strings.ToLower(got), "opening thesis paragraph") {
		t.Errorf("leaked thesis label should be stripped: %q", got)
	}
	if !strings.Contains(got, "The real thesis follows here.") {
		t.Errorf("real thesis should survive the strip: %q", got)
	}
}

func TestNormalizeDropsUnfilledThesisButKeepsRealOne(t *testing.T) {
	// A bare ellipsis/empty bold thesis is a copied placeholder: drop the line.
	for _, ph := range []string{"**...**", "**…**", "****", "**  **"} {
		got := normalizeDraft("# Title\n\n" + ph + "\n\n## Section\n\nbody.")
		if strings.Contains(got, ph) {
			t.Errorf("unfilled thesis %q should be dropped: %q", ph, got)
		}
	}
	// A real bold thesis must be preserved untouched.
	got := normalizeDraft("# Title\n\n**Router-Q cuts FLOPs threefold.**\n\n## S\n\nbody.")
	if !strings.Contains(got, "**Router-Q cuts FLOPs threefold.**") {
		t.Errorf("a real bold thesis must survive: %q", got)
	}
}

func TestNormalizeDropsUnfilledHeadingKeepsRealOnes(t *testing.T) {
	in := "# Title\n\n## Real Heading\n\nSome prose.\n\n## ...\n\nMore prose under a dropped heading.\n"
	got := normalizeDraft(in)
	if strings.Contains(got, "## ...") {
		t.Errorf("unfilled heading should be dropped: %q", got)
	}
	if !strings.Contains(got, "## Real Heading") {
		t.Errorf("real heading must survive: %q", got)
	}
	if !strings.Contains(got, "More prose under a dropped heading.") {
		t.Errorf("body under a dropped heading must survive: %q", got)
	}
}

func TestStripCalibrationEcho(t *testing.T) {
	style := "### Style sample\nStrong drafts open with a claim worth defending, not a definition. They stay concrete with real numbers and named methods."
	article := "# Title\n\n## Section\n\nStrong drafts open with a claim worth defending, not a definition. They stay concrete with real numbers and named methods.\n\nReal grounded content about Router-Q and its six attention heads goes here.\n"
	got := stripCalibrationEcho(article, style)
	if strings.Contains(got, "Strong drafts open with a claim worth defending") {
		t.Errorf("echoed calibration prose should be stripped: %q", got)
	}
	if !strings.Contains(got, "Real grounded content about Router-Q") {
		t.Errorf("real content must survive: %q", got)
	}
	if !strings.Contains(got, "## Section") {
		t.Errorf("headings must survive: %q", got)
	}
	// With no style text there is nothing to strip.
	if got := stripCalibrationEcho(article, ""); got != article {
		t.Error("empty style text must be a no-op")
	}
}

func TestTrimToLastSentence(t *testing.T) {
	cases := []struct{ in, want string }{
		{"A full stop here. Then a fragment", "A full stop here."},
		{"Ends cleanly already.", "Ends cleanly already."},
		{"A loss of 3.1 and then it cuts", ""}, // the '.' in 3.1 is not a boundary
		{"no terminator at all", ""},
		{"Quote closes here.” trailing bit", "Quote closes here.”"},
	}
	for _, c := range cases {
		if got := trimToLastSentence(c.in); got != c.want {
			t.Errorf("trimToLastSentence(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestWriteBudgetScalesWithClaims(t *testing.T) {
	// A thin ledger yields a short target near the floor; a dense one is capped
	// at the house maximum. min stays below max and never under the house floor.
	_, fewMax := writeBudget(2, rules.DefaultStyle())
	_, manyMax := writeBudget(200, rules.DefaultStyle())
	if fewMax >= manyMax {
		t.Errorf("more claims should allow a longer article: few=%d many=%d", fewMax, manyMax)
	}
	if manyMax != rules.MaxWords {
		t.Errorf("a dense ledger should reach the house maximum, got %d", manyMax)
	}
	for _, c := range []int{0, 1, 6, 20, 60, 500} {
		lo, hi := writeBudget(c, rules.DefaultStyle())
		if lo < rules.MinWords {
			t.Errorf("claims=%d: min %d below house floor %d", c, lo, rules.MinWords)
		}
		if hi > rules.MaxWords {
			t.Errorf("claims=%d: max %d above house ceiling %d", c, hi, rules.MaxWords)
		}
		if hi < lo+150 {
			t.Errorf("claims=%d: range too narrow: %d–%d", c, lo, hi)
		}
	}
}

func TestPromptBudgetLeavesHeadroomUnderTheLimit(t *testing.T) {
	for _, tc := range []struct{ lo, hi, wantHi int }{
		{2250, 3000, 2700}, // a dense ledger at the house maximum
		{500, 650, 585},    // a thin ledger at the floor
		{600, 610, 600},    // never below the minimum
	} {
		lo, hi := promptBudget(tc.lo, tc.hi)
		if lo != tc.lo || hi != tc.wantHi {
			t.Errorf("promptBudget(%d, %d) = %d-%d, want %d-%d", tc.lo, tc.hi, lo, hi, tc.lo, tc.wantHi)
		}
	}
}

func TestWriteNumPredictBoundedByBudgetAndCeiling(t *testing.T) {
	// A small budget produces a small cap; the ceiling always wins when lower.
	if got := writeTokenLimit(1000, 6000); got <= 1000 || got >= 6000 {
		t.Errorf("expected a token cap between the word count and the ceiling, got %d", got)
	}
	if got := writeTokenLimit(3000, 1500); got != 1500 {
		t.Errorf("ceiling must clamp the cap, got %d", got)
	}
}

func TestWritePassesBoundedNumPredict(t *testing.T) {
	// The write request must carry a positive token cap sized to the budget, not
	// the raw default, so a local model cannot pad toward its ceiling.
	cfg := testConfig(t)
	cfg.PredictLength = 6000 // the real default ceiling
	eng := okEngine("fake")
	_, errText, _ := drain(t, cfg, []engine.Engine{eng}, Job{Sources: []string{writeSource(t)}})
	if errText != "" {
		t.Fatalf("unexpected failure: %s", errText)
	}
	if eng.lastWritePred <= 0 {
		t.Errorf("write should receive a bounded NumPredict, got %d", eng.lastWritePred)
	}
	if eng.lastWritePred > cfg.PredictLength {
		t.Errorf("NumPredict %d exceeded ceiling %d", eng.lastWritePred, cfg.PredictLength)
	}
}

func TestSkipsUnreadableSource(t *testing.T) {
	cfg := testConfig(t)
	good := writeSource(t)
	bad := filepath.Join(t.TempDir(), "bad.xyz") // unsupported extension
	os.WriteFile(bad, []byte("x"), 0o644)
	done, errText, logs := drain(t, cfg, []engine.Engine{okEngine("fake")}, Job{Sources: []string{bad, good}})
	if errText != "" {
		t.Fatalf("should still succeed with one readable source: %s", errText)
	}
	if done.OutputPath == "" {
		t.Error("expected an article")
	}
	if !hasLog(logs, "skipped") {
		t.Errorf("expected a skip log, got %v", logs)
	}
}

func TestWarningsAreLoggedAndSaveTheArticle(t *testing.T) {
	cfg := testConfig(t)
	// A valid article containing a number absent from the claims produces a
	// faithfulness warning, which is logged (not fatal).
	eng := &fakeEngine{name: "fake", writer: func(int) (string, bool) {
		return validArticle(" It later reached 4242 in follow-up trials."), false
	}}
	done, errText, logs := drain(t, cfg, []engine.Engine{eng}, Job{Sources: []string{writeSource(t)}})
	if errText != "" {
		t.Fatalf("warnings should not fail the run: %s", errText)
	}
	if done.OutputPath == "" {
		t.Error("expected a saved article")
	}
	if !hasLog(logs, "review:") {
		t.Errorf("expected a review warning log, got %v", logs)
	}
}

func TestRetrySucceedsSecondAttempt(t *testing.T) {
	cfg := testConfig(t)
	cfg.WriteRetries = 1
	eng := &fakeEngine{name: "fake", writer: func(call int) (string, bool) {
		if call == 1 {
			return "# Bad\n\n## S\n\ntoo short.", false // fails validation
		}
		return validArticle("."), false // retry succeeds
	}}
	done, errText, logs := drain(t, cfg, []engine.Engine{eng}, Job{Sources: []string{writeSource(t)}})
	if errText != "" {
		t.Fatalf("retry should recover: %s", errText)
	}
	if done.OutputPath == "" || !hasLog(logs, "write retry") {
		t.Errorf("expected a retry log and a saved article, logs=%v", logs)
	}
	// The log names the rule that sent the draft back, not only how many
	// failed: without it a run that needs retries cannot say why.
	if !hasLog(logs, "write retry 1: article is ") {
		t.Errorf("expected the retry log to name the violation, logs=%v", logs)
	}
}

func hasLog(logs []string, sub string) bool {
	for _, l := range logs {
		if strings.Contains(l, sub) {
			return true
		}
	}
	return false
}

func TestTruncatedButAlreadyComplete(t *testing.T) {
	cfg := testConfig(t)
	// Backend reports Truncated=true but the text already ends on punctuation:
	// continueGeneration should break immediately without another call.
	eng := &fakeEngine{name: "fake", writer: func(int) (string, bool) { return validArticle("."), true }}
	done, errText, _ := drain(t, cfg, []engine.Engine{eng}, Job{Sources: []string{writeSource(t)}})
	if errText != "" {
		t.Fatalf("should succeed without a continuation: %s", errText)
	}
	if eng.writeCalls != 1 {
		t.Errorf("expected exactly one write call, got %d", eng.writeCalls)
	}
	if done.OutputPath == "" {
		t.Error("expected a saved draft")
	}
}

func TestContinueGenerationEdgeCases(t *testing.T) {
	cfg := testConfig(t)
	cfg.MaxContinue = 2

	t.Run("continuation error warns and returns trimmed", func(t *testing.T) {
		errEng := &fakeEngine{name: "fake", failAll: errors.New("engine error")}
		r := NewRunner(cfg, []engine.Engine{errEng}, nil)
		res := r.continueGeneration(context.Background(), "# Title\n\nA sentence. Incomplete part", "")
		if !strings.Contains(res, "A sentence.") || strings.Contains(res, "Incomplete part") {
			t.Errorf("unexpected trimmed result: %q", res)
		}
	})

	t.Run("empty continuation breaks", func(t *testing.T) {
		emptyEng := &fakeEngine{name: "fake", writer: func(int) (string, bool) { return "", false }}
		r := NewRunner(cfg, []engine.Engine{emptyEng}, nil)
		res := r.continueGeneration(context.Background(), "# Title\n\nA sentence. Incomplete part", "")
		if !strings.Contains(res, "A sentence.") {
			t.Errorf("unexpected result: %q", res)
		}
	})

	t.Run("an answer about the article is not added to it", func(t *testing.T) {
		eng := &fakeEngine{name: "fake", writer: func(int) (string, bool) {
			return "The article is already complete: it ends with its reference list, so I have no text to append.", false
		}}
		r := NewRunner(cfg, []engine.Engine{eng}, nil)
		if res := r.continueGeneration(context.Background(), "# Title\n\nA sentence. Incomplete part", ""); res != "# Title\n\nA sentence." {
			t.Errorf("%q", res)
		}
	})

	t.Run("no sentence found falls back to partial", func(t *testing.T) {
		errEng := &fakeEngine{name: "fake", failAll: errors.New("engine error")}
		r := NewRunner(cfg, []engine.Engine{errEng}, nil)
		res := r.continueGeneration(context.Background(), "no punctuation anywhere in this whole text", "")
		if res != "no punctuation anywhere in this whole text" {
			t.Errorf("expected original partial, got: %q", res)
		}
	})
}

func TestWriteGenerationFailure(t *testing.T) {
	cfg := testConfig(t)
	errEng := &fakeEngine{name: "fake", failAll: errors.New("write failed")}
	r := NewRunner(cfg, []engine.Engine{errEng}, nil)
	_, err := r.write(context.Background(), "prompt", "")
	if err == nil || !strings.Contains(err.Error(), "generation failed") {
		t.Errorf("expected generation failed error, got: %v", err)
	}
}

func TestExtractAlternatesNilOrExhausted(t *testing.T) {
	cfg := testConfig(t)
	r := NewRunner(cfg, nil, nil)
	refusal := errors.New("original refusal")
	if _, err := r.extractAlternates(context.Background(), "body", refusal, nil); err != refusal {
		t.Errorf("expected refusal with nil chain, got: %v", err)
	}
	cs := &chainState{cur: 1, engines: []engine.Engine{&fakeEngine{name: "f"}}}
	if _, err := r.extractAlternates(context.Background(), "body", refusal, cs); err != refusal {
		t.Errorf("expected refusal with exhausted chain, got: %v", err)
	}
}
