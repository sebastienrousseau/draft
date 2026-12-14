// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/provenance"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
	"github.com/sebastienrousseau/draft/skeleton"
)

const citingList = `Lu, C., Lange, R. (2024). The AI scientist. arXiv preprint arXiv:2408.06292.
Yamada, Y. (2025). The AI scientist v2. arXiv preprint arXiv:2504.08066.
Smith, A. (2023). Routing for small models. NeurIPS.`

const citingSource = "Introduction\nRouting helps small models (Lu et al., 2024) and scales well.\n" +
	"The system reached a score of 0.82 on the test set.\n\nReferences\n" + citingList + "\n"

const citingExtraction = `CLAIM: Routing helps small models and scales well.
SOURCE_QUOTE: "Routing helps small models (Lu et al., 2024) and scales well"
TYPE: result
STRENGTH: demonstrated
---
CLAIM: The system reached a score of 0.82 on the test set.
SOURCE_QUOTE: "The system reached a score of 0.82 on the test set"
TYPE: metric
STRENGTH: demonstrated
---`

// luID is the ID of the entry the routing claim cites.
var luID = refs.Parse(citingList, "paper.txt")[0].ID

// stubLookup answers every reference with the same works.
type stubLookup struct{ works []resolve.Work }

func (s stubLookup) Name() string { return "stub" }
func (s stubLookup) Find(context.Context, refs.Reference) ([]resolve.Work, []byte, error) {
	return s.works, []byte("stub body"), nil
}

var luWork = resolve.Work{Title: "The <i>AI</i> Scientist", Authors: []string{"Lu", "Lange"}, Year: 2024, ArXiv: "2408.06292", Venue: "arXiv"}

// runCiting runs one job over the citing source, with the writer answering
// write, and returns what it saved and logged.
func runCiting(t *testing.T, cfg config.Config, lookups []resolve.Lookup, write func(int) (string, bool)) (DoneEvent, string, []string, *fakeEngine) {
	t.Helper()
	return runCitingWith(t, cfg, lookups, &fakeEngine{name: "fake", extractResponse: citingExtraction, writer: write})
}

// runCitingWith is runCiting with the engine given, so a test can set how
// it answers edits.
func runCitingWith(t *testing.T, cfg config.Config, lookups []resolve.Lookup, eng *fakeEngine) (DoneEvent, string, []string, *fakeEngine) {
	t.Helper()
	src := filepath.Join(t.TempDir(), "paper.txt")
	if err := os.WriteFile(src, []byte(citingSource), 0o644); err != nil {
		t.Fatal(err)
	}
	events := make(chan Event, 512)
	var done DoneEvent
	var errText string
	var logs []string
	finished := make(chan struct{})
	go func() {
		for e := range events {
			switch ev := e.(type) {
			case DoneEvent:
				done = ev
			case ErrEvent:
				errText = string(ev)
			case LogEvent:
				logs = append(logs, string(ev))
			case WarnEvent:
				logs = append(logs, string(ev))
			}
		}
		close(finished)
	}()
	r := NewRunner(cfg, []engine.Engine{eng}, events)
	r.refLookups = lookups
	r.Run(context.Background(), Job{Sources: []string{src}})
	close(events)
	<-finished
	return done, errText, logs, eng
}

func citingArticle(markers string) func(int) (string, bool) {
	return func(int) (string, bool) {
		return validArticle(" Routing helps small models and scales well " + markers + "."), false
	}
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(err)
	}
}

