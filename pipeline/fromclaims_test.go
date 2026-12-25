// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/skeleton"
	"github.com/sebastienrousseau/draft/validate"
)

// namer answers the two things a claims-built article asks a model for.
type namer struct {
	pick     string
	headings []string // one per call, the last repeated
	failAt   int      // the call that fails, from 1
	calls    int
}

func (n *namer) Name() string { return "ollama" }

func (n *namer) Generate(_ context.Context, req engine.Request) (engine.Result, error) {
	n.calls++
	if n.calls == n.failAt {
		return engine.Result{}, errors.New("the model stopped")
	}
	if strings.Contains(req.Prompt, "numbered list of claims") {
		return engine.Result{Text: n.pick}, nil
	}
	h := n.headings[0]
	if len(n.headings) > 1 {
		n.headings = n.headings[1:]
	}
	return engine.Result{Text: h}, nil
}

func builtRunner(t *testing.T, eng engine.Engine) *Runner {
	t.Helper()
	cfg := testConfig(t)
	cfg.WriteMode, cfg.WriteRetries, cfg.Skeleton = "claims", 2, skeleton.Article()
	return NewRunner(cfg, []engine.Engine{eng}, nil)
}

// siteRecords are n claims about different sites, enough words apart that no
// check takes two of them for one.
func siteRecords(n int) []claims.Record {
	places := []string{"Aberdeen", "Bristol", "Cardiff", "Dundee", "Exeter", "Falmouth", "Glasgow", "Hull", "Inverness", "Jarrow", "Kendal", "Leeds", "Margate", "Newquay", "Oban", "Perth", "Quorn", "Ripon"}
	out := make([]claims.Record, n)
	for i := range out {
		q := fmt.Sprintf("The %s site recorded %d faults in pump trial %d during winter", places[i%len(places)], 100+i, 200+i)
		out[i] = claims.Record{Claim: q, SourceQuote: q, Type: "definition", Strength: "demonstrated"}
	}
	return out
}

// Every sentence of the article is one of its claims: the model names it and
// orders it, and nothing else of the model's gets in.
func TestAnArticleIsBuiltFromItsClaims(t *testing.T) {
	eng := &namer{pick: "Claims 3, 1, 3, 99, 0", headings: []string{"Faults in the pump trial"}}
	r := builtRunner(t, eng)
	events := make(chan Event, 256)
	r.SetEvents(events)
	records := siteRecords(18)
	records[5].Type = "result"
	md, _, style, err := r.compose(context.Background(), records, "")
	if err != nil {
		t.Fatal(err)
	}
	close(events)
	warned := ""
	for e := range events {
		if w, ok := e.(WarnEvent); ok {
			warned += string(w)
		}
	}
	if !strings.Contains(warned, "quote or reword them before you publish") {
		t.Errorf("the run does not say whose words these are: %q", warned)
	}
	if style.MinWords != r.cfg.Style.MinWords {
		t.Errorf("held to %d words, want the house floor %d", style.MinWords, r.cfg.Style.MinWords)
	}
	if !strings.HasPrefix(md, "# Faults in the pump trial\n\n**The Cardiff site recorded 102 faults") {
		t.Errorf("opening:\n%.300s", md)
	}
	aside, body, _ := strings.Cut(md, "\n## ")
	for _, want := range []string{"TL;DR.</strong> The Aberdeen site", "trial 200 during winter. The Falmouth site", "<li>The Bristol site", "> - The "} {
		if !strings.Contains(aside, want) {
			t.Errorf("the opening lacks %q:\n%s", want, aside)
		}
	}
	for _, rec := range records {
		if strings.Count(body, rec.Claim+".") != 1 {
			t.Errorf("the sections state %q %d times", rec.Claim, strings.Count(body, rec.Claim+"."))
		}
	}
	if n := strings.Count(md, "\n## "); n != 3 {
		t.Errorf("%d sections", n)
	}
	style.MinWords = 0
	if errs := validate.ErrorsWithSkeleton(strings.Replace(md, "\n## Faults in the pump trial", "\n## One", 1), style, r.cfg.Skeleton); len(errs) != 1 || !strings.Contains(errs[0], "headed") {
		t.Errorf("faults: %v", errs)
	}
}

