// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/sebastienrousseau/draft/provenance"
)

func TestMathsLettersHaveAnOrdinaryLetterAndAStyle(t *testing.T) {
	for r, want := range map[rune]struct {
		r     rune
		style Style
	}{
		'𝐀': {'A', Bold}, '𝐳': {'z', Bold}, '𝐴': {'A', Italic}, '𝐿': {'L', Italic}, '𝑧': {'z', Italic},
		'𝑨': {'A', Bold | Italic}, '𝒛': {'z', Bold | Italic},
		'𝚨': {'Α', Bold}, '𝛼': {'α', Italic}, '𝜕': {'∂', Italic}, '𝝕': {'ϖ', Bold | Italic}, '𝝎': {'ω', Bold | Italic},
		'𝟎': {'0', Bold}, '𝟗': {'9', Bold},
		// The neighbours of each run, and ordinary text, are left alone.
		'\U0001D3FF': {'\U0001D3FF', 0}, '𝒜': {'𝒜', 0}, '𝔰': {'𝔰', 0}, '𝞉': {'𝞉', 0}, '𝝖': {'𝝖', 0}, '𝟘': {'𝟘', 0}, 'L': {'L', 0}, 'α': {'α', 0},
	} {
		if got, style := plainMath(r); got != want.r || style != want.style {
			t.Errorf("%c (%U): got %c %d, want %c %d", r, r, got, style, want.r, want.style)
		}
	}
}

// Every letter the PDF redraws has a glyph in the face it is redrawn in, so
// none of them turns into a refusal.
func TestEveryMathsLetterDraws(t *testing.T) {
	var b strings.Builder
	b.WriteString("# T\n\n")
	for _, a := range mathAlphabets {
		for i := range a.styles * len(a.chars) {
			b.WriteRune(a.first + rune(i))
			b.WriteString(" ")
		}
	}
	if _, err := Render(PDF, b.String(), provenance.Attribution{}, Meta{}); err != nil {
		t.Error(err)
	}
}

func TestAFormulaReadsBackFromThePDF(t *testing.T) {
	body := "# The 𝐿 loss\n\nWith\ufeff 𝐿(𝑥)\u2060 = 𝛼𝐱 + 𝟐,\u200b as *𝐿* and **𝛼** show.\n"
	pdf := renderPDF(t, body, provenance.Attribution{})
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}
	got := strings.Join(strings.Fields(pdftotext(t, pdf)), " ")
	if want := "The L loss With L(x) = αx + 2, as L and α show."; got != want {
		t.Errorf("read back\n%s\nwant\n%s", got, want)
	}
}

