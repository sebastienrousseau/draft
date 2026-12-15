// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"strings"
)

func (s OCRServer) report(reader, text string) {
	if s.ReportReader == nil || strings.TrimSpace(text) == "" {
		return
	}
	model := ""
	if reader == ReaderOlmOCR {
		model = s.withDefaults().Model
	}
	s.ReportReader(reader, model)
}

func observedReader(name string, server OCRServer, read func(context.Context, string) (string, error)) func(context.Context, string) (string, error) {
	return func(ctx context.Context, path string) (string, error) {
		text, err := read(ctx, path)
		if err == nil {
			server.report(name, text)
		}
		return text, err
	}
}

func formatReader(ext string) string {
	switch ext {
	case ".pdf":
		return ReaderPDFToText
	case ".docx":
		return "textutil"
	default:
		return "native"
	}
}

func reportOCRPages(server OCRServer, pages []string, vision []bool) {
	for i, text := range pages {
		name := ReaderPDFToText
		if vision[i] {
			name = ReaderOlmOCR
		}
		server.report(name, text)
	}
}