func TestRunCitesAResolvedReferenceThroughItsClaim(t *testing.T) {
	cfg := testConfig(t)
	cfg.KeepArtifacts = true
	// Strict, so a marker's hex digits read as numbers would fail the run.
	cfg.StrictNumbers = true
	done, errText, _, eng := runCiting(t, cfg, []resolve.Lookup{stubLookup{works: []resolve.Work{luWork}}}, citingArticle("["+luID+"]"))
	if errText != "" {
		t.Fatalf("run failed: %s", errText)
	}
	// The writer was told what the claim may cite, and what that names.
	for _, want := range []string{"CITES: [" + luID + "]", "REFERENCES (what each marker names", "[" + luID + "] Lu, Lange (2024). The AI Scientist."} {
		if !strings.Contains(eng.lastWritePrompt, want) {
			t.Errorf("write prompt lacks %q", want)
		}
	}
	// The saved article numbers the citation and carries the list draft wrote.
	body, err := os.ReadFile(bodyPath(done.OutputPath))
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	if strings.Contains(text, "["+luID+"]") || !strings.Contains(text, "scales well [1].") {
		t.Errorf("the marker was not rendered:\n%s", text[len(text)-400:])
	}
	if !strings.Contains(text, "\n## References\n\n1. Lu, Lange (2024). The AI Scientist. *arXiv*. <https://arxiv.org/abs/2408.06292>\n") {
		t.Errorf("reference list missing or wrong:\n%s", text[len(text)-300:])
	}
	// Provenance links the sentence to the reference and binds the record.
	var att provenance.Attribution
	readJSON(t, done.AttributionPath, &att)
	if len(att.Citations) != 1 || att.Citations[0].Ref != luID || att.Citations[0].Marker != "[1]" {
		t.Errorf("attribution citations = %+v", att.Citations)
	}
	for _, s := range att.Sentences {
		if strings.Contains(s.Text, "arxiv.org") || slicesContain(s.UngroundedNumbers, "1") {
			t.Errorf("the reference list or a marker was attributed: %+v", s)
		}
	}
	var man struct {
		Assertions []struct {
			Label string          `json:"label"`
			Data  json.RawMessage `json:"data"`
		} `json:"assertions"`
		Ingredients []provenance.Ingredient `json:"ingredients"`
	}
	readJSON(t, done.ManifestPath, &man)
	var g provenance.Grounding
	for _, a := range man.Assertions {
		if a.Label == provenance.GroundingLabel {
			_ = json.Unmarshal(a.Data, &g)
		}
	}
	if len(g.References) != 1 || g.References[0].Status != resolve.Resolved || g.References[0].Digest == "" || g.References[0].Title != "The AI Scientist" {
		t.Errorf("grounding references = %+v", g.References)
	}
	if last := man.Ingredients[len(man.Ingredients)-1]; last.DocumentID != "https://arxiv.org/abs/2408.06292" || last.Relationship != "inputTo" {
		t.Errorf("ingredients = %+v", man.Ingredients)
	}
	// The ledger binds the reference and its resolution, and the manifest
	// still names the ledger's bytes.
	ledgers, _ := filepath.Glob(filepath.Join(cfg.DraftsDir, "*", "*"+LedgerJSONSuffix))
	if len(ledgers) != 1 {
		t.Fatalf("ledgers = %v", ledgers)
	}
	data, _ := os.ReadFile(ledgers[0])
	if !strings.Contains(string(data), `"cites":["`+luID+`"]`) || !strings.Contains(string(data), `"status":"resolved"`) {
		t.Errorf("ledger lacks the citation:\n%s", data)
	}
	if sha256Hex(string(data)) != g.LedgerSHA256 {
		t.Error("the manifest does not name the ledger that binds the references")
	}
	if g.Ledger != filepath.Base(ledgers[0]) {
		t.Errorf("manifest ledger = %q, want %q", g.Ledger, filepath.Base(ledgers[0]))
	}
}

// bodyPath is the body file saved beside a final document.
func bodyPath(final string) string {
	set := filepath.Dir(filepath.Dir(final))
	return filepath.Join(set, "source", strings.TrimSuffix(filepath.Base(final), "-final.md")+"-body.md")
}

