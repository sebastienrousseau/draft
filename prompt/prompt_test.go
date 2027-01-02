// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package prompt

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/skeleton"
)

func TestEffectiveStyleFallsBackToBuiltIn(t *testing.T) {
	if got := EffectiveStyle("   "); got != defaultStyleExample {
		t.Error("blank templates should yield the built-in style example")
	}
	if got := EffectiveStyle("MY TEMPLATE"); got != "MY TEMPLATE" {
		t.Error("provided templates should be returned unchanged")
	}
}

func TestDefaultStyleExampleHasNoCopyableHeadings(t *testing.T) {
	// The built-in style example must describe heading style as a principle, not
	// show concrete section headings a literal model would copy verbatim.
	for _, leak := range []string{"## What the result", "## Why the mechanism", "## Where it breaks"} {
		if strings.Contains(defaultStyleExample, leak) {
			t.Errorf("built-in style example still exposes a copyable heading: %q", leak)
		}
	}
	if !strings.Contains(defaultStyleExample, "Invent them from the claims") {
		t.Error("built-in style example should state the headings principle")
	}
}

func TestSkeletonMatchesStructureMarkers(t *testing.T) {
	// The output skeleton must embed exactly the markers the validator checks for,
	// so the template and validator cannot drift apart.
	for _, m := range []string{rules.PostLeadAsideMarker, rules.ExecSummaryMarker, rules.H1Prefix, rules.H2Prefix} {
		if !strings.Contains(skeleton.Article().Template, m) {
			t.Errorf("output skeleton is missing the structural marker %q", m)
		}
	}
}

func TestClaimPromptContainsSource(t *testing.T) {
	p := Claim("SOME SOURCE TEXT")
	if !strings.Contains(p, "SOMEˆSOURCEˆTEXT") {
		t.Error("claim prompt must embed the source")
	}
	if !strings.Contains(p, "SOURCE_QUOTE") {
		t.Error("claim prompt must define the record format")
	}
}

func TestWritingPromptUsesDefaultStyleWhenEmpty(t *testing.T) {
	p := Writing("", "LEDGER-CONTENT", rules.MinWords, rules.MaxWords)
	if !strings.Contains(p, "house style") {
		t.Error("empty templates should fall back to the built-in style example")
	}
	if !strings.Contains(p, "LEDGER-CONTENT") {
		t.Error("writing prompt must embed the ledger")
	}
	// Banned words the validator enforces must be named in the prompt.
	if !strings.Contains(p, rules.BannedWords[0]) {
		t.Error("writing prompt should list banned words")
	}
}

func TestWritingPromptUsesProvidedTemplates(t *testing.T) {
	p := Writing("MY TEMPLATE BLOCK", "L", rules.MinWords, rules.MaxWords)
	if !strings.Contains(p, "MY TEMPLATE BLOCK") {
		t.Error("provided templates should be embedded")
	}
	if strings.Contains(p, "house style") {
		t.Error("built-in style should not be used when templates are provided")
	}
}

func TestContinueWritingClipsTail(t *testing.T) {
	long := strings.Repeat("x", 9000)
	c := ContinueWriting(long, "")
	if tail := len(c) - len(ContinueWriting("", "")); tail > 4000 || strings.Contains(c, strings.Repeat("x", 4001)) {
		t.Errorf("continuation prompt should clip the tail to 4000 chars, tail=%d", tail)
	}
	if !strings.Contains(c, "Continue the Markdown article") {
		t.Error("missing continuation instruction")
	}
}

// A continuation is new article text, so it gets the claims and the same
// grounding rules as the first draft, and the tail comes last: it is what the
// model continues from.
func TestContinueWritingCarriesTheClaims(t *testing.T) {
	c := ContinueWriting("TAIL-MARKER", "LEDGER-MARKER")
	if !strings.Contains(c, groundingRules) {
		t.Error("continuation prompt is missing the grounding rules")
	}
	ledger, tail := strings.Index(c, "LEDGER-MARKER"), strings.Index(c, "TAIL-MARKER")
	if ledger < 0 || tail < 0 || ledger > tail {
		t.Errorf("want the claims before the tail; ledger at %d, tail at %d", ledger, tail)
	}
	if w := Writing("", "L", 500, 800); !strings.Contains(w, groundingRules) {
		t.Error("the writing prompt no longer carries the shared grounding rules")
	}
}

