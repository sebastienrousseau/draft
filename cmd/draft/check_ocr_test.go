// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"sync/atomic"
	"testing"
)

// draft check reads a PDF through the same page cache as a run, so checking
// a manuscript again does not send its pages to olmOCR again.
func TestCheckCachesOlmOCRPages(t *testing.T) {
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
	t.Setenv("DRAFT_NO_CONFIG", "1")
	t.Setenv("DRAFT_CACHE_DIR", t.TempDir())
	t.Setenv("DRAFT_OCR_URL", srv.URL)
	t.Setenv("DRAFT_OCR_MODEL", "olmocr-test")
	for range 2 {
		var out, errOut bytes.Buffer
		run([]string{"check", "--offline", "--no-support", "--reader", "olmocr",
			"../../internal/pdf/testdata/three-pages.pdf"}, &out, &errOut)
		if bytes.Contains(errOut.Bytes(), []byte("draft check:")) {
			t.Fatalf("check failed: %s", errOut.String())
		}
	}
	if n := calls.Load(); n != 4 {
		t.Errorf("%d page requests over two checks of a four-page PDF, want 4", n)
	}
}
