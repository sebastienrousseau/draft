// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package render

import (
	"strings"
	"testing"
	"unicode"

	"github.com/sebastienrousseau/draft/provenance"
)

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
	if got := text(wrap(glued("ab", "c"), -5)); got != "a|b|c" {
		t.Errorf("got %q", got)
	}
}

// glued is a word of one-point characters set as pieces that touch.
func glued(parts ...string) []atom {
	var out []atom
	for i, p := range parts {
		a := atom{runes: []rune(p), space: i == 0, spaceW: 1}
		for range a.runes {
			a.faces, a.adv, a.kern = append(a.faces, 0), append(a.adv, 1), append(a.kern, 0)
		}
		out = append(out, a)
	}
	return out
}

func text(lines [][]atom) string {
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
		if got := text(wrap(atoms, width)); got != want {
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
	l := atoms(Parse(body, nil).Blocks[0].Spans, &elem{tag: "P"})
	for i := range l {
		if err := shape(&l[i], bodySize, false); err != nil {
			t.Fatal(err)
		}
	}
	lines := strings.Split(text(wrap(l, 400)), "|")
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
		"**TECHNOLOGY**\n\n## Not this\n\n# R&D <now>\n": "R&amp;D &lt;now&gt;",
		"Text only.\n":                                   "",
	} {
		if got := string(renderPDF(t, body, provenance.Attribution{})); strings.Contains(got, "<dc:title>") != (want != "") ||
			want != "" && !strings.Contains(got, "<rdf:li xml:lang=\"x-default\">"+want+"</rdf:li>") {
			t.Errorf("%q: not named %q", body, want)
		}
	}
}

// A small formula, and what only marks a place, read back as they are read
// aloud.
func TestAFormulaReadsBackFromThePDF(t *testing.T) {
	body := "# The 𝐿 loss\n\nWith\ufeff 𝐿(𝑥)\u2060 = 𝛼𝐱 + 𝟐,\u200b as *𝐿* shows.\n\n\u200b\n"
	got := strings.Join(strings.Fields(withoutFoot(strings.Join(pagesOf(t, body), ""))), " ")
	if want := "The 𝐿 loss With 𝐿(𝑥) = 𝛼𝐱 + 𝟐, as 𝐿 shows."; got != want {
		t.Errorf("read back\n%s\nwant\n%s", got, want)
	}
}

// Every letter of the mathematical alphabets draws.
func TestEveryMathsLetterDraws(t *testing.T) {
	missing := 0
	for r := rune(0x1D400); r <= 0x1D7FF; r++ {
		if _, ok := faceWith(sans, r); !ok && unicode.IsPrint(r) {
			missing++
		}
	}
	if missing != 0 {
		t.Errorf("%d letters have no glyph", missing)
	}
}

// Headings that follow one another are kept together, and still go over the
// page when there are more of them than it holds.
func TestMoreHeadingsThanAPageHoldsGoOver(t *testing.T) {
	pages := pagesOf(t, "# T\n\n"+strings.Repeat("## Heading\n\n", 80))
	if n := strings.Count(strings.Join(pages, ""), "Heading"); len(pages) < 3 || n != 80 {
		t.Errorf("%d headings on %d pages", n, len(pages))
	}
}

// Four articles printed the tags of "T<sub>safe</sub>" (2026-12-31).
func TestAnIndexIsLoweredAndAPowerRaised(t *testing.T) {
	body := "# T\n\nWait T<sub>safe</sub> of 10<sup>6</sup> s, *n<sub>i</sub>* and <sub>open.\n\n<aside class=\"post-lead\"><p>A<sub>b</sub>c<sup>d</sup></p></aside>\n"
	pdf := renderPDF(t, body, provenance.Attribution{})
	for _, want := range []string{" " + number(bodySize*0.7) + " Tf 1 0 0 1 ", "/TextPosition /Sub", "/TextPosition /Sup"} {
		if !strings.Contains(string(pdf), want) && !strings.Contains(strings.Join(contents(t, pdf), " "), want) {
			t.Errorf("missing %s", want)
		}
	}
	page, err := Render(HTML, body, provenance.Attribution{}, Meta{})
	for _, want := range []string{"T<sub>safe</sub> of 10<sup>6</sup> s, <em>n</em><em><sub>i</sub></em> and &lt;sub&gt;open.", "A<sub>b</sub>c<sup>d</sup>"} {
		if err != nil || !strings.Contains(string(page), want) {
			t.Errorf("missing %s in\n%s", want, page)
		}
	}
	doc, err := Render(DOCX, body, provenance.Attribution{}, Meta{})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`<w:rPr><w:vertAlign w:val="subscript"/></w:rPr><w:t xml:space="preserve">safe<`, `<w:vertAlign w:val="superscript"/></w:rPr><w:t xml:space="preserve">6<`} {
		if !strings.Contains(unzip(t, doc)["word/document.xml"], want) {
			t.Errorf("missing %s", want)
		}
	}
}
