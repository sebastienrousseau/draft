// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
)

func discoveringRun(t *testing.T, citedText string) (DoneEvent, string, []string, *fakeEngine) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "lu.txt")
	if err := os.WriteFile(path, []byte(citedText), 0o600); err != nil {
		t.Fatal(err)
	}
	w := luWork
	w.FullText = path
	cfg := testConfig(t)
	cfg.References.Discover = 2
	eng := &fakeEngine{name: "fake", extractResponse: citingExtraction, writer: citingArticle("[" + luID + "]")}
	return runCitingWith(t, cfg, []resolve.Lookup{stubLookup{works: []resolve.Work{w}}}, eng)
}

func TestDiscoveredSourceCitableOnlyWithVerifiedClaims(t *testing.T) {
	unrelated := strings.Repeat("A cited work about something else entirely, with nothing the claims quote. ", 40)
	_, errText, logs, eng := discoveringRun(t, unrelated)
	if errText != "" {
		t.Fatalf("run failed: %s", errText)
	}
	if !hasLog(logs, "gave no verified claim; it is not used") || strings.Contains(eng.lastWritePrompt, "## SOURCE:") {
		t.Errorf("a work with no verified claim joined the article: %q", logs)
	}
	related := strings.Repeat("Background on routing and evaluation of models. ", 60) + "\n\nThe system reached a score of 0.82 on the test set.\n"
	done, errText, logs, eng := discoveringRun(t, related)
	if errText != "" {
		t.Fatalf("run failed: %s", errText)
	}
	if !hasLog(logs, "gave 1 verified claim(s)") || !strings.Contains(eng.lastWritePrompt, "## SOURCE: discovered "+luID+": “The AI Scientist”, Lu et al., 2024") {
		t.Errorf("a work with a verified claim did not join: %q\n%.600s", logs, eng.lastWritePrompt)
	}
	var att struct {
		Claims []struct{ ID string } `json:"claims"`
	}
	readJSON(t, done.AttributionPath, &att)
	if len(att.Claims) != 3 {
		t.Errorf("the attribution has %d claims, want the seed's 2 and the discovered 1", len(att.Claims))
	}
}

func TestDiscoveryIsOffByDefault(t *testing.T) {
	r := &Runner{}
	records := []claims.Record{{Claim: "x"}}
	if got := r.discover(context.Background(), records); len(got) != 1 {
		t.Error("discovery ran unasked")
	}
}

func TestCandidatesAreTheMostCitedFirst(t *testing.T) {
	work := func(title, text string) *resolve.Work {
		return &resolve.Work{Title: title, Abstract: text, FullText: "file.pdf"}
	}
	a := &citedRef{ref: refs.Reference{ID: "ra"}, res: resolve.Resolution{Status: resolve.Resolved, Work: work("Caching", "unrelated words only")}}
	b := &citedRef{ref: refs.Reference{ID: "rb"}, res: resolve.Resolution{Status: resolve.Resolved, Work: work("Routing models", "routing helps small models")}}
	c := &citedRef{ref: refs.Reference{ID: "rc"}, res: resolve.Resolution{Status: resolve.Resolved, Work: work("Other", "nothing")}}
	none := &citedRef{ref: refs.Reference{ID: "rn"}, res: resolve.Resolution{Status: resolve.Resolved, Work: &resolve.Work{Title: "No text"}}}
	missing := &citedRef{ref: refs.Reference{ID: "rm"}, res: resolve.Resolution{Status: resolve.NotFound}}
	r := &Runner{refLookups: []resolve.Lookup{}}
	r.citations.cited = []*citedRef{a, b, c, none, missing}
	records := []claims.Record{{Claim: "Routing helps small models", Cites: "rc rb"}, {Claim: "Models again", Cites: "rc"}}
	got := r.candidates(context.Background(), records)
	var ids []string
	for _, cand := range got {
		ids = append(ids, cand.cr.ref.ID)
	}
	if strings.Join(ids, " ") != "rc rb ra" {
		t.Errorf("order %q", ids)
	}
	if citing(records, "rc") != 2 || citing(records, "zz") != 0 {
		t.Error("citing")
	}
	if overlap(claimTerms(records), "") != 0 || overlap(claimTerms(records), "routing helps") != 1 {
		t.Error("overlap")
	}
	if firstOrEmpty(nil) != "" || firstOrEmpty([]string{"Lu"}) != "Lu" || yearOf(0) != "" || yearOf(2024) != "2024" {
		t.Error("helpers")
	}
}

func TestADiscoveredWorkThatCannotBeReadIsSkipped(t *testing.T) {
	r := NewRunner(testConfig(t), []engine.Engine{&fakeEngine{name: "fake"}}, make(chan Event, 16))
	cr := &citedRef{ref: refs.Reference{ID: "rx"}, res: resolve.Resolution{Work: &resolve.Work{FullText: filepath.Join(t.TempDir(), "none.txt")}}}
	if got := r.readDiscovered(context.Background(), cr); got != nil {
		t.Errorf("a missing file gave %v", got)
	}
	short := filepath.Join(t.TempDir(), "short.txt")
	if err := os.WriteFile(short, []byte("A cover page."), 0o600); err != nil {
		t.Fatal(err)
	}
	cr.res.Work.FullText = short
	if got := r.readDiscovered(context.Background(), cr); got != nil {
		t.Errorf("a cover page gave %v", got)
	}
}
