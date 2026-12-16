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

	"github.com/sebastienrousseau/draft/internal/render"
	"github.com/sebastienrousseau/draft/provenance"
)

func TestFactcheckRegeneratesEveryBoundRendition(t *testing.T) {
	article, _ := factcheckFixture(t, correctionAnswer)
	var prior []provenance.Rendition
	oldBody := "The score was 0.70.\n"
	att := provenance.Attribute(oldBody, nil)
	for _, format := range render.Formats() {
		contents, err := render.Render(format, oldBody, att, render.Meta{})
		if err != nil {
			t.Fatal(err)
		}
		path := strings.TrimSuffix(article, ".md") + "." + string(format)
		if err := os.WriteFile(path, contents, 0600); err != nil {
			t.Fatal(err)
		}
		prior = append(prior, provenance.Rendition{Format: string(format), Path: filepath.Base(path), SHA256: correctionHash(contents)})
	}
	changeCorrectionManifest(t, article, func(g *provenance.Grounding) { g.Renditions = prior })
	var out bytes.Buffer
	if code := run([]string{"factcheck", article}, &out, &out); code != 0 {
		t.Fatalf("correction failed: %d %s", code, out.String())
	}
	for _, previous := range prior {
		path := filepath.Join(filepath.Dir(article), previous.Path)
		contents, err := os.ReadFile(path)
		if err != nil || correctionHash(contents) == previous.SHA256 {
			t.Fatalf("stale rendition %s: %v", path, err)
		}
		out.Reset()
		if code := run([]string{"--json", "--verify", path}, &out, &out); code != 0 {
			t.Fatalf("rendition not verified: %d %s", code, out.String())
		}
	}
}

func TestFactcheckVerifiesThePreviousCorrectionLogBeforeANewRun(t *testing.T) {
	article, _ := factcheckFixture(t, correctionAnswer)
	var out, stderr bytes.Buffer
	if code := run([]string{"factcheck", article}, &out, &stderr); code != 0 {
		t.Fatalf("first correction: %s", out.String())
	}
	var first correctionOutcome
	if err := json.Unmarshal(out.Bytes(), &first); err != nil {
		t.Fatal(err)
	}
	set, err := loadCorrectionSet(article)
	if err != nil {
		t.Fatal(err)
	}
	if _, found := set.resolveCorrectionLog("unrelated.json"); found {
		t.Fatal("unrelated evidence resolved as the correction log")
	}
	if err := os.WriteFile(first.Log, []byte("tampered history"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadCorrectionSet(article); err == nil {
		t.Fatal("a tampered previous correction log was ignored")
	}
	if err := os.Remove(first.Log); err != nil {
		t.Fatal(err)
	}
	if _, err := loadCorrectionSet(article); err == nil {
		t.Fatal("a missing previous correction log was ignored")
	}
}
