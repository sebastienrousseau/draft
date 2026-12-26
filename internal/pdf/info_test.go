// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInfoReadsAPDFsOwnRecord(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a shell script stands in for pdfinfo")
	}
	dir := t.TempDir()
	tool := "#!/bin/sh\necho 'Title:           Pumps in Winter: A Trial'\necho 'Subject: x'\necho 'Author:   Ann Lee; Bo Ek'\n"
	if err := os.WriteFile(filepath.Join(dir, "pdfinfo"), []byte(tool), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	src := filepath.Join(dir, "a.PDF")
	if err := os.WriteFile(src, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if title, authors := Info(context.Background(), src); title != "Pumps in Winter: A Trial" || authors != "Ann Lee; Bo Ek" {
		t.Errorf("%q by %q", title, authors)
	}
	if title, authors := Info(context.Background(), strings.TrimSuffix(src, ".PDF")+".md"); title+authors != "" {
		t.Errorf("a Markdown file has a PDF's record: %q by %q", title, authors)
	}
}

func TestInfoWithoutPdfinfoIsEmpty(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if title, authors := Info(context.Background(), "a.pdf"); title+authors != "" {
		t.Errorf("%q by %q", title, authors)
	}
}
