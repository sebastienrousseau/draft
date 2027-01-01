// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/pdf"
)

func TestTheClaimNearestTheTitleIsFirst(t *testing.T) {
	r := digestRunner(t, &quoter{})
	r.sources = map[string]sourceInfo{"trial.pdf": {Title: "Thermal tolerance of coral colonies", Author: "Lee"}}
	rec := func(q string) claims.Record {
		return claims.Record{SourceQuote: q, Type: "result", Section: "trial.pdf section 1"}
	}
	far, near, heavy := rec("Salt rose by 2%."), rec("Thermal tolerance of each colony rose by 2%."), rec("Overall, we found that salt fell by 2%.")
	got := r.byTitle([]claims.Record{far, near, heavy})
	if got[0] != heavy || got[1] != near || got[2] != far {
		t.Errorf("order: %v", got)
	}
}

func TestAFindingIsHeadedByWhatIsSaidOften(t *testing.T) {
	yes := func(string) bool { return true }
	rec := func(q string) claims.Record { return claims.Record{SourceQuote: q} }
	records := []claims.Record{rec("Thermal tolerance rose"), rec("the thermal tolerance fell"), rec("its thermal tolerance held"), rec("clinical E. coli"), rec("clinical E. coli"), rec("clinical E. coli")}
	for quote, want := range map[string]string{
		"Overall, thermal tolerance showed a rise.": "Thermal tolerance",
		"Salt content showed a rise.":               "",
		"In clinical E. coli it rose.":              "Clinical E. coli",
	} {
		if got := phraseOf(quote, records, yes); got != want {
			t.Errorf("%q: %q, want %q", quote, got, want)
		}
	}
	again := slices.Repeat([]claims.Record{rec("the water loss and the pump noise")}, saidOften)
	if got := phraseOf("Water loss rose and pump noise fell.", again, yes); got != "Water loss" {
		t.Errorf("of two said as often, the first: %q", got)
	}
	if got := phraseOf("Thermal tolerance rose.", records, func(string) bool { return false }); got != "" {
		t.Errorf("an unfit heading: %q", got)
	}
}

// A digest without a model quotes its source as any other does.
func TestADigestNeedsNoModel(t *testing.T) {
	records := siteRecords(18)
	r := digestRunner(t, engine.Rules{})
	sections := siteSections(records)
	kept, err := r.digestible(records, sections)
	if err != nil {
		t.Fatal(err)
	}
	md, err := r.writeDigest(t.Context(), kept)
	if err != nil || r.writerName() != config.EngineRules || !r.needsReview() {
		t.Fatalf("%s, %v", r.writerName(), err)
	}
	for _, want := range []string{"The Aberdeen site recorded 100 faults", "## Pump trial", "## Finding 2"} {
		if !contains(md, want) {
			t.Errorf("no %q in\n%s", want, md)
		}
	}
}

// The label of an abstract's part is no clause before the sentence after it,
// and a section's number is no start of one (PMC13869605 and PMC13913079,
// 2027-01-01).
func TestASentenceAfterALabelIsWhole(t *testing.T) {
	const q = "Participants in the new condition reported higher scores on both scales."
	for before, want := range map[string]bool{"Methods: We asked them.\nResults: ": true, "Scores: ": false, "Conclusions: ": true} {
		if got := closesSentence(q, before+q); got != want {
			t.Errorf("after %q: %v", before, got)
		}
	}
	src := newSettings([]pdf.Section{{Label: "a.pdf section 1", Body: "We asked them.\nResults: " + q, FirstPage: 1}})
	if at := src.of(claims.Record{SourceQuote: q, Section: "a.pdf section 1"}); !at.alone || at.before.SourceQuote != "" {
		t.Errorf("after a label: %+v", at)
	}
	const glued = "2.3 New methods of research The rise of models has brought renewal to research."
	src = newSettings([]pdf.Section{{Label: "a.pdf section 1", Body: glued, FirstPage: 1}})
	if src.of(claims.Record{SourceQuote: glued, Section: "a.pdf section 1"}).serves(true) {
		t.Error("a heading and its number were quoted")
	}
}

// Frontiers prints the title in full in the citation beside it.
func TestATitleIsReadFromItsCitation(t *testing.T) {
	info := readSourceInfo("TYPE Original Research\nPUBLISHED 01 December 2026\n\nOPEN ACCESS\nEDITED BY\n\nPaulo Cardoso,\n\nCITATION\n\nWang W, Zhang A and\nYang ZJ (2026) Supporting flow\nexperience: a weaving study.\nFront. Psychol. 17:2025724.\n")
	if info.Title != "Supporting flow experience: a weaving study" || info.Author != "Wang" || info.Year != "2026" {
		t.Errorf("read %q by %q, %s", info.Title, info.Author, info.Year)
	}
}

// BMC and JMIR set the kind of paper over the title (PMC13890904 and
// PMC13812770, 2027-01-01).
func TestATitleUnderTheKindOfPaperIsRead(t *testing.T) {
	for page, want := range map[string][2]string{
		"Moradi et al. BMC Public Health\n(2026) 26:3994\n\nOpen Access\n\nRESEARCH\n\nClinical profiles\nof patients with pumps\n\nAli Moradi1, Sara Lee2*\n": {"Clinical profiles of patients with pumps", "Moradi"},
		"JOURNAL OF PUMPS\n\nTang et al\n\nOriginal Paper\n\nMotivations of\nPump Owners\nXijia Tang1,2, PhD; Dekai Wang1,2, BSc\n":                            {"Motivations of Pump Owners", "Tang"},
		"JOURNAL OF PUMPS\n\nReview\n" + strings.Repeat("words ", 50) + "\nXijia Tang1,2, PhD\n":                                                               {"JOURNAL OF PUMPS", ""},
	} {
		if info := readSourceInfo(page); info.Title != want[0] || info.Author != want[1] {
			t.Errorf("read %q by %q, want %q", info.Title, info.Author, want)
		}
	}
}

