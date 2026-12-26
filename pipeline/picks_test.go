// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/pdf"
)

func picksConfig(t *testing.T) config.Config {
	t.Helper()
	return config.Config{HomeDir: t.TempDir(), CacheDir: t.TempDir(), StructuredOutput: true, SentencePicks: true}
}

const picksBody = "The scan found 7,973 live servers in one week. Every tested server had at least one flaw in it."

// The model answers with a number; the claim is the source's own sentence,
// and a second run reads it from the cache.
func TestAPickedSentenceBecomesAVerifiedClaim(t *testing.T) {
	eng := &recordingEngine{name: "fake", schema: true, out: `{"facts":["2 result"]}`}
	r := NewRunner(picksConfig(t), []engine.Engine{eng}, nil)
	sections := []pdf.Section{{Label: "paper section 1", Body: picksBody}}
	for run := range 2 {
		records, dropped, err := r.extractClaims(context.Background(), Job{}, sections, t.TempDir(), r.chainFor(engine.KindExtract))
		if err != nil || dropped != 0 || len(records) != 1 || records[0].SourceQuote != "Every tested server had at least one flaw in it." {
			t.Fatalf("run %d: records %+v, dropped %d, err %v", run, records, dropped, err)
		}
	}
	reqs := eng.requests()
	if len(reqs) != 1 || !strings.Contains(reqs[0].Prompt, "2:^Every^tested") || reqs[0].NumPredict != 80 {
		t.Errorf("got %d requests, first %+v", len(reqs), reqs)
	}
}

func TestNewExtractionFallsBackToTheWrittenForm(t *testing.T) {
	capable, plain := &recordingEngine{name: "a", schema: true}, &recordingEngine{name: "b"}
	on := config.Config{StructuredOutput: true, SentencePicks: true}
	for _, tc := range []struct {
		name string
		x    extraction
		want bool
	}{
		{"picks", newExtraction(picksBody, capable, on), true},
		{"no schema", newExtraction(picksBody, plain, on), false},
		{"turned off", newExtraction(picksBody, capable, config.Config{StructuredOutput: true}), false},
		{"nothing to number", newExtraction("| a | b |\n| 1 | 2 |", capable, on), false},
	} {
		if got := tc.x.sentences != nil; got != tc.want {
			t.Errorf("%s: numbered %v, want %v", tc.name, got, tc.want)
		}
		if !tc.want && tc.x.claims("NONE") != "NONE" {
			t.Errorf("%s: an answer with its own claims was rewritten", tc.name)
		}
	}
	a, b := newExtraction(picksBody, capable, on), newExtraction(picksBody, capable, config.Config{StructuredOutput: true})
	if a.version() == b.version() {
		t.Error("the numbered and the written form share a cache version")
	}
}

// A refused section goes to the engine behind, whose numbers are read the
// same way.
func TestAnAlternatesNumbersAreRead(t *testing.T) {
	first := &recordingEngine{name: "first", schema: true}
	second := &recordingEngine{name: "second", schema: true, out: `{"facts":["1 metric"]}`}
	r := NewRunner(picksConfig(t), []engine.Engine{first, second}, nil)
	text, err := r.extractAlternates(context.Background(), picksBody, errors.New("refused"), r.chainFor(engine.KindExtract))
	records, dropped := claims.Parse(text, picksBody)
	if err != nil || dropped != 0 || len(records) != 1 || records[0].Claim != "The scan found 7,973 live servers in one week." {
		t.Errorf("got %q, %v", text, err)
	}
}
