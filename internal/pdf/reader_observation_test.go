// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/sebastienrousseau/draft/internal/extractcache"
)

func TestPlainReaderReportsNativeInsteadOfConfiguredVision(t *testing.T) {
	path := filepath.Join(t.TempDir(), "source.txt")
	if err := os.WriteFile(path, []byte("The score is 0.82."), 0600); err != nil {
		t.Fatal(err)
	}
	for _, configured := range []string{"", ReaderAuto, ReaderOlmOCR, ReaderDocling} {
		seen := map[string]string{}
		srv := OCRServer{Model: "unused-vision-model", ReportReader: func(reader, model string) { seen[reader] = model }}
		text, err := ExtractReader(context.Background(), path, configured, srv)
		if err != nil || text != "The score is 0.82." || len(seen) != 1 || seen["native"] != "" {
			t.Fatalf("configured %q: text %q, observed %v, error %v", configured, text, seen, err)
		}
		if _, found := seen["native"]; !found {
			t.Fatal("native text was not reported")
		}
	}
}

func TestFailedAndEmptyReadsReportNoReader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.txt")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{path, filepath.Join(t.TempDir(), "missing.txt")} {
		called := false
		srv := OCRServer{ReportReader: func(string, string) { called = true }}
		_, _ = ExtractReader(context.Background(), name, ReaderAuto, srv)
		if called {
			t.Fatalf("failed or empty source claimed a reader: %s", name)
		}
	}
}

func TestPDFReportsReadersThatActuallyContributedText(t *testing.T) {
	needPoppler(t)
	for _, test := range []struct {
		name, path, configured, response string
		wantNative, wantVision           bool
	}{
		{"native", "testdata/three-pages.pdf", ReaderPDFToText, "unused", true, false},
		{"auto native", "testdata/three-pages.pdf", ReaderAuto, "unused", true, false},
		{"mixed", "testdata/table-page.pdf", ReaderAuto, answer("Read by vision, value 0.82."), true, true},
		{"scan", "testdata/no-text-layer.pdf", ReaderAuto, answer("Read by vision, value 0.82."), false, true},
		{"vision", "testdata/three-pages.pdf", ReaderOlmOCR, answer("Read by vision, value 0.82."), false, true},
		{"fallback", "testdata/three-pages.pdf", ReaderOlmOCR, "garbled", true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newFakeOCR(t, func(int, ocrRequest) (string, string) { return test.response, "stop" })
			seen := map[string]string{}
			srv := f.server()
			srv.ReportReader = func(reader, model string) { seen[reader] = model }
			text, err := ExtractReader(context.Background(), test.path, test.configured, srv)
			if err != nil || text == "" {
				t.Fatalf("reading failed: %q, %v", text, err)
			}
			_, native := seen[ReaderPDFToText]
			_, vision := seen[ReaderOlmOCR]
			if native != test.wantNative || vision != test.wantVision || seen[ReaderPDFToText] != "" {
				t.Fatalf("wrong contributing readers: %v", seen)
			}
			if vision && seen[ReaderOlmOCR] != "olmocr-test" {
				t.Fatalf("wrong actual vision model: %v", seen)
			}
		})
	}
}

func TestDoclingReportsItsSuccessfulReading(t *testing.T) {
	fakeDocling(t, "A Docling reading.")
	seen := map[string]string{}
	srv := OCRServer{ReportReader: func(reader, model string) { seen[reader] = model }}
	text, err := ExtractReader(context.Background(), "paper.pdf", ReaderDocling, srv)
	_, found := seen[ReaderDocling]
	if err != nil || text != "A Docling reading." || !found || len(seen) != 1 || seen[ReaderDocling] != "" {
		t.Fatalf("Docling's actual reading lost: %q, %v, %v", text, seen, err)
	}
}

func TestNativeDOCXReportsTextutil(t *testing.T) {
	standInTextutil(t, "printf 'A native DOCX reading.'\n")
	seen := map[string]string{}
	srv := OCRServer{ReportReader: func(reader, model string) { seen[reader] = model }}
	text, err := ExtractReader(context.Background(), "paper.docx", ReaderAuto, srv)
	_, found := seen["textutil"]
	if err != nil || text != "A native DOCX reading." || !found || len(seen) != 1 || seen["textutil"] != "" {
		t.Fatalf("textutil's actual reading lost: %q, %v, %v", text, seen, err)
	}
}

func TestCachedVisionTextRetainsTheRequestedModel(t *testing.T) {
	needPoppler(t)
	f := newFakeOCR(t, func(int, ocrRequest) (string, string) { return answer("Cached reading, value 0.82."), "stop" })
	srv := f.server()
	srv.Model = ""
	srv.Cache = extractcache.Open(t.TempDir())
	for i := range 2 {
		seen := map[string]string{}
		srv.ReportReader = func(reader, model string) { seen[reader] = model }
		text, err := ExtractReader(context.Background(), "testdata/no-text-layer.pdf", ReaderAuto, srv)
		if err != nil || text != "Cached reading, value 0.82." || len(seen) != 1 || seen[ReaderOlmOCR] != DefaultOCRModel {
			t.Fatalf("reading %d lost model identity: %q, %v, %v", i, text, seen, err)
		}
		f.srv.Close()
	}
	if requests := f.requests(); len(requests) != 1 || requests[0].Model != DefaultOCRModel {
		t.Fatalf("cache/model request mismatch: %+v", requests)
	}
}
