// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/sebastienrousseau/draft/claims"
	"github.com/sebastienrousseau/draft/figure"
	"github.com/sebastienrousseau/draft/internal/atomicfile"
	"github.com/sebastienrousseau/draft/internal/pdf"
)

const (
	figureUsage      = "usage: draft figure <chart|keep> [flags]"
	figureChartUsage = "usage: draft figure chart --ledger FILE --source FILE --spec FILE [--out FILE.svg]"
	figureKeepUsage  = "usage: draft figure keep --source FILE --image FILE --caption TEXT --out DIR [--index N] [--url URL]"
)

// runFigure dispatches `draft figure chart` (P2.17) and `draft figure keep`
// (P2.18).
func runFigure(argv []string, stdout, stderr io.Writer) int {
	if len(argv) == 0 {
		fmt.Fprintln(stderr, figureUsage)
		return 2
	}
	switch strings.TrimSpace(argv[0]) {
	case "chart":
		return runFigureChart(argv[1:], stdout, stderr)
	case "keep":
		return runFigureKeep(argv[1:], stdout, stderr)
	case "-h", "--help":
		fmt.Fprintln(stdout, figureUsage)
		return 0
	default:
		fmt.Fprintf(stderr, "draft figure: unknown subcommand %q\n%s\n", argv[0], figureUsage)
		return 2
	}
}

// runFigureChart validates a JSON chart spec against claims re-verified from a
// ledger and source document, then renders deterministic pure-Go SVG.
func runFigureChart(argv []string, stdout, stderr io.Writer) int {
	fs := commandFlags("draft figure chart", figureChartUsage, stderr)
	ledgerPath := fs.String("ledger", "", "verified claim ledger (.json or .md)")
	sourcePath := fs.String("source", "", "source document to re-verify ledger claims against")
	specPath := fs.String("spec", "", "JSON chart specification file")
	outPath := fs.String("out", "", "output SVG file (default: stdout)")
	if code, stop := parseFlags(fs, argv); stop {
		return code
	}
	if *ledgerPath == "" || *sourcePath == "" || *specPath == "" || fs.NArg() != 0 {
		fmt.Fprintln(stderr, figureChartUsage)
		return 2
	}
	svg, err := renderChartFromFiles(*ledgerPath, *sourcePath, *specPath)
	if err != nil {
		fmt.Fprintln(stderr, "draft figure chart:", err)
		return 1
	}
	if *outPath == "" {
		_, _ = stdout.Write(svg)
		return 0
	}
	if err := atomicfile.Write(*outPath, svg, 0o644); err != nil {
		fmt.Fprintln(stderr, "draft figure chart:", err)
		return 1
	}
	fmt.Fprintln(stdout, *outPath)
	return 0
}

func renderChartFromFiles(ledgerPath, sourcePath, specPath string) ([]byte, error) {
	recs, err := reverifyLedgerForFigure(ledgerPath, sourcePath)
	if err != nil {
		return nil, err
	}
	specBytes, err := os.ReadFile(specPath)
	if err != nil {
		return nil, err
	}
	var spec figure.Spec
	if err := json.Unmarshal(specBytes, &spec); err != nil {
		return nil, fmt.Errorf("invalid spec JSON: %w", err)
	}
	if err := figure.ValidateSpec(spec, recs, nil); err != nil {
		return nil, err
	}
	return figure.RenderSVG(spec)
}

// reverifyLedgerForFigure enforces the repository invariant that a saved
// ledger is always re-verified verbatim against its source before use.
func reverifyLedgerForFigure(ledgerPath, sourcePath string) ([]claims.Record, error) {
	ledgerData, err := os.ReadFile(ledgerPath)
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	srcText, err := pdf.Extract(ctx, sourcePath)
	if err != nil {
		return nil, err
	}
	srcText = pdf.WithHyphens(ctx, sourcePath, srcText)
	doc := pdf.SplitDocument(filepath.Base(sourcePath), srcText)
	secs := make([]claims.Section, len(doc.Sections))
	for i, s := range doc.Sections {
		secs[i] = claims.Section{Label: s.Label, Body: s.Body, FirstPage: s.FirstPage}
	}
	recs, _, err := claims.ResumeLedger(ledgerData, secs)
	return recs, err
}

// runFigureKeep verifies a figure caption verbatim against its source text and
// copies the image under open licences or returns a link otherwise.
func runFigureKeep(argv []string, stdout, stderr io.Writer) int {
	fs := commandFlags("draft figure keep", figureKeepUsage, stderr)
	sourcePath := fs.String("source", "", "source document containing the caption and licence notice")
	imagePath := fs.String("image", "", "extracted figure image file")
	caption := fs.String("caption", "", "verbatim figure caption from the source")
	outDir := fs.String("out", "", "article set directory to store figures/ under")
	index := fs.Int("index", 1, "1-based figure index in the source")
	sourceURL := fs.String("url", "", "canonical source URL for linking when reuse is restricted")
	if code, stop := parseFlags(fs, argv); stop {
		return code
	}
	if *sourcePath == "" || *imagePath == "" || *caption == "" || *outDir == "" || fs.NArg() != 0 {
		fmt.Fprintln(stderr, figureKeepUsage)
		return 2
	}
	srcText, err := pdf.Extract(context.Background(), *sourcePath)
	if err != nil {
		fmt.Fprintln(stderr, "draft figure keep:", err)
		return 1
	}
	res, err := figure.KeepSourceFigure(figure.SourceFigure{
		Index:     *index,
		Caption:   *caption,
		ImagePath: *imagePath,
		SourceURL: *sourceURL,
	}, srcText, srcText, *outDir)
	if err != nil {
		fmt.Fprintln(stderr, "draft figure keep:", err)
		return 1
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(res)
	return 0
}
