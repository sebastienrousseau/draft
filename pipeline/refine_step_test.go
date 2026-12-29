// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/data"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/provenance"
	"github.com/sebastienrousseau/draft/refs/resolve"
	"github.com/sebastienrousseau/draft/rules"
	"github.com/sebastienrousseau/draft/skeleton"
)

type refineFakeEngine struct {
	replies []string
	err     error
	idx     int
}

func (*refineFakeEngine) Name() string { return "fake" }

func (f *refineFakeEngine) Generate(_ context.Context, _ engine.Request) (engine.Result, error) {
	if f.err != nil {
		return engine.Result{}, f.err
	}
	if f.idx >= len(f.replies) {
		return engine.Result{Text: `[]`}, nil
	}
	out := f.replies[f.idx]
	f.idx++
	return engine.Result{Text: out}, nil
}

func TestRefineDraftIntegratesGatesAndRecordsRounds(t *testing.T) {
	cfg := testConfig(t)
	cfg.Refine = 2
	style := rules.DefaultStyle()
	style.MinWords, style.MaxWords = 10, 400

	recs := []claims.Record{
		{Claim: "Router-S reduced latency by 42% across four shards.", SourceQuote: "Router-S reduced latency by 42% across four shards.", Type: "result", Strength: "demonstrated"},
	}
	r := NewRunner(cfg, nil, make(chan Event, 32))
	r.cfg.Skeleton = skeleton.Skeleton{Name: "custom"}
	draft := "# Router-S Trial\n\n**Fast shard routing.**\n\n## Findings\n\nRouter-S reduced latency by 42% across four shards in our trial.\n"

	fe := &refineFakeEngine{
		replies: []string{
			`[{"find":"Router-S reduced latency by 42% across four shards in our trial.","replace":"Router-S reduced latency by 42% across four shards.","reason":""}]`,
			`not json`,
		},
	}
	r.chains[engine.KindEdit] = &chainState{engines: []engine.Engine{fe}}
	r.derived = []data.Derivation{{Result: "42"}}
	out := r.refineDraft(context.Background(), draft, recs, style)
	if !strings.Contains(out, "Router-S reduced latency by 42% across four shards.") {
		t.Errorf("expected accepted refinement in output:\n%s", out)
	}
	if len(r.refineRounds) != 2 || !r.refineRounds[0].Accepted || r.refineRounds[1].Accepted {
		t.Errorf("unexpected refineRounds: %+v", r.refineRounds)
	}

	// Engine error falls back cleanly to prior draft with a warning.
	errRunner := NewRunner(cfg, []engine.Engine{&refineFakeEngine{err: errors.New("boom")}}, make(chan Event, 32))
	if kept := errRunner.refineDraft(context.Background(), draft, recs, style); kept != draft {
		t.Errorf("expected prior draft preserved on error, got %q", kept)
	}
	if toManifestRefineRounds(nil) != nil {
		t.Error("expected nil conversion on empty slice")
	}
}

const (
	routing = " Routing helps small models and scales well"
	scored  = " The system reached a score of 0.82 on the test set."
)

// refineCiting saves an article that cites a reference once, with one round of
// refinement answering edits, and returns the saved body, the recorded rounds
// and what was logged.
func refineCiting(t *testing.T, edits string) (string, []provenance.RefineRound, []string) {
	t.Helper()
	cfg := testConfig(t)
	cfg.Refine, cfg.Entailment = 1, config.EntailmentLocal
	eng := &fakeEngine{name: "fake", extractResponse: citingExtraction, editResponse: edits, writer: func(int) (string, bool) {
		return validArticle(routing + " [" + luID + "]." + scored), false
	}}
	done, errText, logs, _ := runCitingWith(t, cfg, []resolve.Lookup{stubLookup{works: []resolve.Work{luWork}}}, eng)
	if errText != "" {
		t.Fatalf("run failed: %s", errText)
	}
	body, err := os.ReadFile(bodyPath(done.OutputPath))
	if err != nil {
		t.Fatal(err)
	}
	return string(body), manifestRounds(t, done.ManifestPath), logs
}

func manifestRounds(t *testing.T, path string) []provenance.RefineRound {
	t.Helper()
	var man struct {
		Assertions []struct {
			Label string          `json:"label"`
			Data  json.RawMessage `json:"data"`
		} `json:"assertions"`
	}
	readJSON(t, path, &man)
	for _, a := range man.Assertions {
		if a.Label == provenance.RefineLabel {
			var d struct {
				Rounds []provenance.RefineRound `json:"rounds"`
			}
			if err := json.Unmarshal(a.Data, &d); err != nil {
				t.Fatal(err)
			}
			return d.Rounds
		}
	}
	t.Fatal("the manifest records no refinement")
	return nil
}