func slicesContain(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func TestRunWithoutResolutionGivesTheWriterNothingToCite(t *testing.T) {
	_, errText, logs, eng := runCiting(t, testConfig(t), nil, citingArticle(""))
	if errText != "" {
		t.Fatalf("run failed: %s", errText)
	}
	if strings.Contains(eng.lastWritePrompt, "CITES:") || strings.Contains(eng.lastWritePrompt, "REFERENCES (") {
		t.Error("an unchecked reference reached the writer")
	}
	if !containsLog(logs, "references: 3 listed, 1 cited by verified claims") || !containsLog(logs, "--resolve-refs or --bib") {
		t.Errorf("logs = %q", logs)
	}
}

func TestRunAllowingUncheckedCitesTheSourcesEntry(t *testing.T) {
	cfg := testConfig(t)
	cfg.References.AllowUnchecked = true
	done, errText, _, _ := runCiting(t, cfg, nil, citingArticle("["+luID+"]"))
	if errText != "" {
		t.Fatalf("run failed: %s", errText)
	}
	body, _ := os.ReadFile(bodyPath(done.OutputPath))
	if !strings.Contains(string(body), "1. Lu, C., Lange, R. (2024). The AI scientist. arXiv preprint arXiv:2408.06292. (not checked)") {
		t.Errorf("unchecked entry not rendered as such:\n%s", body)
	}
}

func TestANotFoundReferenceIsNeverCitable(t *testing.T) {
	cfg := testConfig(t)
	cfg.References.AllowUnchecked = true
	_, errText, logs, eng := runCiting(t, cfg, []resolve.Lookup{stubLookup{}}, citingArticle(""))
	if errText != "" {
		t.Fatalf("run failed: %s", errText)
	}
	if strings.Contains(eng.lastWritePrompt, "CITES:") {
		t.Error("a reference no lookup found reached the writer")
	}
	if !containsLog(logs, "reference not found: Lu, C., Lange, R. (2024)") {
		t.Errorf("the unresolved reference is not named: %q", logs)
	}
}

func TestAMarkerTheWriterWasNotGivenIsRewritten(t *testing.T) {
	cfg := testConfig(t)
	cfg.WriteRetries = 1
	write := func(n int) (string, bool) {
		if n == 1 {
			return validArticle(" Routing helps small models and scales well [r0123456789] (Smith, 2023)."), false
		}
		return validArticle(" Routing helps small models and scales well [" + luID + "]."), false
	}
	_, errText, logs, eng := runCiting(t, cfg, []resolve.Lookup{stubLookup{works: []resolve.Work{luWork}}}, write)
	if errText != "" {
		t.Fatalf("run failed: %s", errText)
	}
	if eng.writeCalls != 2 || !containsLog(logs, "cites [r0123456789], which no CLAIM's CITES gives") || !containsLog(logs, `writes its own citation "(Smith, 2023)"`) {
		t.Errorf("%d writes; logs %q", eng.writeCalls, logs)
	}
	if !strings.Contains(eng.lastWritePrompt, "use only the markers its attributed claims carry: ["+luID+"]") || !strings.Contains(eng.lastWritePrompt, "Routing helps small models and scales well") {
		t.Fatalf("retry lost the failed sentence or its verified marker: %s", eng.lastWritePrompt)
	}

}

func containsLog(logs []string, want string) bool {
	for _, l := range logs {
		if strings.Contains(l, want) {
			return true
		}
	}
	return false
}

func TestCheckCitationsRefusesAListOfItsOwn(t *testing.T) {
	r := &Runner{}
	r.citations.given = map[string]bool{luID: true}
	errs := r.checkCitations("Body [" + luID + "].\n\n## References\n\n1. Something.")
	if len(errs) != 1 || !strings.Contains(errs[0], "its own reference list") {
		t.Errorf("errs = %q", errs)
	}
	if errs := r.checkCitations("Body [" + luID + "] and again [" + luID + "]."); len(errs) != 0 {
		t.Errorf("a given marker was refused: %q", errs)
	}
}

func TestRenderCitationsNumbersByFirstUse(t *testing.T) {
	r := &Runner{}
	a := &citedRef{ref: refs.Reference{ID: "raaaaaaaaaa"}, res: resolve.Resolution{Status: resolve.Resolved, Work: &resolve.Work{Title: "A", Authors: []string{"P", "Q", "R", "S"}, Year: 2020, DOI: "10.1/a"}}}
	b := &citedRef{ref: refs.Reference{ID: "rbbbbbbbbbb"}, res: resolve.Resolution{Status: resolve.Resolved, Work: &resolve.Work{Title: "B", Year: 2021, URL: "https://example.org/b"}}}
	r.citations.byID = map[string]*citedRef{a.ref.ID: a, b.ref.ID: b}
	r.citations.given = map[string]bool{a.ref.ID: true, b.ref.ID: true}
	got, used := r.renderCitations("One [rbbbbbbbbbb]. Two [raaaaaaaaaa]. Three [rbbbbbbbbbb].")
	want := "One [1]. Two [2]. Three [1].\n\n## References\n\n1. Anonymous (2021). B. <https://example.org/b>\n2. P, Q, R et al. (2020). A. <https://doi.org/10.1/a>"
	if got != want || len(used) != 2 || used[0] != b {
		t.Errorf("renderCitations =\n%s\nwant\n%s", got, want)
	}
	if got, used := r.renderCitations("No citations here."); got != "No citations here." || used != nil {
		t.Errorf("an article without markers changed: %q", got)
	}
}

func TestSourceOfASectionLabel(t *testing.T) {
	for label, want := range map[string]string{"paper.pdf section 3": "paper.pdf", "my section notes.txt section 12": "my section notes.txt", "odd": "odd"} {
		if got := sourceOf(label); got != want {
			t.Errorf("sourceOf(%q) = %q", label, got)
		}
	}
}

func TestATeXSourceCitesFromItsBibFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "refs.bib"), []byte("@article{lu24, author={Lu, C.}, title={The AI Scientist}, year={2024}}"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := &Runner{}
	r.citations.lists = []sourceList{{name: "paper.tex", dir: dir, bibFiles: []string{"refs", "missing"}}}
	lists := r.parseLists()
	recs := []claims.Record{{SourceQuote: `Routing helps \cite{lu24}`, Section: "paper.tex section 1"}}
	if got := refs.Cited(recs[0].SourceQuote, lists[sourceOf(recs[0].Section)]); len(got) != 1 {
		t.Errorf("the \\cite did not link its .bib entry: %v", lists)
	}
}