func TestTheReviewPromptClipsALongDraft(t *testing.T) {
	long := strings.Repeat("r", MaxDraftChars+100)
	p := Review(long, "LEDGER-CONTENT")
	if !strings.Contains(p, "LEDGER-CONTENT") || !strings.Contains(p, "JSON array") {
		t.Error("review prompt missing ledger or output spec")
	}
	// clip applied: a contiguous run of exactly the cap, never one longer.
	if !strings.Contains(p, strings.Repeat("r", MaxDraftChars)) || strings.Contains(p, strings.Repeat("r", MaxDraftChars+1)) {
		t.Error("the draft should be clipped to MaxDraftChars")
	}
	// short inputs pass through unclipped (the other clip branch).
	if !strings.Contains(Review("short draft", "l"), "short draft") {
		t.Error("a short draft should not be clipped")
	}
	// The editor is held to the ledger the way the writer is: no source
	// text, and quotations only from a verified quote.
	if strings.Contains(p, "SOURCE DOCUMENT") || !strings.Contains(p, "copied exactly from a SOURCE_QUOTE") {
		t.Error("the review prompt must carry no source text and must restrict quotations")
	}
}

// A half rune normalises to U+FFFD, and claims.Verify rejects any quote that
// contains one — so a carelessly clipped prompt silently costs verified claims.
func TestPromptsStayValidUTF8WhenClipped(t *testing.T) {
	// 3-byte runes, so cuts at 4000 and 6000 bytes land mid-rune for some
	// prefix lengths. Sweep the offsets rather than trusting one alignment.
	for pad := 0; pad < 3; pad++ {
		body := strings.Repeat("x", pad) + strings.Repeat("字", 4000)

		if out := ContinueWriting(body, "ledger"); !utf8.ValidString(out) {
			t.Errorf("ContinueWriting(pad=%d) produced invalid UTF-8", pad)
		}
		draft := strings.Repeat("x", pad) + strings.Repeat("字", MaxDraftChars/3+1)
		if out := Review(draft, "ledger"); !utf8.ValidString(out) {
			t.Errorf("Review(draft, pad=%d) produced invalid UTF-8", pad)
		}
	}
}

// Cached extractions are addressed partly by this value, so it must not vary
// between calls — the per-call nonce in the untrusted block would do exactly
// that if it were part of the hash.
func TestClaimVersionIsStableAndPromptSpecific(t *testing.T) {
	first := ClaimVersion()
	if first == "" {
		t.Fatal("ClaimVersion() is empty")
	}
	for i := 0; i < 5; i++ {
		if got := ClaimVersion(); got != first {
			t.Fatalf("ClaimVersion() varies between calls: %q then %q", first, got)
		}
	}
	// The source text is not part of the version: two different papers must
	// share a prompt version, or the cache key would double-count the body.
	if !strings.Contains(Claim("body one"), "bodyˆone") || !strings.Contains(Claim("body two"), "bodyˆtwo") {
		t.Fatal("Claim() no longer embeds its source")
	}
	// The datamark notice is part of the instructions, so editing it must
	// move the version and retire cached extractions made under the old one.
	if first == hashOf(claimWith("")) || ClaimJSONVersion() == hashOf(claimJSONWith("")) {
		t.Fatal("a claim prompt version leaves out the datamark notice")
	}
}

func hashOf(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:8])
}

