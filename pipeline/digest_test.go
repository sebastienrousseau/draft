// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/pdf"
	"github.com/sebastienrousseau/draft/skeleton"
	"github.com/sebastienrousseau/draft/validate"
)

var sitePat = regexp.MustCompile(`The (\w+) site recorded (\d+) faults in pump trial (\d+) during winter`)

var namedSite = regexp.MustCompile(`(\w+) site`)

// quoter answers the three things a digest asks a model for.
type quoter struct {
	pick   string
	drifts string // the site it says something else about
	head   []string
	topic  string // its answer when asked for a topic
	failAt int    // the call that fails, from 1
	calls  int
	list   string // the claims it was shown to pick from
}

func (q *quoter) Name() string { return "claude" }

func (q *quoter) Generate(_ context.Context, req engine.Request) (engine.Result, error) {
	q.calls++
	if q.calls == q.failAt {
		return engine.Result{}, errors.New("the model stopped")
	}
	if strings.Contains(req.Prompt, "numbered list of statements") {
		q.list = req.Prompt
		return engine.Result{Text: q.pick}, nil
	}
	if strings.Contains(req.Prompt, "Name the topic") {
		return engine.Result{Text: q.topic}, nil
	}
	m := sitePat.FindStringSubmatch(req.Prompt)
	if strings.Contains(req.Prompt, "Restate it") {
		if m[1] == q.drifts {
			return engine.Result{Text: "Every pump on earth will soon fail without warning."}, nil
		}
		return engine.Result{Text: fmt.Sprintf("During winter, pump trial %s recorded %s faults at the %s site.", m[3], m[2], m[1])}, nil
	}
	if len(q.head) > 0 {
		h := q.head[0]
		if len(q.head) > 1 {
			q.head = q.head[1:]
		}
		return engine.Result{Text: h}, nil
	}
	return engine.Result{Text: namedSite.FindStringSubmatch(req.Prompt)[1] + " pump faults"}, nil
}

func digestRunner(t *testing.T, eng engine.Engine) *Runner {
	t.Helper()
	cfg := testConfig(t)
	var err error
	if cfg.Skeleton, err = skeleton.Load("digest", ""); err != nil {
		t.Fatal(err)
	}
	cfg.WriteRetries, cfg.Style.MinWords, cfg.Style.MaxWords = 2, cfg.Skeleton.MinWords, cfg.Skeleton.MaxWords
	return NewRunner(cfg, []engine.Engine{eng}, nil)
}

// siteRecords are n claims about different sites, enough words apart that no
// check takes two of them for one.
func siteRecords(n int) []claims.Record {
	places := []string{"Aberdeen", "Bristol", "Cardiff", "Dundee", "Exeter", "Falmouth", "Glasgow", "Hull", "Inverness", "Jarrow", "Kendal", "Leeds", "Margate", "Newquay", "Oban", "Perth", "Quorn", "Ripon"}
	out := make([]claims.Record, n)
	for i := range out {
		q := fmt.Sprintf("The %s site recorded %d faults in pump trial %d during winter", places[i%len(places)], 100+i, 200+i)
		out[i] = claims.Record{Claim: q, SourceQuote: q, Type: "result", Strength: "demonstrated", Section: "trial.pdf section 2", Page: 1 + i/2}
	}
	return out
}

