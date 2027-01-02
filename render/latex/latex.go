// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package latex

import (
	"cmp"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/sebastienrousseau/draft/internal/render"
	"github.com/sebastienrousseau/draft/provenance"
	"github.com/sebastienrousseau/draft/refs"
)

// Options configures LaTeX rendering for a single article.
type Options struct {
	Venue          string
	Author         string
	Affiliation    string
	Anonymous      bool
	VerifiedQuotes []string
	References     []refs.Reference
	// Bibliography is the .bib file that lists References, without its
	// extension. Empty is "references".
	Bibliography string
}

// Render turns Markdown body and its sentence attribution into deterministic
// LaTeX source bound to opts.Venue.
func Render(body string, att provenance.Attribution, opts Options) ([]byte, error) {
	if !utf8.ValidString(body) {
		return nil, fmt.Errorf("latex: the article is not valid UTF-8")
	}
	venue, err := VenueByName(opts.Venue)
	if err != nil {
		return nil, err
	}
	art := render.Parse(body, att.Sentences)
	var b strings.Builder
	writeHeader(&b, venue, art.Title, opts)
	citeKeys := buildCiteKeys(opts.References)
	for _, blk := range art.Blocks {
		writeBlock(&b, blk, opts.VerifiedQuotes, citeKeys)
	}
	if len(opts.References) > 0 {
		fmt.Fprintf(&b, "\n\\bibliographystyle{plain}\n\\bibliography{%s}\n", cmp.Or(opts.Bibliography, "references"))
	}
	b.WriteString("\\end{document}\n")
	return []byte(b.String()), nil
}

func writeHeader(b *strings.Builder, venue Venue, title string, opts Options) {
	b.WriteString(venue.DocumentClass + "\n")
	b.WriteString(venue.Preamble + "\n")
	if title != "" {
		fmt.Fprintf(b, "\\title{%s}\n", EscapeWithMaths(title, opts.VerifiedQuotes))
	}
	b.WriteString("\\author{" + authorLine(opts) + "}\n")
	b.WriteString("\\begin{document}\n")
	if title != "" {
		b.WriteString("\\maketitle\n")
	}
}

func authorLine(opts Options) string {
	if opts.Anonymous {
		return "Anonymous Author(s)"
	}
	if opts.Author == "" {
		return ""
	}
	if opts.Affiliation == "" {
		return Escape(opts.Author)
	}
	return Escape(opts.Author) + ` \\ ` + Escape(opts.Affiliation)
}

func buildCiteKeys(list []refs.Reference) map[string]string {
	out := make(map[string]string, len(list))
	for _, r := range list {
		if r.Label != "" {
			out["["+r.Label+"]"] = `\cite{` + BibKey(r) + `}`
		}
	}
	return out
}

func writeBlock(b *strings.Builder, blk render.Block, quotes []string, citeKeys map[string]string) {
	switch blk.Kind {
	case render.Heading:
		fmt.Fprintf(b, "\n%s{%s}\n", headingCommand(blk.Level), renderSpans(blk.Spans, quotes, citeKeys))
	case render.Paragraph:
		b.WriteString("\n" + renderSpans(blk.Spans, quotes, citeKeys) + "\n")
	case render.List:
		writeList(b, blk, quotes, citeKeys)
	case render.Quote, render.Lead:
		b.WriteString("\n\\begin{quote}\n")
		for _, child := range blk.Children {
			writeBlock(b, child, quotes, citeKeys)
		}
		b.WriteString("\\end{quote}\n")
	case render.CodeBlock:
		writeCodeBlock(b, blk.Items)
	case render.Table:
		writeTable(b, blk, quotes, citeKeys)
	case render.Rule:
		b.WriteString("\n\\hrule\n")
	}
}

func headingCommand(level int) string {
	switch level {
	case 1, 2:
		return `\section`
	case 3:
		return `\subsection`
	default:
		return `\subsubsection`
	}
}

func writeList(b *strings.Builder, blk render.Block, quotes []string, citeKeys map[string]string) {
	env := "itemize"
	if blk.Ordered {
		env = "enumerate"
	}
	fmt.Fprintf(b, "\n\\begin{%s}\n", env)
	for _, item := range blk.Items {
		fmt.Fprintf(b, "  \\item %s\n", renderSpans(item, quotes, citeKeys))
	}
	fmt.Fprintf(b, "\\end{%s}\n", env)
}

// writeCodeBlock escapes each line. In a verbatim environment the text itself
// could end it, and what follows would be read as commands.
func writeCodeBlock(b *strings.Builder, lines [][]render.Span) {
	b.WriteString("\n\\begin{flushleft}\n")
	for _, line := range lines {
		var text strings.Builder
		for _, sp := range line {
			text.WriteString(sp.Text)
		}
		if strings.TrimSpace(text.String()) == "" {
			b.WriteString("\\mbox{}\\\\\n")
			continue
		}
		b.WriteString(`\texttt{` + strings.ReplaceAll(Escape(text.String()), " ", `\ `) + "}\\\\\n")
	}
	b.WriteString("\\end{flushleft}\n")
}

func writeTable(b *strings.Builder, blk render.Block, quotes []string, citeKeys map[string]string) {
	if len(blk.Rows) == 0 {
		return
	}
	cols := len(blk.Rows[0])
	align := strings.Repeat("l", cols)
	fmt.Fprintf(b, "\n\\begin{tabular}{%s}\n\\hline\n", align)
	for i, row := range blk.Rows {
		cells := make([]string, len(row))
		for j, cell := range row {
			cells[j] = renderSpans(cell, quotes, citeKeys)
		}
		b.WriteString(strings.Join(cells, " & ") + " \\\\\n")
		if i == 0 {
			b.WriteString("\\hline\n")
		}
	}
	b.WriteString("\\hline\n\\end{tabular}\n")
}

func renderSpans(spans []render.Span, quotes []string, citeKeys map[string]string) string {
	var b strings.Builder
	for _, sp := range spans {
		text := replaceCitations(sp.Text, quotes, citeKeys)
		text = styleSpan(text, sp)
		b.WriteString(text)
	}
	return b.String()
}

func replaceCitations(text string, quotes []string, citeKeys map[string]string) string {
	if len(citeKeys) == 0 {
		return EscapeWithMaths(text, quotes)
	}
	escaped := EscapeWithMaths(text, quotes)
	for marker, cmd := range citeKeys {
		escaped = strings.ReplaceAll(escaped, Escape(marker), cmd)
	}
	return escaped
}

func styleSpan(text string, sp render.Span) string {
	if sp.Style&render.Code != 0 {
		text = `\texttt{` + text + `}`
	}
	if sp.Style&render.Bold != 0 {
		text = `\textbf{` + text + `}`
	}
	if sp.Style&render.Italic != 0 {
		text = `\textit{` + text + `}`
	}
	if sp.Href != "" {
		text = `\href{` + Escape(sp.Href) + `}{` + text + `}`
	}
	return text
}
