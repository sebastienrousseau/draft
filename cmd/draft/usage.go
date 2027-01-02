// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/sebastienrousseau/draft/engine"
	"github.com/sebastienrousseau/draft/internal/brand"
)

// usageExamples is the example list the help text and the generated manpage
// both render, so a new example cannot appear in one and not the other.
var usageExamples = [][2]string{
	{"draft run --dry-run batch.conf", "preview a batch without moving inputs"},
	{"draft run --engine codex batch.conf", "draft and archive a batch"},
	{"draft queue add paper.pdf", "enqueue a paper for offline or online runs"},
	{"draft queue run --offline --budget 30m", "process the queue in a bounded offline slice"},
	{"draft factcheck final/article-final.md", "apply source-backed corrections to an article set"},
	{`draft "2603.23420.pdf"`, "one paper"},
	{"draft a.pdf b.pdf c.pdf", "three drafts, queued"},
	{"draft 2604.05018", "download an arXiv paper first"},
	{"draft --merge paper.pdf results.csv", "ground numbers in a results file"},
	{"draft --merge notes.md paper.pdf", "combine into a single draft"},
	{"draft --engine ollama paper.pdf", "force the local model"},
	{"draft --review draft.md paper.pdf", "enhance an existing draft"},
	{"draft --frontmatter source/x-body.md", "regenerate the yaml + final set"},
	{"draft disclose --venue iclr final/x-final.md", "generate venue AI-use disclosure from provenance"},
	{"draft latex --venue neurips2026 final/x-final.md", "render an article set to LaTeX (add --pdf to compile)"},
	{"draft figure chart --ledger l.json --source s.pdf --spec c.json", "render a grounded SVG chart from verified claims"},
	{"draft check paper.pdf", "verify a manuscript's references and citations"},
}

// usageBanner prints the logo, or the wordmark when the logo is off, and the
// one-line description that opens --help.
func usageBanner(w io.Writer) {
	if brand.ShowLogo() {
		fmt.Fprint(w, brand.Logo(false))
	} else {
		fmt.Fprint(w, "  "+brand.Accent.Render(brand.Wordmark)+"  "+brand.Subtle.Render(brand.Tagline)+"\n\n")
	}
	fmt.Fprintf(w, "  %s\n\n", brand.Help.Render("draft "+version+" — research PDFs into grounded Markdown drafts"))
}

// usage prints the branded help: the logo and wordmark, then coral section
// headings over the reference text. Colour is dropped automatically when the
// output is not a terminal, and DRAFT_SHOW_LOGO=0 suppresses the logo.
func usage(w io.Writer) {
	w = brand.Writer(w)
	head := func(s string) string { return brand.Title.Render(s) }
	flag := func(s string) string { return brand.Accent.Render(s) }
	dim := func(s string) string { return brand.Help.Render(s) }

	usageBanner(w)

	fmt.Fprintf(w, "%s\n  draft [flags] <source> [more-sources...]\n  draft queue <add|list|run> [flags]           (offline queue and online upgrade)\n  draft check [flags] <manuscript> [more...]   (see draft check -h)\n  draft serve [--root DIR] [--http ADDR]      (tools for agents, over MCP)\n\n", head("USAGE"))
	fmt.Fprintf(w, "  %s\n  %s\n\n",
		dim("Bare filenames resolve against ~/Drop/Drafts/Sources."),
		dim("Each source becomes its own draft, processed as a queue."))

	fmt.Fprintf(w, "%s\n", head("EXAMPLES"))
	for _, ex := range usageExamples {
		fmt.Fprintf(w, "  %-40s %s\n", ex[0], dim("# "+ex[1]))
	}
	fmt.Fprintln(w)

	fmt.Fprintf(w, "%s\n", head("ENGINE"))
	fmt.Fprintf(w, `  In auto mode (default) draft writes with the first installed AI coding-agent
  CLI, using that tool's own logged-in session — no API token. Supported
  providers, in preference order:

    %s

  claude, copilot, codex and agy are verified and run without tools. claude-acp
  is verified but keeps its own tools; a turn that runs one fails. The rest are
  experimental (output unverified, or tools not taken away) and used by auto
  only with --experimental. Force any by name.

  If a session call fails because the machine is offline, draft fails over to a
  local Ollama model and stays there for the rest of the run. A prompt the model
  declines is not a provider failure: the section is recorded as having no
  claims and the provider is kept.

`, strings.Join(engine.ProviderNames(), ", "))

	fmt.Fprintf(w, "%s\n", head("FLAGS"))
	for _, f := range flagHelp {
		fmt.Fprintf(w, "  %s%s%s\n", flag(f[0]), strings.Repeat(" ", max(1, 23-len(f[0]))), dim(f[1]))
	}
	fmt.Fprintln(w)

	for _, s := range helpSections {
		fmt.Fprintf(w, "%s\n", head(s.title))
		for _, line := range s.lines {
			fmt.Fprintf(w, "  %s\n", dim(line))
		}
		fmt.Fprintln(w)
	}

	fmt.Fprintf(w, "%s\n  %s\n\n", head("REQUIREMENTS"),
		dim("pdftotext (Poppler) for PDFs, textutil for DOCX, plus either a session CLI (online) or a running Ollama server (offline).\n  "+
			"Optional: docling (--reader docling) reads PDF and DOCX with tables and headings intact, on every platform, slower."))

	fmt.Fprintf(w, "%s\n  %s\n", head("KEYS"),
		dim("q / esc quit · enter queue another source · j/k · arrows · pgup/pgdn scroll"))
}
