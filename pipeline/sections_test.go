// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/validate"
)

var budgetPattern = regexp.MustCompile(`(?i)at most (\d+) words`)

// fakeBudgetCeiling is more words than any article's band. A fake writer
// asked for more fails at once: writing it out would hang the test, and a
// hang hides the miscounted budget that asked for it.
const fakeBudgetCeiling = 10000

// overshooter writes like the 4B model of 2026-12-21: every section 10%
// over the budget it was given, but a shortened section within it.
type overshooter struct {
	name string
	mu   sync.Mutex
	// calls counts write calls by kind: section, shorten, opening, whole.
	calls map[string]int
}

func (o *overshooter) Name() string { return o.name }

func words(n int, word string) string {
	return strings.TrimSpace(strings.Repeat(word+" ", n))
}

func (o *overshooter) Generate(_ context.Context, req engine.Request) (engine.Result, error) {
	budget := 0
	if m := budgetPattern.FindStringSubmatch(req.Prompt); m != nil {
		budget, _ = strconv.Atoi(m[1])
	}
	if budget > fakeBudgetCeiling {
		return engine.Result{}, fmt.Errorf("asked for %d words, more than any article", budget)
	}
	kind := "whole"
	text := "# Whole\n\n" + words(4000, "word") + "."
	switch {
	case strings.Contains(req.Prompt, "You are writing ONE section"):
		kind = "section"
		text = "## Section\n\n" + words(budget*11/10, "prose") + "."
	case strings.Contains(req.Prompt, "is too long"):
		kind = "shorten"
		text = "## Section\n\n" + words(budget-5, "prose") + "."
	case strings.Contains(req.Prompt, "You are writing the OPENING"):
		kind = "opening"
		text = "# Title\n\n**" + words(budget-5, "lead") + ".**"
	}
	o.mu.Lock()
	if o.calls == nil {
		o.calls = map[string]int{}
	}
	o.calls[kind]++
	o.mu.Unlock()
	return engine.Result{Text: text}, nil
}

func bandRecords(n int) []claims.Record {
	recs := make([]claims.Record, n)
	for i := range recs {
		q := fmt.Sprintf("Finding %d held in the trial.", i)
		recs[i] = claims.Record{Claim: q, SourceQuote: q, Type: "result", Strength: "demonstrated", Section: fmt.Sprintf("paper section %d", i/3+1)}
	}
	return recs
}

// P1.51: a model that overshoots each section's budget by a tenth still
// yields an article inside the band, after one shortening per section.
func TestSectionedWriteStaysInBand(t *testing.T) {
	cfg := testConfig(t)
	cfg.WriteMode = "sections"
	eng := &overshooter{name: "fake"}
	r := NewRunner(cfg, []engine.Engine{eng}, nil)
	records := bandRecords(24)
	markdown, _, style, err := r.compose(context.Background(), records, r.writerText(records))
	if err != nil {
		t.Fatal(err)
	}
	n := validate.WordCount(markdown)
	if n < style.MinWords || n > style.MaxWords {
		t.Errorf("article is %d words, band %d-%d", n, style.MinWords, style.MaxWords)
	}
	sections := strings.Count(markdown, "\n## ")
	if sections < 3 || eng.calls["section"] != sections || eng.calls["shorten"] != sections || eng.calls["opening"] != 1 || eng.calls["whole"] != 0 {
		t.Errorf("%d sections from calls %v", sections, eng.calls)
	}
	if !strings.HasPrefix(markdown, "# Title") {
		t.Errorf("the opening does not lead: %.40q", markdown)
	}
}

// Sectioned writing is the default for a local writer only; whole and
// sections can be forced either way.
func TestWriteModeDefaultsToSectionsForOllamaOnly(t *testing.T) {
	cases := []struct {
		mode, engine string
		want         bool
	}{
		{"", "ollama", true},
		{"", "claude", false},
		{"", "api:local", true},
		{"whole", "ollama", false},
		{"sections", "claude", true},
	}
	for _, tc := range cases {
		r := NewRunner(config.Config{WriteMode: tc.mode}, []engine.Engine{&overshooter{name: tc.engine}}, nil)
		if got := r.sectioned(); got != tc.want {
			t.Errorf("mode %q engine %s: sectioned %v, want %v", tc.mode, tc.engine, got, tc.want)
		}
	}
}

