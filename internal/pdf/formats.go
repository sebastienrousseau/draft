// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package pdf

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/sebastienrousseau/draft/data"
)

// formats reads a source by its extension, once ExtractWith has resolved
// its path and settled the reader. Markdown, text, LaTeX and results files
// are read directly whatever the reader; PDF and DOCX go through it.
var formats = map[string]func(ctx context.Context, path, ext string) (string, error){
	".md":    readPlain,
	".txt":   readPlain,
	".tex":   readTeX,
	".pdf":   readPDF,
	".docx":  readDOCX,
	".csv":   readData,
	".tsv":   readData,
	".json":  readData,
	".html":  readHTML,
	".htm":   readHTML,
	".xhtml": readHTML,
	".epub":  readEPUB,
}

func readPlain(_ context.Context, path, _ string) (string, error) {
	b, err := readCapped(path)
	if err != nil {
		return "", err
	}
	return NormaliseSpace(string(b)), nil
}

// readTeX reads LaTeX, which carries maths as exact text, which is the whole
// reason to accept it: pdftotext scrambles a formula and a layout reader only
// approximates it. deTeX strips comments and the preamble and leaves the body
// verbatim, so a SOURCE_QUOTE still matches byte for byte.
func readTeX(_ context.Context, path, _ string) (string, error) {
	b, err := readCapped(path)
	if err != nil {
		return "", err
	}
	text := NormaliseSpace(deTeX(string(b)))
	if text == "" {
		return "", ErrNoTextLayer
	}
	return text, nil
}

// readPDF reads in reading order, not physical layout. `-layout` preserves
// the visual arrangement, which on a two-column paper splices the left and
// right columns onto shared lines — sentences then break mid-thought and
// merge with unrelated text, so a claim's SOURCE_QUOTE can never match the
// source verbatim. Poppler's default flows each column in turn.
func readPDF(ctx context.Context, path, _ string) (string, error) {
	out, err := runTool(ctx, 120*time.Second, "pdftotext", path, "-")
	if err != nil {
		return "", fmt.Errorf("pdftotext: %w", err)
	}
	text := NormaliseSpace(out)
	if text == "" {
		return "", ErrNoTextLayer
	}
	return text, nil
}

// readDOCX converts through textutil, which is macOS-only; elsewhere DOCX is
// unsupported rather than a confusing "command not found".
func readDOCX(ctx context.Context, path, _ string) (string, error) {
	if operatingSystem != "darwin" {
		return "", fmt.Errorf("DOCX extraction requires macOS (textutil); convert to PDF or Markdown first")
	}
	out, err := runTool(ctx, 120*time.Second, "textutil", "-convert", "txt", "-stdout", path)
	if err != nil {
		return "", fmt.Errorf("textutil: %w", err)
	}
	return NormaliseSpace(out), nil
}

// readData renders a results file as Markdown tables, whose cells
// claims.TableClaims reads as claims.
func readData(_ context.Context, path, ext string) (string, error) {
	b, err := readCapped(path)
	if err != nil {
		return "", err
	}
	text, err := data.Render(ext, b)
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", filepath.Base(path), err)
	}
	return NormaliseSpace(text), nil
}
