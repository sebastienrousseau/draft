// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/sebastienrousseau/draft/internal/pdf"
)

type config struct {
	bench, subset, out string
	ocrURL, ocrModel   string
	readers            []string
}

// readersRun are the readers run page by page; auto is assembled after,
// once pdftotext and olmocr have both run.
var readersRun = []string{pdf.ReaderPDFToText, pdf.ReaderOlmOCR, pdf.ReaderDocling}

func runBench(ctx context.Context, c config, log io.Writer) error {
	if err := c.check(); err != nil {
		return err
	}
	list, err := readSubset(c.subset)
	if err != nil {
		return err
	}
	if err := stage(c, list); err != nil {
		return err
	}
	if err := readAll(ctx, c, list, log); err != nil {
		return err
	}
	if !slices.Contains(c.readers, pdf.ReaderPDFToText) || !slices.Contains(c.readers, pdf.ReaderOlmOCR) {
		return nil
	}
	return assembleAuto(c.out, list)
}

func (c config) check() error {
	if c.bench == "" || c.subset == "" || c.out == "" {
		return errors.New("run needs -bench, -subset and -out")
	}
	for _, r := range c.readers {
		if !slices.Contains(readersRun, r) {
			return fmt.Errorf("-readers: %q is not one of %s", r, strings.Join(readersRun, ", "))
		}
	}
	return nil
}

// readAll reads every PDF with each reader in turn, so one reader's pages
// are timed together rather than interleaved with another's.
func readAll(ctx context.Context, c config, list []entry, log io.Writer) error {
	ocr := pdf.OCRServer{URL: c.ocrURL, Model: c.ocrModel}
	for _, r := range c.readers {
		for i, e := range list {
			fmt.Fprintf(log, "%s %d/%d %s\n", r, i+1, len(list), e.pdf)
			if err := readOne(ctx, c.out, r, e.pdf, ocr); err != nil {
				return err
			}
		}
	}
	return nil
}

// stage copies the subset's PDFs, after checking each against its pinned
// SHA-256, and the benchmark's tests for them, into out.
func stage(c config, list []entry) error {
	keep := map[string]bool{}
	for _, e := range list {
		src := filepath.Join(c.bench, "pdfs", e.pdf)
		if sum, err := fileSHA256(src); err != nil || sum != e.sum {
			return fmt.Errorf("%s is not the pinned file (sha256 %s): %v", e.pdf, e.sum, err)
		}
		if err := copyFile(src, filepath.Join(c.out, "pdfs", e.pdf)); err != nil {
			return err
		}
		keep[e.pdf] = true
	}
	tests, err := filepath.Glob(filepath.Join(c.bench, "*.jsonl"))
	if err != nil {
		return err
	}
	for _, t := range tests {
		if err := filterTests(t, filepath.Join(c.out, filepath.Base(t)), keep); err != nil {
			return err
		}
	}
	return nil
}

// filterTests writes the tests of src that are about a kept PDF, and no
// file when there are none.
func filterTests(src, dst string, keep map[string]bool) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	var kept bytes.Buffer
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		var t struct {
			PDF string `json:"pdf"`
		}
		if json.Unmarshal(sc.Bytes(), &t) == nil && keep[t.PDF] {
			kept.Write(sc.Bytes())
			kept.WriteByte('\n')
		}
	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("%s: %w", src, err)
	}
	if kept.Len() == 0 {
		return nil
	}
	return os.WriteFile(dst, kept.Bytes(), 0o600)
}

// outPath is where the scorer looks for a reader's reading of a PDF: its
// one page, read once.
func outPath(out, reader, pdfName string) string {
	return filepath.Join(out, reader, strings.TrimSuffix(pdfName, ".pdf")+"_pg1_repeat1.md")
}

// readOne reads one PDF with one reader, unless it has been, and records
// how long it took. A failure is a reading of nothing: the scorer fails
// that page's tests, as it should, and the run goes on. A server that has
// failed stops the run instead: recorded, its failures would be kept by
// every resumed run as readings of nothing.
func readOne(ctx context.Context, out, reader, pdfName string, ocr pdf.OCRServer) error {
	dst := outPath(out, reader, pdfName)
	if _, err := os.Stat(dst); err == nil {
		return nil
	}
	start := time.Now()
	text, err := pdf.ExtractReader(ctx, filepath.Join(out, "pdfs", pdfName), reader, ocr)
	secs := time.Since(start).Seconds()
	if stopsRun(err) {
		return err
	}
	why := ""
	if err != nil {
		text, why = "", firstLine(err.Error())
	}
	if err := writeFile(dst, strings.ReplaceAll(text, "\f", "\n\n")); err != nil {
		return err
	}
	return appendLine(filepath.Join(out, "timings.tsv"), fmt.Sprintf("%s\t%s\t%.3f\t%s", reader, pdfName, secs, why))
}

// assembleAuto writes what --reader auto would have read: olmocr's page
// where pdftotext's shows a flattened table, formulae or no text, else
// pdftotext's.
func assembleAuto(out string, list []entry) error {
	for _, e := range list {
		plain, err := os.ReadFile(outPath(out, pdf.ReaderPDFToText, e.pdf))
		if err != nil {
			return err
		}
		src := pdf.ReaderPDFToText
		if pdf.NeedsVLM(string(plain)) {
			src = pdf.ReaderOlmOCR
		}
		text, err := os.ReadFile(outPath(out, src, e.pdf))
		if err != nil {
			return err
		}
		if err := writeFile(outPath(out, pdf.ReaderAuto, e.pdf), string(text)); err != nil {
			return err
		}
		if err := appendLine(filepath.Join(out, "auto.tsv"), e.pdf+"\t"+src); err != nil {
			return err
		}
	}
	return nil
}

// stopsRun reports an error that would fail every page the same way: the
// server's. A page that outlasted the reader's limit fails alone.
func stopsRun(err error) bool {
	return errors.Is(err, pdf.ErrOCRServer) && !errors.Is(err, pdf.ErrPageTimeout)
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(s, "\n")
	return strings.ReplaceAll(s, "\t", " ")
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return writeFile(dst, string(b))
}

func writeFile(path, s string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(s), 0o600)
}

func appendLine(path, line string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(f, line); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
