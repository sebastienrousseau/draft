// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/provenance"
)

func renderPDF(t *testing.T, body string, att provenance.Attribution) []byte {
	t.Helper()
	out, err := Render(PDF, body, att, Meta{Lang: "en-GB"})
	if err != nil {
		t.Fatal(err)
	}
	checkXref(t, out)
	return out
}

// checkXref confirms every cross-reference entry points at its object, the
// first thing a strict reader checks and the last a lenient one forgives.
func checkXref(t *testing.T, pdf []byte) {
	t.Helper()
	m := regexp.MustCompile(`startxref\n(\d+)\n%%EOF\n$`).FindSubmatch(pdf)
	if m == nil {
		t.Fatal("no startxref")
	}
	at, _ := strconv.Atoi(string(m[1]))
	entries := regexp.MustCompile(`(\d{10}) 00000 n `).FindAllSubmatch(pdf[at:], -1)
	for i, e := range entries {
		off, _ := strconv.Atoi(string(e[1]))
		if want := fmt.Sprintf("%d 0 obj\n", i+1); !bytes.HasPrefix(pdf[off:], []byte(want)) {
			t.Fatalf("xref entry %d points at %q", i+1, pdf[off:off+12])
		}
	}
}

func TestPDFDestinationsCarryClaimIDs(t *testing.T) {
	body, att := attributed()
	pdf := string(renderPDF(t, body, att))
	for _, want := range []string{
		"/URI (https://doi.org/10.1/x)", "/Lang <FEFF0065006E002D00470042>",
		"+DejaVuSerif-Bold /Encoding /Identity-H", "+DejaVuSansMono /Encoding /Identity-H",
	} {
		if !strings.Contains(pdf, want) {
			t.Errorf("missing %q", want)
		}
	}
	// Both claims name the place sentence 4 starts, on the first page.
	page := regexp.MustCompile(`/Kids \[(\d+) 0 R`).FindStringSubmatch(pdf)[1]
	for _, c := range []string{"c0123456789", "cabcdefabcd"} {
		if want := "/" + c + "_s4 [" + page + " 0 R /XYZ "; !strings.Contains(pdf, want) {
			t.Errorf("missing %q", want)
		}
	}
}

// pdftotext is the reader draft itself uses for PDFs: a rendition it reads
// back to the article's words is one draft check can read.
func TestPDFReadsBackThroughPdftotext(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}
	body, att := attributed()
	text := pdftotext(t, renderPDF(t, body, att))
	want := alnum("The Result That Holds" + "A single number tells the story." + "TL;DR. A grounded look." + "Score. 0.82 on the test set." +
		"Executive Summary" + "The system reached 0.82 on the test set." + "What the result shows" +
		"The system reached 0.82 on the test set [1]. It held across runs, as seed=3 shows." +
		"3. First point." + "4. Second point carried on." + "Detail" + "See https://example.org/a and the paper." +
		"References" + "1. Lu, Chen (2024). Title. Venue. https://doi.org/10.1/x")
	if got := alnum(text); got != want {
		t.Errorf("pdftotext read\n%s\nwant\n%s", got, want)
	}
}

func pdftotext(t *testing.T, pdf []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "a.pdf")
	if err := os.WriteFile(path, pdf, 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("pdftotext", "-enc", "UTF-8", path, "-").CombinedOutput()
	if err != nil {
		t.Fatalf("pdftotext could not read the rendition: %v: %s", err, out)
	}
	return string(out)
}

// A character the font has no glyph for fails the PDF and is named, rather
// than drawn as an empty box or left out.
func TestPDFRefusesACharacterItCannotDraw(t *testing.T) {
	for body, char := range map[string]string{"# T\n\nthe set 𝔰 here\n": "U+1D530", "# T\n\n- 名\n": "U+540D", "# \u0378\n": "U+0378"} {
		if _, err := Render(PDF, body, provenance.Attribution{}, Meta{}); err == nil || !strings.Contains(err.Error(), char+" ") || !strings.Contains(err.Error(), "cannot draw") {
			t.Errorf("%q: got %v", body, err)
		}
	}
}

