// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/skeleton"
	"github.com/sebastienrousseau/draft/validate"
)

func TestAnArticleSplitsIntoItsParts(t *testing.T) {
	for _, c := range []struct {
		name, in string
		want     []string
	}{
		{"opening and sections", "# T\n\nLead.\n\n## A\n\nOne.\n\n### Sub\n\nTwo.\n\n## B\n\nThree.\n", []string{"# T\n\nLead.", "## A\n\nOne.\n\n### Sub\n\nTwo.", "## B\n\nThree."}},
		{"no sections", "# T\n\nLead.", []string{"# T\n\nLead."}},
		{"empty", "", []string{""}},
		{"a section first", "\n## A\n\nOne.", []string{"", "## A\n\nOne."}},
	} {
		if got := splitParts(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// partsFixture is an article that passes: an opening in the house shape and
// three sections, each stating its own claims.
func partsFixture() ([]string, []claims.Record) {
	subjects := []string{"Harbour cranes lifted containers", "Alpine farmers planted barley", "Night trains carried passengers"}
	parts := []string{"# Cranes, Barley and Trains\n\n**Three trades changed.**\n\n" + rules.PostLeadAsideMarker + ">\n<p>Harbour cranes lifted containers.</p>\n</aside>\n\n" + "> **" + rules.ExecSummaryMarker + "**\n>\n> Harbour cranes lifted containers."}
	var recs []claims.Record
	for i, s := range subjects {
		text := fmt.Sprintf("%s during season %d.", s, i+11)
		recs = append(recs, claims.Record{Claim: text, SourceQuote: text, Type: "result", Strength: "demonstrated", Section: "paper section 1"})
		parts = append(parts, fmt.Sprintf("## Part %c\n\n%s", 'A'+i, text))
	}
	spare := "Quarry owners sold limestone abroad."
	limit := "Weather records stop at midsummer."
	recs = append(recs,
		claims.Record{Claim: spare, SourceQuote: spare, Type: "result", Strength: "demonstrated", Section: "paper section 2"},
		claims.Record{Claim: limit, SourceQuote: limit, Type: "limitation", Strength: "demonstrated", Section: "paper section 2"})
	return parts, recs
}

func partsRunner(eng engine.Engine) *Runner {
	return NewRunner(config.Config{WriteMode: "sections", WriteRetries: 1, Skeleton: skeleton.Article()}, []engine.Engine{eng}, nil)
}

func looseStyle() rules.Style {
	st := rules.DefaultStyle()
	st.MinWords, st.MaxWords = 1, 3000
	return st
}

// Each fault goes to the part that has it, and to no other.
func TestPartFaultsBlameThePartAtFault(t *testing.T) {
	for _, c := range []struct {
		name string
		edit func(p []string)
		want map[int]string
	}{
		{"no summary", func(p []string) { p[0] = strings.Replace(p[0], rules.ExecSummaryMarker, "Notes", 1) }, map[int]string{0: "missing Executive Summary"}},
		{"unknown metric", func(p []string) { p[2] += " It improved the BLEU score." }, map[int]string{2: "bleu"}},
		{"second title", func(p []string) { p[1] += "\n\n# Another title\n\nMore cranes." }, map[int]string{1: "H1 headings"}},
		{"stops mid-sentence", func(p []string) { p[3] += " And then the" }, map[int]string{3: "truncated"}},
		{"made-up marker", func(p []string) { p[1] += " So it goes [r0123456789]." }, map[int]string{1: "r0123456789"}},
	} {
		parts, recs := partsFixture()
		c.edit(parts)
		r := partsRunner(&exactWriter{})
		r.citations.given = map[string]bool{"r9999999999": true}
		got := r.partFaults(parts, recs[:4], looseStyle(), []string{"the article's error"})
		for i := range parts {
			joined := strings.Join(got[i], "; ")
			want, blamed := c.want[i]
			if blamed != (joined != "") || !strings.Contains(strings.ToLower(joined), strings.ToLower(want)) {
				t.Errorf("%s: part %d has %q, want %q", c.name, i, joined, want)
			}
		}
	}
}

func longParagraph(word string) string {
	var b strings.Builder
	for i := range 12 {
		fmt.Fprintf(&b, "%s%c moves past %s%c slowly. ", word, 'a'+i, word, 'n'+i)
	}
	return strings.TrimSpace(b.String())
}

// A paragraph that repeats an earlier part's is the later part's fault; one
// repeated inside a part is already reported by that part's own checks.
// The part that tells a sentence a third time is the one to write again.
func TestPartFaultsFindARetoldSentence(t *testing.T) {
	const told = "\n\nRail carried more freight than road in every year. This held for %s."
	parts, recs := partsFixture()
	r := partsRunner(&exactWriter{})
	for i, span := range []string{"", "a decade", "two decades", "ever"} {
		if i > 0 {
			parts[i] += fmt.Sprintf(told, span)
		}
	}
	got := r.partFaults(parts, recs[:4], looseStyle(), nil)
	if len(got[1])+len(got[2]) != 0 || !strings.Contains(strings.Join(got[3], ";"), "is stated three times") {
		t.Errorf("faults %q; want the third telling on part 3 alone", got)
	}
	parts[1] += fmt.Sprintf(told, "years") + fmt.Sprintf(told, "long")
	got = r.partFaults(parts, recs[:4], looseStyle(), nil)
	if s := strings.Join(got[1], ";"); strings.Count(s, "is stated three times") != 1 || strings.Contains(strings.Join(got[2], ";"), "stated three") {
		t.Errorf("faults %q; want one, on the part that tells it three times", got)
	}
}

func TestPartFaultsFindARepeatedParagraph(t *testing.T) {
	parts, recs := partsFixture()
	parts[1] += "\n\n" + longParagraph("zeta")
	parts[3] += "\n\n" + longParagraph("zeta")
	r := partsRunner(&exactWriter{})
	got := r.partFaults(parts, recs[:4], looseStyle(), nil)
	if len(got[1])+len(got[2]) != 0 || !strings.Contains(strings.Join(got[3], ";"), "1 paragraph(s) repeat an earlier section") {
		t.Errorf("faults %q; want the repeat on part 3 alone", got)
	}
	parts[2] += "\n\n" + longParagraph("zeta")
	for i, f := range r.partFaults(parts, recs[:4], looseStyle(), nil)[2:] {
		if s := strings.Join(f, ";"); !strings.Contains(s, "1 paragraph(s) repeat an earlier section") {
			t.Errorf("repeated twice, part %d has %q; want its own one repeat", i+2, s)
		}
	}
	parts, _ = partsFixture()
	parts[2] += "\n\n" + longParagraph("zeta") + "\n\n" + longParagraph("zeta")
	if got := strings.Join(r.partFaults(parts, recs[:4], looseStyle(), nil)[2], ";"); strings.Contains(got, "earlier section") || !strings.Contains(got, "near-duplicate") {
		t.Errorf("a repeat inside a part reads %q", got)
	}
}

// What no part shows on its own goes to the last section: a limitation the
// article never states, or an error none of the checks could place.
func TestPartFaultsKeepWhatNoPartOwns(t *testing.T) {
	parts, recs := partsFixture()
	r := partsRunner(&exactWriter{})
	got := r.partFaults(parts, recs, looseStyle(), []string{"the article's error"})
	if len(got[0])+len(got[1])+len(got[2]) != 0 || len(got[3]) != 1 || !strings.Contains(got[3][0], "limitation") {
		t.Errorf("faults %q; want the limitation on the last part", got)
	}
	parts[1] += " It improved the BLEU score."
	if got = r.partFaults(parts, recs, looseStyle(), []string{"the article's error"}); len(got[1]) != 1 || len(got[3]) != 1 || !strings.Contains(got[3][0], "limitation") {
		t.Errorf("faults %q; want the metric on part 1 and the limitation on the last", got)
	}
	parts, _ = partsFixture()
	got = r.partFaults(parts, recs[:4], looseStyle(), []string{"the article's error"})
	if !reflect.DeepEqual(got, [][]string{nil, nil, nil, {"the article's error"}}) {
		t.Errorf("faults %q; want the unplaced error on the last part", got)
	}
}

// An article over its band is cut by all its sections, each in proportion
// to its length; the opening keeps its own size.
func TestALongArticleIsCutByEverySection(t *testing.T) {
	r := partsRunner(&exactWriter{})
	parts := []string{"# T\n\n" + words(99, "lead") + ".", "## A\n\n" + words(299, "alpha") + ".", "## B\n\n" + words(99, "beta") + "."}
	style := rules.DefaultStyle()
	style.MinWords, style.MaxWords = 200, 400
	// The aim is 280, halfway from 200 to the prompt's 360; less the
	// opening's 100 words the sections share 180, 300:100 of 400 words.
	if got := lengthTargets(parts, style); !reflect.DeepEqual(got, []int{0, 135, 45}) {
		t.Errorf("targets %v, want 0, 135 and 45", got)
	}
	if s := strings.Join(r.partFaults(parts, nil, style, nil)[1], ";"); !strings.Contains(s, "this section is 300 words; write about 135") {
		t.Errorf("part 1 faults %q", s)
	}
	for _, band := range [][2]int{{500, 900}, {300, 500}} {
		style.MinWords, style.MaxWords = band[0], band[1]
		if got := lengthTargets(parts, style); !reflect.DeepEqual(got, []int{0, 0, 0}) {
			t.Errorf("500 words in %v has targets %v, want none", band, got)
		}
	}
	style.MinWords, style.MaxWords = 200, 499
	if got := lengthTargets(parts, style); got[1] == 0 || got[1] >= 300 {
		t.Errorf("one word over, targets %v; want the sections cut", got)
	}
}

// On 2026-12-24 rfc9958 was 95 words short: all 13 sections were written
// again, twice, for 35 words. A short article is extended in its shortest
// section, or its two shortest when one would have to grow too much.
func TestAShortArticleIsExtendedInOneOrTwoSections(t *testing.T) {
	style := rules.DefaultStyle()
	parts := []string{"# T\n\n" + words(99, "lead") + ".", "## A\n\n" + words(299, "alpha") + ".", "## B\n\n" + words(99, "beta") + ".", "## C\n\n" + words(199, "gamma") + "."}
	for _, c := range []struct {
		min, max int
		want     []int
	}{
		{701, 999, []int{0, 0, 200, 0}},    // aim 800, 100 short
		{750, 1000, []int{0, 0, 225, 0}},   // aim 825, 125 short
		{800, 1000, []int{0, 0, 250, 0}},   // aim 850, 150 short: as much as one takes
		{802, 1000, []int{0, 0, 176, 276}}, // aim 851, 151 short: two, rounded up
	} {
		style.MinWords, style.MaxWords = c.min, c.max
		if got := lengthTargets(parts, style); !reflect.DeepEqual(got, c.want) {
			t.Errorf("700 words in %d to %d: targets %v, want %v", c.min, c.max, got, c.want)
		}
	}
	style.MinWords, style.MaxWords = 900, 1000
	if got := lengthTargets(parts[:2], style); got[0] != 0 || got[1] != 800 {
		t.Errorf("one section, 500 short: targets %v, want it to take all of it", got)
	}
	if got := lengthTargets([]string{"# T\n\n" + words(499, "lead") + ".", "##"}, rules.Style{MinWords: 100, MaxWords: 200}); got[1] != 0 {
		t.Errorf("an opening alone over the band sets targets %v, want none", got)
	}
	if got := lengthFault(100, 100); got != "this section is 100 words; write about 100" {
		t.Errorf("a section at its target reads %q, want no call to extend it", got)
	}
	style.MinWords, style.MaxWords = 750, 1000
	got := partsRunner(&exactWriter{}).partFaults(parts, nil, style, nil)
	if s := strings.Join(got[2], ";"); !strings.Contains(s, "extend this section from 100 to about 225 words with CLAIMS it does not state yet") {
		t.Errorf("the extended section's faults are %q", s)
	}
}

// A part is shown the claims it rests on. A section also gets claims no part
// uses, in proportion to its length to be, and no two get the same one: both
// would state it, and the article would repeat itself.
func TestAPartIsShownTheClaimsItRestsOn(t *testing.T) {
	parts, recs := partsFixture()
	faults := [][]string{{"x"}, {"x"}, {"x"}, {"x"}}
	spares := []claims.Record{}
	for _, s := range []string{"Quarry owners sold limestone abroad.", "Glass makers hired apprentices.", "Tin miners flooded shafts.", "Beekeepers exported wax."} {
		spares = append(spares, claims.Record{Claim: s, SourceQuote: s, Type: "result", Strength: "demonstrated", Section: "paper section 2"})
	}
	shown := append(append([]claims.Record{}, recs[:3]...), spares...)
	n := func(i int) int { return validate.WordCount(parts[i]) }
	total := n(0) + n(1) + n(2) + n(3)
	// Seven claims: a section aiming at 2/7 of the article is due two.
	// The opening's own target is there to show it gets none for it.
	targets := []int{total, total * 2 / 7, total * 2 / 7, 0}
	got := partClaims(parts, shown, faults, targets, false)
	if want := claimTexts([]claims.Record{recs[0], spares[0]}); claimTexts(got[1]) != want {
		t.Errorf("part 1 is shown %q, want %q", claimTexts(got[1]), want)
	}
	if want := claimTexts([]claims.Record{recs[1], spares[1]}); claimTexts(got[2]) != want {
		t.Errorf("part 2 is shown %q, want the next unused claim: %q", claimTexts(got[2]), want)
	}
	if s := claimTexts(got[0]); !strings.Contains(s, "cranes") || !strings.Contains(s, "barley") || !strings.Contains(s, "trains") || strings.Contains(s, "Quarry") {
		t.Errorf("the opening is shown %q, want what the sections' leads rest on and no more", s)
	}
	faults[1] = nil
	got = partClaims(parts, shown, faults, targets, false)
	if len(got[1]) != 0 || !strings.Contains(claimTexts(got[2]), "Quarry") {
		t.Errorf("a part not revised holds %q, and part 2 %q", claimTexts(got[1]), claimTexts(got[2]))
	}
	got = partClaims(parts, recs, [][]string{nil, nil, nil, {"x"}}, make([]int, 4), true)
	if s := claimTexts(got[3]); !strings.Contains(s, "midsummer") {
		t.Errorf("asked for a limitation, the last part is shown %q", s)
	}
}

// reviser answers every call with text, keeping the prompts.
type reviser struct {
	prompts []string
	text    string
	err     error
}

func (*reviser) Name() string { return "fake" }
func (v *reviser) Generate(_ context.Context, req engine.Request) (engine.Result, error) {
	v.prompts = append(v.prompts, req.Prompt)
	return engine.Result{Text: v.text}, v.err
}

// F75: a retry rewrote a sound article whole and made it worse, from the
// longest prompt of the run. It revises the part at fault and no other.
func TestARetryRevisesOnlyThePartAtFault(t *testing.T) {
	parts, recs := partsFixture()
	good := parts[2]
	parts[2] += " It improved the BLEU score."
	eng := &reviser{text: good}
	r := partsRunner(eng)
	events := make(chan Event, 100)
	r.events = events
	out, err := r.validateWithRetry(context.Background(), "WHOLE ARTICLE PROMPT", strings.Join(parts, "\n\n"), recs[:4], looseStyle())
	parts[2] = good
	if err != nil || out != strings.Join(parts, "\n\n") {
		t.Fatalf("err %v, article:\n%s", err, out)
	}
	if len(eng.prompts) != 1 {
		t.Fatalf("%d calls, want one", len(eng.prompts))
	}
	close(events)
	var said []string
	for e := range events {
		said = append(said, fmt.Sprint(e))
	}
	if log := strings.Join(said, "\n"); !strings.Contains(log, "revising part 3 of 4") {
		t.Errorf("the run does not say which part it revises:\n%s", log)
	}
	p := eng.prompts[0]
	for _, want := range []string{"You are writing ONE section", "BLEU", "Alpine farmers", "revised section"} {
		if !strings.Contains(p, want) {
			t.Errorf("the revision prompt lacks %q", want)
		}
	}
	for _, not := range []string{"WHOLE ARTICLE PROMPT", "Harbour cranes", "Night trains", "This is the last section"} {
		if strings.Contains(p, not) {
			t.Errorf("the revision prompt holds %q, which this part does not need", not)
		}
	}
}

func TestARetryRevisesTheOpeningFromTheLeads(t *testing.T) {
	parts, recs := partsFixture()
	good := parts[0]
	parts[0] = strings.Replace(good, rules.ExecSummaryMarker, "Notes", 1)
	eng := &reviser{text: good + "\n\n## A section it was not asked for\n\nText."}
	r := partsRunner(eng)
	out, err := r.validateWithRetry(context.Background(), "base", strings.Join(parts, "\n\n"), recs[:4], looseStyle())
	parts[0] = good
	if err != nil || out != strings.Join(parts, "\n\n") {
		t.Fatalf("err %v, article:\n%s", err, out)
	}
	if p := eng.prompts[0]; !strings.Contains(p, "You are writing the OPENING") || !strings.Contains(p, "Night trains") || !strings.Contains(p, "revised opening") || !strings.Contains(p, "At most 350 words") {
		t.Errorf("the opening is not revised with its own prompt:\n%s", p)
	}
}

// The last section closes the article, so it is asked for the limitation
// nobody stated and shown the claims that state it, and only then.
func TestTheLastSectionIsAskedForTheLimitation(t *testing.T) {
	parts, recs := partsFixture()
	eng := &reviser{text: "## Part C\n\n" + words(40, "prose") + "."}
	out, err := partsRunner(eng).reviseParts(context.Background(), parts, recs, looseStyle(), nil)
	if err != nil || len(eng.prompts) != 1 || !strings.HasSuffix(out, "prose.") {
		t.Fatalf("%d calls, err %v, article:\n%s", len(eng.prompts), err, out)
	}
	for _, want := range []string{"Weather records stop", "This is the last section", "at most 11 words"} {
		if !strings.Contains(eng.prompts[0], want) {
			t.Errorf("the last section's prompt lacks %q:\n%s", want, eng.prompts[0])
		}
	}
	other := "Snow data end in spring."
	recs = append(recs, claims.Record{Claim: other, SourceQuote: other, Type: "limitation", Strength: "demonstrated", Section: "paper section 2"})
	parts[3] += " Weather records stop at midsummer. It improved the BLEU score."
	eng.prompts = nil
	if _, err := partsRunner(eng).reviseParts(context.Background(), parts, recs, looseStyle(), nil); err != nil || strings.Contains(eng.prompts[0], "Snow data") {
		t.Errorf("with one limitation stated, err %v; the other should not be pressed on it", err)
	}
}

// An answer that is not the part asked for is not taken, and a failed call
// fails the retry as a whole-article one does.
func TestARevisionMustBeThePart(t *testing.T) {
	parts, recs := partsFixture()
	parts[3] += " It improved the BLEU score."
	article := strings.Join(parts, "\n\n")
	good := "## Part C\n\nNight trains carried passengers during season 13."
	for _, text := range []string{"", "Sorry, here is the section.", "# A title\n\nText.",
		// Seen on 2026-12-24: the model counted its words, then tried again.
		good + "\n\n**Word count check:** 7 words.", good + "\n\nIt fits.\n\n" + good} {
		out, err := partsRunner(&reviser{text: text}).validateWithRetry(context.Background(), "base", article, recs[:4], looseStyle())
		if err == nil || out != article {
			t.Errorf("answer %q: err %v; want the section kept and the rule still failing", text, err)
		}
	}
	opening := parts[0] + "\n\nLet's count the revised text."
	if _, ok := (&Runner{}).samePart(opening, true); ok {
		t.Error("an opening with the model's notes in it was taken")
	}
	down := errors.New("down")
	if _, err := partsRunner(&reviser{err: down}).validateWithRetry(context.Background(), "base", article, recs[:4], looseStyle()); !errors.Is(err, down) {
		t.Errorf("err %v, want the call's own", err)
	}
}

// A part is shown fewer claims than the article was, and the other parts'
// citations must still count as given.
func TestARevisionKeepsTheCitationsGiven(t *testing.T) {
	parts, recs := partsFixture()
	r := partsRunner(&reviser{text: parts[1]})
	r.citations.byID = map[string]*citedRef{}
	for i := range recs[:4] {
		id := fmt.Sprintf("r%010d", i)
		recs[i].Cites = id
		r.citations.byID[id] = &citedRef{ref: refs.Reference{ID: id, Raw: "Reference " + id}}
	}
	if _, err := r.reviseParts(context.Background(), append([]string{}, parts...), recs[:4], looseStyle(), []string{"x"}); err != nil {
		t.Fatal(err)
	}
	if len(r.citations.given) != 4 {
		t.Errorf("%d references given, want all 4", len(r.citations.given))
	}
}

// One call wrote it, or it has no sections: the retry is whole, as before.
func TestAnArticleWithoutPartsIsRevisedWhole(t *testing.T) {
	_, recs := partsFixture()
	for name, c := range map[string]struct{ mode, md string }{
		"written whole": {"whole", "# T\n\nLead.\n\n## A\n\nIt improved the BLEU score."},
		"no sections":   {"sections", "# T\n\nIt improved the BLEU score."},
	} {
		eng := &reviser{text: "# T\n\nStill wrong."}
		r := partsRunner(eng)
		r.cfg.WriteMode = c.mode
		_, _ = r.validateWithRetry(context.Background(), "WHOLE ARTICLE PROMPT", c.md, recs[:4], looseStyle())
		if len(eng.prompts) != 1 || !strings.HasPrefix(eng.prompts[0], "WHOLE ARTICLE PROMPT") {
			t.Errorf("%s: %d prompt(s), want one whole-article retry", name, len(eng.prompts))
		}
	}
}
