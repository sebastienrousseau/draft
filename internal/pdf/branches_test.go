// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// A reference that is not "#/<list>/<n>" names nothing, and the walk goes on
// to the next one rather than giving up on the document's pages.
func TestDoclingPageStartsSkipAMalformedReference(t *testing.T) {
	starts, err := doclingPageStarts([]byte(`{"body":{"children":[{"$ref":"texts/0"},{"$ref":"#/texts/0"}]},"texts":[{"text":"A","prov":[{"page_no":2}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(starts) != 1 || starts[0] != (pageStart{2, "A"}) {
		t.Errorf("starts = %+v, want only the well-formed reference's item", starts)
	}
}

func TestReadTeXReportsAMissingFile(t *testing.T) {
	_, err := readTeX(context.Background(), filepath.Join(t.TempDir(), "gone.tex"), ".tex")
	if !os.IsNotExist(err) {
		t.Errorf("readTeX = %v, want the file reported missing", err)
	}
}

// standInTextutil puts a script called textutil first on PATH and makes the
// package think it runs on macOS, so the DOCX path runs on any Unix: the
// real textutil exits 0 even for a missing file, and off macOS there is none.
func standInTextutil(t *testing.T, script string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in textutil is a shell script")
	}
	original := operatingSystem
	operatingSystem = "darwin"
	t.Cleanup(func() { operatingSystem = original })
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "textutil"), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// textutil's own failure is reported as textutil's.
func TestReadDOCXReportsATextutilFailure(t *testing.T) {
	standInTextutil(t, "echo 'cannot read the file' >&2\nexit 1\n")
	_, err := readDOCX(context.Background(), filepath.Join(t.TempDir(), "memo.docx"), ".docx")
	if err == nil || !strings.HasPrefix(err.Error(), "textutil: ") || !strings.Contains(err.Error(), "cannot read the file") {
		t.Errorf("readDOCX = %v, want textutil's own error", err)
	}
}

// textutil's text comes back with its line endings and blank runs
// normalised, as every reader's does.
func TestReadDOCXNormalisesTextutilOutput(t *testing.T) {
	standInTextutil(t, "printf '\\n  A memo\\r\\n\\n\\n\\n\\nwith a result of 42.\\n\\n'\n")
	got, err := readDOCX(context.Background(), filepath.Join(t.TempDir(), "memo.docx"), ".docx")
	if want := "A memo\n\n\nwith a result of 42."; err != nil || got != want {
		t.Errorf("readDOCX = %q, %v; want %q", got, err, want)
	}
}

// Every reader that stages files in a temporary directory stops when it
// cannot have one, and says which reader it was.
func TestReadersNeedATemporaryDirectory(t *testing.T) {
	// Windows finds its temporary directory through TMP and TEMP, not TMPDIR.
	missing := filepath.Join(t.TempDir(), "missing")
	t.Setenv("TMPDIR", missing)
	t.Setenv("TMP", missing)
	t.Setenv("TEMP", missing)
	ctx := context.Background()
	if _, err := convertDocling(ctx, "paper.pdf"); err == nil || !strings.Contains(err.Error(), "docling: could not create an output directory") {
		t.Errorf("convertDocling = %v", err)
	}
	if _, err := readPagesWithOCR(ctx, "paper.pdf", OCRServer{}, []string{""}, []int{0}); err == nil || !strings.Contains(err.Error(), "olmocr: could not create a work directory") {
		t.Errorf("readPagesWithOCR = %v", err)
	}
}

// Markdown that Docling writes under another name but cannot be read stops
// the conversion with Docling's name on it, rather than passing as empty.
func TestDoclingRenamedOutputThatCannotBeRead(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake reader is a shell script")
	}
	dir := t.TempDir()
	// A directory named like Markdown: the glob finds it, reading it fails.
	script := "#!/bin/sh\nwhile [ $# -gt 1 ]; do [ \"$1\" = --output ] && out=\"$2\"; shift; done\nmkdir \"$out/converted.md\"\n"
	if err := os.WriteFile(filepath.Join(dir, "docling"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	if _, err := convertDocling(context.Background(), "paper.pdf"); err == nil || !strings.HasPrefix(err.Error(), "docling: ") {
		t.Errorf("convertDocling = %v, want a docling read error", err)
	}
}

// A page pdftoppm cannot render stops the OCR reader with pdftoppm's error.
func TestRenderPageReportsPdftoppm(t *testing.T) {
	_, err := renderPage(context.Background(), filepath.Join(t.TempDir(), "gone.pdf"), 1, t.TempDir())
	if err == nil || !strings.HasPrefix(err.Error(), "pdftoppm: ") {
		t.Errorf("renderPage = %v, want a pdftoppm error", err)
	}
}

// pdftoppm that exits cleanly without writing the page is still a failed
// render, not an empty image sent to the model.
func TestRenderPageReportsAMissingImage(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in pdftoppm is a shell script")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pdftoppm"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	_, err := renderPage(context.Background(), "paper.pdf", 1, t.TempDir())
	if err == nil || !strings.HasPrefix(err.Error(), "pdftoppm: ") || !os.IsNotExist(errors.Unwrap(err)) {
		t.Errorf("renderPage = %v, want the missing page.png reported", err)
	}
}

// A temperature JSON cannot carry is refused before anything is sent.
func TestOCRAttemptRefusesAnUnencodableRequest(t *testing.T) {
	c := ocrClient{srv: OCRServer{URL: "http://127.0.0.1:0"}.withDefaults(), http: &http.Client{}}
	if _, err := c.attempt(context.Background(), []byte("png"), math.NaN(), time.Now().Add(time.Minute)); err == nil || !strings.Contains(err.Error(), "unsupported value") {
		t.Errorf("attempt = %v, want the NaN refused", err)
	}
}

// An answer cut off before its declared length is the server's failure.
func TestOCRPostReportsATruncatedAnswer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "1000")
		_, _ = w.Write([]byte(`{"choices":`))
	}))
	t.Cleanup(srv.Close)
	c := ocrClient{srv: OCRServer{URL: srv.URL}.withDefaults(), http: srv.Client()}
	_, err := c.post(context.Background(), []byte(`{}`), time.Now().Add(time.Minute))
	if err == nil || !strings.Contains(err.Error(), "EOF") || !strings.Contains(err.Error(), srv.URL) {
		t.Errorf("post = %v, want an unexpected EOF naming the server", err)
	}
}

// A file whose size Stat does not report, such as a device, is still held
// to the limit by what is actually read.
func TestReadCappedLimitHoldsWhenStatSaysNothing(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs /dev/zero")
	}
	if _, err := readCappedLimit("/dev/zero", 10); err == nil || !strings.Contains(err.Error(), "exceeds the 10 byte limit") {
		t.Errorf("readCappedLimit = %v", err)
	}
}

// A section that is not a slice of the text leaves it and every later
// section without a page, rather than guessing one.
func TestNumberPagesStopsAtASectionNotInTheText(t *testing.T) {
	sections := []Section{{Body: "one"}, {Body: "elsewhere"}, {Body: "two"}}
	numberPages("one\ftwo", sections)
	if got := []int{sections[0].FirstPage, sections[1].FirstPage, sections[2].FirstPage}; got[0] != 1 || got[1] != 0 || got[2] != 0 {
		t.Errorf("pages = %v, want [1 0 0]", got)
	}
}
