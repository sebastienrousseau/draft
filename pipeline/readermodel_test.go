// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/pdf"
	"github.com/sebastienrousseau/draft/provenance"
)

// The text claims were grounded in is a vision model's reading when the
// reader sent it pages, so the manifest names that model beside the reader.
func TestManifestNamesTheReadersModel(t *testing.T) {
	for _, c := range []struct {
		reader, model, want string
	}{
		{"", "", ""},
		{pdf.ReaderDocling, "", ""},
		{pdf.ReaderOlmOCR, "", pdf.DefaultOCRModel},
		{pdf.ReaderAuto, "olmocr", "olmocr"},
	} {
		cfg := testConfig(t)
		cfg.Reader, cfg.OCR = c.reader, config.OCR{Model: c.model}
		g := groundingOfARun(t, cfg)
		wantReader := c.reader
		if wantReader == "" {
			wantReader = pdf.ReaderPDFToText
		}
		if g.Reader != wantReader || g.ReaderModel != c.want {
			t.Errorf("reader %q: manifest says %q with %q, want %q with %q", c.reader, g.Reader, g.ReaderModel, wantReader, c.want)
		}
	}
}

// groundingOfARun runs a job on a text source, which no reader touches, and
// returns the manifest's grounding assertion.
func groundingOfARun(t *testing.T, cfg config.Config) provenance.Grounding {
	t.Helper()
	src := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(src, []byte(citingSource), 0o644); err != nil {
		t.Fatal(err)
	}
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
	NewRunner(cfg, []engine.Engine{eng}, events).Run(context.Background(), Job{Sources: []string{src}})
	close(events)
	<-finished
	if errText != "" {
		t.Fatalf("run failed: %s", errText)
	}
	var man struct {
		Assertions []struct {
			Label string          `json:"label"`
			Data  json.RawMessage `json:"data"`
		} `json:"assertions"`
	}
	readJSON(t, done.ManifestPath, &man)
	var g provenance.Grounding
	for _, a := range man.Assertions {
		if a.Label == provenance.GroundingLabel {
			_ = json.Unmarshal(a.Data, &g)
		}
	}
	return g
}
