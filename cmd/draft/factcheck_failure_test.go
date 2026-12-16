// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/pipeline"
	"github.com/sebastienrousseau/draft/provenance"
)

func changeCorrectionManifest(t *testing.T, article string, change func(*provenance.Grounding)) {
	t.Helper()
	_, path, err := locateSet(article)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	g, _, err := provenance.ParseManifest(data)
	if err != nil {
		t.Fatal(err)
	}
	change(&g)
	var manifest provenance.Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	for i := range manifest.Assertions {
		if manifest.Assertions[i].Label == provenance.GroundingLabel {
			manifest.Assertions[i].Data = g
		}
	}
	data, err = json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestFactcheckRefusesInvalidSetsBeforeEditing(t *testing.T) {
	for _, scenario := range []string{"missing manifest", "invalid manifest", "foreign manifest", "missing final", "no frontmatter", "empty body", "different body", "different metadata", "bad digest", "no sources", "too many sources", "changed source", "missing source", "signed", "bad rendition", "duplicate rendition", "too many renditions", "unrecorded rendition", "bad previous log"} {
		t.Run(scenario, func(t *testing.T) {
			article, source := factcheckFixture(t, correctionAnswer)
			body, manifest, err := locateSet(article)
			if err != nil {
				t.Fatal(err)
			}
			switch scenario {
			case "missing manifest":
				if err := os.Remove(manifest); err != nil {
					t.Fatal(err)
				}
			case "invalid manifest":
				writeFile(t, manifest, "[")
			case "foreign manifest":
				writeFile(t, manifest, "{}")
			case "missing final":
				if err := os.Remove(article); err != nil {
					t.Fatal(err)
				}
			case "no frontmatter":
				writeFile(t, article, "body")
			case "empty body":
				writeFile(t, article, "---\ntitle: x\n---\n")
			case "different body":
				writeFile(t, body, "editor changes")
			case "different metadata":
				writeFile(t, filepath.Join(filepath.Dir(filepath.Dir(article)), "yaml", strings.TrimSuffix(filepath.Base(article), "-final.md")+"-frontmatter.yaml"), "---\ntitle: other\n---\n")
			case "bad digest":
				changeCorrectionManifest(t, article, func(g *provenance.Grounding) { g.ArticleSHA256 = strings.Repeat("a", 64) })
			case "no sources":
				changeCorrectionManifest(t, article, func(g *provenance.Grounding) { g.Sources = nil })
			case "too many sources":
				changeCorrectionManifest(t, article, func(g *provenance.Grounding) { g.Sources = make([]provenance.Source, 257) })
			case "changed source":
				writeFile(t, source, "new source version")
			case "missing source":
				if err := os.Remove(source); err != nil {
					t.Fatal(err)
				}
			case "signed":
				changeCorrectionManifest(t, article, func(g *provenance.Grounding) { g.Signed = true })
			case "bad rendition":
				changeCorrectionManifest(t, article, func(g *provenance.Grounding) {
					g.Renditions = []provenance.Rendition{{Format: "bad", Path: "../../outside"}}
				})
			case "duplicate rendition":
				changeCorrectionManifest(t, article, func(g *provenance.Grounding) {
					r := provenance.Rendition{Format: "html", Path: strings.TrimSuffix(filepath.Base(article), ".md") + ".html"}
					g.Renditions = []provenance.Rendition{r, r}
				})
			case "too many renditions":
				changeCorrectionManifest(t, article, func(g *provenance.Grounding) { g.Renditions = make([]provenance.Rendition, 4) })
			case "unrecorded rendition":
				writeFile(t, strings.TrimSuffix(article, ".md")+".html", "edited HTML")
			case "bad previous log":
				changeCorrectionManifest(t, article, func(g *provenance.Grounding) {
					g.CorrectionLog = &provenance.Source{Path: "missing.json", SHA256: strings.Repeat("a", 64)}
				})
			}
			newFactcheckRunner = func(config.Config, chan<- pipeline.Event) *pipeline.Runner {
				t.Fatal("invalid set reached the model")
				return nil
			}
			var out bytes.Buffer
			if code := run([]string{"factcheck", article}, &out, &out); code != 1 {
				t.Fatalf("invalid set accepted: %d %s", code, out.String())
			}
		})
	}
}

func TestFactcheckRefusesBodyAndSourceRaces(t *testing.T) {
	for _, scenario := range []string{"body", "source", "source removed"} {
		t.Run(scenario, func(t *testing.T) {
			article, source := factcheckFixture(t, correctionAnswer)
			body, _, err := locateSet(article)
			if err != nil {
				t.Fatal(err)
			}
			newFactcheckRunner = func(cfg config.Config, events chan<- pipeline.Event) *pipeline.Runner {
				e := correctionEngine{answer: correctionAnswer, onEdit: func() {
					switch scenario {
					case "body":
						writeFile(t, body, "editor changes")
					case "source":
						writeFile(t, source, "updated source")
					case "source removed":
						if err := os.Remove(source); err != nil {
							t.Fatal(err)
						}
					}
				}}
				return pipeline.NewRunner(cfg, []engine.Engine{e}, events)
			}
			var out bytes.Buffer
			if code := run([]string{"factcheck", article}, &out, &out); code != 1 {
				t.Fatalf("race accepted: %d %s", code, out.String())
			}
			final, err := os.ReadFile(article)
			if err != nil || !strings.Contains(string(final), "0.70") {
				t.Fatal("race published corrections")
			}
		})
	}
}
