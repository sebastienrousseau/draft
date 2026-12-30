// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func TestTheReaderListNamesEveryReader(t *testing.T) {
	if got := ReaderList(); got != "pdftotext (default), docling, olmocr or auto" {
		t.Errorf("ReaderList() = %q", got)
	}
}

func TestFrontValueIgnoresLinesWithoutAKey(t *testing.T) {
	front := "a stray line\nprimary_language: en\nis_rotation_valid:  FALSE "
	if got := frontValue(front, "is_rotation_valid"); got != "false" {
		t.Errorf("is_rotation_valid = %q", got)
	}
	if got := frontValue(front, "is_table"); got != "" {
		t.Errorf("an absent key = %q", got)
	}
}

// A server's error body can be a page of HTML: the message keeps its first
// line, and no more than 200 bytes of it.
func TestOCRServerErrorsStayShort(t *testing.T) {
	needPoppler(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, strings.Repeat("x", 300)+"\nsecond line", http.StatusInternalServerError)
	}))
	defer srv.Close()
	_, err := ExtractReader(context.Background(), "testdata/three-pages.pdf", ReaderOlmOCR, OCRServer{URL: srv.URL, Model: "m"})
	if err == nil || strings.Contains(err.Error(), "second line") || strings.Contains(err.Error(), strings.Repeat("x", 201)) {
		t.Errorf("error = %.300v", err)
	}
	_, err = ExtractReader(context.Background(), "testdata/three-pages.pdf", ReaderOlmOCR, OCRServer{URL: "http://[::1", Model: "m"})
	if err == nil || !strings.Contains(err.Error(), "olmocr server") {
		t.Errorf("an unparseable server URL: %v", err)
	}
}

// A file pdftotext cannot read fails both vision readers before any page is
// sent anywhere.
func TestVisionReadersNeedAReadablePDF(t *testing.T) {
	needPoppler(t)
	bad := filepath.Join(t.TempDir(), "bad.pdf")
	if err := os.WriteFile(bad, []byte("not a pdf"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, r := range []string{ReaderOlmOCR, ReaderAuto} {
		if _, err := ExtractReader(context.Background(), bad, r, OCRServer{URL: "http://127.0.0.1:1"}); err == nil || !strings.Contains(err.Error(), "pdftotext") {
			t.Errorf("%s: %v", r, err)
		}
	}
}

// Without pdftoppm no page can be rendered: the run says so rather than
// keeping pdftotext's text under another reader's name.
func TestOlmOCRNeedsPdftoppm(t *testing.T) {
	if runtime.GOOS == "windows" {
		// A lone link to pdftotext.exe cannot run there: Poppler's DLLs sit
		// beside it. The check under test does not depend on the platform.
		t.Skip("needs a PATH holding pdftotext without pdftoppm")
	}
	plain, err := exec.LookPath("pdftotext")
	if err != nil {
		t.Skip("pdftotext not installed")
	}
	dir := t.TempDir()
	if err := os.Symlink(plain, filepath.Join(dir, "pdftotext")); err != nil {
		t.Skip("cannot link pdftotext: " + err.Error())
	}
	t.Setenv("PATH", dir)
	_, err = ExtractReader(context.Background(), "testdata/three-pages.pdf", ReaderOlmOCR, OCRServer{URL: "http://127.0.0.1:1"})
	if err == nil || !strings.Contains(err.Error(), "pdftoppm") {
		t.Errorf("err = %v", err)
	}
}

func TestAModelReferenceIsSplitOrRefused(t *testing.T) {
	for ref, ok := range map[string]bool{"#/texts/3": true, "texts/3": false, "#/texts": false, "#/texts/x": false, "#/texts/-1": false} {
		if _, _, got := splitRef(ref); got != ok {
			t.Errorf("splitRef(%q) ok = %v, want %v", ref, got, ok)
		}
	}
}

// ollamaRepeatAbortBody is Ollama 0.40's answer when the model loops on a page,
// recorded from a run on 2026-12-08.
const ollamaRepeatAbortBody = `{"error":{"message":"prediction aborted, token repeat limit reached","type":"api_error","param":null,"code":null}}`

// A model that loops on a page is that page's fault, not the server's: the
// page is asked again at the higher temperature, as a cut-off answer is,
// and keeps pdftotext's text if it loops again. The run goes on.
func TestOlmOCRAPageTheModelLoopsOnIsRetried(t *testing.T) {
	needPoppler(t)
	var (
		mu    sync.Mutex
		temps []float64
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req := decodeOCRRequest(t, r)
		mu.Lock()
		n := len(temps)
		temps = append(temps, req.Temperature)
		mu.Unlock()
		if n == 0 || n == 2 || n == 3 { // page 1 once, page 2 twice
			http.Error(w, ollamaRepeatAbortBody, http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{
			"message": map[string]string{"content": answer(fmt.Sprintf("Model page, request %d.", n))}, "finish_reason": "stop"}}})
	}))
	defer srv.Close()
	text, err := ExtractReader(context.Background(), "testdata/three-pages.pdf", ReaderOlmOCR, OCRServer{URL: srv.URL, Model: "m"})
	if err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(temps) != 6 || temps[1] != 0.3 || temps[3] != 0.3 {
		t.Errorf("temperatures = %v, want a retry at 0.3 for each page that looped", temps)
	}
	pages := strings.Split(text, "\f")
	if len(pages) != 4 || !strings.Contains(pages[0], "request 1") || !strings.Contains(pages[1], "second page") ||
		!strings.Contains(pages[2], "request 4") || !strings.Contains(pages[3], "request 5") {
		t.Errorf("pages = %q", pages)
	}
}
