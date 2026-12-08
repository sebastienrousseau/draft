// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/refs"
	"github.com/sebastienrousseau/draft/refs/resolve"
)

// stubFullText answers every full-text read with text and records the
// paths asked for.
func stubFullText(t *testing.T, text string) *[]string {
	t.Helper()
	old := extractText
	t.Cleanup(func() { extractText = old })
	var read []string
	extractText = func(_ context.Context, path string) (string, error) {
		read = append(read, path)
		return text, nil
	}
	return &read
}

// The quote extractionResponse verifies, padded past minFullTextChars.
var discoverableText = strings.Repeat("Background on routing and evaluation of models. ", 60) +
	"\n\nThe system reached a score of 0.82 on the test set.\n"

func resolvedWith(id, title, path string) *citedRef {
	return &citedRef{ref: refs.Reference{ID: id}, res: resolve.Resolution{Status: resolve.Resolved,
		Work: &resolve.Work{Title: title, Authors: []string{"Lu"}, Year: 2024, FullText: path}}}
}

// With two works cited equally often, the one closer to the claims is read
// first, and --discover's budget stops the reading once it is spent.
func TestDiscoveryReadsTheClosestWorkWithinItsBudget(t *testing.T) {
	read := stubFullText(t, discoverableText)
	cfg := testConfig(t)
	cfg.References.Discover = 1
	r := NewRunner(cfg, []engine.Engine{&fakeEngine{name: "fake"}}, make(chan Event, 64))
	far := resolvedWith("r00000000aa", "Caching", "far.pdf")
	near := resolvedWith("r00000000bb", "Score on the test set", "near.pdf")
	r.citations.cited = []*citedRef{far, near}
	seed := []claims.Record{{Claim: "The system reached a score on the test set", Cites: "r00000000aa r00000000bb"}}

	got := r.discover(context.Background(), seed)
	if strings.Join(*read, " ") != "near.pdf" {
		t.Errorf("read %q, want only the closer work", *read)
	}
	if len(got) != 2 || got[1].SourceQuote == "" {
		t.Errorf("records %+v, want the seed and the discovered claim", got)
	}
	if info, ok := r.sources["discovered r00000000bb"]; !ok || info.Author != "Lu" || info.Year != "2024" {
		t.Errorf("sources %+v", r.sources)
	}
	if len(r.sourceDigests) != 1 || r.sourceDigests[0].Path != "near.pdf" {
		t.Errorf("digests %+v", r.sourceDigests)
	}
}

// A full text long enough to count but with no words in it splits into no
// sections, and gives nothing rather than an empty source.
func TestABlankFullTextGivesNoClaims(t *testing.T) {
	stubFullText(t, strings.Repeat(" \n", minFullTextChars))
	r := NewRunner(testConfig(t), []engine.Engine{&fakeEngine{name: "fake"}}, make(chan Event, 16))
	if got := r.readDiscovered(context.Background(), resolvedWith("r00000000cc", "Blank", "blank.pdf")); got != nil {
		t.Errorf("a blank text gave %v", got)
	}
	if len(r.sources) != 0 || len(r.sourceDigests) != 0 {
		t.Errorf("a blank text was recorded as a source: %+v %+v", r.sources, r.sourceDigests)
	}
}