// Two sections cannot share a heading, and a heading in the model's own
// words is asked for once more, then replaced.
func TestAHeadingKeepsToItsClaims(t *testing.T) {
	const passage, plain = "The pump trial recorded 12 faults in Leeds.", "Findings, part 1"
	for _, c := range []struct {
		answers []string
		max     int
		want    string
		calls   int
	}{
		{[]string{"Faults the pump recorded"}, 0, "Faults the pump recorded", 1},
		{[]string{"A crisis for every pump", "faults in Leeds"}, 0, "Faults in Leeds", 2},
		{[]string{"A crisis for every pump"}, 0, plain, 2},
		{[]string{"Recorded 13 faults"}, 0, plain, 2},
		{[]string{"Faults the pump recorded"}, 24, "Faults the pump recorded", 1},
		{[]string{"Faults the pump recorded"}, 23, plain, 2},
	} {
		eng := &namer{headings: c.answers}
		got, err := builtRunner(t, eng).nameOf(context.Background(), passage, c.max, plain)
		if err != nil || got != c.want || eng.calls != c.calls {
			t.Errorf("%q, limit %d: %q after %d call(s), %v; want %q after %d", c.answers, c.max, got, eng.calls, err, c.want, c.calls)
		}
	}
}

func TestABuiltArticleStopsWithItsModel(t *testing.T) {
	for at := 1; at <= 3; at++ {
		eng := &namer{pick: "1", headings: []string{"Pump faults"}, failAt: at}
		if _, _, _, err := builtRunner(t, eng).compose(context.Background(), siteRecords(18), ""); err == nil || !strings.Contains(err.Error(), "the model stopped") {
			t.Errorf("call %d failed: %v", at, err)
		}
	}
}

// What does not read as a sentence of its own is left out.
func TestStandsAlone(t *testing.T) {
	for claim, want := range map[string]bool{
		"The pump cools the air in summer":               true,
		"The pump cools the air":                         false, // five words
		"It cools the air in every summer":               false,
		"The pump that we built cools the air":           false,
		"The pump cools the air as Table 3 shows":        false,
		"The pump cools the air as Appendix B shows":     false,
		"The pump cools the room as the table is set":    true,
		"The steps to cool the air are as follows":       false,
		strings.TrimSpace(strings.Repeat("pump ", 45)):   true,
		strings.TrimSpace(strings.Repeat("pump ", 46)):   false,
		"The method needs both pumps to cool the air":    true,
		"Both cool the air in the summer and the autumn": false,
		"Among them the pump cools the air":              false,
		"Cooling the air with one pump in summer":        false,
		"The pump can therefore cool only the air":       false,
		"The pump cools and that the air is dry":         false,
	} {
		if got := standsAlone(claims.Record{Claim: claim}); got != want {
			t.Errorf("%q: %v", claim, got)
		}
	}
	if standsAlone(claims.Record{Claim: "The pump cools the air in summer", Kind: claims.KindTable}) {
		t.Error("a table cell stands alone")
	}
}

