// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestReaderList(t *testing.T) {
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

func TestSplitRef(t *testing.T) {
	for ref, ok := range map[string]bool{"#/texts/3": true, "texts/3": false, "#/texts": false, "#/texts/x": false, "#/texts/-1": false} {
		if _, _, got := splitRef(ref); got != ok {
			t.Errorf("splitRef(%q) ok = %v, want %v", ref, got, ok)
		}
	}
}
