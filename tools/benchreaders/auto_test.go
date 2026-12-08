// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sebastienrousseau/draft/internal/pdf"
)

// readings lays out a pdftotext reading of a/one.pdf that auto keeps, and
// whatever else is given, under a fresh output directory.
func readings(t *testing.T, extra map[string]string) string {
	t.Helper()
	out := t.TempDir()
	files := map[string]string{outPath(out, pdf.ReaderPDFToText, "a/one.pdf"): "Plain prose."}
	for k, v := range extra {
		files[filepath.Join(out, k)] = v
	}
	for path, body := range files {
		if err := writeFile(path, body); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// auto takes each page from a reading that exists, and records where it
// came from; any step it cannot take stops it, so auto never scores a page
// it did not assemble.
func TestAssembleAutoStopsAtEachStep(t *testing.T) {
	list := []entry{{pdf: "a/one.pdf"}}
	// The page pdf.NeedsVLM sends to olmocr has no olmocr reading.
	out := t.TempDir()
	if err := writeFile(outPath(out, pdf.ReaderPDFToText, "a/one.pdf"), ""); err != nil {
		t.Fatal(err)
	}
	if err := assembleAuto(out, list); !os.IsNotExist(err) {
		t.Errorf("no olmocr reading: %v", err)
	}
	// The auto folder is a file.
	if err := assembleAuto(readings(t, map[string]string{pdf.ReaderAuto: ""}), list); err == nil {
		t.Error("auto was written under a file")
	}
	// auto.tsv is a directory.
	if err := assembleAuto(readings(t, map[string]string{"auto.tsv/x": ""}), list); err == nil {
		t.Error("auto.tsv was appended to as a directory")
	}
	out = readings(t, nil)
	if err := assembleAuto(out, list); err != nil {
		t.Fatal(err)
	}
	if got := readText(t, outPath(out, pdf.ReaderAuto, "a/one.pdf")); got != "Plain prose." {
		t.Errorf("auto reading = %q, want pdftotext's", got)
	}
}
