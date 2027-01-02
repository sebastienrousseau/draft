// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
)

// An article a model on this machine wrote says it needs a review; one a
// session engine wrote does not.
func TestALocalModelsArticleNeedsReview(t *testing.T) {
	for engineName, want := range map[string]bool{config.EngineOllama: true, config.EngineLocal: true, config.EngineRules: true, "claude": false} {
		cfg := testConfig(t)
		events := make(chan Event, 256)
		r := NewRunner(cfg, []engine.Engine{&fakeEngine{name: engineName}}, events)
		dir := t.TempDir()
		path, _, err := r.save(context.Background(), dir, "# A title\n\nThe pump cools the air.", bandRecords(1))
		if err != nil {
			t.Fatal(err)
		}
		close(events)
		warned := false
		for e := range events {
			w, ok := e.(WarnEvent)
			warned = warned || (ok && strings.HasPrefix(string(w), "needs review: "))
		}
		if saved := savedText(t, path); strings.Contains(saved, "\ndraft_review: \"needs review\"\n") != want || warned != want || r.needsReview() != want {
			t.Errorf("%s: warned %v, want %v\n%.200s", engineName, warned, want, saved)
		}
	}
}

func savedText(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