// What the real articles hold beyond Windows-1252 (Greek, arrows,
// operators, a combining mark) draws, and reads back as itself.
func TestPDFDrawsWhatArticlesHold(t *testing.T) {
	body := "# Δ and λ\n\n“Quoted” — café, 5 €, η ≤ √2, ∀x ∃y, a ↔ b, x̄, ∞ − 1, `code θ`, **β** *χ* ***ε***.\n"
	pdf := renderPDF(t, body, provenance.Attribution{})
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}
	got := strings.Join(strings.Fields(pdftotext(t, pdf)), " ")
	if want := "Δ and λ “Quoted” — café, 5 €, η ≤ √2, ∀x ∃y, a ↔ b, x̄, ∞ − 1, code θ, β χ ε."; got != want {
		t.Errorf("read back\n%s\nwant\n%s", got, want)
	}
}

// A long article breaks across pages, a heading never ends a page, and a
// word longer than a line is cut rather than run off the page.
func TestPDFPaginatesAndWraps(t *testing.T) {
	var b strings.Builder
	b.WriteString("# Long\n\n" + strings.Repeat("x", 200) + "\n\n---\n\n")
	for i := range 60 {
		fmt.Fprintf(&b, "## Section %d\n\n%s\n\n", i, strings.Repeat("word ", 60))
	}
	pdf := renderPDF(t, b.String(), provenance.Attribution{})
	pages := regexp.MustCompile(`/Count (\d+)`).FindSubmatch(pdf)
	if n, _ := strconv.Atoi(string(pages[1])); n < 5 {
		t.Errorf("want several pages, got %s", pages[1])
	}
	if !bytes.Contains(pdf, []byte(" l S\n")) && !bytes.Contains(pdf, []byte("FlateDecode")) {
		t.Error("no content")
	}
	if _, err := exec.LookPath("pdftotext"); err == nil {
		text := pdftotext(t, pdf)
		if got := strings.Count(alnum(text), "word"); got != 60*60 {
			t.Errorf("want every word once, got %d", got)
		}
		if !strings.Contains(alnum(text), strings.Repeat("x", 200)) {
			t.Error("the long word lost characters")
		}
	}
}

// The less common shapes: nothing at all, a rule before any text, a
// heading below level three, a tab, and a paragraph longer than a page.
func TestUnusualTextReadsBackFromThePDF(t *testing.T) {
	for body, want := range map[string]string{
		"":                                 "",
		"---\n":                            "",
		"# T\n\n#### Small\n\ntab\there\n": "TSmalltabhere",
		"# T\n\n" + strings.Repeat("word ", 1500): "T" + strings.Repeat("word", 1500),
	} {
		pdf := renderPDF(t, body, provenance.Attribution{})
		if _, err := exec.LookPath("pdftotext"); err == nil {
			if got := alnum(pdftotext(t, pdf)); got != want {
				t.Errorf("%.20q: read back %.60q, want %.60q", body, got, want)
			}
		}
	}
}

func TestLinesWrapAtTheirWidth(t *testing.T) {
	// Every character and space one point wide: a line of 5 holds five.
	w := func(s string) atom {
		a := atom{runes: []rune(s), space: true, spaceW: 1}
		for range a.runes {
			a.glyphs, a.adv = append(a.glyphs, 0), append(a.adv, 1)
		}
		return a
	}
	lines := wrap([]atom{w("aa"), w("bbbbbbb"), w("cc"), w("d"), w("eeeeeeeee")}, 5)
	var got []string
	for _, l := range lines {
		var s []string
		for _, a := range l {
			s = append(s, fmt.Sprintf("%s%v", string(a.runes), a.space))
		}
		got = append(got, strings.Join(s, ","))
	}
	if want := "aafalse|bbbbbfalse|bbfalse,cctrue|dfalse|eeeeefalse|eeeefalse"; strings.Join(got, "|") != want {
		t.Errorf("got %s, want %s", strings.Join(got, "|"), want)
	}
}

func TestNumbersAreWrittenShort(t *testing.T) {
	for f, want := range map[float64]string{72: "72", 595.28: "595.28", 10.5: "10.5", 0.004: "0"} {
		if got := number(f); got != want {
			t.Errorf("num(%v) = %s, want %s", f, got, want)
		}
	}
}