// stopper stops mid-sentence, as a model does at its token limit.
type stopper struct{}

func (stopper) Name() string { return "fake" }
func (stopper) Generate(_ context.Context, req engine.Request) (engine.Result, error) {
	req.OnChunk("## Part")
	return engine.Result{Text: "## Part\n\nThe first sentence is whole. The second stops in", Truncated: true}, nil
}

// A part that stopped mid-sentence is cut back to its last whole sentence
// rather than continued: a section is short, and a continuation would
// cost another call for a few words.
func TestASectionStoppedMidSentenceIsTrimmed(t *testing.T) {
	r := NewRunner(testConfig(t), []engine.Engine{stopper{}}, nil)
	got, err := r.writePart(context.Background(), "prompt", 100)
	if err != nil || !strings.HasSuffix(got, "The first sentence is whole.") {
		t.Errorf("writePart = %q, %v", got, err)
	}
}

// failOn wraps the overshooter and fails the write call of one kind.
type failOn struct {
	overshooter
	kind string
}

func (f *failOn) Generate(ctx context.Context, req engine.Request) (engine.Result, error) {
	for kind, marker := range map[string]string{"section": "You are writing ONE section", "shorten": "is too long", "opening": "You are writing the OPENING"} {
		if kind == f.kind && strings.Contains(req.Prompt, marker) {
			return engine.Result{}, fmt.Errorf("%s down", kind)
		}
	}
	return f.overshooter.Generate(ctx, req)
}

// A failed call at any step fails the write, as a whole-article call does:
// the chain's fallback has already run by then.
func TestASectionedWriteFailsWithItsCall(t *testing.T) {
	for _, kind := range []string{"section", "shorten", "opening"} {
		cfg := testConfig(t)
		cfg.WriteMode, cfg.NoFallback = "sections", true
		r := NewRunner(cfg, []engine.Engine{&failOn{overshooter: overshooter{name: "fake"}, kind: kind}}, nil)
		records := bandRecords(12)
		if _, _, _, err := r.compose(context.Background(), records, r.writerText(records)); err == nil || !strings.Contains(err.Error(), kind+" down") {
			t.Errorf("%s failing: err %v", kind, err)
		}
	}
}

// A skeleton that names its headings is written whole: sections choose
// their own headings and could not promise the required ones.
func TestRequiredHeadingsAreWrittenWhole(t *testing.T) {
	r := NewRunner(config.Config{WriteMode: "sections"}, []engine.Engine{&overshooter{name: "ollama"}}, nil)
	r.cfg.Skeleton.RequiredHeadings = []string{"Related Work"}
	if r.sectioned() {
		t.Error("a skeleton with required headings was written by section")
	}
}

// lengthener answers a request to shorten with something longer.
type lengthener struct{ overshooter }

func (l *lengthener) Generate(ctx context.Context, req engine.Request) (engine.Result, error) {
	if strings.Contains(req.Prompt, "is too long") {
		return engine.Result{Text: "## Section\n\n" + words(900, "longer") + "."}, nil
	}
	return l.overshooter.Generate(ctx, req)
}

// A shortening that comes back longer is not taken: the section stays as
// first written, and validation judges the article as usual.
func TestALongerShorteningIsIgnored(t *testing.T) {
	r := NewRunner(testConfig(t), []engine.Engine{&lengthener{overshooter{name: "fake"}}}, nil)
	got, err := r.writeSection(context.Background(), "You are writing ONE section, at most 100 words", "", 100)
	if err != nil || validate.WordCount(got) != 111 {
		t.Errorf("section of %d words, %v; want the 111-word original", validate.WordCount(got), err)
	}
}

