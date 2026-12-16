// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"strings"
	"unicode"
)

// --reader auto keeps pdftotext, which reads prose as well as any reader and
// in a fraction of the time, for the pages it reads well, and sends to
// olmOCR only the pages it reads badly: those with no text layer, and those
// whose text says a table or formulae were flattened.

// readerFor is the reader that replaces a format's own for this source, or
// nil: Docling reads PDF and DOCX, the vision readers PDF only.
func readerFor(reader, ext string, ocr OCRServer) func(context.Context, string) (string, error) {
	switch {
	case reader == ReaderDocling && (ext == ".pdf" || ext == ".docx"):
		return observedReader(ReaderDocling, ocr, extractDocling)
	case reader == ReaderOlmOCR && ext == ".pdf":
		return func(ctx context.Context, path string) (string, error) { return extractOlmOCR(ctx, path, ocr) }
	case reader == ReaderAuto && ext == ".pdf":
		return func(ctx context.Context, path string) (string, error) { return extractAuto(ctx, path, ocr) }
	}
	return nil
}

// extractAuto reads a PDF with pdftotext and re-reads with olmOCR each page
// NeedsVLM picks.
func extractAuto(ctx context.Context, path string, srv OCRServer) (string, error) {
	pages, err := pdftotextPages(ctx, path)
	if err != nil {
		return "", err
	}
	var pick []int
	for i, p := range pages {
		if NeedsVLM(p) {
			pick = append(pick, i)
		}
	}
	if len(pick) == 0 {
		// Every page has text: a page without any is always picked.
		text := NormaliseSpace(strings.Join(pages, "\f"))
		srv.report(ReaderPDFToText, text)
		return text, nil
	}
	return readPagesWithOCR(ctx, path, srv, pages, pick)
}

const (
	// autoMathShare is the share of a page's visible characters that are
	// maths symbols (operators, Greek, arrows, script letters) above which
	// its formulae are taken to be what pdftotext lost.
	autoMathShare = 0.02
	// autoNumberLines and autoNumberShare pick a flattened table: pdftotext
	// writes a table's cells one per line, so a page with many lines that
	// are a bare number, and a large share of them, held one.
	autoNumberLines = 8
	autoNumberShare = 0.25
)

// NeedsVLM reports whether a page's pdftotext text shows that a vision
// reader would read it better.
func NeedsVLM(page string) bool {
	visible, maths := 0, 0
	for _, r := range page {
		if unicode.IsSpace(r) {
			continue
		}
		visible++
		if isMathsRune(r) {
			maths++
		}
	}
	if visible == 0 {
		return true // no text layer on this page: a scan
	}
	if float64(maths) > autoMathShare*float64(visible) {
		return true
	}
	lines, numbers := 0, 0
	for _, line := range strings.Split(page, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		lines++
		if isNumberCell(line) {
			numbers++
		}
	}
	return numbers >= autoNumberLines && float64(numbers) >= autoNumberShare*float64(lines)
}

func isMathsRune(r rune) bool {
	switch {
	case r >= 0x2200 && r <= 0x22FF, // mathematical operators
		r >= 0x2190 && r <= 0x21FF,   // arrows
		r >= 0x0391 && r <= 0x03C9,   // Greek
		r >= 0x1D400 && r <= 0x1D7FF, // mathematical alphanumerics
		r >= 0x2070 && r <= 0x209F,   // super- and subscripts
		r == '±', r == '×', r == '÷', r == '√':
		return true
	}
	return false
}

// isNumberCell reports a line that is one number, as a table cell is: digits
// with at most a sign, decimal point or comma, a percent sign, and a ± part.
func isNumberCell(line string) bool {
	digits := 0
	for _, r := range line {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case strings.ContainsRune("+-−.,%± ()", r):
		default:
			return false
		}
	}
	return digits > 0
}