func TestResolverBuildsTheLookupsAsked(t *testing.T) {
	bib := filepath.Join(t.TempDir(), "refs.bib")
	if err := os.WriteFile(bib, []byte("@misc{a, title={A}, year={2020}}\n@misc{b, title={B"), 0o600); err != nil {
		t.Fatal(err)
	}
	names := func(r *Runner) []string {
		res := r.resolver(context.Background())
		if res == nil {
			return nil
		}
		var out []string
		for _, l := range res.Lookups {
			out = append(out, l.Name())
		}
		return out
	}
	if got := names(&Runner{}); got != nil {
		t.Errorf("nothing asked for, lookups %q", got)
	}
	events := make(chan Event, 16)
	r := &Runner{cfg: config.Config{References: config.ReferenceConfig{Resolve: true, BibPath: bib}}, events: events}
	if got := strings.Join(names(r), " "); got != "bibfile arxiv crossref openalex" {
		t.Errorf("lookups %q", got)
	}
	close(events)
	var warned bool
	for e := range events {
		if w, ok := e.(WarnEvent); ok && strings.Contains(string(w), "--bib") {
			warned = true
		}
	}
	if !warned {
		t.Error("a .bib that breaks part way was not reported")
	}
}

func TestClipTextKeepsWholeCharacters(t *testing.T) {
	if got := clipText("héllo wörld", 2); got != "h…" {
		t.Errorf("clipText = %q", got)
	}
	if got := clipText("short", 10); got != "short" {
		t.Errorf("clipText = %q", got)
	}
}

func TestNoteKeepsTheFirstCitationAndIgnoresUnknownIDs(t *testing.T) {
	list := refs.Parse(citingList, "paper.txt")
	c := &citeState{byID: map[string]*citedRef{}}
	c.note(list[1].ID, list)
	c.note(list[1].ID, list)
	c.note("rffffffffff", list)
	if len(c.cited) != 1 || c.cited[0].ref.ID != list[1].ID {
		t.Errorf("cited = %+v", c.cited)
	}
}

func TestRelatedWorkSkeletonRequiresCitations(t *testing.T) {
	cfg := testConfig(t)
	rw, err := skeleton.Load("related-work", "")
	if err != nil {
		t.Fatal(err)
	}
	// The test article has one section and the house length; the rule
	// under test is the citations.
	rw.MinWords, rw.MaxWords, rw.MinSections = 0, 0, 1
	cfg.Skeleton = rw
	_, errText, _, _ := runCiting(t, cfg, []resolve.Lookup{stubLookup{works: []resolve.Work{luWork}}}, citingArticle(""))
	if !strings.Contains(errText, "the related-work skeleton cites the works it describes: cite at least 1 of the works CITES gives, not 0") {
		t.Errorf("an uncited related-work section was saved: %q", errText)
	}
	done, errText, _, _ := runCiting(t, cfg, []resolve.Lookup{stubLookup{works: []resolve.Work{luWork}}}, citingArticle("["+luID+"]"))
	if errText != "" || done.OutputPath == "" {
		t.Errorf("a cited related-work section failed: %q", errText)
	}
}

func TestAnArticleSkeletonNeedsNoCitation(t *testing.T) {
	_, errText, _, _ := runCiting(t, testConfig(t), []resolve.Lookup{stubLookup{works: []resolve.Work{luWork}}}, citingArticle(""))
	if errText != "" {
		t.Errorf("an uncited article failed: %q", errText)
	}
}
