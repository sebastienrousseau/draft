// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/pdf"
	"github.com/sebastienrousseau/draft/rules"
)

func TestAThinSourceGetsAShorterArticle(t *testing.T) {
	for _, c := range []struct{ source, low, high, wantLow, wantHigh int }{
		{0, 1500, 2250, 1500, 2250},    // not counted
		{1000, 1000, 3000, 1000, 3000}, // as long as the least: not thin
		{999, 1000, 3000, 1000, 1998},  // just under
		{100, 600, 650, 600, 650},      // a band already as short
		{100, 1500, 2250, 487, 650},    // the shortest band
		{503, 1500, 2250, 754, 1006},   // F90
	} {
		if low, high := thinSourceBudget(c.source, c.low, c.high); low != c.wantLow || high != c.wantHigh {
			t.Errorf("%d words, band %d to %d: %d to %d, want %d to %d", c.source, c.low, c.high, low, high, c.wantLow, c.wantHigh)
		}
	}
}

func TestSectionsAreFewerForAShortArticle(t *testing.T) {
	records := make([]claims.Record, 60)
	whole := len(sectionGroupsFor(records, 0))
	for words, want := range map[int]int{100: 2, 750: 3, 100000: whole} {
		if got := len(sectionGroupsFor(records, words)); got != want {
			t.Errorf("%d words: %d sections, want %d", words, got, want)
		}
	}
	if got := sectionGroupsFor(nil, 500); len(got) != 0 {
		t.Errorf("no claims gave %d sections", len(got))
	}
}

func TestAWarningQuotesAtMostEightyBytes(t *testing.T) {
	exact := strings.Repeat("a", 80)
	for in, want := range map[string]string{
		" " + exact + " ":               exact,
		exact + "b":                     exact + "...",
		strings.Repeat("a", 79) + "é b": strings.Repeat("a", 79) + "...",
	} {
		if got := trimSnippet(in); got != want || !utf8.ValidString(got) {
			t.Errorf("%q = %q, want %q", in, got, want)
		}
	}
}

