// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package latex

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sebastienrousseau/draft/internal/render"
	"github.com/sebastienrousseau/draft/provenance"
	"github.com/sebastienrousseau/draft/refs"
)

func TestTemplatesAreNotOlderThanTwelveMonths(t *testing.T) {
	ref := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	venues := Venues()
	if len(venues) != 7 {
		t.Fatalf("venues = %d, want 7", len(venues))
	}
	for _, v := range venues {
		if ref.Sub(v.Updated) > 365*24*time.Hour {
			t.Errorf("venue %s updated %s is older than 12 months", v.Name, v.Updated)
		}
		got, err := VenueByName(v.Name)
		if err != nil || got.Name != v.Name {
			t.Errorf("VenueByName(%q) = %+v, %v", v.Name, got, err)
		}
	}
	if _, err := VenueByName("nonexistent"); err == nil {
		t.Error("unknown venue did not fail")
	}
}

func TestLatexNeverShellEscapes(t *testing.T) {
	for _, tool := range []string{"latexmk", "tectonic"} {
		args, err := CompilerArgs(tool, "paper.tex", "/tmp/out")
		if err != nil {
			t.Fatalf("%s: %v", tool, err)
		}
		if slices.Contains(args, "-shell-escape") || slices.Contains(args, "--shell-escape") {
			t.Errorf("%s enables shell escape: %v", tool, args)
		}
	}
	lmk, _ := CompilerArgs("latexmk", "paper.tex", "/tmp/out")
	if !slices.Contains(lmk, "-no-shell-escape") {
		t.Errorf("latexmk missing -no-shell-escape: %v", lmk)
	}
	if _, err := CompilerArgs("pdflatex", "paper.tex", "/tmp/out"); err == nil {
		t.Error("unsupported compiler did not fail")
	}
	if err := CompilePDF(t.Context(), "pdflatex", "paper.tex", t.TempDir()); err == nil {
		t.Error("CompilePDF accepted unsupported compiler")
	}
	if runtime.GOOS == "windows" {
		return
	}
	dir := t.TempDir()
	logFile := filepath.Join(dir, "args.txt")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > '" + logFile + "'\n"
	if err := os.WriteFile(filepath.Join(dir, "latexmk"), []byte(script), 0o700); err != nil { //nolint:gosec // test tool
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err := CompilePDF(t.Context(), "latexmk", "paper.tex", dir); err != nil {
		t.Fatalf("CompilePDF: %v", err)
	}
	raw, err := os.ReadFile(logFile)
	if err != nil || !strings.Contains(string(raw), "-no-shell-escape") {
		t.Fatalf("logged args = %q, err=%v", raw, err)
	}
	failScript := "#!/bin/sh\necho boom >&2\nexit 1\n"
	if err := os.WriteFile(filepath.Join(dir, "tectonic"), []byte(failScript), 0o700); err != nil { //nolint:gosec // test tool
		t.Fatal(err)
	}
	if err := CompilePDF(t.Context(), "tectonic", "paper.tex", dir); err == nil {
		t.Error("failing compiler did not return error")
	}
}

func TestLatexRenderEscapesAndKeepsVerifiedMaths(t *testing.T) {
	if _, err := Render(string([]byte{0xff}), provenance.Attribution{}, Options{}); err == nil {
		t.Error("invalid UTF-8 did not fail")
	}
	if _, err := Render("# T", provenance.Attribution{}, Options{Venue: "unknown"}); err == nil {
		t.Error("unknown venue did not fail")
	}
	body := strings.Join([]string{
		"# Study of 100% & $x^2$",
		"",
		"---",
		"",
		"> Lead note with **bold** and *italic* and `code` and [link](https://example.org).",
		"",
		"## Results",
		"",
		"Verified maths $x^2$ stays, unverified $y^2$ and dangling $ stay escaped [1].",
		"",
		"### Details",
		"",
		"#### Extra",
		"",
		"- item one",
		"",
		"1. ordered one",
		"",
		"| Col | Val |",
		"| --- | --- |",
		"| A_1 | 10% |",
		"",
		"```",
		"x := 1",
		"```",
	}, "\n")
	refList := []refs.Reference{
		{ID: "r1", Label: "1", Key: "smith2024", Title: "Fast Caching & Tuning", FirstAuthor: "Smith", Year: 2024, DOI: "10.1/x", ArXiv: "2401.00001", ISBN: "978-0-12-345678-9", URL: "https://example.org"},
		{ID: "r2", Label: "2", Title: "Second", FirstAuthor: "Lovelace", Year: 2025},
		{ID: "r3"},
	}
	out, err := Render(body, provenance.Attribution{}, Options{
		Venue:          "neurips2026",
		Author:         "Sebastien Rousseau",
		Affiliation:    "Beonux",
		VerifiedQuotes: []string{"The loss satisfies $x^2$ on every split."},
		References:     refList,
	})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	got := string(out)
	for _, want := range []string{
		`\usepackage{neurips_2026}`,
		`100\% \& $x^2$`,
		`Verified maths $x^2$ stays, unverified \$y\textasciicircum{}2\$ and dangling \$ stay escaped \cite{smith2024}.`,
		`\textbf{bold}`,
		`\textit{italic}`,
		`\texttt{code}`,
		`\href{https://example.org}{link}`,
		`\section{Results}`,
		`\subsection{Details}`,
		`\subsubsection{Extra}`,
		`\begin{itemize}`,
		`\begin{enumerate}`,
		`\begin{tabular}{ll}`,
		`\begin{flushleft}`,
		`\hrule`,
		`\bibliography{references}`,
		`Sebastien Rousseau \\ Beonux`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	anon, err := Render("# T\n\nPlain text.", provenance.Attribution{}, Options{Author: "A", Anonymous: true})
	if err != nil || !strings.Contains(string(anon), "Anonymous Author(s)") {
		t.Fatalf("anonymous render = %q, err=%v", anon, err)
	}
	plainAuthor, _ := Render("# T\n\nPlain text.", provenance.Attribution{}, Options{Author: "Solo"})
	if !strings.Contains(string(plainAuthor), `\author{Solo}`) {
		t.Errorf("plain author missing: %s", plainAuthor)
	}
	noAuthor, _ := Render("Plain text without title.", provenance.Attribution{}, Options{})
	if !strings.Contains(string(noAuthor), `\author{}`) {
		t.Errorf("empty author missing: %s", noAuthor)
	}
	bib := WriteBibTeX(refList)
	for _, want := range []string{"@article{smith2024,", "@misc{lovelace2025r2,", "@misc{refr3,", `title = {Fast Caching \& Tuning}`} {
		if !strings.Contains(bib, want) {
			t.Errorf("bib missing %q:\n%s", want, bib)
		}
	}
	if got := EscapeWithMaths("$x^2$ trailing", []string{"$x^2$"}); got != "$x^2$ trailing" {
		t.Errorf("trailing after maths: %q", got)
	}
	if Escape(`\ { } $ & # _ % ~ ^`) != `\textbackslash{} \{ \} \$ \& \# \_ \% \textasciitilde{} \textasciicircum{}` {
		t.Errorf("escape mismatch: %q", Escape(`\ { } $ & # _ % ~ ^`))
	}
	var emptyTable strings.Builder
	writeTable(&emptyTable, render.Block{}, nil, nil)
	if emptyTable.Len() != 0 {
		t.Errorf("empty table wrote %q", emptyTable.String())
	}
}
