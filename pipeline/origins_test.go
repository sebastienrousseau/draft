// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/provenance"
)

// A source fetched from the network is named in the manifest by the
// address it came from, beside its digest; a local one is not.
func TestManifestNamesTheAddressAFetchedSourceCameFrom(t *testing.T) {
	cfg := testConfig(t)
	dir := t.TempDir()
	fetched := filepath.Join(dir, "arxiv-2604.05018-0123abcd.txt")
	local := filepath.Join(dir, "notes.txt")
	for _, p := range []string{fetched, local} {
		if err := os.WriteFile(p, []byte(citingSource), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const addr = "https://arxiv.org/pdf/2604.05018"
	events := make(chan Event, 512)
	var done DoneEvent
	var errText string
	finished := make(chan struct{})
	go func() {
		for e := range events {
			switch ev := e.(type) {
			case DoneEvent:
				done = ev
			case ErrEvent:
				errText = string(ev)
			}
		}
		close(finished)
	}()
	eng := &fakeEngine{name: "fake", extractResponse: citingExtraction, writer: citingArticle("")}
	r := NewRunner(cfg, []engine.Engine{eng}, events)
	r.Run(context.Background(), Job{Sources: []string{fetched, local}, Origins: map[string]string{fetched: addr}})
	close(events)
	<-finished
	if errText != "" {
		t.Fatalf("run failed: %s", errText)
	}
	if len(done.Sources) != 2 || done.Sources[0].URL != addr || done.Sources[1].URL != "" {
		t.Fatalf("done sources = %+v", done.Sources)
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
	if len(g.Sources) != 2 || g.Sources[0].URL != addr || g.Sources[1].URL != "" {
		t.Errorf("grounding sources = %+v", g.Sources)
	}
	if len(man.Ingredients) < 2 || man.Ingredients[0].DocumentID != addr || man.Ingredients[1].DocumentID != "" {
		t.Errorf("ingredients = %+v", man.Ingredients)
	}
}
