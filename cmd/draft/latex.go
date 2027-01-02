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

	"github.com/sebastienrousseau/draft/internal/atomicfile"
	"github.com/sebastienrousseau/draft/provenance"
	"github.com/sebastienrousseau/draft/render/latex"
)

const latexUsage = "usage: draft latex [--venue NAME] [--anonymous] [--author NAME] [--affiliation ORG] [--pdf] [--compiler latexmk|tectonic] [--out DIR] <article.md>"

// compileLatexPDF is overridden in unit tests so PDF compilation is tested
// without requiring TeX on every CI runner.
var compileLatexPDF = latex.CompilePDF

// runLatex implements `draft latex`, rendering a grounded Markdown draft set
// to a venue-formatted .tex file and optionally compiling it to PDF with
// shell escape disabled.
func runLatex(argv []string, stdout, stderr io.Writer) int {
	fs := commandFlags("draft latex", latexUsage, stderr)
	venue := fs.String("venue", "generic", "built-in venue template: generic, arxiv, iclr2026, neurips2026, cvpr2026, acl2026 or ieee-conf")
	anonymous := fs.Bool("anonymous", false, "omit author and affiliation for double-blind submission")
	author := fs.String("author", "", "author name for the LaTeX header")
	affiliation := fs.String("affiliation", "", "author affiliation for the LaTeX header")
	compilePDF := fs.Bool("pdf", false, "compile the rendered .tex file to PDF with shell escape disabled")
	compiler := fs.String("compiler", "latexmk", "LaTeX compiler for --pdf: latexmk or tectonic")
	outDir := fs.String("out", "", "output directory (default: beside the input Markdown)")
	if code, stop := parseFlags(fs, argv); stop {
		return code
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, latexUsage)
		return 2
	}
	template, err := latex.VenueByName(*venue)
	if err != nil {
		fmt.Fprintln(stderr, "draft latex:", err)
		return 2
	}
	if note := template.StyleNote(); note != "" {
		fmt.Fprintln(stderr, "draft latex:", note)
	}
	return writeLatexCommand(fs.Arg(0), *outDir, *compilePDF, *compiler, latex.Options{
		Venue:       template.Name,
		Author:      *author,
		Affiliation: *affiliation,
		Anonymous:   *anonymous,
	}, stdout, stderr)
}

func writeLatexCommand(srcPath, outDir string, compilePDF bool, compiler string, opts latex.Options, stdout, stderr io.Writer) int {
	raw, err := os.ReadFile(srcPath)
	if err != nil {
		fmt.Fprintln(stderr, "draft latex:", err)
		return 1
	}
	body := stripLeadingFrontmatter(string(raw))
	att, quotes := loadSiblingAttribution(srcPath)
	opts.VerifiedQuotes = quotes
	data, err := latex.Render(body, att, opts)
	if err != nil {
		fmt.Fprintln(stderr, "draft latex:", err)
		return 1
	}
	dir := outDir
	if dir == "" {
		dir = filepath.Dir(srcPath)
	}
	stem := strings.TrimSuffix(filepath.Base(srcPath), filepath.Ext(srcPath))
	if strings.HasSuffix(stem, "-final") {
		stem += "-" + opts.Venue // the set's own .tex is bound to its manifest
	}
	texPath := filepath.Join(dir, stem+".tex")
	if err := atomicfile.Write(texPath, data, 0o644); err != nil {
		fmt.Fprintln(stderr, "draft latex:", err)
		return 1
	}
	fmt.Fprintln(stdout, texPath)
	if compilePDF {
		if err := compileLatexPDF(context.Background(), compiler, texPath, dir); err != nil {
			fmt.Fprintln(stderr, "draft latex:", err)
			return 1
		}
		fmt.Fprintln(stdout, filepath.Join(dir, stem+".pdf"))
	}
	return 0
}

// stripLeadingFrontmatter drops a leading YAML frontmatter block delimited by
// "---" lines so rendered LaTeX contains only the article body.
func stripLeadingFrontmatter(md string) string {
	trimmed := strings.TrimLeft(md, "\r\n")
	if !strings.HasPrefix(trimmed, "---\n") {
		return md
	}
	rest := trimmed[4:]
	if _, after, ok := strings.Cut(rest, "\n---\n"); ok {
		return strings.TrimLeft(after, "\r\n")
	}
	return md
}

// loadSiblingAttribution loads the provenance attribution JSON beside a draft
// final Markdown file when present, returning verified quotes so verbatim
// maths passes through LaTeX escaping.
func loadSiblingAttribution(mdPath string) (provenance.Attribution, []string) {
	stem := strings.TrimSuffix(filepath.Base(mdPath), "-final.md")
	attPath := filepath.Join(filepath.Dir(filepath.Dir(mdPath)), "provenance", stem+"-attribution.json")
	b, err := os.ReadFile(attPath)
	if err != nil {
		return provenance.Attribution{}, nil
	}
	var att provenance.Attribution
	if err := json.Unmarshal(b, &att); err != nil {
		return provenance.Attribution{}, nil
	}
	quotes := make([]string, 0, len(att.Claims))
	for _, c := range att.Claims {
		quotes = append(quotes, c.Quote)
	}
	return att, quotes
}
