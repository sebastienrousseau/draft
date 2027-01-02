// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractTextAndMarkdown(t *testing.T) {
	dir := t.TempDir()
	for _, ext := range []string{".txt", ".md"} {
		p := filepath.Join(dir, "f"+ext)
		if err := os.WriteFile(p, []byte("hello\r\n\r\n\r\n\r\nworld"), 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := Extract(context.Background(), p)
		if err != nil {
			t.Fatalf("%s: %v", ext, err)
		}
		if !strings.HasPrefix(got, "hello") || strings.Contains(got, "\r") {
			t.Errorf("%s: not normalised: %q", ext, got)
		}
	}
}

func TestExtractDataFiles(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"r.csv":  "model,acc\nbase,0.10\n",
		"r.tsv":  "model\tacc\nbase\t0.10\n",
		"r.json": `[{"model":"base","acc":0.10}]`,
	}
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := Extract(context.Background(), p)
		if err != nil || got != "| model | acc |\n| --- | --- |\n| base | 0.10 |" {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
	bad := filepath.Join(dir, "bad.csv")
	if err := os.WriteFile(bad, []byte("a,b\n1,2,3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Extract(context.Background(), bad); err == nil || !strings.Contains(err.Error(), "reading bad.csv") {
		t.Errorf("a malformed file: err = %v", err)
	}
	if _, err := Extract(context.Background(), filepath.Join(dir, "missing.csv")); err == nil {
		t.Error("a missing data file must be an error")
	}
}

func TestAnUnsupportedFileTypeIsAnError(t *testing.T) {
	p := filepath.Join(t.TempDir(), "f.xyz")
	os.WriteFile(p, []byte("x"), 0o644)
	if _, err := Extract(context.Background(), p); err == nil {
		t.Error("unsupported extension should error")
	}
}

func TestExtractMissingFile(t *testing.T) {
	if _, err := Extract(context.Background(), "/no/such/file.txt"); err == nil {
		t.Error("missing file should error")
	}
}

func TestSplitSectionsSingleShortBlock(t *testing.T) {
	secs := SplitSections("f.txt", "Just one short paragraph with no headings.")
	if len(secs) != 1 {
		t.Fatalf("expected 1 section, got %d", len(secs))
	}
	if !strings.Contains(secs[0].Label, "section 1") {
		t.Errorf("bad label: %q", secs[0].Label)
	}
}

func TestSplitSectionsEmpty(t *testing.T) {
	if len(SplitSections("f.txt", "   \n\n  ")) != 0 {
		t.Error("blank input should yield no sections")
	}
	// A document that is only a reference list is known by its entries;
	// a bare "References" heading in the front matter is not end matter.
	refsOnly := "References\n[1] A. Smith. Routing. 2021.\n[2] B. Jones. Scaling. 2022.\n[3] C. Lee. Sparsity. 2023."
	if len(SplitSections("f.txt", refsOnly)) != 0 {
		t.Error("reference-only input should yield no sections")
	}
}
