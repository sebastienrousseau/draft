// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/extractcache"
	"github.com/sebastienrousseau/draft/refs"
)

func fieldsRunner(t *testing.T, answer string, fail bool) (*Runner, *fieldsEngine, chan Event) {
	t.Helper()
	eng := &fieldsEngine{answer: answer, fail: fail}
	events := make(chan Event, 64)
	return NewRunner(testConfig(t), []engine.Engine{eng}, events), eng, events
}

// fieldsEngine answers every request with answer and counts them.
type fieldsEngine struct {
	answer string
	fail   bool
	calls  int
	last   engine.Request
}

func (c *fieldsEngine) Name() string { return "fields" }
func (c *fieldsEngine) Generate(_ context.Context, req engine.Request) (engine.Result, error) {
	c.calls++
	c.last = req
	if c.fail {
		return engine.Result{}, context.DeadlineExceeded
	}
	return engine.Result{Text: c.answer}, nil
}

func TestCompleteCitedFillsOnlyWhatTheEntrySays(t *testing.T) {
	codex := &citedRef{ref: refs.Reference{ID: "r0000000001", Raw: "OpenAI, Codex, a coding agent, 2025. URL https://openai.com/codex/."}}
	full := &citedRef{ref: refs.Reference{ID: "r0000000002", Raw: "Lu, C. (2024). The AI scientist.", Title: "The AI scientist", FirstAuthor: "Lu", Year: 2024}}
	answer := "ID: r0000000001\nAUTHOR: OpenAI\nTITLE: Codex, a coding agent\nYEAR: 2025\n---\nID: r0000000009\nTITLE: Not asked about\n---\nID: r0000000002\nTITLE: Something else"
	r, eng, events := fieldsRunner(t, answer, false)
	r.citations.cited = []*citedRef{codex, full}
	r.completeCited(context.Background())
	if codex.ref.Title != "Codex, a coding agent" || codex.ref.FirstAuthor != "OpenAI" || codex.ref.Year != 2025 || codex.ref.ID != "r0000000001" {
		t.Errorf("completed %+v", codex.ref)
	}
	if full.ref.Title != "The AI scientist" {
		t.Errorf("a full entry was changed: %+v", full.ref)
	}
	if eng.calls != 1 || eng.last.Kind != engine.KindExtract || !strings.Contains(eng.last.Prompt, "r0000000001 OpenAI, Codex") || strings.Contains(eng.last.Prompt, "r0000000002") {
		t.Errorf("asked %d times: %.400s", eng.calls, eng.last.Prompt)
	}
	close(events)
	if !hasEvent(events, "read 3 missing reference field(s)") {
		t.Error("no log of the fields read")
	}
}

func TestCompleteCitedBatchesCachesAndSurvivesAFailure(t *testing.T) {
	var cited []*citedRef
	for i := range refFieldBatch + 1 {
		cited = append(cited, &citedRef{ref: refs.Reference{ID: refs.EntryID(strings.Repeat("x", i+1)), Raw: "an entry with nothing"}})
	}
	r, eng, _ := fieldsRunner(t, "ID: none", false)
	r.cache = extractcache.Open(t.TempDir())
	r.citations.cited = cited
	r.completeCited(context.Background())
	r.completeCited(context.Background())
	if eng.calls != 2 {
		t.Errorf("%d requests for two batches asked twice", eng.calls)
	}
	r, _, events := fieldsRunner(t, "", true)
	r.citations.cited = cited[:1]
	r.completeCited(context.Background())
	close(events)
	if !hasEvent(events, "could not read the fields of 1 reference") || cited[0].ref.Title != "" {
		t.Error("a failed request was not reported, or changed the entry")
	}
	r, eng, _ = fieldsRunner(t, "", false)
	r.citations.cited = []*citedRef{{ref: refs.Reference{Title: "T", FirstAuthor: "A", Year: 1}}}
	r.completeCited(context.Background())
	if eng.calls != 0 {
		t.Error("asked about complete entries")
	}
}

func TestExtractIdentityAndFieldHelpers(t *testing.T) {
	r, _, _ := fieldsRunner(t, "", false)
	if !strings.HasPrefix(r.extractIdentity(), "fields\x00") || (&Runner{chains: map[engine.Kind]*chainState{}}).extractIdentity() != "" {
		t.Error("extract identity")
	}
	f := blockFields("\n id : r1 \nTITLE: A: B\nnot a field")
	if f["ID"] != "r1" || f["TITLE"] != "A: B" || len(f) != 2 {
		t.Errorf("fields %v", f)
	}
	if changed("a", "a") != 0 || changed("a", "b") != 1 {
		t.Error("changed")
	}
}