// A paragraph past the skeleton's sentence limit is split where its
// sentences end, with no generation spent on it.
func TestALongParagraphIsSplitWithoutARewrite(t *testing.T) {
	eng := &overshooter{name: "fake"}
	r := NewRunner(config.Config{WriteRetries: 1}, []engine.Engine{eng}, nil)
	md := validArticle("\n\nOne fact held. Two facts held. Three facts held. Four facts held. Five facts held.")
	out, err := r.validateWithRetry(context.Background(), "base prompt", md, nil, rules.DefaultStyle())
	if err != nil || len(eng.calls) != 0 {
		t.Fatalf("validateWithRetry = %v after %d call(s)", err, len(eng.calls))
	}
	if !strings.Contains(out, "Two facts held.\n\nThree facts held.") {
		t.Errorf("the paragraph was not split at a sentence end:\n%s", out[len(out)-120:])
	}
}

// severalSections answers each section call with more than was asked for.
type severalSections struct{ text string }

func (severalSections) Name() string { return "fake" }

func (e severalSections) Generate(context.Context, engine.Request) (engine.Result, error) {
	return engine.Result{Text: e.text}, nil
}

func TestASectionCallYieldsOneSection(t *testing.T) {
	const first = "## Rail\n\nRail carried more.\n\n### Why\n\nIt was cheaper."
	const code = "## Rail\n\n```sh\n## b\n```\n\nDone."
	for text, want := range map[string]string{
		first + "\n\n## Rail again\n\nRail carried more, again.": first,
		first: first,
		code:  code,
		"No heading.\n\n## Rail\n\nIt was cheaper.": "No heading.\n\n## Rail\n\nIt was cheaper.",
	} {
		r, log := loggingRunner(severalSections{text})
		got, err := r.writeSection(t.Context(), "Write.", "", 400)
		if err != nil || got != want {
			t.Errorf("got %q, %v; want %q", got, err, want)
		}
		if logged := strings.Contains(log(), "kept the first of 2 sections"); logged != (text != want) {
			t.Errorf("%q: logged %v", text, logged)
		}
	}
}

// A shortened section is held to one section too.
func TestAShorterSectionIsOneSection(t *testing.T) {
	w := &answers{texts: []string{
		"## Rail\n\n" + strings.Repeat("Rail carried more freight. ", 20),
		"## Rail\n\nRail carried more.\n\n## Again\n\nIt did.",
	}}
	got, err := partsRunner(w).writeSection(t.Context(), "Write.", "", 40)
	if err != nil || got != "## Rail\n\nRail carried more." {
		t.Errorf("got %q, %v", got, err)
	}
}

// F90 (P1.51): a short 500-word source that yields 39 overlapping claims must
// not ask a sectioned local writer for 2,250 to 3,000 words (a 4.5x expansion
// that forced qwen3.5:4b to invent filler sentences).
func TestThinSourceScalesSectionedBudgetOnLocalWriter(t *testing.T) {
	cfg := testConfig(t)
	cfg.WriteMode = "sections"
	eng := &overshooter{name: "ollama"}
	r := NewRunner(cfg, []engine.Engine{eng}, nil)
	r.sourceWords = 503
	records := bandRecords(39)
	markdown, _, style, err := r.compose(context.Background(), records, r.writerText(records))
	if err != nil {
		t.Fatal(err)
	}
	if style.MaxWords > 1050 {
		t.Errorf("thin-source MaxWords = %d, want <= 1050 for 503 source words", style.MaxWords)
	}
	n := validate.WordCount(markdown)
	if n < style.MinWords || n > style.MaxWords {
		t.Errorf("article is %d words, want within scaled band %d-%d", n, style.MinWords, style.MaxWords)
	}
	// Very tiny sourceWords (< 100) still clamps cleanly to the 650-word cap.
	minW, maxW := thinSourceBudget(50, 2250, 3000)
	if minW != 487 || maxW != 650 {
		t.Errorf("tiny thinSourceBudget = (%d, %d), want (487, 650)", minW, maxW)
	}
	// When capWords >= maxWords, thinSourceBudget leaves the band unchanged.
	if lo, hi := thinSourceBudget(450, 600, 800); lo != 600 || hi != 800 {
		t.Errorf("already-compact thinSourceBudget = (%d, %d), want (600, 800)", lo, hi)
	}
	// Small maxWords reduces sectionGroupsFor to 2 sections.
	if g := sectionGroupsFor(records, 600); len(g) != 2 {
		t.Errorf("sectionGroupsFor(600) = %d groups, want 2", len(g))
	}
}