// A refined article is held to what a fresh one is (F128), seen where it
// counts: in the saved article and its manifest (F145).
func TestARefinedArticlePassesTheWholeGate(t *testing.T) {
	marker := "[" + luID + "]"
	for _, tc := range []struct{ name, edits, reason, kept string }{
		{"an invented citation", `[{"find":"` + marker + `","replace":"` + marker + ` [r0123456789]"}]`, "breaks a rule: the article cites [r0123456789]", "scales well [1]."},
		{"the only citation removed", `[{"find":" ` + marker + `","replace":""}]`, "dropped the citation " + luID, "scales well [1]."},
		{"a sentence no claim supports", `[{"find":"The grounded result stands on its own aave bave cave.","replace":"Hospitals adopted it nationwide."}]`, "added a sentence no claim supports: Hospitals adopted", "0.82 on the test set."},
	} {
		body, rounds, _ := refineCiting(t, tc.edits)
		if len(rounds) != 1 || rounds[0].Accepted || rounds[0].Applied != 1 || !strings.HasPrefix(rounds[0].Reason, tc.reason) {
			t.Errorf("%s: rounds = %+v, want refused: %s", tc.name, rounds, tc.reason)
		}
		if !strings.Contains(body, tc.kept) || strings.Contains(body, "Hospitals") || strings.Contains(body, "r0123456789") {
			t.Errorf("%s: saved a refused edit:\n%s", tc.name, body[len(body)-400:])
		}
	}
	body, rounds, _ := refineCiting(t, `[{"find":"The system reached a score of","replace":"The system attained a score of","reason":"plainer"}]`)
	if len(rounds) != 1 || !rounds[0].Accepted || rounds[0].Engine != "fake" || rounds[0].Model != "session default" {
		t.Errorf("rounds = %+v, want one accepted, naming its engine", rounds)
	}
	if !strings.Contains(body, "The system attained a score of 0.82") {
		t.Errorf("the accepted edit was not saved:\n%s", body[len(body)-400:])
	}
}

// A number the article computed keeps its standing through refinement, which
// sees it without its marker, and one an edit computes is checked the same.
func TestRefinementCarriesDerivedNumbers(t *testing.T) {
	cfg := testConfig(t)
	cfg.StrictNumbers, cfg.Refine = true, 2
	r := NewRunner(cfg, nil, make(chan Event, 64))
	r.cfg.Skeleton = skeleton.Skeleton{Name: "custom"}
	style := rules.DefaultStyle()
	style.MinWords, style.MaxWords = 5, 400
	recs := []claims.Record{
		{Claim: "For ours, accuracy is 0.82.", SourceQuote: "ours,0.82", Kind: claims.KindData},
		{Claim: "For base, accuracy is 0.74.", SourceQuote: "base,0.74", Kind: claims.KindData},
	}
	known := data.Derivation{Op: "sub", A: oursID, B: baseID, AValue: "0.82", BValue: "0.74", Result: "0.08"}
	r.derived = []data.Derivation{known}
	draft := "# Ours and base\n\n**Two models.**\n\n## Findings\n\nThe accuracy for ours is 0.82. The accuracy for ours beats base by 0.08.\n"
	r.chains[engine.KindEdit] = &chainState{engines: []engine.Engine{&refineFakeEngine{replies: []string{
		`[{"find":"The accuracy for ours is 0.82.","replace":"The accuracy for ours is 0.82, a ratio of [= ratio ` + oursID + ` ` + baseID + ` = 9.9]."}]`,
		`[{"find":"beats base by","replace":"is above base by"}]`,
	}}}}
	out := r.refineDraft(context.Background(), draft, recs, style)
	if len(r.refineRounds) != 2 || r.refineRounds[0].Accepted || !r.refineRounds[1].Accepted {
		t.Fatalf("rounds = %+v, want the wrong sum refused and the wording accepted", r.refineRounds)
	}
	if !strings.Contains(out, "is above base by 0.08.") || strings.Contains(out, "[=") {
		t.Errorf("refined = %q", out)
	}
	if len(r.derived) != 1 || r.derived[0] != known {
		t.Errorf("derived = %+v, want only the kept article's", r.derived)
	}
}