// With no readable source, the first failure is the one reported: for a scan,
// the advice on scans.
func TestTheFirstFailureIsReported(t *testing.T) {
	dir := t.TempDir()
	var bad []string
	for _, name := range []string{"a.first", "b.second"} {
		bad = append(bad, filepath.Join(dir, name))
		if err := os.WriteFile(bad[len(bad)-1], []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	r := NewRunner(config.Config{}, nil, nil)
	_, err := r.sections(context.Background(), bad)
	if err == nil || !strings.Contains(err.Error(), ".first") || strings.Contains(err.Error(), ".second") {
		t.Errorf("err = %v", err)
	}
	scan := filepath.Join("..", "internal", "pdf", "testdata", "no-text-layer.pdf")
	_, err = r.sections(context.Background(), []string{scan, scan})
	if want := "no readable text extracted from the source(s): " + pdf.ErrNoTextLayer.Error(); err == nil || err.Error() != want {
		t.Errorf("err = %v, want %s", err, want)
	}
}

// Refinement that was not asked for leaves the article as it is, unresolved
// markers and all.
func TestNoRefinementTouchesNothing(t *testing.T) {
	r := NewRunner(testConfig(t), nil, make(chan Event, 32))
	r.cfg.Refine = 0
	records := []claims.Record{
		{Claim: "For ours, accuracy is 0.82.", SourceQuote: "ours,0.82", Kind: claims.KindData},
		{Claim: "For base, accuracy is 0.74.", SourceQuote: "base,0.74", Kind: claims.KindData},
	}
	doc := "# T\n\nOurs is ahead by [= sub " + oursID + " " + baseID + " = 0.08].\n"
	if resolved, _ := r.inspectRefined(doc, records, rules.DefaultStyle(), nil); resolved == doc {
		t.Fatal("the fixture has nothing an inspection would change")
	}
	if got := r.refineDraft(context.Background(), doc, records, rules.DefaultStyle()); got != doc {
		t.Errorf("got %q", got)
	}
}

// A run given only a power check has no time limit.
func TestNoTimeLimitNeverRunsOut(t *testing.T) {
	ctx, cancel := WithSlicePolicy(context.Background(), 0, func() error { return nil })
	defer cancel()
	if err := ctx.Value(budgetKey{}).(*budget).tripped(); err != nil {
		t.Errorf("tripped: %v", err)
	}
}

// Each cue adds its own weight.
func TestEachCueWeighsOnItsOwn(t *testing.T) {
	plain := weightOf(claims.Record{SourceQuote: "The sample holds letters"}, false)
	if got := weightOf(claims.Record{SourceQuote: "One limitation is the sample"}, false); got != plain+1 {
		t.Errorf("a limitation weighs %d, a plain sentence %d", got, plain)
	}
	if got := weightOf(claims.Record{SourceQuote: "The sample holds letters", Type: "result"}, false); got != plain+1 {
		t.Errorf("a result weighs %d, a plain sentence %d", got, plain)
	}
}

func TestEveryCitationIsCounted(t *testing.T) {
	r := NewRunner(testConfig(t), nil, make(chan Event, 32))
	const one, two = "r0123456789", "rabcdef0123"
	records := []claims.Record{{Claim: "One fell.", SourceQuote: "One fell.", Cites: one + " " + two}}
	_, in := r.inspectRefined("# T\n\nOne fell ["+one+"]. One fell ["+two+"].\n", records, rules.DefaultStyle(), nil)
	if !slices.Equal(in.Cited, []string{one, two}) {
		t.Errorf("cited = %q, want both", in.Cited)
	}
}

// An edit with no reason is given one; one with a reason keeps it. A failed
// round is reported, and a finished one is not.
func TestARoundReportsItsReasonsAndFailures(t *testing.T) {
	for _, tc := range []struct {
		eng    *refineFakeEngine
		issues []string
		warned bool
	}{
		{&refineFakeEngine{replies: []string{`[{"find":"a","replace":"b","reason":"clearer"},{"find":"c","replace":"d","reason":" "}]`}}, []string{"clearer", "surgical refinement"}, false},
		{&refineFakeEngine{err: errors.New("gone")}, nil, true},
	} {
		cfg := testConfig(t)
		cfg.Refine = 1
		events := make(chan Event, 64)
		r := NewRunner(cfg, nil, events)
		r.chains[engine.KindEdit] = &chainState{engines: []engine.Engine{tc.eng}}
		issues, _, _ := r.proposeRefineEdits(context.Background(), "a c", "", 1)
		if !slices.Equal(issues, tc.issues) {
			t.Errorf("issues = %q, want %q", issues, tc.issues)
		}
		tc.eng.idx = 0
		r.refineDraft(context.Background(), "a c", nil, rules.DefaultStyle())
		close(events)
		stopped := false
		for e := range events {
			stopped = stopped || strings.Contains(fmt.Sprintf("%+v", e), "refinement stopped cleanly")
		}
		if stopped != tc.warned {
			t.Errorf("%v: reported a stop %v, want %v", tc.eng.err, stopped, tc.warned)
		}
	}
}

func TestHowLongARateLimitIsWaitedFor(t *testing.T) {
	limited := func(after time.Duration) error {
		return &engine.HTTPError{StatusCode: http.StatusTooManyRequests, RetryAfter: after}
	}
	for _, c := range []struct {
		after, wait time.Duration
		retry       bool
	}{
		{0, defaultRateLimitWait, true},
		{time.Second, time.Second, true},
		{maxRateLimitWait, maxRateLimitWait, true},
		{maxRateLimitWait + 1, 0, false},
	} {
		if wait, retry := retryWait(limited(c.after)); wait != c.wait || retry != c.retry {
			t.Errorf("Retry-After %v: %v, %v", c.after, wait, retry)
		}
	}
}
