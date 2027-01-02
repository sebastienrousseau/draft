// SPDX-FileCopyrightText: 2027 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package latex

import (
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/provenance"
)

// A paper can hold any text, and a quote that matches it is no less the
// paper's: neither code nor maths may carry a command of its own.
func TestTextOfAPaperRunsNoCommand(t *testing.T) {
	for _, body := range []string{
		"# T\n\n```\nx\n\\end{verbatim}\\input{/etc/hosts}\n```\n",
		"# T\n\nA value $\\input{/etc/hosts}$ here.\n",
		"# T\n\nA value $^^5cinput{/etc/hosts}$ here.\n",
		"# T\n\nA value $x}\\input{/etc/hosts}{$ here.\n",
	} {
		out, err := Render(body, provenance.Attribution{}, Options{Venue: "generic", VerifiedQuotes: []string{body}})
		if err != nil || strings.Contains(string(out), `\input`) || strings.Contains(string(out), "^^") {
			t.Errorf("%q: %v\n%s", body, err, out)
		}
	}
}

func TestOnlyPlainMathsIsPassedOn(t *testing.T) {
	for span, want := range map[string]bool{
		`$\alpha_{i}^2 \leq 0.05$`: true, `$\frac{a}{b} \times 10^{-3}$`: true, `$x = 3$`: true,
		`$\write18{ls}$`: false, `$\def\a{b}$`: false, `$\alpha + \input{x}$`: false, `$x^^41$`: false, `$a}b{c$`: false, `${a$`: false, `$a % b$`: false, `$\alphabet$`: false,
	} {
		if got := plainMaths(span); got != want {
			t.Errorf("%s: %v, want %v", span, got, want)
		}
	}
}

// latexmk runs the Perl in any latexmkrc it finds.
func TestLatexmkReadsNoSettingsFile(t *testing.T) {
	args, err := CompilerArgs("latexmk", "a.tex", "out")
	if err != nil || args[0] != "-norc" {
		t.Errorf("args %v, %v", args, err)
	}
}

func TestCodeKeepsItsLinesAndSpaces(t *testing.T) {
	out, err := Render("# T\n\n```\na_b\n\n  c\n```\n", provenance.Attribution{}, Options{Venue: "generic"})
	if want := "\\texttt{a\\_b}\\\\\n\\mbox{}\\\\\n\\texttt{\\ \\ c}\\\\\n"; err != nil || !strings.Contains(string(out), want) {
		t.Errorf("%v\n%s", err, out)
	}
}

// Four venues hand their style out themselves. The note names the file that
// the template looks for.
func TestAVenueWithItsOwnStyleSaysWhichFileIsMissing(t *testing.T) {
	for _, v := range Venues() {
		style := venueStyle[v.Name]
		asks := strings.Contains(v.Preamble, `\IfFileExists{`)
		if asks != (style != "") || !strings.Contains(v.Preamble, style) || (v.StyleNote() != "") != asks || !strings.Contains(v.StyleNote(), style) {
			t.Errorf("%s: style %q, note %q", v.Name, style, v.StyleNote())
		}
	}
}
