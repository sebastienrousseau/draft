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

func TestPlainSourceDoesNotClaimTheConfiguredOCRModel(t *testing.T) {
	cfg := testConfig(t)
	cfg.Reader = pdf.ReaderAuto
	cfg.OCR = config.OCR{Model: "unused-vision-model"}
	g := groundingOfARun(t, cfg)
	if g.Reader != "native" || g.ReaderModel != "" {
		t.Fatalf("plain-text run claimed a configured vision reader: %q / %q", g.Reader, g.ReaderModel)
	}
}

// The text claims were grounded in is a vision model's reading when the
// reader sent it pages, so the manifest names that model beside the reader.
func TestTextManifestNamesItsNativeReader(t *testing.T) {
	for _, c := range []struct {
		reader, model string
	}{
		{"", ""},
		{pdf.ReaderDocling, ""},
		{pdf.ReaderOlmOCR, ""},
		{pdf.ReaderAuto, "olmocr"},
	} {
		cfg := testConfig(t)
		cfg.Reader, cfg.OCR = c.reader, config.OCR{Model: c.model}
		g := groundingOfARun(t, cfg)
		if g.Reader != "native" || g.ReaderModel != "" {
			t.Errorf("configured reader %q: text manifest says %q with %q", c.reader, g.Reader, g.ReaderModel)
		}
	}
}

func TestObservedReadersRetainTheirModelAndResetForTheNextJob(t *testing.T) {
	r := &Runner{cfg: config.Config{Reader: pdf.ReaderAuto, OCR: config.OCR{Model: "unused-model"}}}
	r.recordReaders(nil)
	if reader, model := r.readerUsed(); reader != "" || model != "" {
		t.Fatalf("unobserved reader guessed: %q / %q", reader, model)
	}
	r.recordReaders(map[string]string{"native": "", pdf.ReaderOlmOCR: "observed-model", pdf.ReaderPDFToText: ""})
	if reader, model := r.readerUsed(); reader != "native,olmocr,pdftotext" || model != "observed-model" {
		t.Fatalf("observed readers lost their identity: %q / %q", reader, model)
	}
	r.startRun(context.Background(), Job{})
	if reader, model := r.readerUsed(); reader != "" || model != "" {
		t.Fatalf("previous job's reader leaked: %q / %q", reader, model)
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
