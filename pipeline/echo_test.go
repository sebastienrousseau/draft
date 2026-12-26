// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/prompt"
	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/skeleton"
	"github.com/sebastienrousseau/draft/validate"
)

// A heading or ledger line added to a writing prompt must be added to the
// check too, so both are read from the prompts here.
func TestEveryPromptHeadingAndLedgerLineIsAnEcho(t *testing.T) {
	sk, st := skeleton.Article(), rules.DefaultStyle()
	rec := claims.Record{Claim: "It holds 0.82.", SourceQuote: "It holds 0.82", Type: "result", Strength: "demonstrated", Section: "p.pdf section 1", Cites: "r1"}
	ledger := claims.RenderPromptLedger([]claims.Record{rec}, 5, 5000)
	section := prompt.SectionWriting("", "L", st, sk, 300, true)
	prompts := []string{
		section, prompt.ShortenSection("S", "L", 100), prompt.RetryPart(section, "D", []string{"e"}, false),
		strings.Replace(prompt.Opening("", "L", "S", st, sk, 300), prompt.OpeningShape(sk), "", 1),
		prompt.ContinueWriting("P", "L"), prompt.Afresh("P"),
	}
	headings := regexp.MustCompile(`(?m)^## .+$`)
	n := 0
	for _, p := range prompts {
		for _, h := range headings.FindAllString(p, -1) {
			n++
			if validate.PromptEcho(h) == "" {
				t.Errorf("the prompt heading %q is not refused", h)
			}
		}
	}
	for _, line := range strings.Split(ledger, "\n") {
		if line != "" && line != "---" && validate.PromptEcho(line) == "" {
			t.Errorf("the ledger line %q is not refused", line)
		}
	}
	if n < 20 {
		t.Errorf("read %d prompt headings; the pattern no longer finds them", n)
	}
}

// answers gives each call the next answer and keeps its prompt.
type answers struct {
	texts   []string
	prompts []string
}

func (a *answers) Name() string { return "ollama" }

func (a *answers) Generate(_ context.Context, req engine.Request) (engine.Result, error) {
	a.prompts = append(a.prompts, req.Prompt)
	if len(a.prompts) > len(a.texts) {
		return engine.Result{}, errors.New("no more answers")
	}
	return engine.Result{Text: a.texts[len(a.prompts)-1]}, nil
}

func TestAnAnswerThatIsNotOnlyArticleIsWrittenOnceMore(t *testing.T) {
	const clean, copied, noted = "## A\n\nProse.", "## A\n\nProse.\n\n## GROUNDING\n\nMore.", "## A\n\nProse.\n\nLet's try again."
	for name, c := range map[string]struct {
		texts []string
		want  string
	}{
		"clean at once":     {[]string{clean}, clean},
		"copied, then not":  {[]string{copied, clean}, clean},
		"notes, then not":   {[]string{noted, clean}, clean},
		"copied both times": {[]string{copied, copied}, copied},
	} {
		eng := &answers{texts: c.texts}
		got, err := partsRunner(eng).writePart(context.Background(), "PROMPT", 100)
		if err != nil || got != c.want || len(eng.prompts) != len(c.texts) {
			t.Errorf("%s: %q after %d calls, %v", name, got, len(eng.prompts), err)
		}
		if len(eng.prompts) == 2 && (eng.prompts[1] != prompt.Afresh("PROMPT") || strings.Contains(eng.prompts[1], "Prose.")) {
			t.Errorf("%s: asked again with %q", name, eng.prompts[1])
		}
	}
	if _, err := partsRunner(&answers{texts: []string{copied}}).writePart(context.Background(), "PROMPT", 100); err == nil {
		t.Error("a failed second call was not reported")
	}
}

func TestAShorteningMustBeArticleAndNotEmpty(t *testing.T) {
	long := "## A\n\n" + words(60, "prose") + "."
	for name, short := range map[string]string{"empty": "", "copied": "## A\n\nCLAIM: x."} {
		got, err := partsRunner(&answers{texts: []string{long, short, short}}).writeSection(context.Background(), "PROMPT", "L", 50)
		if err != nil || got != long {
			t.Errorf("%s: took %q, %v", name, got, err)
		}
	}
}

func TestARetryDoesNotShowAPartItsCopiedPrompt(t *testing.T) {
	parts, recs := partsFixture()
	parts[2] += "\n\nSOURCE_QUOTE: \"copied\""
	eng := &answers{texts: []string{"## Part B\n\nAlpine farmers planted barley during season 12.", "## Part C\n\nWeather records stop at midsummer."}}
	got, err := partsRunner(eng).reviseParts(context.Background(), parts, recs, rules.Style{MaxWords: 3000}, nil)
	if err != nil || validate.PromptEcho(got) != "" || len(eng.prompts) != 2 {
		t.Fatalf("%d calls, %v: %q", len(eng.prompts), err, got)
	}
	if strings.Contains(eng.prompts[0], `"copied"`) || !strings.Contains(eng.prompts[0], "ANSWER WITH THE TEXT ALONE") {
		t.Error("the retry was shown the copied text")
	}
}

// eagerOpener writes a section when asked for one, and an opening that goes
// on to sections of its own.
type eagerOpener struct{ overshooter }

func (e *eagerOpener) Generate(ctx context.Context, req engine.Request) (engine.Result, error) {
	res, err := e.overshooter.Generate(ctx, req)
	if strings.Contains(req.Prompt, "You are writing the OPENING") {
		res.Text += "\n\n## Extra\n\nA second telling."
	}
	return res, err
}

func TestAnOpeningIsCutBeforeSectionsOfItsOwn(t *testing.T) {
	r := partsRunner(&eagerOpener{overshooter{name: "ollama"}})
	got, err := r.writeSections(context.Background(), bandRecords(24), "", rules.DefaultStyle(), 1200)
	if err != nil || !strings.HasPrefix(got, "# Title") || strings.Contains(got, "Extra") || !strings.Contains(got, "\n\n## Section") {
		t.Errorf("%v: %.200q", err, got)
	}
}

func TestASectionWithAnEarlierHeadingIsAtFault(t *testing.T) {
	parts, recs := partsFixture()
	parts[2] = strings.Replace(parts[2], "## Part B", "## Part A", 1)
	faults := partsRunner(&answers{}).partFaults(parts, recs, rules.Style{MaxWords: 3000}, nil)
	if len(faults[1]) != 0 || len(faults[2]) != 1 || !strings.Contains(faults[2][0], `already headed "Part A"`) {
		t.Errorf("faults = %q", faults)
	}
	if strings.Contains(strings.Join(faults[3], ""), "already headed") {
		t.Errorf("the section after it was blamed too: %q", faults[3])
	}
}
