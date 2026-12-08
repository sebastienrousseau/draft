// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pipeline

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"sync/atomic"
	"testing"

	"github.com/sebastienrousseau/draft/config"
	"github.com/sebastienrousseau/draft/internal/pdf"
)

// A redraft of a paper olmOCR has read sends none of its pages to the model
// again: the pages are cached under the run's cache directory, as the
// extractions are.
func TestOlmOCRPagesAreCachedAcrossRuns(t *testing.T) {
	for _, tool := range []string{"pdftotext", "pdftoppm"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " not installed")
		}
	}
	var calls atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		content := "---\nprimary_language: en\nis_rotation_valid: True\nrotation_correction: 0\n" +
			"is_table: False\nis_diagram: False\n---\nRead by the model."
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{
			"message": map[string]string{"content": content}, "finish_reason": "stop"}}})
	}))
	defer srv.Close()
	cfg := config.Config{HomeDir: t.TempDir(), CacheDir: t.TempDir(), Reader: pdf.ReaderOlmOCR,
		OCR: config.OCR{URL: srv.URL, Model: "olmocr-test"}}
	for range 2 {
		if _, err := NewRunner(cfg, nil, nil).readSource(context.Background(), "../internal/pdf/testdata/three-pages.pdf"); err != nil {
			t.Fatal(err)
		}
	}
	if n := calls.Load(); n != 4 {
		t.Errorf("%d page requests over two runs of a four-page PDF, want 4", n)
	}
}