func TestAWordSplitsOnlyWhereItsStyleChanges(t *testing.T) {
	var got []string
	for _, a := range piecesOf("ab𝐿𝑥c", Bold) {
		got = append(got, fmt.Sprint(string(a.runes), a.style))
	}
	if want := "ab1|Lx3|c1"; strings.Join(got, "|") != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// The break between two lines is in a sentence that runs over it, and in
// neither of two sentences that meet there.
func TestALineBreakBelongsToTheSentenceAroundIt(t *testing.T) {
	body := "One.  \nTwo.\n"
	for want, sentences := range map[int][]provenance.Sentence{
		-1: {{Index: 0, Start: 0, End: 4}, {Index: 1, Start: 7, End: 11}},
		5:  {{Index: 5, Start: 0, End: 11}},
	} {
		for _, s := range Parse(body, sentences).Blocks[0].Spans {
			if s.Text == lineBreak && s.Sentence != want {
				t.Errorf("the break is in sentence %d, want %d", s.Sentence, want)
			}
		}
	}
}

// A page too narrow for one character, as quotes nested thirty deep leave
// it, still ends.
func TestAPageWithNoRoomStillEnds(t *testing.T) {
	if got := words(wrap(glued("ab", "c"), -5)); got != "a|b|c" {
		t.Errorf("got %q", got)
	}
}

// glued is a word of one-point characters set as pieces that touch.
func glued(parts ...string) []atom {
	var out []atom
	for i, p := range parts {
		a := atom{runes: []rune(p), space: i == 0, spaceW: 1}
		for range a.runes {
			a.glyphs, a.adv = append(a.glyphs, 0), append(a.adv, 1)
		}
		out = append(out, a)
	}
	return out
}

func words(lines [][]atom) string {
	var out []string
	for _, l := range lines {
		s := ""
		for _, a := range l {
			if a.space {
				s += " "
			}
			s += string(a.runes)
		}
		out = append(out, s)
	}
	return strings.Join(out, "|")
}

// A word of several styles stays on one line when it fits on one.
func TestAWordOfSeveralPiecesMovesAsOne(t *testing.T) {
	for want, atoms := range map[string][]atom{
		"aa bb|cc,":    append(append(glued("aa"), glued("bb")...), glued("cc", ",")...),
		"aaa|bb,c":     append(glued("aaa"), glued("bb", ",", "c")...),
		"a|bbb,":       append(glued("a"), glued("bbb", ",")...),
		"a|bb,c|d":     append(append(glued("a"), glued("bb", ",", "c")...), glued("d")...),
		"a|bbb|ccc":    append(glued("a"), glued("bbb", "ccc")...),
		"aa|bbbbb":     append(glued("aa"), glued("bbbbb")...),
		"aaaa|bbbb":    glued("aaaa", "bbbb"),
		"a|bbbb|cc":    append(glued("a"), glued("bbbb", "cc")...),
		"aa bb":        append(glued("aa"), glued("bb")...),
		"aa bb|c d":    append(append(append(glued("aa"), glued("bb")...), glued("c")...), glued("d")...),
		"aaaaa|b ccc,": append(append(glued("aaaaa"), glued("b")...), glued("ccc", ",")...),
	} {
		width := 5.0
		if strings.HasSuffix(want, "ccc,") {
			width = 6
		}
		if got := words(wrap(atoms, width)); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

// Two spaces at the end of a line keep the lines apart in every format; one
// newline alone is a space.
func TestALineBreakIsKept(t *testing.T) {
	body := "# T\n\nPublished today  \n*Source:* a paper\nthat goes on.\n"
	html, err := Render(HTML, body, provenance.Attribution{}, Meta{})
	if err != nil || !strings.Contains(string(html), "Published today<br>\n<em>Source:</em> a paper that goes on.") {
		t.Errorf("HTML: %v\n%s", err, html)
	}
	if doc := docxText(t, body); strings.Count(doc, "<w:br/>") != 1 {
		t.Errorf("DOCX:\n%s", doc)
	}
	l := atoms(Parse(body, nil).Blocks[0].Spans)
	for i := range l {
		if err := shape(&l[i], bodySize); err != nil {
			t.Fatal(err)
		}
	}
	lines := strings.Split(words(wrap(l, 400)), "|")
	if len(lines) != 2 || lines[0] != "Published today" || lines[1] != "Source: a paper that goes on." {
		t.Errorf("PDF: %q", lines)
	}
}

func docxText(t *testing.T, body string) string {
	t.Helper()
	out, err := Render(DOCX, body, provenance.Attribution{}, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	return unzip(t, out)["word/document.xml"]
}

// A viewer names the article even when its title is not the first line.
func TestThePDFIsNamedAfterItsFirstHeading(t *testing.T) {
	for body, want := range map[string]string{
		"# First\n\nText.\n":                             "First",
		"**TECHNOLOGY**\n\n## Not this\n\n# The title\n": "The title",
		"Text only.\n":                                   "",
	} {
		if got := string(renderPDF(t, body, provenance.Attribution{})); !strings.Contains(got, "/Title "+textString(want)+" >>") {
			t.Errorf("%q: not named %q", body, want)
		}
	}
}
