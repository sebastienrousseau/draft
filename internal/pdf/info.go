// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"path/filepath"
	"strings"
	"time"
)

// Info is the title and authors a PDF records about itself, by the pdfinfo
// that comes with pdftotext. Either is "" when there is none, when path is
// not a PDF or when pdfinfo is missing: it is a courtesy to the reader, never
// a reason to stop.
func Info(ctx context.Context, path string) (title, authors string) {
	abs, err := filepath.Abs(path)
	if err != nil || !strings.EqualFold(filepath.Ext(path), ".pdf") {
		return "", ""
	}
	// Short, since pdfinfo reads a file's trailer and no pages.
	out, err := runTool(ctx, 20*time.Second, "pdfinfo", "-enc", "UTF-8", abs)
	if err != nil {
		return "", ""
	}
	for _, line := range strings.Split(out, "\n") {
		if v, ok := strings.CutPrefix(line, "Title:"); ok {
			title = strings.TrimSpace(v)
		} else if v, ok := strings.CutPrefix(line, "Author:"); ok {
			authors = strings.TrimSpace(v)
		}
	}
	return title, authors
}
