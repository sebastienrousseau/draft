// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/engine"
)

// mergeExtraction names one claim from each source; each section verifies
// only the claim whose quote it holds.
const mergeExtraction = `CLAIM: Routing reached a score of 0.82 on the test set.
SOURCE_QUOTE: "Routing reached a score of 0.82 on the test set"
TYPE: metric
STRENGTH: demonstrated
---
CLAIM: Caching cut latency to 40 milliseconds on the benchmark.
SOURCE_QUOTE: "Caching cut latency to 40 milliseconds on the benchmark"
TYPE: metric
STRENGTH: demonstrated
---`

func TestAMergedRunGroupsTheWritersClaimsBySource(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "routing.txt"), filepath.Join(dir, "caching.txt")
	if err := os.WriteFile(a, []byte("Routing reached a score of 0.82 on the test set."), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("Caching cut latency to 40 milliseconds on the benchmark."), 0o600); err != nil {
		t.Fatal(err)
	}
	eng := &fakeEngine{name: "fake", extractResponse: mergeExtraction, writer: func(int) (string, bool) {
		return validArticle(" Routing reached a score of 0.82 on the test set, and caching cut latency to 40 milliseconds on the benchmark."), false
	}}
	cfg := testConfig(t)
	done, errText, _ := drain(t, cfg, []engine.Engine{eng}, Job{Sources: []string{a, b}})
	if errText != "" {
		t.Fatalf("run failed: %s", errText)
	}
	for _, want := range []string{"from 2 sources", "## SOURCE: routing.txt: “Routing reached a score of 0.82 on the test set.” (1 of its 1 verified claims)", "## SOURCE: caching.txt: “Caching cut latency"} {
		if !strings.Contains(eng.lastWritePrompt, want) {
			t.Errorf("the write prompt lacks %q", want)
		}
	}
	var att struct {
		Sentences []struct {
			Text    string   `json:"text"`
			Sources []string `json:"sources"`
		} `json:"sentences"`
	}
	readJSON(t, done.AttributionPath, &att)
	both := false
	for _, s := range att.Sentences {
		if strings.Join(s.Sources, ",") == "caching.txt,routing.txt" {
			both = true
		}
	}
	if !both {
		t.Errorf("no sentence lists both sources: %+v", att.Sentences)
	}
}