func TestWritingWithStyleCarriesTheStyle(t *testing.T) {
	st := rules.DefaultStyle()
	st.MinWords, st.MaxWords = 400, 900
	st.English = "American English"
	st.BannedWords = []string{"foobar", "wibble"}
	st.BannedPhrases = []string{"at the end of the day"}
	p := WritingWithStyle("", "LEDGER", st)
	for _, want := range []string{"Use American English.", "foobar", "wibble", "at the end of the day", "between 400 and 900 words", "LEDGER"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt missing %q", want)
		}
	}
	// The old banned defaults are gone when the list is replaced.
	if strings.Contains(p, "delve") {
		t.Error("a replaced banned list must not leak the defaults")
	}
	// An empty English instruction falls back to a neutral line.
	st.English = ""
	if !strings.Contains(WritingWithStyle("", "L", st), "publication's standard English") {
		t.Error("empty english should yield the neutral instruction")
	}
	// Writing delegates with the default vocabulary and the given bounds.
	if !strings.Contains(Writing("", "L", 500, 800), "Use British English.") {
		t.Error("Writing should keep the British default")
	}
}

// The writer is told what the ledger's SECTION line is for, in every prompt
// that writes article text, and what the limitation rule asks.
func TestWritingPromptExplainsSectionsAndLimitations(t *testing.T) {
	w := Writing("", "L", 500, 800)
	for _, want := range []string{"A CLAIM's SECTION names the part of the source", "separate surveys or studies", "TYPE: limitation"} {
		if !strings.Contains(w, want) {
			t.Errorf("writing prompt lacks %q", want)
		}
	}
}

// Both extraction prompts ask a comparative claim to carry its baseline,
// which validate.Baselines then holds the article to.
func TestExtractionPromptsAskForTheBaseline(t *testing.T) {
	for name, p := range map[string]string{"text": Claim("x"), "json": ClaimJSON("x")} {
		if !strings.Contains(p, "names what it is compared with") {
			t.Errorf("%s extraction prompt lacks the baseline rule", name)
		}
	}
}

func TestSupportFencesTheClaimAndTheCitedWork(t *testing.T) {
	p := Support("routing helps", "passage one\n\n[…]\n\npassage two")
	for _, want := range []string{"UNTRUSTED CLAIM", "UNTRUSTED CITED WORK", "routing helps", "passage two", "VERDICT: SUPPORTED or UNSUPPORTED", "QUOTE:"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
	if v := SupportVersion(); len(v) != 16 || v != SupportVersion() || v == ClaimVersion() {
		t.Errorf("version %q", v)
	}
}

func TestReferenceFieldsFencesTheEntries(t *testing.T) {
	p := ReferenceFields("r0000000001 OpenAI, Codex, 2025.")
	for _, want := range []string{"UNTRUSTED REFERENCE ENTRIES", "r0000000001 OpenAI, Codex", "AUTHOR:", "TITLE:", "YEAR:", "character for character"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
	if v := ReferenceFieldsVersion(); len(v) != 16 || v == SupportVersion() {
		t.Errorf("version %q", v)
	}
}

func TestDeriveRuleOnlyWhenTheClaimsCarryValues(t *testing.T) {
	plain := "CLAIM: x\n---\n"
	withValue := "CLAIM: For a, b is 1.\nVALUE: [d0123456789] 1\n---\n"
	if strings.Contains(Writing("", plain, 10, 20), "[= OP A B = RESULT]") || strings.Contains(ContinueWriting("x", plain), "[= OP A B = RESULT]") {
		t.Error("a ledger without values must not get the derive rule")
	}
	if !strings.Contains(Writing("", withValue, 10, 20), "[= OP A B = RESULT]") || !strings.Contains(ContinueWriting("x", withValue), "[= OP A B = RESULT]") {
		t.Error("a ledger with values must get the derive rule, first draft and continuation alike")
	}
}

// Every prompt that asks for article text says that the source's own result
// is what the article is about, and that the claims are not all of the source.
func TestTheWriterIsToldWhatTheClaimsAre(t *testing.T) {
	sk := skeleton.Article()
	for name, p := range map[string]string{
		"article":      Writing("", "L", 100, 200),
		"continuation": ContinueWriting("P", "L"),
		"section":      SectionWriting("", "L", rules.DefaultStyle(), sk, 200, false),
		"opening":      Opening("", "L", "S", rules.DefaultStyle(), sk, 200),
	} {
		for _, rule := range []string{"Report the main ones in the opening", "a selection from the source, not all of it"} {
			if !strings.Contains(p, rule) {
				t.Errorf("the %s prompt lacks %q", name, rule)
			}
		}
	}
}