// A digest is quotations, each verbatim, and sentences each held to one.
func TestADigestQuotesItsSource(t *testing.T) {
	r := digestRunner(t, &quoter{pick: "Statements 3, 1, 3, 99, 0, 7, 9", drifts: "Aberdeen"})
	records := siteRecords(18)
	records[10].Type = "limitation"
	records[16].Type = "method"
	md, prompt, style, err := r.compose(context.Background(), records, "")
	if err != nil {
		t.Fatal(err)
	}
	if style.MinWords != 200 || style.MaxWords != 1500 {
		t.Errorf("held to %d to %d words", style.MinWords, style.MaxWords)
	}
	top, body, _ := strings.Cut(md, "\n## ")
	if !strings.Contains(top, "\n\n**During winter, pump trial 202 recorded 102 faults at the Cardiff site.**\n\n") {
		t.Errorf("the standfirst is not the first finding picked:\n%s", top)
	}
	// Picked and restated, then the results left, then the limitation.
	for i, site := range []string{"Glasgow", "Inverness", "Bristol", "Dundee", "Kendal"} {
		points := strings.Split(top, "\n> * ")
		if len(points) != 6 || !strings.Contains(points[i+1], site) {
			t.Errorf("key point %d is not %s:\n%s", i+1, site, top)
		}
	}
	if !strings.Contains(top, "> * **Scope:** During winter, pump trial 210") || strings.Contains(md, "on earth") {
		t.Errorf("top:\n%s", top)
	}
	// The sections follow the source, each quoting it.
	at := -1
	for _, i := range []int{1, 2, 3, 6, 8, 10} {
		next := strings.Index(body, "> \""+records[i].SourceQuote+"\"\n>\n> — **trial.pdf**")
		if next <= at {
			t.Errorf("record %d is quoted at %d, after %d", i, next, at)
		}
		at = next
	}
	if n := strings.Count(md, "\n## "); n != 6 {
		t.Errorf("%d sections", n)
	}
	// Aberdeen drifted when it was said again, and is Bristol's context: that
	// is quoted, so it cannot drift. Dundee's two before are findings.
	for _, want := range []string{"Earlier on the same page, the source says: \"The Aberdeen site", "**Context:** No earlier sentence is quoted with this one.", "On the page before, the source says: \"The Falmouth site"} {
		if !strings.Contains(body, want) {
			t.Errorf("no context %q in:\n%s", want, body)
		}
	}
	_, table, _ := strings.Cut(body, "### Selected Paraphrases & Data Points")
	if n := strings.Count(table, " | Verified |"); n != maxDataPoints {
		t.Errorf("%d data points:\n%s", n, table)
	}
	for _, i := range []int{1, 2, 3, 6, 8, 10, 5, 7, 9} {
		if strings.Contains(table, fmt.Sprintf("trial %d ", 200+i)) {
			t.Errorf("record %d is told again in the table:\n%s", i, table)
		}
	}
	if strings.Index(table, "trial 204 ") > strings.Index(table, "trial 211 ") {
		t.Errorf("the table is out of the source's order:\n%s", table)
	}
	got, err := r.validateWithRetry(context.Background(), prompt, md, records, style)
	if err != nil || got != md {
		t.Errorf("the finished digest was refused or changed: %v", err)
	}
}