// What a person asked said is theirs, and not the paper's (PMC13812770).
func TestAnInterviewIsNotQuotedAsThePaper(t *testing.T) {
	const q = "The post was a very short piece, but it ended up with over 10,000 views."
	for before, want := range map[string]bool{
		"The nurses were rude to me, and I have no idea why. ": true,
		"My mother saw it. ":                  true,
		"Ten posts were read. ":               false,
		"I was ill.\n\nTen posts were read. ": false,
	} {
		src := newSettings([]pdf.Section{{Label: "a.pdf section 1", Body: before + q, FirstPage: 1}})
		if got := src.of(claims.Record{SourceQuote: q, Section: "a.pdf section 1"}).others; got != want {
			t.Errorf("after %q: %v", before, got)
		}
	}
}

// What came out goes before what only tells about the work.
func TestWhatIsFoundGoesBeforeTheRest(t *testing.T) {
	r := digestRunner(t, engine.Rules{})
	rest := claims.Record{SourceQuote: "We hold every count fixed at 20.5%."}
	found := claims.Record{SourceQuote: "We show that the count rose."}
	if got := r.byTitle([]claims.Record{rest, found}); !slices.Equal(got, []claims.Record{found, rest}) {
		t.Errorf("order: %v", got)
	}
}

func TestARecordsNamesLoseTheirByteOrderMark(t *testing.T) {
	info := sourceInfo{head: "Supporting flow\nWanWan Wang, AiLi Zhang"}.recorded("", "WanWan \uFEFFWang\uFEFF")
	if info.Author != "Wang" {
		t.Errorf("author %q", info.Author)
	}
}

// A claim pooled from a run with a model makes the digest partly the model's.
func TestOnlyADigestOfRulesAloneHasNoModel(t *testing.T) {
	byRules, byModel := claims.Record{Origin: "rules/none"}, claims.Record{Origin: "ollama/qwen3.5:4b"}
	r, other := digestRunner(t, engine.Rules{}), digestRunner(t, &quoter{})
	if !r.noModel([]claims.Record{byRules}) || r.noModel([]claims.Record{byRules, byModel}) || other.noModel([]claims.Record{byRules}) {
		t.Error("the record of who made it is wrong")
	}
}

// Rules answer with numbers alone, so they are always asked for numbers.
func TestRulesAreAskedForSentences(t *testing.T) {
	const body = "We found that the noise of the pumps fell in every town."
	if x := newExtraction(body, engine.Rules{}, config.Config{}); len(x.sentences) != 1 || len(x.Choices) != 1 {
		t.Errorf("rules were given %q", x.Choices)
	}
	if x := newExtraction(body, nil, config.Config{}); x.sentences != nil {
		t.Errorf("no engine was given %q", x.sentences)
	}
}

// The record of a digest says that no model was used, and only then.
func TestTheRecordSaysThatNoModelWasUsed(t *testing.T) {
	for _, c := range []struct {
		writer engine.Engine
		want   bool
	}{{engine.Rules{}, true}, {&fakeEngine{name: config.EngineOllama}, false}} {
		r, dir := digestRunner(t, c.writer), t.TempDir()
		if _, _, err := r.save(t.Context(), dir, "# A title\n\nThe pump cools the air.", bandRecords(1)); err != nil {
			t.Fatal(err)
		}
		said := false
		_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, _ error) error {
			said = said || !d.IsDir() && strings.HasSuffix(path, ".json") && strings.Contains(savedText(t, path), "algorithmicMedia")
			return nil
		})
		if said != c.want {
			t.Errorf("%s: no model %v, want %v", c.writer.Name(), said, c.want)
		}
	}
}

func TestATitleStandsUnderTheKindOfItsPaper(t *testing.T) {
	const names = "Xijia Tang1,2, PhD"
	long := strings.TrimSpace(strings.Repeat("word ", maxTitleWords))
	for _, c := range []struct {
		lines         []string
		title, author string
	}{
		{[]string{"Original Paper", "Pumps in towns", names}, "Pumps in towns", "Tang"},
		{[]string{"Original Paper", names, "Pumps in towns"}, "", ""},
		{[]string{"Article", "Pumps in towns", "Abdullah F. Alajmi 1 , * , Fatma A. Madouh 1"}, "Pumps in towns", "Alajmi"},
		{[]string{"Original research", "Pumps in towns", "Tolusha Dahanayake Yapa \u200d \u200d ,1,2 Peter Griffiths \u200d ,1,3"}, "Pumps in towns", "Yapa"},
		{[]string{"Original Paper", long, names}, long, "Tang"},
		{[]string{"Original Paper", long + " more", names}, "", ""},
		{[]string{"Pumps in towns", names}, "", ""},
	} {
		if title, author := underKind(c.lines); title != c.title || author != c.author {
			t.Errorf("%.60q: %q by %q", c.lines, title, author)
		}
	}
}