func TestBuildable(t *testing.T) {
	r := builtRunner(t, &namer{})
	records := siteRecords(13)
	records[4].Claim = "It cools the air in every summer"
	kept, err := r.buildable(records)
	if err != nil || len(kept) != 12 || slices.Contains(kept, records[4]) || len(records) != 13 {
		t.Errorf("%d kept, %v", len(kept), err)
	}
	reworded := claims.Record{Claim: "One pump cools all of the air in summer"}
	if first := (claims.Record{Claim: "The pump cools the air in summer nights"}); !saysAgain(reworded, first) || saysAgain(reworded, records[0]) {
		t.Error("a claim said again in other words is told by the words the two share")
	}
	again := append(slices.Clone(records), claims.Record{Claim: "In winter the Hull site recorded 107 faults in pump trial 207"})
	if kept, err := r.buildable(again); err != nil || len(kept) != 12 {
		t.Errorf("a claim said again is kept: %d, %v", len(kept), err)
	}
	if _, err := r.buildable(kept[1:]); err == nil || !strings.Contains(err.Error(), "only 11 claim(s)") {
		t.Errorf("too few: %v", err)
	}
	r.cfg.WriteMode = "sections"
	if kept, err := r.buildable(records[:1]); err != nil || len(kept) != 1 {
		t.Errorf("another mode is filtered: %d, %v", len(kept), err)
	}
	r.cfg.WriteMode, r.cfg.Skeleton.RequiredHeadings = "claims", []string{"Methods"}
	if r.builtFromClaims() {
		t.Error("a skeleton that names its headings cannot be built this way")
	}
}

// A run with too few claims ends there, and one that breaks a rule is not
// handed back to the model to write.
func TestABuiltArticleIsNeverRewritten(t *testing.T) {
	eng := &namer{pick: "1", headings: []string{"Pump faults"}}
	r := builtRunner(t, eng)
	records := siteRecords(18)
	md, prompt, style, err := r.compose(context.Background(), records, "")
	if err != nil {
		t.Fatal(err)
	}
	style.MinWords = 5000
	before := eng.calls
	if _, err := r.validateWithRetry(context.Background(), prompt, md, records, style); err == nil || !strings.Contains(err.Error(), "after 0 retr") || eng.calls != before {
		t.Errorf("%v after %d more call(s)", err, eng.calls-before)
	}
}

func TestABuiltSentenceCitesWhatItsQuoteCites(t *testing.T) {
	rec := claims.Record{Claim: "Routing helps the pump to cool (Lu et al., 2024).", Cites: "r0123456789 rabcdefabcd"}
	if got := sentence(rec); got != "Routing helps the pump to cool [r0123456789] [rabcdefabcd]." {
		t.Errorf("%q", got)
	}
	if got := sentence(claims.Record{Claim: "The pump cools the air [Lu et al., 2019], the room,, and the hall"}); got != "The pump cools the air, the room, and the hall." {
		t.Errorf("%q", got)
	}
	if got := refs.StripMarkers(plainClaims([]claims.Record{rec})); got != "Routing helps the pump to cool." {
		t.Errorf("%q", got)
	}
}

// The skeleton decides which parts the opening has.
func TestABuiltOpeningFollowsItsSkeleton(t *testing.T) {
	r := builtRunner(t, &namer{})
	lead := siteRecords(leadClaims)
	lead[3].Claim = "Pumps with a head < 4 m & a filter failed"
	if got := r.builtOpening("T", lead); !strings.Contains(got, "<li>Pumps with a head &lt; 4 m &amp; a filter failed.</li>") {
		t.Errorf("a claim's signs are markup:\n%s", got)
	}
	r.cfg.Skeleton.PostLead, r.cfg.Skeleton.ExecutiveSummary = false, false
	if got := r.builtOpening("T", lead); got != "# T\n\n**"+lead[0].Claim+".**" {
		t.Errorf("%q", got)
	}
}

// Too few claims end the run before a word is written.
func TestARunWithTooFewClaimsToBuildFromFails(t *testing.T) {
	cfg := testConfig(t)
	cfg.WriteMode = "claims"
	eng := okEngine("fake")
	if _, errText, _ := drain(t, cfg, []engine.Engine{eng}, Job{Sources: []string{writeSource(t)}}); !strings.Contains(errText, "an article built from claims needs 12") || eng.writeCalls != 0 {
		t.Errorf("%q after %d write call(s)", errText, eng.writeCalls)
	}
}
