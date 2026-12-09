// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/internal/render"
	"github.com/sebastienrousseau/draft/provenance"
)

// writeRenditionSet writes a set whose manifest records a PDF rendition,
// and the PDF itself, as the pipeline does with --format pdf.
func writeRenditionSet(t *testing.T) (pdfPath string) {
	t.Helper()
	day, stem := writeSet(t, "# Title\n\nA grounded sentence about a result.", false)
	body, _ := os.ReadFile(filepath.Join(day, "source", stem+"-body.md"))
	att := provenance.Attribute(string(body), nil)
	pdf, err := render.Render(render.PDF, string(body), att, render.Meta{})
	if err != nil {
		t.Fatal(err)
	}
	pdfPath = filepath.Join(day, "final", stem+"-final.pdf")
	if err := os.WriteFile(pdfPath, pdf, 0o644); err != nil {
		t.Fatal(err)
	}
	man := provenance.NewManifest(provenance.ManifestInput{Title: "x", Body: string(body), Version: "0.0.34", Attribution: &att,
		Renditions: []provenance.Rendition{{Format: "pdf", Path: filepath.Base(pdfPath), SHA256: sha256Bytes(pdf)}}})
	mb, _ := json.MarshalIndent(man, "", "  ")
	if err := os.WriteFile(filepath.Join(day, "provenance", stem+"-c2pa.json"), mb, 0o644); err != nil {
		t.Fatal(err)
	}
	return pdfPath
}

func TestRunVerifyChecksARendition(t *testing.T) {
	pdf := writeRenditionSet(t)
	var out, errb strings.Builder
	if code := runVerify(pdf, verifyOptions{}, &out, &errb); code != 0 || !strings.Contains(out.String(), "matches the one draft wrote") {
		t.Fatalf("an untouched PDF should verify (%d):\n%s%s", code, out.String(), errb.String())
	}
	data, _ := os.ReadFile(pdf)
	if err := os.WriteFile(pdf, append(data, ' '), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runVerify(pdf, verifyOptions{}, &out, &errb); code != 1 || !strings.Contains(out.String(), "differs from the one draft wrote") {
		t.Errorf("an edited PDF must fail (%d):\n%s", code, out.String())
	}
}

func TestRunVerifyRejectsARenditionTheManifestDoesNotRecord(t *testing.T) {
	pdf := writeRenditionSet(t)
	html := strings.TrimSuffix(pdf, ".pdf") + ".html"
	if err := os.WriteFile(html, []byte("<p>not draft's</p>"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errb strings.Builder
	if code := runVerify(html, verifyOptions{}, &out, &errb); code != 1 || !strings.Contains(out.String(), "not a rendition this manifest records") {
		t.Errorf("got %d:\n%s", code, out.String())
	}
	out.Reset()
	if code := runVerifyJSON(html, verifyOptions{}, &out, &errb); code != 1 || !strings.Contains(out.String(), `"recorded": false`) {
		t.Errorf("JSON: got %d:\n%s", code, out.String())
	}
}

func TestRunVerifyRenditionUnreadable(t *testing.T) {
	pdf := writeRenditionSet(t)
	if err := os.Remove(pdf); err != nil {
		t.Fatal(err)
	}
	// The operating system words the error (Windows does not say "no such
	// file"), so expect its own message for this path.
	_, want := os.Open(pdf)
	var out, errb strings.Builder
	if code := runVerify(pdf, verifyOptions{}, &out, &errb); code != 1 || want == nil || !strings.Contains(errb.String(), want.Error()) {
		t.Errorf("got %d: %s, want %v", code, errb.String(), want)
	}
}