// A digest no rule passes is not handed to the model to write.
func TestADigestIsNeverRewritten(t *testing.T) {
	eng := &quoter{pick: "1"}
	r := digestRunner(t, eng)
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

func TestADigestStopsWithItsModel(t *testing.T) {
	const pick = "3, 6, 9, 12, 14, 16"
	records := siteRecords(18)
	records[17].Type = "limitation"
	whole := &quoter{pick: pick}
	if md, _, _, err := digestRunner(t, whole).compose(context.Background(), records, ""); err != nil || !strings.Contains(md, "the source says:") {
		t.Fatalf("%v\n%s", err, md)
	}
	for at := 1; at <= whole.calls; at++ {
		if _, _, _, err := digestRunner(t, &quoter{pick: pick, failAt: at}).compose(context.Background(), records, ""); err == nil || !strings.Contains(err.Error(), "the model stopped") {
			t.Errorf("call %d of %d failed: %v", at, whole.calls, err)
		}
	}
}

func TestADigestNeedsFindings(t *testing.T) {
	records := siteRecords(5)
	r := digestRunner(t, &quoter{pick: "1", drifts: "Bristol"})
	if _, err := r.writeDigest(context.Background(), records); err != nil {
		t.Errorf("four findings are enough: %v", err)
	}
	if _, err := r.writeDigest(context.Background(), records[:4]); err == nil || !strings.Contains(err.Error(), "only 3 finding(s)") {
		t.Errorf("three findings: %v", err)
	}
}

func TestOnlyAWholeStatementIsQuotable(t *testing.T) {
	word := func(n int) string { return "Pump" + strings.Repeat(" pump", n-1) }
	for quote, want := range map[string]bool{
		word(8):  true,
		word(7):  false,
		word(45): true,
		word(46): false,
		"the pump cools the air in summer and winter":                                                   false,
		"40 pumps cool the air in summer and winter":                                                    true,
		"Some were broken early in their respective competitions using straightforward methods.":        false,
		"Some pumps were broken early in their competitions using straightforward methods.":             true,
		"No late ICANS was observed during outpatient follow-up of 18, 13, and 9 months, respectively.": false,
		"The mean latency of the pump and the fan was 0.7 s and 0.9 s, respectively.":                   true,
		"At 1.25× the nominal task size, the proposed agent and DQN are equal (13.7% and 13.8%).":       false,
		"At 1.25× the nominal task size, the failure rates of both agents are equal (13.7% and 13.8%).": true,
		"It cools the air in summer and in the winter":                                                  false,
		"The pump cools the air as Table 3 shows it to":                                                 false,
		"The pump cools the room as the table is set out":                                               true,
		"The pump cools the *air* in summer and winter":                                                 false,
		"The pump cools the \"air\" in summer and winter":                                               false,
		"The pump cools the air by 𝑥 degrees in summer":                                                 false,
		"The pump is the strongest in this respect by far":                                              false,
		"GPT-5.5 does this most aggressively, firing hundreds of scripted sessions":                     false,
		"The informed heuristics do not reach this region by far":                                       false,
		"As a result the pump cools the air in winter too":                                              false,
		"Mythos 5 does so on roughly eight of the ciphers":                                              false,
		// Seen in four digests on 2026-12-26: 2 to the 64th, a note's number,
		// and a sentence about a table the reader does not have.
		"The scheme can sign up to 264 messages with one key pair":           false,
		"The authors in4 noted that the pump cools the air in winter":        false,
		"The table below provides the sizes of the keys for each of them":    false,
		"The corresponding rates for the other learners are 20.3% and 33.1%": false,
		"Standard DDPG shows a similar failure rate of about 23% here":       false,
		"The scheme can sign up to 200 messages with one SHA3 key pair":      true,
		// And on 2026-12-30: 2 to the 90th, and two that lean on a list.
		"The best attack has a runtime of 290 operations against the scheme":   false,
		"Fourth, Tier 2 and the challenge set remain far from saturated":       false,
		"Others are considered broken only in a theoretical sense by now":      false,
		"115 of 119 servers (96.6%) exhibited at least one C1 flaw":            false,
		"Finding 3.3: Delegated authorization is common in the dataset":        false,
		"Similarly24, reported a cooperative approach for resource allocation": false,
		"The proposed agent uses about 13% less device energy in the trial":    false,
		"The proposed agent uses about 13% less device energy than DQN does":   true,
		// And on 2026-12-31: a square on the line, and the start of a proof.
		"The attention has O(n2 ) memory complexity in the sequence length": false,
		"The search has O(n log n) time complexity in the sequence length":  true,
		"Suppose the mass of the heat pump is multiplied by a factor k":     false,
		"First light on the pump came in summer and not in winter":          true,
		"The pump\ncools the   air in summer and winter too":                true,
	} {
		if got := quotable(claims.Record{SourceQuote: quote}); got != want {
			t.Errorf("%q: %v", quote, got)
		}
	}
	if quotable(claims.Record{SourceQuote: word(8), Kind: claims.KindTable}) {
		t.Error("a table cell is quoted")
	}
}

func TestAQuotationClosesItsSentence(t *testing.T) {
	const body = "Among the servers, 81 integrate with external\nproviders. The pump cools the air. The fan costs 3.5 pounds. It is quiet"
	for quote, want := range map[string]bool{
		"81 integrate with external":           false,
		"81 integrate with external providers": false,
		"The pump cools the air.":              true,
		"The fan costs 3":                      false,
		"It is quiet":                          true,
		"The pump heats the air":               false,
	} {
		if got := closesSentence(quote, body); got != want {
			t.Errorf("%q: %v", quote, got)
		}
	}
	for body, want := range map[string]bool{"Fan: It is quiet.": false, "At night, It is quiet.": false, "It is dark. It is quiet.": true} {
		if closesSentence("It is quiet", body) != want {
			t.Errorf("in %q: want %v", body, want)
		}
	}
	if !closesSentence("It is quiet", "It is quiet.") {
		t.Error("a full stop at the end of the text closes a sentence")
	}
}

func TestTooFewFindingsMakeNoDigest(t *testing.T) {
	r := digestRunner(t, &quoter{})
	records := siteRecords(7)
	var body strings.Builder
	for _, rec := range records {
		body.WriteString(rec.SourceQuote)
		if rec == records[4] {
			body.WriteString(" and spring") // cut short, so it cannot be quoted
		}
		body.WriteString(". ")
	}
	again := records[1]
	again.Claim = "In winter the Bristol site recorded 101 faults in pump trial 201"
	records = append(records, again)
	records[2].SourceQuote = "it is quiet"
	sections := []pdf.Section{{Label: "other.pdf section 1"}, {Label: "trial.pdf section 2", Body: body.String()}}
	kept, err := r.digestible(records, sections)
	if err != nil || len(kept) != 5 || slices.Contains(kept, records[2]) || slices.Contains(kept, again) {
		t.Errorf("%d kept, %v", len(kept), err)
	}
	if kept, err := r.digestible(records[:6], sections); err != nil || len(kept) != minFindings {
		t.Errorf("%d kept, %v", len(kept), err)
	}
	if _, err := r.digestible(records[:4], sections); err == nil || !strings.Contains(err.Error(), "only 3 finding(s)") {
		t.Errorf("too few: %v", err)
	}
	r.cfg.Skeleton = skeleton.Article()
	if kept, err := r.digestible(records[:1], nil); err != nil || len(kept) != 1 {
		t.Errorf("another shape is filtered: %d, %v", len(kept), err)
	}
}

func TestALostHyphenIsNoticed(t *testing.T) {
	hyphened := joinedHyphens([]pdf.Section{{Body: "It uses SLH-DSA and state-of-the-art keys - now"}})
	for quote, want := range map[string]bool{
		"SLHDSA is small": true, "SLH-DSA is small": false, "Slhdsa": true, "stateoftheart": true, "keys now": false,
	} {
		if lostHyphen(quote, hyphened) != want {
			t.Errorf("%q: want %v", quote, want)
		}
	}
	records := siteRecords(5)
	var body strings.Builder
	for _, rec := range records {
		body.WriteString(rec.SourceQuote + ". ")
	}
	sections := []pdf.Section{{Label: "trial.pdf section 2", Body: body.String()}, {Label: "trial.pdf section 3", Body: "Bris-tol"}}
	kept, err := digestRunner(t, &quoter{}).digestible(records, sections)
	if err != nil || len(kept) != 4 || slices.Contains(kept, records[1]) {
		t.Errorf("%d kept, %v", len(kept), err)
	}
}

func TestAFindingToldAgainIsNoticed(t *testing.T) {
	claim := func(s string) claims.Record { return claims.Record{Claim: s} }
	first := claim("The pump cools the air in summer nights")
	if !saysAgain(claim("One pump cools all of the air in summer"), first) || saysAgain(claim("One pump cools 3 of the air in summer"), first) {
		t.Error("a claim said again in other words is told by the words the two share, unless its figures differ")
	}
	// Three of five words is the most two claims may share.
	if saysAgain(claim("red green blue four five"), claim("red green blue six seven")) || !saysAgain(claim("red green blue four five"), claim("red green blue four seven")) {
		t.Error("the bound on shared words moved")
	}
}

func TestALimitationIsAmongTheFindings(t *testing.T) {
	records := siteRecords(9)
	lead := []restated{{records[0], "a"}, {records[1], "b"}}
	for _, c := range []struct {
		limits []int
		drifts string
		want   int // the last finding
		rest   int
	}{{nil, "", 1, 7}, {[]int{0, 5}, "", 1, 7}, {[]int{5, 6}, "", 5, 7}, {[]int{5, 6}, "Falmouth", 6, 7}, {[]int{5}, "Falmouth", 1, 7}} {
		marked := slices.Clone(records)
		for _, i := range c.limits {
			marked[i].Type = "limitation"
		}
		lead[0].rec, lead[1].rec = marked[0], marked[1]
		r := digestRunner(t, &quoter{drifts: c.drifts})
		got, rest, err := r.withLimitation(context.Background(), lead, marked[2:])
		if err != nil || len(got) != 2 || got[0] != lead[0] || got[1].rec != marked[c.want] || len(rest) != c.rest || slices.Contains(rest, got[1].rec) {
			t.Errorf("limitations %v, %q drifting: %v and %d left, %v", c.limits, c.drifts, got, len(rest), err)
		}
	}
	marked := slices.Clone(records)
	marked[5].Type = "limitation"
	if _, _, err := digestRunner(t, &quoter{failAt: 1}).withLimitation(context.Background(), lead, marked[2:]); err == nil {
		t.Error("a model that stopped went unnoticed")
	}
}

// The headline is not the sentence printed right under it.
func TestTheHeadlineIsNotTheStandfirst(t *testing.T) {
	r := digestRunner(t, &quoter{pick: "1", head: []string{"During winter, pump trial 200 recorded 100 Faults at the Aberdeen site"}})
	md, err := r.writeDigest(context.Background(), siteRecords(8))
	if err != nil || !strings.Contains(md, "\n# What the Source Reports\n") {
		t.Errorf("%v\n%s", err, md)
	}
}

// One finding names a whole paper badly, so the paper's own title comes first.
func TestADigestIsNamedForItsSource(t *testing.T) {
	r := digestRunner(t, &quoter{pick: "1", head: []string{"Pump trial recorded faults"}})
	for title, want := range map[string]string{"Pumps in Winter": "A digest of Pumps in Winter", "": "Pump trial recorded faults"} {
		r.sources = map[string]sourceInfo{"trial.pdf": {Title: title, Author: "Lee"}}
		md, err := r.writeDigest(context.Background(), siteRecords(8))
		if err != nil || !strings.Contains(md, "\n# "+want+"\n") {
			t.Errorf("%q: %v\n%.300s", title, err, md)
		}
	}
}

// A headline that claims a first place says among what, or is not used.
func TestAHeadlineKeepsWhatItIsFirstAmong(t *testing.T) {
	const line = "Under nominal conditions, the proposed agent reaches the lowest mean latency at 1.027 s among learning methods."
	r := digestRunner(t, &quoter{head: []string{"Proposed agent reaches lowest mean latency", "Lowest mean latency among learning methods"}})
	got, err := r.nameOf(context.Background(), "", line, "", r.fitsTitle)
	if err != nil || got != "Lowest mean latency among learning methods" {
		t.Errorf("%q, %v", got, err)
	}
}

func TestOnlyAPlainQuotationIsRestated(t *testing.T) {
	words := func(n int) string { return strings.TrimSpace(strings.Repeat("pump ", n)) }
	for quote, want := range map[string]bool{
		words(30): true, words(31): false, "The pump cools; the fan dries": false,
		words(14) + ": one": true, words(15) + ": one": false,
	} {
		if restatable(quote) != want {
			t.Errorf("%q: want %v", quote, want)
		}
	}
	eng := &quoter{}
	if line, err := digestRunner(t, eng).restate(context.Background(), words(31)); line != "" || err != nil || eng.calls != 0 {
		t.Errorf("%q, %v after %d call(s)", line, err, eng.calls)
	}
}

// onlyAnswer gives one answer to everything.
type onlyAnswer string

func (onlyAnswer) Name() string { return "claude" }

func (a onlyAnswer) Generate(context.Context, engine.Request) (engine.Result, error) {
	return engine.Result{Text: string(a)}, nil
}

// A line that would act as Markdown is no restatement, and neither is one
// copied from the prompt.
func TestRestateRefusesWhatCannotBePrinted(t *testing.T) {
	const quote = "The pump cools the air in summer and winter alike"
	if line, _ := digestRunner(t, onlyAnswer("In summer and winter, the pump cools air.")).restate(context.Background(), quote); line != "In summer and winter, the pump cools air." {
		t.Errorf("%q", line)
	}
	if line, _ := digestRunner(t, onlyAnswer("In summer and winter, the *pump* cools air.")).restate(context.Background(), quote); line != "" {
		t.Errorf("%q", line)
	}
}

// The context is the nearest claim before, of the same source, not used yet.
func TestTheContextIsTheNearestClaimBefore(t *testing.T) {
	records := siteRecords(6)
	records[2].Section = "other.pdf section 1"
	for _, c := range []struct {
		of    int
		taken []claims.Record
		want  string
	}{
		{5, nil, "trial 204 "}, {5, records[4:5], "trial 203 "}, {5, records[3:5], ""}, {4, records[3:4], ""}, {1, nil, "trial 200 "}, {0, nil, ""},
	} {
		got := contextOf(records[c.of], records, c.taken)
		if (got.SourceQuote != "") != (c.want != "") || !strings.Contains(got.SourceQuote, c.want) {
			t.Errorf("before %d without %d: %q", c.of, len(c.taken), got.SourceQuote)
		}
	}
}

// A heading in the model's own words is asked for once more, then given up.
func TestAHeadingKeepsToItsQuotation(t *testing.T) {
	const passage = "The pump trial recorded 12 faults in Leeds."
	for _, c := range []struct {
		answers []string
		max     int
		want    string
		calls   int
	}{
		{[]string{"pump recorded faults"}, 0, "Pump recorded faults", 1},
		{[]string{"faults the pump recorded"}, 0, "", 2},
		{[]string{"A crisis for every pump", "faults in Leeds"}, 0, "Faults in Leeds", 2},
		{[]string{"A crisis for every pump"}, 0, "", 2},
		{[]string{"Recorded 13 faults"}, 0, "", 2},
		{[]string{"Pump recorded faults"}, 20, "Pump recorded faults", 1},
		{[]string{"Pump recorded faults"}, 19, "", 2},
	} {
		eng := &quoter{head: c.answers}
		r := digestRunner(t, eng)
		r.cfg.Skeleton.MaxTitleChars = c.max
		got, err := r.nameOf(context.Background(), "", passage, "", r.fitsTitle)
		if err != nil || got != c.want || eng.calls != c.calls {
			t.Errorf("%q, limit %d: %q after %d call(s), %v; want %q after %d", c.answers, c.max, got, eng.calls, err, c.want, c.calls)
		}
	}
}

// Cross-heads have no punctuation, and no two are the same.
// A heading may follow the restated line, which has an order of its own.
func TestAHeadingMayFollowTheRestatement(t *testing.T) {
	for orIn, want := range map[string]string{"The pumps are cooled by fans.": "Pumps are cooled by fans", "": ""} {
		got, err := digestRunner(t, &quoter{head: []string{"Pumps are cooled by fans"}}).nameOf(context.Background(), "", "Fans cool the pumps.", orIn, func(string) bool { return true })
		if err != nil || got != want {
			t.Errorf("after %q: %q, %v", orIn, got, err)
		}
	}
}

func TestAHeadingIsNotInTheAuthorsVoice(t *testing.T) {
	got, err := digestRunner(t, &quoter{head: []string{"We ran the pumps", "ran the pumps"}}).nameOf(context.Background(), "", "We ran the pumps in Leeds.", "", func(string) bool { return true })
	if err != nil || got != "Ran the pumps" {
		t.Errorf("%q, %v", got, err)
	}
}

func TestAnUnfitCrossHeadIsLeftOut(t *testing.T) {
	r := digestRunner(t, &quoter{head: []string{"Pump trial: the faults", "faults in the pump trial", "Faults In The Pump Trial", "site faults", "3.5% of site faults", "faults, by site", "winter faults"}})
	records := siteRecords(3)
	lead := []restated{{records[0], "x"}, {records[1], "x"}, {records[2], "x"}}
	found, err := r.placeFindings(context.Background(), lead, nil, nil)
	if err != nil || found[0].heading != "Faults in the pump trial" || found[1].heading != "Site faults" || found[2].heading != "Finding 3" {
		t.Errorf("%v: %q %q %q", err, found[0].heading, found[1].heading, found[2].heading)
	}
	for h, want := range map[string]bool{"GLM-5.2 fails 3.5% of the servers’ tests and/or trials": false, "Is it so?": true, "One. Two": true, "One, two": true} {
		if punctuated.MatchString(h) != want {
			t.Errorf("%q: want %v", h, want)
		}
	}
}

// A cross-head that does not fit gives way to a topic, in the source's words.
func TestAFindingIsHeadedByItsTopic(t *testing.T) {
	records := siteRecords(2)
	lead := []restated{{records[0], "x"}, {records[1], "x"}}
	r := digestRunner(t, &quoter{head: []string{"A crisis"}, topic: "pump trial"})
	found, err := r.placeFindings(context.Background(), lead, nil, nil)
	if err != nil || found[0].heading != "Pump trial" || found[1].heading != "Finding 2" {
		t.Errorf("%v: %q %q", err, found[0].heading, found[1].heading)
	}
	r = digestRunner(t, &quoter{head: []string{"A crisis"}, topic: "pump trial", failAt: 3})
	if _, err := r.placeFindings(context.Background(), lead, nil, nil); err == nil {
		t.Error("a model that stopped went unnoticed")
	}
}

func TestAHeadingBeginsWithACapital(t *testing.T) {
	for in, want := range map[string]string{"pump": "Pump", "été chaud": "Été chaud"} {
		if got := capitalised(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

func TestASectionWithNoHeadingIsNumbered(t *testing.T) {
	r := digestRunner(t, &quoter{pick: "1", head: []string{"A crisis for everyone"}})
	md, err := r.writeDigest(context.Background(), siteRecords(12))
	if err != nil || !strings.Contains(md, "\n## Finding 1\n") || !strings.Contains(md, "\n## Finding 6\n") || !strings.Contains(md, "\n# What the Source Reports\n") {
		t.Errorf("%v\n%s", err, md)
	}
}

func TestOnlyAMeasuredFigureCounts(t *testing.T) {
	for quote, want := range map[string]int{
		"The set holds 191 tasks": 1, "A share of 40.55% fails": 1, "A share of 40 % fails": 1, "It took 1.027 s": 1,
		"Mythos 5 is the strongest": 0, "GLM-5.2 comes closest": 0, "191 tasks are held": 1, "The set (12 tasks) is small": 1, "It is Mythos 5, by far": 0, "The pump cools": 0,
	} {
		if got := withFigures([]claims.Record{{SourceQuote: quote}}); len(got) != want {
			t.Errorf("%q: %d", quote, len(got))
		}
	}
}

// A limitation no restatement kept to is warned of, not a reason to fail.
func TestADigestWithoutItsLimitationIsSaved(t *testing.T) {
	r := digestRunner(t, &quoter{})
	records := siteRecords(2)
	records[1].Type = "limitation"
	if errs, warnings := r.limitations("Nothing of it.", records); len(errs) != 0 || len(warnings) != 1 {
		t.Errorf("a digest: %q, %q", errs, warnings)
	}
	r.cfg.Skeleton = skeleton.Article()
	if errs, _ := r.limitations("Nothing of it.", records); len(errs) != 1 {
		t.Errorf("an article: %q", errs)
	}
}

// The table holds results the digest has not used, with a figure, in the
// source's order.
func TestTheTableIsOfFiguresInOrder(t *testing.T) {
	records := siteRecords(9)
	records[6].Type = "method"
	records[7].SourceQuote = "The Hull site recorded many faults in one pump trial during winter"
	md, err := digestRunner(t, &quoter{pick: "1, 2, 3, 4, 5, 6"}).writeDigest(context.Background(), records)
	_, table, _ := strings.Cut(md, "### Selected")
	method, result := strings.Index(table, "trial 206 "), strings.Index(table, "trial 208 ")
	if err != nil || method < 0 || result < method || strings.Contains(table, "Hull") {
		t.Errorf("%v\n%s", err, table)
	}
}

// What the model picks is tried first, then the rest by weight: a result
// before a method.
func TestResultsAreTriedNext(t *testing.T) {
	records := siteRecords(4)
	records[0].Type, records[1].Type = "definition", "method"
	model := &quoter{pick: "4"}
	got, err := digestRunner(t, model).rankClaims(context.Background(), records)
	if err != nil || !slices.Equal(got, []claims.Record{records[1], records[2], records[3], records[0]}) {
		t.Errorf("%v, %v", got, err)
	}
	// The number a claim is shown under is the one its answer is read by.
	for i, rec := range []claims.Record{records[2], records[3], records[0], records[1]} {
		if line := fmt.Sprintf("\n%d. %s\n", i+1, quoteOf(rec)); !strings.Contains(model.list, line) {
			t.Errorf("the model was not shown %q", line)
		}
	}
}

func TestFindingsAreFoundByTheirNumbers(t *testing.T) {
	if got := numbered("0, 5, 1 and 6", 5); !slices.Equal(got, []int{4, 0}) {
		t.Errorf("places %v", got)
	}
}

// Two findings near each other do not get the same context.
func TestAContextIsUsedOnce(t *testing.T) {
	records := siteRecords(4)
	found, err := digestRunner(t, &quoter{}).placeFindings(context.Background(), []restated{{records[3], "x"}, {records[2], "x"}}, nil, records)
	if err != nil || !strings.Contains(found[0].context.SourceQuote, "trial 201 ") || found[1].context.SourceQuote != "" {
		t.Errorf("%v: %v", err, found)
	}
}

func TestADigestIsNotRepaired(t *testing.T) {
	r := digestRunner(t, &quoter{})
	md := "# The pump trial of winter: " + strings.Repeat("a long tale ", 9) + "\n\nText."
	if got, err := r.repair(context.Background(), md, r.cfg.Style); err != nil || got != md {
		t.Errorf("%q, %v", got, err)
	}
	r.cfg.Skeleton.Digest = false
	if got, _ := r.repair(context.Background(), md, r.cfg.Style); got == md {
		t.Error("the text is one no repair would change, so it shows nothing")
	}
}

// Too few quotations end the run before a word is written.
func TestARunWithTooFewQuotationsFails(t *testing.T) {
	cfg := testConfig(t)
	cfg.Skeleton, _ = skeleton.Load("digest", "")
	eng := okEngine("fake")
	if _, errText, _ := drain(t, cfg, []engine.Engine{eng}, Job{Sources: []string{writeSource(t)}}); !strings.Contains(errText, "a digest needs 4") || eng.writeCalls != 0 {
		t.Errorf("%q after %d write call(s)", errText, eng.writeCalls)
	}
}

// The figures a digest gives of itself, its dates and pages, are not claims.
func TestADigestsOwnFiguresAreNotChecked(t *testing.T) {
	r := digestRunner(t, &quoter{pick: "1"})
	r.cfg.StrictNumbers = true
	records := siteRecords(18)
	md, _, style, err := r.compose(context.Background(), records, "")
	if err != nil {
		t.Fatal(err)
	}
	if f := r.inspect(md, records, style, r.cfg.Skeleton); len(f.errors())+len(f.warnings) != 0 {
		t.Errorf("%q %q", f.errors(), f.warnings)
	}
	bad := strings.Replace(md, "recorded 100 faults", "recorded 999 faults", 1)
	if f := r.inspect(bad, records, style, r.cfg.Skeleton); len(f.facts) == 0 {
		t.Error("a figure no claim states passed")
	}
	if errs := validate.ErrorsWithSkeleton(md, style, skeleton.Article()); !slices.Contains(errs, "body-only mode must start with a Markdown H1") {
		t.Errorf("only a digest has a line above its H1: %q", errs)
	}
}

// The first quotation is of self-esteem, and stood in a digest under a line on
// online support; the second reports another paper (PMC13912649, 2026-12-30).
func TestADigestLineNamesItsSubjectAndItsSource(t *testing.T) {
	for _, q := range []string{
		"Functionally, it serves as an interpersonal gauge, monitoring the quality of acceptance in one’s relationships and guiding adaptive behavioral strategies (Kernis, 1995).",
		"In turn, they report a stronger sense of belonging to the group that helped them.",
	} {
		if quotable(claims.Record{SourceQuote: q}) {
			t.Errorf("a quotation without its subject passed: %q", q)
		}
	}
	if q := "Overall, items on support loaded on one factor in the sample of students."; !quotable(claims.Record{SourceQuote: q}) {
		t.Errorf("a quotation with its subject was refused: %q", q)
	}
	if got := keyPoint(restated{claims.Record{Type: "method", Strength: "demonstrated", SourceQuote: "Support was measured as before (Du et al., 2026)."}, "L."}); got != "**Scope:** L." {
		t.Errorf("a method that credits others is %q", got)
	}
	for q, want := range map[string]string{
		"Relative to offline contexts, online support is more accessible and derives from a greater variety of sources (Hosen et al., 2021).": "Background",
		"Attackers reuse a stolen token within minutes of its theft [12, 14].":                                                                "Background",
		"We confirm that online support is more accessible, as others found (Hosen et al., 2021).":                                            "Finding",
		"Unlike Hosen et al. (2021), the survey finds online support no more accessible.":                                                     "Finding",
	} {
		if got := keyPoint(restated{claims.Record{Type: "result", Strength: "demonstrated", SourceQuote: q}, "L."}); got != "**"+want+":** L." {
			t.Errorf("keyPoint(%q) = %q, want %s", q, got, want)
		}
	}
}
